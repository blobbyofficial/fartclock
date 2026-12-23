package update

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestCompareVersion(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{{"1.2.0", "1.1.9", 1}, {"1.0.0", "1.0.0", 0}, {"1.0.1", "1.1.0", -1}, {"v2.0.0", "1.9.9", 1}}
	for _, c := range cases {
		if got := compareVersion(c.a, c.b); got != c.want {
			t.Errorf("compareVersion(%q,%q)=%d want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestCompareVersionSemanticPrerelease(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"0.1.0-alpha.2", "0.1.0-alpha.10", -1},
		{"0.1.0-alpha.2", "0.1.0-beta.1", -1},
		{"0.1.0-rc.1", "0.1.0", -1},
		{"0.1.1", "0.1.0", 1},
		{"v1.2.3", "1.2.3", 0},
		{"1.0.0-184467440737095516160", "1.0.0-184467440737095516159", 1},
		{"184467440737095516160.0.0", "184467440737095516159.0.0", 1},
	}
	for _, c := range cases {
		if got := compareVersion(c.a, c.b); got != c.want {
			t.Errorf("compareVersion(%q,%q)=%d want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestTrustedInstallerURL(t *testing.T) {
	for _, value := range []string{"https://github.com/blobbyofficial/fartclock/releases/download/v0.1.0/FartClock-Setup.exe"} {
		if !trustedInstallerURL(value) {
			t.Errorf("expected trusted URL %q", value)
		}
	}
	for _, value := range []string{"http://github.com/setup.exe", "https://example.com/setup.exe", "https://github.com.evil.example/setup.exe", "https://user@github.com/setup.exe"} {
		if trustedInstallerURL(value) {
			t.Errorf("unexpectedly trusted URL %q", value)
		}
	}
}

func TestInstallerURLVersionMustMatchManifestVersion(t *testing.T) {
	valid := Manifest{
		Version: "0.2.0", Channel: "stable", Published: true,
		InstallerURL: "https://github.com/blobbyofficial/fartclock/releases/download/v0.2.1/FartClock-Setup.exe",
		SHA256:       strings.Repeat("a", 64),
	}
	if trustedInstallerURLForVersion(valid.InstallerURL, valid.Version) {
		t.Fatal("installer tag version mismatch was accepted")
	}
	valid.InstallerURL = "https://github.com/blobbyofficial/fartclock/releases/download/v0.2.0/fartclock-setup.exe"
	if trustedInstallerURL(valid.InstallerURL) {
		t.Fatal("non-canonical installer asset casing was accepted")
	}
}

func TestTrustedManifestRedirect(t *testing.T) {
	for _, value := range []string{
		"https://blobbyofficial.github.io/fartclock/updates/stable.json",
		"https://blobbyofficial.github.io/fartclock/updates/preview.json",
		"https://blobbyofficial.github.io:443/fartclock/updates/stable.json",
	} {
		u, err := url.Parse(value)
		if err != nil || !trustedManifestRedirect(u) {
			t.Errorf("expected trusted manifest redirect %q", value)
		}
	}
	for _, value := range []string{
		"http://blobbyofficial.github.io/fartclock/updates/stable.json",
		"https://blobbyofficial.github.io.evil.example/fartclock/updates/stable.json",
		"https://user@blobbyofficial.github.io/fartclock/updates/stable.json",
		"https://blobbyofficial.github.io:8443/fartclock/updates/stable.json",
		"https://blobbyofficial.github.io/other/stable.json",
		"https://blobbyofficial.github.io/fartclock/updates/stable.json?next=1",
		"https://blobbyofficial.github.io/fartclock/updates/stable.json#fragment",
	} {
		u, err := url.Parse(value)
		if err != nil || trustedManifestRedirect(u) {
			t.Errorf("unexpectedly trusted manifest redirect %q", value)
		}
	}
}

func TestTrustedRedirectHost(t *testing.T) {
	for _, value := range []string{
		"https://release-assets.githubusercontent.com/example?token=x",
		"https://objects.githubusercontent.com/example",
		"https://github-releases.githubusercontent.com/example",
	} {
		u, err := url.Parse(value)
		if err != nil || !trustedRedirectHost(u) {
			t.Errorf("expected trusted redirect URL %q", value)
		}
	}
	for _, value := range []string{
		"http://release-assets.githubusercontent.com/example",
		"https://release-assets.githubusercontent.com.evil.example/example",
		"https://user@release-assets.githubusercontent.com/example",
		"https://example.com/example",
	} {
		u, err := url.Parse(value)
		if err != nil || trustedRedirectHost(u) {
			t.Errorf("unexpectedly trusted redirect URL %q", value)
		}
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

type cancelBody struct {
	ctx     context.Context
	started chan struct{}
	once    sync.Once
}

func (b *cancelBody) Read([]byte) (int, error) {
	b.once.Do(func() { close(b.started) })
	<-b.ctx.Done()
	return 0, b.ctx.Err()
}

func (b *cancelBody) Close() error { return nil }

type interruptedReader struct {
	sent bool
}

func (r *interruptedReader) Read(p []byte) (int, error) {
	if r.sent {
		return 0, errors.New("simulated interrupted download")
	}
	r.sent = true
	return copy(p, []byte("partial installer payload")), nil
}

func TestCheckManifestValidatesPublishedUpdate(t *testing.T) {
	payload := Manifest{
		Version: "0.2.0-alpha.1", Channel: "preview", Published: true,
		InstallerURL: "https://github.com/blobbyofficial/fartclock/releases/download/v0.2.0-alpha.1/FartClock-Setup.exe",
		SHA256:       strings.Repeat("a", 64), Notes: "Improved updater tests",
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.Header.Get("User-Agent") != "FartClock-Updater/1.0" ||
			r.Header.Get("Accept") != "application/json" ||
			r.Header.Get("Cache-Control") != "no-cache" ||
			r.Header.Get("Pragma") != "no-cache" {
			t.Errorf("unexpected manifest request: method=%s user-agent=%q accept=%q cache-control=%q pragma=%q",
				r.Method, r.Header.Get("User-Agent"), r.Header.Get("Accept"), r.Header.Get("Cache-Control"), r.Header.Get("Pragma"))
		}
		_ = json.NewEncoder(w).Encode(payload)
	}))
	defer server.Close()

	result, err := checkManifest(context.Background(), "0.1.9", "preview", server.URL, server.Client())
	if err != nil {
		t.Fatal(err)
	}
	if !result.Available || result.Latest != payload.Version || result.Manifest.SHA256 != payload.SHA256 ||
		result.Channel != "preview" || !result.FeedPublished {
		t.Fatalf("unexpected update result: %+v", result)
	}
}

func TestCheckManifestReportsUnpublishedFeedInsteadOfTreatingItAsCurrentRelease(t *testing.T) {
	payload := Manifest{
		Version: "0.0.0", Channel: "stable", Published: false,
		Notes: "No stable release has been published.",
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Cache-Control") != "no-cache" {
			t.Errorf("update feed request is cacheable: Cache-Control=%q", r.Header.Get("Cache-Control"))
		}
		_ = json.NewEncoder(w).Encode(payload)
	}))
	defer server.Close()

	result, err := checkManifest(context.Background(), "0.1.0-alpha.2", "stable", server.URL, server.Client())
	if err != nil {
		t.Fatal(err)
	}
	if result.Available || result.FeedPublished || result.Channel != "stable" ||
		result.Current != "0.1.0-alpha.2" || result.Manifest.Published {
		t.Fatalf("unpublished feed was reported as a published current release: %+v", result)
	}
}

func TestCheckManifestRejectsTrailingJSONAndWrongChannel(t *testing.T) {
	for name, body := range map[string]string{
		"trailing value": `{"version":"0.2.0","channel":"stable","published":false} {}`,
		"wrong channel":  `{"version":"0.2.0","channel":"preview","published":false}`,
	} {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, body) }))
			defer server.Close()
			if _, err := checkManifest(context.Background(), "0.1.0", "stable", server.URL, server.Client()); err == nil {
				t.Fatal("expected invalid manifest to be rejected")
			}
		})
	}
}

