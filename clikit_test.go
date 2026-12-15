package clikit

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestIsNewerVersion(t *testing.T) {
	cases := []struct {
		latest  string
		current string
		want    bool
	}{
		{"v1.2.1", "1.2.0", true},
		{"1.2.0", "v1.2.0", false},
		{"v1.1.9", "1.2.0", false},
		{"v2.0.0", "1.9.9", true},
		{"", "1.0.0", false},
	}
	for _, tc := range cases {
		if got := IsNewerVersion(tc.latest, tc.current); got != tc.want {
			t.Errorf("IsNewerVersion(%q, %q) = %v, want %v", tc.latest, tc.current, got, tc.want)
		}
	}
}

func TestCanNotifyUpdateSuppressFlags(t *testing.T) {
	if CanNotifyUpdate([]string{"--json"}) {
		t.Fatal("expected --json to suppress update notification")
	}
	if CanNotifyUpdate([]string{"-ha"}) {
		t.Fatal("expected -ha to suppress update notification")
	}
	if CanNotifyUpdate([]string{"--version"}) {
		t.Fatal("expected --version to suppress update notification")
	}
}

func TestXDGDirsRespectEnv(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, "cfg"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(tmp, "cache"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(tmp, "data"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(tmp, "state"))

	if got := XDGConfigDir("kb"); got != filepath.Join(tmp, "cfg", "kb") {
		t.Fatalf("XDGConfigDir = %q", got)
	}
	if got := XDGCacheDir("kb"); got != filepath.Join(tmp, "cache", "kb") {
		t.Fatalf("XDGCacheDir = %q", got)
	}
	if got := XDGDataDir("kb"); got != filepath.Join(tmp, "data", "kb") {
		t.Fatalf("XDGDataDir = %q", got)
	}
	if got := XDGStateDir("kb"); got != filepath.Join(tmp, "state", "kb") {
		t.Fatalf("XDGStateDir = %q", got)
	}
}

func TestMaybeNotifyUpdateCachesResult(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", tmp)
	t.Setenv("CI", "")
	t.Setenv("NO_UPDATE_NOTIFIER", "")

	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		_ = json.NewEncoder(w).Encode(map[string]string{"tag_name": "v2.0.0"})
	}))
	defer srv.Close()

	opts := UpdateOptions{
		App:            "testtool",
		CurrentVersion: "1.0.0",
		GitHubRepo:     "bicole/testtool",
		APIBaseURL:     srv.URL,
		ForceTTY:       true,
	}
	MaybeNotifyUpdate(opts)
	MaybeNotifyUpdate(opts)
	if hits != 1 {
		t.Fatalf("expected 1 HTTP hit due to 24h cache, got %d", hits)
	}
}
