package manage

import (
	"testing"
	"time"
)

func TestIsUncensoredRelease(t *testing.T) {
	cases := []struct {
		path string
		want bool
	}{
		// Markers the metatube-plus plugin recognised.
		{"/media/JAV/ABC-123/ABC-123-UC.mp4", true},
		{"/media/JAV/ABC-123/ABC-123-LTX.mp4", true},
		{"/media/JAV/ABC-123/ABC-123-U.mp4", true},
		{"/media/JAV/ABC-123/ABC-123-uc.mkv", true},
		{"/media/JAV/ABC-123/ABC-123-U.mkv", true},
		{`D:\JAV\ABC-123\ABC-123-UC.mp4`, true},

		// Whole-segment rule: "U" or "UC" must not match a longer word.
		{"/media/JAV/ABC-123/ABC-123-UHD.mp4", false},
		{"/media/JAV/ABC-123/ABC-123-ULTRA.mp4", false},
		{"/media/JAV/ABC-123/ABC-123.mp4", false},
		{"/media/JAV/ABC-123/UNCENSORED-ABC-123.mp4", false},
		{"/media/JAV/ABC-123/ABC-123-4K.mp4", false},

		// Other separators behave the same way.
		{"/media/JAV/ABC-123/ABC_123_UC.mp4", true},
		{"/media/JAV/ABC-123/ABC.123.UC.mp4", true},

		// Only the base name counts, not the directory.
		{"/media/JAV-UC/ABC-123/ABC-123.mp4", false},

		// Degenerate input.
		{"", false},
		{"   ", false},
	}

	for _, c := range cases {
		if got := isUncensoredRelease(c.path); got != c.want {
			t.Errorf("isUncensoredRelease(%q) = %v, want %v", c.path, got, c.want)
		}
	}
}

func TestBaseNameNoExt(t *testing.T) {
	cases := map[string]string{
		"/a/b/ABC-123-UC.mp4":  "ABC-123-UC",
		`D:\a\b\ABC-123.mp4`:   "ABC-123",
		"ABC-123.mp4":          "ABC-123",
		"/a/b/ABC.123.mp4":     "ABC.123",
		"/a/b/noext":           "noext",
		"":                     "",
	}
	for in, want := range cases {
		if got := baseNameNoExt(in); got != want {
			t.Errorf("baseNameNoExt(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestNextRunAt(t *testing.T) {
	loc := time.Local
	now := time.Date(2026, 11, 29, 6, 30, 0, 0, loc)

	// Hour already passed today -> tomorrow.
	got := nextRunAt(now, 3)
	want := time.Date(2026, 11, 30, 3, 0, 0, 0, loc)
	if !got.Equal(want) {
		t.Errorf("nextRunAt(06:30, 3) = %v, want %v", got, want)
	}

	// Hour still ahead today -> today.
	got = nextRunAt(now, 9)
	want = time.Date(2026, 11, 29, 9, 0, 0, 0, loc)
	if !got.Equal(want) {
		t.Errorf("nextRunAt(06:30, 9) = %v, want %v", got, want)
	}

	// Exactly on the hour -> tomorrow (strictly after).
	onHour := time.Date(2026, 11, 29, 3, 0, 0, 0, loc)
	got = nextRunAt(onHour, 3)
	want = time.Date(2026, 11, 30, 3, 0, 0, 0, loc)
	if !got.Equal(want) {
		t.Errorf("nextRunAt(03:00, 3) = %v, want %v", got, want)
	}

	// Out-of-range hour falls back to 03:00.
	got = nextRunAt(now, 99)
	want = time.Date(2026, 11, 30, 3, 0, 0, 0, loc)
	if !got.Equal(want) {
		t.Errorf("nextRunAt(06:30, 99) = %v, want %v", got, want)
	}
}

func TestContainsGenre(t *testing.T) {
	genres := []string{"中文字幕", "无码破解", "单体作品"}
	if !containsGenre(genres, Uncensored) {
		t.Error("expected to find the uncensored genre")
	}
	if !containsGenre(genres, "单体作品") {
		t.Error("expected exact match")
	}
	if containsGenre(genres, "高清") {
		t.Error("unexpected match")
	}
	if containsGenre(nil, Uncensored) {
		t.Error("nil slice should not match")
	}
}

func TestParseDurationOr(t *testing.T) {
	cases := []struct {
		in   string
		want time.Duration
		ok   bool
	}{
		{"", 0, true},
		{"0", 0, true},
		{"0s", 0, true},
		{"5s", 5 * time.Second, true},
		{"1m", time.Minute, true},
		{"1.5s", 1500 * time.Millisecond, true},
		// Bare numbers mean seconds: hand-written in the old MetaTube.json.
		{"1", time.Second, true},
		{"10", 10 * time.Second, true},
		{"2.5", 2500 * time.Millisecond, true},
		// Nonsense is rejected rather than silently ignored.
		{"abc", 0, false},
		// A negative duration is a valid Go duration; throttle treats it as
		// "no limit", which is why it parses.
		{"-5s", -5 * time.Second, true},
	}
	for _, c := range cases {
		got, ok := parseDurationOr(c.in)
		if ok != c.ok || (ok && got != c.want) {
			t.Errorf("parseDurationOr(%q) = (%v, %v), want (%v, %v)", c.in, got, ok, c.want, c.ok)
		}
	}
}

func TestSettingsRoundTrip(t *testing.T) {
	dir := t.TempDir()
	settingsMu.Lock()
	oldPath, oldMod, old := settingsPath, settingsMod, settings
	settingsMu.Unlock()
	defer func() {
		settingsMu.Lock()
		settingsPath, settingsMod, settings = oldPath, oldMod, old
		settingsMu.Unlock()
	}()

	settingsMu.Lock()
	settingsPath = dir + "/manage-settings.json"
	settings = defaultSettings()
	settingsMu.Unlock()

	if _, ok := loadSettingsFile(); ok {
		t.Fatal("a missing file must not load")
	}

	want := Settings{
		FanzaRateLimit:  "2s",
		JavdbRateLimit:  "5s",
		ActorFallback:   false,
		DisableSummary:  true,
		UncensoredGenre: false,
		UncensoredHour:  5,
	}
	settingsMu.Lock()
	settings = want
	settingsMu.Unlock()
	if err := saveSettingsFile(); err != nil {
		t.Fatalf("save: %v", err)
	}

	got, ok := loadSettingsFile()
	if !ok {
		t.Fatal("saved file did not load")
	}
	if got != want {
		t.Errorf("round trip = %+v, want %+v", got, want)
	}
}