func TestVersionMustMatchUpdateChannel(t *testing.T) {
	tests := []struct {
		name    string
		version string
		channel string
		want    bool
	}{
		{name: "stable version on stable channel", version: "0.2.0", channel: "stable", want: true},
		{name: "preview version on preview channel", version: "0.2.0-alpha.1", channel: "preview", want: true},
		{name: "prerelease cannot enter stable channel", version: "0.2.0-alpha.1", channel: "stable", want: false},
		{name: "stable version cannot enter preview channel", version: "0.2.0", channel: "preview", want: false},
		{name: "unknown channel rejected", version: "0.2.0", channel: "nightly", want: false},
		{name: "invalid version rejected", version: "not-semver", channel: "stable", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := versionMatchesChannel(tt.version, tt.channel); got != tt.want {
				t.Fatalf("versionMatchesChannel(%q, %q) = %t, want %t", tt.version, tt.channel, got, tt.want)
			}
		})
	}
}

func TestCheckManifestRejectsVersionChannelMismatch(t *testing.T) {
	tests := []struct {
		name, version, channel string
	}{
		{name: "stable feed contains a prerelease", version: "0.2.0-alpha.1", channel: "stable"},
		{name: "preview feed contains a stable version", version: "0.2.0", channel: "preview"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			payload := Manifest{
				Version: tt.version, Channel: tt.channel, Published: true,
				InstallerURL: "https://github.com/blobbyofficial/fartclock/releases/download/v" + tt.version + "/FartClock-Setup.exe",
				SHA256: strings.Repeat("a", 64),
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_ = json.NewEncoder(w).Encode(payload)
			}))
			defer server.Close()
			if _, err := checkManifest(context.Background(), "0.1.0", tt.channel, server.URL, server.Client()); err == nil {
				t.Fatal("mismatched version/channel manifest was accepted")
			}
		})
	}
}

