// Package manage is the operator console for metatube-plus. It covers:
//
//   - library audit (missing or Japanese titles, actors, genres, covers)
//   - batch metadata refresh and wipe
//   - online actor-mapping table sync (li-peifeng/Jav-Actors-Mapping)
//   - in-memory log capture and query
//   - a read-only mirror of the native MetaTube plugin settings
//
// Configuration comes from environment variables (see cmd). The embedded web UI
// at /ui has three pages: library audit, sources/mapping sync, and logs.
package manage

import (
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/metatube-community/metatube-sdk-go/common/enrich"
	"github.com/metatube-community/metatube-sdk-go/common/mapping"
)

// Config holds the manage module configuration.
type Config struct {
	// Emby server connection.
	EmbyURL        string
	EmbyAPIKey     string
	EmbyUserID     string
	EmbyLibraryIDs []string

	// Local actor mapping table path (shared with the JavDB provider).
	ActorMappingPath string

	// MappingOnline enables the online source sync (default on when a mapping
	// path is configured).
	MappingOnline bool
	// MappingSyncInterval is the periodic sync interval (24h default; <=0
	// disables the background ticker).
	MappingSyncInterval time.Duration

	// EmbyPluginDir is a read-only mount of Emby's plugin configuration dir.
	EmbyPluginDir string

	// SettingsFile is the backend-owned settings JSON (see settings.go). An
	// empty path keeps the values in memory only.
	SettingsFile string
}

var (
	mu        sync.RWMutex
	cfg       *Config
	pipeline  *enrich.Pipeline // shared with the engine; single mapping owner
	syncState = jobStatus{}
)

// SetPipeline attaches the shared enrich pipeline. Its settings are applied
// later by Setup via initSettings, once the config (mapping path, plugin dir)
// is available.
func SetPipeline(p *enrich.Pipeline) {
	mu.Lock()
	pipeline = p
	mu.Unlock()
}

func getPipeline() *enrich.Pipeline {
	mu.RLock()
	defer mu.RUnlock()
	return pipeline
}

// Setup initializes the manage module and starts the mapping sync loop.
func Setup(c *Config) {
	mu.Lock()
	cfg = c
	mu.Unlock()

	initSettings()
	// The daily "无码破解" pass lives here now: an upstream plugin build has no
	// such task (see uncensored.go).
	if c.EmbyURL != "" && c.EmbyAPIKey != "" {
		StartUncensoredScheduler()
	}
	if c.MappingOnline {
		go func() {
			// First sync shortly after startup.
			time.Sleep(10 * time.Second)
			if res, err := SyncMappingNow(); err != nil {
				log.Printf("[manage] initial mapping sync failed: %v", err)
			} else if res.Updated {
				log.Printf("[manage] initial mapping sync: %s", res.Message)
			}
			if c.MappingSyncInterval <= 0 {
				return
			}
			ticker := time.NewTicker(c.MappingSyncInterval)
			defer ticker.Stop()
			for range ticker.C {
				if _, err := SyncMappingNow(); err != nil {
					log.Printf("[manage] periodic mapping sync failed: %v", err)
				}
			}
		}()
	}
	log.Printf("[manage] initialized: emby=%s mapping=%s online-sync=%v interval=%s",
		c.EmbyURL, c.ActorMappingPath, c.MappingOnline, c.MappingSyncInterval)
}

func getConfig() *Config {
	mu.RLock()
	defer mu.RUnlock()
	return cfg
}

// getActorMap returns the loaded actor mapping (nil when unavailable).
func getActorMap() *mapping.ActorMap {
	if p := getPipeline(); p != nil {
		return p.ActorMap()
	}
	return nil
}

// isJavdbMappingActive reports whether the shared JavDB actor mapping table is
// loaded, i.e. whether actor names get canonicalized on JavDB data.
func isJavdbMappingActive() bool {
	m := getActorMap()
	return m != nil && m.Len() > 0
}

// SyncMappingNow runs one online mapping sync and hot-reloads the table.
func SyncMappingNow() (*mapping.SyncResult, error) {
	c := getConfig()
	if c == nil || c.ActorMappingPath == "" {
		return nil, ErrNotConfigured
	}
	res, err := mapping.SyncOnlineActorMapping(c.ActorMappingPath)
	if err != nil {
		syncState.fail(err.Error())
		return nil, err
	}
	syncState.finish(map[string]any{
		"updated": res.Updated,
		"version": res.Version,
		"records": res.Records,
		"message": res.Message,
	})
	// The table reloads itself on mtime change (see mapping.baseMap.reloadIfChanged),
	// so the shared pipeline picks up the synced file and no swap is needed here.
	if res.Updated {
		log.Printf("[manage] mapping table replaced: %s (%d records)", res.Version, res.Records)
	}
	return res, nil
}

// MappingStatus describes the current mapping table state for the UI.
func MappingStatus() map[string]any {
	c := getConfig()
	status := map[string]any{
		"path":    "",
		"entries": 0,
		"version": "",
		"syncing": false,
		"online":  false,
	}
	if c == nil {
		return status
	}
	status["path"] = c.ActorMappingPath
	status["online"] = c.MappingOnline
	status["sync"] = syncState.get()
	if data, err := readVersionFile(c.ActorMappingPath + ".version"); err == nil {
		status["version"] = data
	}
	if m := getActorMap(); m != nil {
		status["entries"] = m.Len()
	}
	return status
}

// ActorMapping returns the shared actor mapping table (nil when not loaded).
func ActorMapping() *mapping.ActorMap {
	return getActorMap()
}

// jobStatus is a simple one-slot background job status holder.
type jobStatus struct {
	mu       sync.Mutex
	running  bool
	progress float64
	message  string
	result   map[string]any
	error    string
}

func (s *jobStatus) finish(result map[string]any) {
	s.mu.Lock()
	s.running = false
	s.progress = 100
	s.result = result
	s.message = "完成"
	s.mu.Unlock()
}

func (s *jobStatus) fail(err string) {
	s.mu.Lock()
	s.running = false
	s.error = err
	s.message = "失败"
	s.mu.Unlock()
}

func (s *jobStatus) get() map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	return map[string]any{
		"running":  s.running,
		"progress": s.progress,
		"message":  s.message,
		"result":   s.result,
		"error":    s.error,
	}
}

func readVersionFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}
