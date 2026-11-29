package cmd

// This file holds everything metatube-plus adds on top of the upstream cmd
// package: the extra flags, the MT_* environment overrides, the enrich
// pipeline and the operator console. cmd.go keeps the upstream structure and
// only calls into here, so an upstream change to cmd.go stays mergeable.

import (
	"encoding/json"
	goflag "flag"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/metatube-community/metatube-sdk-go/common/enrich"
	"github.com/metatube-community/metatube-sdk-go/engine"
	"github.com/metatube-community/metatube-sdk-go/internal/envconfig"
	"github.com/metatube-community/metatube-sdk-go/internal/seed"
	"github.com/metatube-community/metatube-sdk-go/manage"
	"github.com/metatube-community/metatube-sdk-go/provider"
	"github.com/metatube-community/metatube-sdk-go/route"
	"github.com/metatube-community/metatube-sdk-go/route/auth"
)

// Extra is embedded into Config so the upstream field list stays untouched.
type Extra struct {
	// TranslateLang is the target language for genre translation.
	TranslateLang string

	// summary switch
	DisableSummary bool

	// operator console
	Manage           bool
	ManageEmbyURL    string
	ManageEmbyAPIKey string
	ManageEmbyUserID string
	// ManageEmbyLibraries is a CSV of Emby library ids to scope scanning.
	ManageEmbyLibraries string

	// mapping tables (applied to every provider by the enrich pipeline)
	MappingActorFile    string
	MappingInfoFile     string
	MappingOnline       bool
	MappingSyncInterval time.Duration

	// GenreDictFile is the persistent Japanese->Chinese tag dictionary.
	// Empty means "<dir of mapping files>/genre_dict.json".
	GenreDictFile string

	// EmbyPluginDir is a read-only mount of Emby plugin configuration
	// directories, used for conflict checks against the plugin's settings.
	EmbyPluginDir string

	// ManageSettingsFile is the backend-owned runtime settings JSON. It holds
	// the switches that used to live on the plugin settings page, which an
	// upstream plugin build no longer declares.
	ManageSettingsFile string

	// ActorFallback is a CSV of provider names consulted when a scrape
	// returned no actors (e.g. "JavDB"). Empty disables the fallback.
	ActorFallback string
}

// registerExtraFlags declares the metatube-plus flags on the upstream flag set.
func registerExtraFlags(flag *goflag.FlagSet) {
	flag.StringVar(&Config.TranslateLang, "translate-lang", "zh-CN", "Target language for genre translation")
	flag.BoolVar(&Config.DisableSummary, "disable-summary", false, "Disable movie summaries (no scrape output, no translation)")
	flag.BoolVar(&Config.Manage, "manage", false, "Enable the operator console (/ui)")
	flag.StringVar(&Config.EmbyPluginDir, "emby-plugin-dir", "/emby-plugins", "Read-only mount of Emby plugin configurations (for conflict checks)")
	flag.StringVar(&Config.ManageSettingsFile, "manage-settings-file", "/data/manage-settings.json", "Backend-owned runtime settings JSON")
	flag.StringVar(&Config.ManageEmbyURL, "manage-emby-url", "", "Emby server base URL for the operator console")
	flag.StringVar(&Config.ManageEmbyAPIKey, "manage-emby-api-key", "", "Emby API key for the operator console")
	flag.StringVar(&Config.ManageEmbyUserID, "manage-emby-user-id", "", "Emby user id for the operator console")
	flag.StringVar(&Config.ManageEmbyLibraries, "manage-emby-libraries", "", "CSV of Emby library ids the console may scan")
	flag.StringVar(&Config.MappingActorFile, "mapping-actor-file", "", "Local actor mapping table path")
	flag.StringVar(&Config.MappingInfoFile, "mapping-info-file", "", "Local genre/tag mapping table path")
	flag.StringVar(&Config.GenreDictFile, "genre-dict", "", "Persistent genre dictionary path (default: next to the mapping files)")
	flag.StringVar(&Config.ActorFallback, "actor-fallback", "JavDB", "CSV of providers used to fill missing actors")
	flag.BoolVar(&Config.MappingOnline, "mapping-online", true, "Enable online actor-mapping source sync")
	flag.DurationVar(&Config.MappingSyncInterval, "mapping-sync-interval", 24*time.Hour, "Online mapping sync interval")
}