func TestDownloadVerifiedRejectsVersionChannelMismatch(t *testing.T) {
	manifest := Manifest{
		Version: "0.2.0", Channel: "preview", Published: true,
		InstallerURL: "https://github.com/blobbyofficial/fartclock/releases/download/v0.2.0/FartClock-Setup.exe",
		SHA256: strings.Repeat("a", 64),
	}
	var requested atomic.Bool
	client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		requested.Store(true)
		return nil, errors.New("download should not start for a channel mismatch")
	})}
	if _, err := downloadVerified(context.Background(), manifest, t.TempDir(), client); err == nil {
		t.Fatal("mismatched version/channel installer was accepted")
	}
	if requested.Load() {
		t.Fatal("installer request started despite a version/channel mismatch")
	}
}

func TestDownloadVerifiedChecksSHA256AndCleansFailures(t *testing.T) {
	installer := []byte("test installer bytes")
	digest := sha256.Sum256(installer)
	manifest := Manifest{
		Version: "0.2.0", Channel: "stable", Published: true,
		InstallerURL: "https://github.com/blobbyofficial/fartclock/releases/download/v0.2.0/FartClock-Setup.exe",
		SHA256:       hex.EncodeToString(digest[:]),
	}
	client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.Host != "github.com" || !strings.Contains(req.Header.Get("User-Agent"), "FartClock-Updater") {
			t.Fatalf("unexpected download request: %s (%q)", req.URL, req.Header.Get("User-Agent"))
		}
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(bytes.NewReader(installer)), ContentLength: int64(len(installer)), Request: req}, nil
	})}

	dir := t.TempDir()
	path, err := downloadVerified(context.Background(), manifest, dir, client)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, installer) {
		t.Fatal("downloaded installer bytes differ from response")
	}

	bad := manifest
	bad.SHA256 = strings.Repeat("0", 64)
	if _, err := downloadVerified(context.Background(), bad, dir, client); err == nil {
		t.Fatal("expected incorrect SHA-256 to be rejected")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("failed download left temporary files behind: %d entries", len(entries))
	}
}

func TestDownloadVerifiedCleansCancelledAndInterruptedDownloads(t *testing.T) {
	manifest := Manifest{
		Version: "0.2.0", Channel: "stable", Published: true,
		InstallerURL: "https://github.com/blobbyofficial/fartclock/releases/download/v0.2.0/FartClock-Setup.exe",
		SHA256:       strings.Repeat("a", 64),
	}

	t.Run("cancelled response body", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		started := make(chan struct{})
		client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK, Header: make(http.Header),
				Body: &cancelBody{ctx: req.Context(), started: started},
				ContentLength: -1, Request: req,
			}, nil
		})}
		dir := t.TempDir()
		result := make(chan error, 1)
		go func() {
			_, err := downloadVerified(ctx, manifest, dir, client)
			result <- err
		}()
		select {
		case <-started:
		case <-time.After(3 * time.Second):
			t.Fatal("download did not begin reading its response body")
		}
		cancel()
		select {
		case err := <-result:
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("cancelled download returned %v, want context.Canceled", err)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("cancelled download did not return promptly")
		}
		assertDirectoryEmpty(t, dir)
	})

	t.Run("interrupted response body", func(t *testing.T) {
		client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK, Header: make(http.Header),
				Body: io.NopCloser(&interruptedReader{}),
				ContentLength: -1, Request: req,
			}, nil
		})}
		dir := t.TempDir()
		if _, err := downloadVerified(context.Background(), manifest, dir, client); err == nil ||
			!strings.Contains(err.Error(), "simulated interrupted download") {
			t.Fatalf("interrupted response was not rejected: %v", err)
		}
		assertDirectoryEmpty(t, dir)
	})
}

