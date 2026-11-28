package manage

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/metatube-community/metatube-sdk-go/common/throttle"
	"github.com/metatube-community/metatube-sdk-go/provider/fanza"
	"github.com/metatube-community/metatube-sdk-go/provider/javdb"
)

// Settings are the runtime toggles the backend owns.
//
// These used to be extra fields on the native MetaTube plugin settings page
// (PluginConfiguration.Plus.cs). An upstream plugin build does not declare
// them, so Emby drops them from MetaTube.json as soon as its settings page is
// saved. The backend therefore keeps its own copy on disk and treats it as the
// single source of truth; MetaTube.json is read only once, to migrate the
// values that a metatube-plus plugin build wrote there.
type Settings struct {
	FanzaRateLimit string `json:"fanza_rate_limit"`
	JavdbRateLimit string `json:"javdb_rate_limit"`
	ActorFallback  bool   `json:"actor_fallback"`
	DisableSummary bool   `json:"disable_summary"`

	// UncensoredGenre keeps the "无码破解" genre in sync with the file name.
	// It replaces the plugin-side OrganizeMetadataTask addition.
	UncensoredGenre bool `json:"uncensored_genre"`
	// UncensoredHour is the local hour the genre pass runs at (0-23).
	UncensoredHour int `json:"uncensored_hour"`
}

var (
	settingsMu   sync.Mutex
	settings     Settings
	settingsPath string
	settingsMod  time.Time
)

// defaultSettings mirrors the defaults the metatube-plus plugin shipped with.
func defaultSettings() Settings {
	return Settings{
		FanzaRateLimit:  "0",
		JavdbRateLimit:  "10s",
		ActorFallback:   true,
		DisableSummary:  false,
		UncensoredGenre: true,
		UncensoredHour:  3,
	}
}

// parseDurationOr accepts a Go duration ("10s", "1m") or a bare number of
// seconds ("1", "10"), which is how the rate limits were written by hand in
// MetaTube.json. An empty value or "0" means no throttling.
func parseDurationOr(s string) (time.Duration, bool) {
	s = strings.TrimSpace(s)
	if s == "" || s == "0" {
		return 0, true
	}
	if d, err := time.ParseDuration(s); err == nil {
		return d, true
	}
	// Bare number: seconds.
	if n, err := strconv.ParseFloat(s, 64); err == nil && n >= 0 {
		return time.Duration(n * float64(time.Second)), true
	}
	return 0, false
}

// GetSettings returns a copy of the current settings for the console.
func GetSettings() Settings {
	settingsMu.Lock()
	defer settingsMu.Unlock()
	return settings
}

// initSettings loads the persisted settings, creating the file on first run by
// migrating whatever a metatube-plus plugin build left in MetaTube.json.
func initSettings() {
	c := getConfig()
	if c != nil && c.SettingsFile != "" {
		settingsMu.Lock()
		settingsPath = c.SettingsFile
		settingsMu.Unlock()
	}

	if s, ok := loadSettingsFile(); ok {
		settingsMu.Lock()
		settings = s
		settingsMu.Unlock()
		return
	}

	// First run: seed from the plugin config so existing behaviour carries over.
	s := defaultSettings()
	if legacy, ok := readLegacyPluginSettings(); ok {
		s.DisableSummary = legacy.DisableSummary
		s.ActorFallback = legacy.EnableActorFallback
		if strings.TrimSpace(legacy.FanzaRateLimit) != "" {
			s.FanzaRateLimit = legacy.FanzaRateLimit
		}
		if strings.TrimSpace(legacy.JavdbRateLimit) != "" {
			s.JavdbRateLimit = legacy.JavdbRateLimit
		}
		if legacy.EnableUncensoredBadge != nil {
			s.UncensoredGenre = *legacy.EnableUncensoredBadge
		}
	}
	settingsMu.Lock()
	settings = s
	settingsMu.Unlock()
	if err := saveSettingsFile(); err != nil {
		log.Printf("[manage] settings: cannot persist initial values: %v", err)
	} else {
		log.Printf("[manage] settings: migrated from MetaTube.json to %s", settingsPath)
	}
}