// prepareExtra installs the shared pipeline and the console log capture.
func prepareExtra(opts []engine.Option) ([]engine.Option, *enrich.Pipeline) {
	if written, err := seed.EnsureMappingInfo(Config.MappingInfoFile); err != nil {
		log.Printf("[seed] install genre mapping table: %v", err)
	} else if written {
		log.Printf("[seed] installed built-in genre mapping table: %s", Config.MappingInfoFile)
	}

	// Mirror standard/engine/gin logs into the console ring before anything logs.
	engineLogger := manage.InstallLogCapture()
	opts = append(opts, engine.WithLogger(engineLogger))

	// One metadata pipeline for every provider.
	pipe := buildEnrichPipeline()
	opts = append(opts, engine.WithEnrich(pipe))
	return opts, pipe
}

// mountExtra attaches the operator console to the router built by upstream.
func mountExtra(ginApp *gin.Engine, pipe *enrich.Pipeline, token auth.Validator) *gin.Engine {
	pipe.SetActorFallback(buildActorFallback())
	manage.SetPipeline(pipe)
	ginApp.GET("/healthz", manage.HealthHandler)

	if Config.Manage && Config.ManageEmbyURL != "" {
		var libraries []string
		for _, lib := range strings.Split(Config.ManageEmbyLibraries, ",") {
			if lib = strings.TrimSpace(lib); lib != "" {
				libraries = append(libraries, lib)
			}
		}
		manage.Setup(&manage.Config{
			EmbyURL:             Config.ManageEmbyURL,
			EmbyAPIKey:          Config.ManageEmbyAPIKey,
			EmbyUserID:          Config.ManageEmbyUserID,
			EmbyLibraryIDs:      libraries,
			ActorMappingPath:    Config.MappingActorFile,
			EmbyPluginDir:       Config.EmbyPluginDir,
			SettingsFile:        Config.ManageSettingsFile,
			MappingOnline:       Config.MappingOnline && Config.MappingActorFile != "",
			MappingSyncInterval: Config.MappingSyncInterval,
		})
		manage.SetBackendURL("http://127.0.0.1:" + Config.Port)
		manage.StartPluginSettingsWatch()
		manage.RegisterRoutes(ginApp, route.RequireToken(token))
	} else if Config.MappingOnline && Config.MappingActorFile != "" {
		manage.Setup(&manage.Config{
			ActorMappingPath:    Config.MappingActorFile,
			EmbyPluginDir:       Config.EmbyPluginDir,
			MappingOnline:       true,
			MappingSyncInterval: Config.MappingSyncInterval,
		})
	}
	return ginApp
}