func assertDirectoryEmpty(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("failed download left %d staging entries behind: %v", len(entries), entries)
	}
}

func TestCleanupStaleDownloadsOnlyRemovesOldOwnedInstallerFiles(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 17, 19, 0, 0, 0, time.UTC)
	stale := filepath.Join(dir, "FartClock-update-abandoned.exe")
	fresh := filepath.Join(dir, "FartClock-update-recent.exe")
	unrelated := filepath.Join(dir, "FartClock-Setup.exe")
	backup := filepath.Join(dir, "FartClock-update-abandoned.exe.bak")
	nested := filepath.Join(dir, "FartClock-update-folder.exe")

	for _, path := range []string{stale, fresh, unrelated, backup} {
		if err := os.WriteFile(path, []byte("test data"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(nested, 0o700); err != nil {
		t.Fatal(err)
	}
	oldTime := now.Add(-StaleInstallerMaxAge - time.Hour)
	if err := os.Chtimes(stale, oldTime, oldTime); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(unrelated, oldTime, oldTime); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(backup, oldTime, oldTime); err != nil {
		t.Fatal(err)
	}
	recentTime := now.Add(-time.Hour)
	if err := os.Chtimes(fresh, recentTime, recentTime); err != nil {
		t.Fatal(err)
	}

	if err := cleanupStaleDownloadsAt(dir, StaleInstallerMaxAge, now); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(stale); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("old app-owned staged installer was not removed: %v", err)
	}
	for _, path := range []string{fresh, unrelated, backup, nested} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("cleanup removed or damaged unrelated/recent content %q: %v", path, err)
		}
	}
}

func TestCleanupStaleDownloadsRejectsUnsafeDirectories(t *testing.T) {
	root := t.TempDir()
	if err := CleanupStaleDownloads(filepath.Join(root, "not-created-yet")); err != nil {
		t.Fatalf("missing staging directory should be a no-op: %v", err)
	}
	file := filepath.Join(root, "not-a-directory")
	if err := os.WriteFile(file, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := CleanupStaleDownloads(file); err == nil {
		t.Fatal("regular file was accepted as an update staging directory")
	}
	if err := cleanupStaleDownloadsAt(root, 0, time.Now()); err == nil {
		t.Fatal("zero cleanup age was accepted")
	}
	link := filepath.Join(root, "staging-link")
	if err := os.Symlink(root, link); err == nil {
		if err := CleanupStaleDownloads(link); err == nil {
			t.Fatal("symbolic-link staging directory was accepted")
		}
	}
}

func TestDownloadVerifiedRejectsOversizedContentLength(t *testing.T) {
	manifest := Manifest{
		Version: "0.2.0", Channel: "stable", Published: true,
		InstallerURL: "https://github.com/blobbyofficial/fartclock/releases/download/v0.2.0/FartClock-Setup.exe",
		SHA256:       strings.Repeat("a", 64),
	}
	client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader("")), ContentLength: MaxInstallerBytes + 1, Request: req}, nil
	})}
	if _, err := downloadVerified(context.Background(), manifest, t.TempDir(), client); err == nil {
		t.Fatal("expected oversized installer to be rejected")
	}
}

func TestInstallerURLMustBelongToThisProject(t *testing.T) {
	for _, raw := range []string{
		"https://github.com/other/project/releases/download/v1.0.0/FartClock-Setup.exe",
		"https://github.com/blobbyofficial/fartclock/releases/latest/FartClock-Setup.exe",
		"https://github.com/blobbyofficial/fartclock/releases/download/v1.0.0/Other-Setup.exe",
		"https://github.com/blobbyofficial/fartclock/releases/download/v1.0.0/FartClock-Setup.exe?download=1",
	} {
		if trustedInstallerURL(raw) {
			t.Errorf("untrusted installer URL accepted: %s", raw)
		}
	}
}

func TestCheckManifestRejectsOversizedFeed(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"version":"0.2.0","channel":"stable","published":false}`+strings.Repeat(" ", maxManifestBytes))
	}))
	defer server.Close()
	if _, err := checkManifest(context.Background(), "0.1.0", "stable", server.URL, server.Client()); err == nil || !strings.Contains(err.Error(), "64 KB") {
		t.Fatalf("oversized manifest was not rejected by size limit: %v", err)
	}
}