// SaveSettings validates, persists and applies a new settings value.
func SaveSettings(s Settings) error {
	if s.UncensoredHour < 0 || s.UncensoredHour > 23 {
		return errInvalidHour
	}
	if _, ok := parseDurationOr(s.FanzaRateLimit); !ok {
		return errBadFanzaLimit
	}
	if _, ok := parseDurationOr(s.JavdbRateLimit); !ok {
		return errBadJavdbLimit
	}

	settingsMu.Lock()
	settings = s
	settingsMu.Unlock()

	if err := saveSettingsFile(); err != nil {
		return err
	}
	ApplySettings()
	log.Printf("[manage] settings saved")
	return nil
}

// ApplySettings pushes the current settings into the live pipeline, throttles
// and Emby-related switches. Safe to call repeatedly.
func ApplySettings() {
	s := GetSettings()
	if app := getPipeline(); app != nil {
		app.SetDisableSummary(s.DisableSummary)
		app.SetActorFallbackEnabled(s.ActorFallback)
	}
	if d, ok := parseDurationOr(s.FanzaRateLimit); ok {
		throttle.Set(fanza.Name, d)
	}
	if d, ok := parseDurationOr(s.JavdbRateLimit); ok {
		throttle.Set(javdb.Name, d)
	}
}

func loadSettingsFile() (Settings, bool) {
	settingsMu.Lock()
	path := settingsPath
	settingsMu.Unlock()
	if path == "" {
		return Settings{}, false
	}
	info, err := os.Stat(path)
	if err != nil {
		return Settings{}, false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Settings{}, false
	}
	var s Settings
	if err := json.Unmarshal(data, &s); err != nil {
		return Settings{}, false
	}
	// An explicit zero hour means midnight, which is valid; only an absent
	// file falls back to defaults, so no post-processing is needed here.
	settingsMu.Lock()
	settingsMod = info.ModTime()
	settingsMu.Unlock()
	return s, true
}

func saveSettingsFile() error {
	settingsMu.Lock()
	path := settingsPath
	s := settings
	settingsMu.Unlock()
	if path == "" {
		return nil // console disabled: keep the values in memory only
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		return err
	}
	if info, err := os.Stat(path); err == nil {
		settingsMu.Lock()
		settingsMod = info.ModTime()
		settingsMu.Unlock()
	}
	return nil
}

// reloadSettingsIfChanged picks up edits made directly to the settings file.
func reloadSettingsIfChanged() {
	settingsMu.Lock()
	path, mod := settingsPath, settingsMod
	settingsMu.Unlock()
	if path == "" {
		return
	}
	info, err := os.Stat(path)
	if err != nil || !info.ModTime().After(mod) {
		return
	}
	if s, ok := loadSettingsFile(); ok {
		settingsMu.Lock()
		settings = s
		settingsMu.Unlock()
		ApplySettings()
		log.Printf("[manage] settings reloaded from disk")
	}
}

var (
	errInvalidHour   = errSettings("运行时段的钟点必须是 0-23")
	errBadFanzaLimit = errSettings("FANZA 冷却间隔格式无效，例如 3s 或 0")
	errBadJavdbLimit = errSettings("JavDB 冷却间隔格式无效，例如 10s 或 0")
)

type errSettings string

func (e errSettings) Error() string { return string(e) }

// legacyPluginSettings are the extra fields a metatube-plus plugin build wrote
// into MetaTube.json. They are read exactly once, to migrate an existing
// installation; an upstream build drops them the next time its settings page
// is saved, which is why the backend owns them from then on.
type legacyPluginSettings struct {
	DisableSummary        bool    `json:"DisableSummary"`
	EnableActorFallback   bool    `json:"EnableActorFallback"`
	FanzaRateLimit        string  `json:"FanzaRateLimit"`
	JavdbRateLimit        string  `json:"JavdbRateLimit"`
	EnableUncensoredBadge *bool   `json:"EnableUncensoredBadge"`
}

// readLegacyPluginSettings reads the plugin-written toggles, if still present.
func readLegacyPluginSettings() (legacyPluginSettings, bool) {
	path := pluginConfigPath()
	if path == "" {
		return legacyPluginSettings{}, false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return legacyPluginSettings{}, false
	}
	var v legacyPluginSettings
	if json.Unmarshal(data, &v) != nil {
		return legacyPluginSettings{}, false
	}
	return v, true
}