// applyExtraEnv applies MT_ prefixed environment variables on top
// of ff's plain-name env parsing, so backend settings follow the same MT_*
// convention as the provider configs.
func applyExtraEnv() {
	if v := os.Getenv("MT_TRANSLATE_LANG"); v != "" {
		Config.TranslateLang = v
	}
	if v := os.Getenv("MT_DISABLE_SUMMARY"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			Config.DisableSummary = b
		}
	}
	if v := os.Getenv("MT_MANAGE"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			Config.Manage = b
		}
	}
	if v := os.Getenv("MT_MANAGE_EMBY_URL"); v != "" {
		Config.ManageEmbyURL = v
	}
	if v := os.Getenv("MT_MANAGE_EMBY_API_KEY"); v != "" {
		Config.ManageEmbyAPIKey = v
	}
	if v := os.Getenv("MT_MANAGE_EMBY_USER_ID"); v != "" {
		Config.ManageEmbyUserID = v
	}
	if v := os.Getenv("MT_MANAGE_EMBY_LIBRARIES"); v != "" {
		Config.ManageEmbyLibraries = v
	}
	if v := os.Getenv("MT_MAPPING_ACTOR_FILE"); v != "" {
		Config.MappingActorFile = v
	}
	if v := os.Getenv("MT_MAPPING_INFO_FILE"); v != "" {
		Config.MappingInfoFile = v
	}
	if v := os.Getenv("MT_GENRE_DICT"); v != "" {
		Config.GenreDictFile = v
	}
	if v := os.Getenv("MT_EMBY_PLUGIN_DIR"); v != "" {
		Config.EmbyPluginDir = v
	}
	if v := os.Getenv("MT_MANAGE_SETTINGS_FILE"); v != "" {
		Config.ManageSettingsFile = v
	}
	if v := os.Getenv("MT_ACTOR_FALLBACK"); v != "" {
		Config.ActorFallback = v
	}
	if v := os.Getenv("MT_MAPPING_ONLINE"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			Config.MappingOnline = b
		}
	}
	if v := os.Getenv("MT_MAPPING_SYNC_INTERVAL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			Config.MappingSyncInterval = d
		}
	}
}

// buildEnrichPipeline assembles the post-processing pipeline used by every
// provider. Mapping tables load lazily: a missing file only disables that step
// until the table appears, without a restart.
func buildEnrichPipeline() *enrich.Pipeline {
	cfg := enrich.Config{
		TranslateLang:  Config.TranslateLang,
		DisableSummary: Config.DisableSummary,
		CleanSummary:   true,
		// ActorFallbackDisabled keeps its zero value (fallback on); the plugin
		// settings page can turn it off and the backend follows at runtime.
	}
	if Config.MappingActorFile != "" {
		cfg.Actors = enrich.NewLazyActor(Config.MappingActorFile)
	}
	if Config.MappingInfoFile != "" {
		cfg.Info = enrich.NewLazyInfo(Config.MappingInfoFile)
	}
	cfg.Genres = enrich.LoadGenreDict(genreDictPath())
	return enrich.New(cfg)
}

// javNumberRe matches a standard JAV number (FLAV-414, BLOR-211, START-015,
// T-38027) and rejects multi-segment labels such as FC2-PPV-xxx, where an actor
// lookup never pays off.
var javNumberRe = regexp.MustCompile(`(?i)^[a-z]{1,10}-?\d{2,6}$`)

// negativeActors remembers numbers whose fallback already failed, so a
// library refresh does not hammer JavDB for the same unfixable titles.
var (
	negativeMu    sync.Mutex
	negativeUntil = map[string]time.Time{}
)

const negativeTTL = 12 * time.Hour

// negativeFilePath stores the negative cache next to the mapping tables, so a
// restart does not re-query JavDB for titles without actors.
func negativeFilePath() string {
	if Config.MappingActorFile == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(Config.MappingActorFile), "negative_actors.json")
}

var negativeLoaded bool

