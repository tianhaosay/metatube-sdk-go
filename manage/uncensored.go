package manage

import (
	"fmt"
	"log"
	"strings"
	"time"
)

// Uncensored is the genre the backend keeps in sync with the file name.
//
// The metatube-plus plugin added it inside its OrganizeMetadataTask, next to the
// upstream "中文字幕" handling. An upstream plugin build has no such code, so the
// backend owns it now: it walks the library through the Emby API, where the item
// Path is available, and never touches artwork.
const Uncensored = "无码破解"

// uncensoredSuffixes are the release markers that qualify a file as uncensored.
//
// Mirrors the plugin's regex (?i)-(ltx|uc|u)([-_.]|$): the marker must be a
// whole segment, so "ABC-123-UC" and "ABC-123-UC.mp4" match while "ABC-123-UHD"
// does not.
var uncensoredSuffixes = []string{"ltx", "uc", "u"}

// isUncensoredRelease reports whether a file path carries an uncensored marker.
func isUncensoredRelease(path string) bool {
	name := strings.TrimSpace(baseNameNoExt(path))
	if name == "" {
		return false
	}
	// Any of '-', '_' or '.' separates segments in a release name.
	segs := strings.FieldsFunc(name, func(r rune) bool {
		return r == '-' || r == '_' || r == '.'
	})
	for _, seg := range segs {
		for _, marker := range uncensoredSuffixes {
			if strings.EqualFold(seg, marker) {
				return true
			}
		}
	}
	return false
}

// baseNameNoExt returns the last path segment without its extension, accepting
// both '/' (Emby on Linux) and '\' (configs copied from Windows).
func baseNameNoExt(path string) string {
	s := strings.TrimSpace(path)
	if s == "" {
		return ""
	}
	if idx := strings.LastIndexAny(s, `/\`); idx >= 0 {
		s = s[idx+1:]
	}
	if idx := strings.LastIndex(s, "."); idx > 0 {
		s = s[:idx]
	}
	return s
}

// UncensoredResult reports one genre pass.
type UncensoredResult struct {
	Scanned  int      `json:"scanned"`
	Matched  int      `json:"matched"`
	Added    int      `json:"added"`
	Removed  int      `json:"removed"`
	Skipped  int      `json:"skipped"`
	Failed   int      `json:"failed"`
	Details  []string `json:"details,omitempty"`
	Duration string   `json:"duration"`
}

// SyncUncensoredGenre walks every configured library and adds or removes the
// "无码破解" genre so it matches the file name. Only that one genre is touched;
// images, posters and the "中文字幕" genre are left alone.
func SyncUncensoredGenre() (*UncensoredResult, error) {
	c := getConfig()
	if c == nil {
		return nil, ErrNotConfigured
	}
	client, err := newEmbyClient(c)
	if err != nil {
		return nil, err
	}

	start := time.Now()
	res := &UncensoredResult{}
	// An empty library list means "every library".
	libs := c.EmbyLibraryIDs
	if len(libs) == 0 {
		libs = []string{""}
	}

	for _, lib := range libs {
		offset, total := 0, -1
		for {
			items, count, err := client.FetchMovies(lib, offset, uncensoredPageSize)
			if err != nil {
				return res, fmt.Errorf("读取媒体库失败: %w", err)
			}
			if total < 0 {
				total = count
			}
			if len(items) == 0 {
				break
			}
			for _, it := range items {
				res.Scanned++
				want := isUncensoredRelease(it.Path)
				if want {
					res.Matched++
				}
				has := containsGenre(it.Genres, Uncensored)
				if want == has {
					res.Skipped++
					continue
				}
				var opErr error
				switch {
				case want:
					// Copy the slice header before mutating: it is only used here.
					opErr = client.setGenre(it.Id, Uncensored, true)
				default:
					opErr = client.setGenre(it.Id, Uncensored, false)
				}
				if opErr != nil {
					res.Failed++
					res.Details = append(res.Details, fmt.Sprintf("%s: %v", it.Name, opErr))
					continue
				}
				if want {
					res.Added++
				} else {
					res.Removed++
				}
				time.Sleep(embyWriteDelay)
			}
			offset += len(items)
			if len(items) < uncensoredPageSize || (total > 0 && offset >= total) {
				break
			}
		}
	}

	res.Duration = time.Since(start).Round(time.Second).String()
	log.Printf("[manage] uncensored genre pass: scanned=%d matched=%d added=%d removed=%d failed=%d (%s)",
		res.Scanned, res.Matched, res.Added, res.Removed, res.Failed, res.Duration)
	return res, nil
}

// uncensoredPageSize keeps each Emby query (and the response body) modest.
const uncensoredPageSize = 500

func containsGenre(genres []string, want string) bool {
	for _, g := range genres {
		if strings.EqualFold(strings.TrimSpace(g), want) {
			return true
		}
	}
	return false
}

// uncensoredJob tracks the background pass for the console.
var uncensoredJob = jobStatus{}

// UncensoredStatus reports the last background pass.
func UncensoredStatus() map[string]any {
	return uncensoredJob.get()
}

// StartUncensoredSync runs one pass in the background, refusing a second
// concurrent pass.
func StartUncensoredSync() map[string]any {
	uncensoredJob.mu.Lock()
	if uncensoredJob.running {
		uncensoredJob.mu.Unlock()
		return map[string]any{"running": true, "message": "已在运行"}
	}
	uncensoredJob.running = true
	uncensoredJob.progress = 0
	uncensoredJob.message = "开始整理"
	uncensoredJob.error = ""
	uncensoredJob.result = nil
	uncensoredJob.mu.Unlock()

	go func() {
		res, err := SyncUncensoredGenre()
		if err != nil {
			uncensoredJob.fail(err.Error())
			log.Printf("[manage] uncensored genre pass failed: %v", err)
			return
		}
		uncensoredJob.finish(map[string]any{
			"scanned":  res.Scanned,
			"matched":  res.Matched,
			"added":    res.Added,
			"removed":  res.Removed,
			"failed":   res.Failed,
			"duration": res.Duration,
		})
	}()
	return map[string]any{"running": true, "message": "开始整理"}
}

// StartUncensoredScheduler runs the genre pass once a day at the configured
// hour, replacing the plugin task that an upstream build no longer provides.
func StartUncensoredScheduler() {
	go func() {
		// Let the server finish starting and the Emby connection settle.
		time.Sleep(30 * time.Second)
		for {
			s := GetSettings()
			next := nextRunAt(time.Now(), s.UncensoredHour)
			sleep := time.Until(next)
			if sleep < time.Minute {
				sleep = time.Minute
			}
			time.Sleep(sleep)
			s = GetSettings() // re-read: the console may have changed it
			if !s.UncensoredGenre {
				log.Printf("[manage] uncensored genre pass skipped (disabled in settings)")
				continue
			}
			if _, err := SyncUncensoredGenre(); err != nil {
				log.Printf("[manage] scheduled uncensored pass failed: %v", err)
			}
		}
	}()
}

// nextRunAt returns the next occurrence of hour:00 strictly after now.
func nextRunAt(now time.Time, hour int) time.Time {
	if hour < 0 || hour > 23 {
		hour = 3
	}
	next := time.Date(now.Year(), now.Month(), now.Day(), hour, 0, 0, 0, now.Location())
	if !next.After(now) {
		next = next.Add(24 * time.Hour)
	}
	return next
}