func loadNegativeCache() {
	negativeMu.Lock()
	defer negativeMu.Unlock()
	if negativeLoaded {
		return
	}
	negativeLoaded = true
	path := negativeFilePath()
	if path == "" {
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var raw map[string]int64
	if json.Unmarshal(data, &raw) != nil {
		return
	}
	now := time.Now()
	for k, v := range raw {
		if t := time.Unix(v, 0); t.After(now) {
			negativeUntil[k] = t
		}
	}
	if len(negativeUntil) > 0 {
		log.Printf("[enrich] negative actor cache loaded: %d entries", len(negativeUntil))
	}
}

func saveNegativeCacheLocked() {
	path := negativeFilePath()
	if path == "" {
		return
	}
	raw := make(map[string]int64, len(negativeUntil))
	for k, v := range negativeUntil {
		raw[k] = v.Unix()
	}
	if data, err := json.Marshal(raw); err == nil {
		_ = os.WriteFile(path, data, 0o644)
	}
}

func negativeHit(number string) bool {
	loadNegativeCache()
	negativeMu.Lock()
	defer negativeMu.Unlock()
	until, ok := negativeUntil[number]
	if !ok {
		return false
	}
	if time.Now().After(until) {
		delete(negativeUntil, number)
		return false
	}
	return true
}

func negativeMark(number string) {
	loadNegativeCache()
	negativeMu.Lock()
	negativeUntil[number] = time.Now().Add(negativeTTL)
	saveNegativeCacheLocked()
	negativeMu.Unlock()
	log.Printf("[FALLBACK] number=%s result=miss (12h 内不再尝试)", number)
}

// genreDictPath resolves the tag dictionary location: explicit config wins,
// otherwise it lives next to the mapping tables.
func genreDictPath() string {
	if Config.GenreDictFile != "" {
		return Config.GenreDictFile
	}
	if Config.MappingActorFile != "" {
		return filepath.Join(filepath.Dir(Config.MappingActorFile), "genre_dict.json")
	}
	return ""
}

// buildActorFallback fills in actors when the primary provider returned none.
// JavBus mirrors DMM, so it is empty for exactly the titles that lack actors in
// DMM; JavDB keeps its own cast list and is the only source that can fill the
// gap. Only movies with zero actors are looked up, so the common path does not
// pay for it; failures are cached for 12h (negativeTTL) and the provider's
// throttle still applies.
func buildActorFallback() func(number string) []string {
	providers := make([]provider.MovieProvider, 0, 2)
	for _, name := range strings.Split(Config.ActorFallback, ",") {
		if name = strings.TrimSpace(name); name == "" {
			continue
		}
		p, err := provider.GetMovieProviderByName(name)
		if err != nil {
			log.Printf("[enrich] actor fallback %q unavailable: %v", name, err)
			continue
		}
		configureFallbackProvider(p, name)
		providers = append(providers, p)
	}
	if len(providers) == 0 {
		return nil
	}
	return func(number string) []string {
		n := strings.TrimSpace(number)
		if n == "" || !javNumberRe.MatchString(n) || negativeHit(n) {
			return nil
		}
		for _, p := range providers {
			info, err := p.GetMovieInfoByID(n)
			if err != nil || info == nil {
				continue
			}
			if actors := []string(info.Actors); len(actors) > 0 {
				log.Printf("[FALLBACK] number=%s provider=%s result=ok actors=%d", n, p.Name(), len(actors))
				return actors
			}
		}
		negativeMark(n)
		return nil
	}
}

// configureFallbackProvider applies the same request timeout, proxy and provider
// config the engine applies to its own instances. The fallback builds its own
// instance through the provider factory, because the engine drops disabled
// providers (JavDB ships disabled); without this it would run on defaults only.
func configureFallbackProvider(p provider.MovieProvider, name string) {
	if s, ok := p.(provider.RequestTimeoutSetter); ok && Config.RequestTimeout >= time.Second {
		s.SetRequestTimeout(Config.RequestTimeout)
	}
	cfg, ok := envconfig.MovieProviderConfigs.Get(name)
	if !ok {
		return
	}
	if s, ok := p.(provider.ProxySetter); ok && cfg.Has("proxy") {
		if v, err := cfg.GetString("proxy"); err == nil {
			if err := s.SetProxy(v); err != nil {
				log.Printf("[enrich] actor fallback %q proxy: %v", name, err)
			}
		}
	}
	if s, ok := p.(provider.ConfigSetter); ok {
		if err := s.SetConfig(cfg); err != nil {
			log.Printf("[enrich] actor fallback %q config: %v", name, err)
		}
	}
}
