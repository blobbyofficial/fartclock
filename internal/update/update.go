package update

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	MaxInstallerBytes = 120 << 20
	maxManifestBytes  = 64 << 10

	// StaleInstallerMaxAge is the minimum age before an abandoned staged
	// installer is eligible for cleanup.
	StaleInstallerMaxAge = 24 * time.Hour
	// StaleInstallerCleanupInterval controls how often a running host retries cleanup.
	StaleInstallerCleanupInterval = 6 * time.Hour

	stagedInstallerPrefix = "FartClock-update-"
)

type Manifest struct {
	Version      string `json:"version"`
	Channel      string `json:"channel"`
	Published    bool   `json:"published"`
	InstallerURL string `json:"installerUrl"`
	SHA256       string `json:"sha256"`
	Notes        string `json:"notes"`
	PublishedAt  string `json:"publishedAt"`
}

type Result struct {
	Available     bool     `json:"available"`
	Current       string   `json:"current"`
	Latest        string   `json:"latest,omitempty"`
	Channel       string   `json:"channel"`
	FeedPublished bool     `json:"feedPublished"`
	Notes         string   `json:"notes,omitempty"`
	Error         string   `json:"error,omitempty"`
	Manifest      Manifest `json:"manifest,omitempty"`
}

var manifestHTTPClient = &http.Client{
	Timeout: 15 * time.Second,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 3 || !trustedManifestRedirect(req.URL) {
			return errors.New("update feed redirect was not trusted")
		}
		return nil
	},
}

// trustedManifestRedirect only permits the canonical project update-feed paths.
// Trusting the hostname alone would also allow a redirect to a different port,
// URL path or user-info URL on that host.
func trustedManifestRedirect(u *url.URL) bool {
	if u == nil || !strings.EqualFold(u.Scheme, "https") ||
		!strings.EqualFold(u.Hostname(), "blobbyofficial.github.io") ||
		(u.Port() != "" && u.Port() != "443") || u.User != nil ||
		u.RawPath != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return false
	}
	return u.Path == "/fartclock/updates/stable.json" ||
		u.Path == "/fartclock/updates/preview.json"
}

// Installer downloads can be substantially larger than the small JSON feed.
// Keep a finite overall timeout, but do not apply the short manifest timeout.
var downloadHTTPClient = &http.Client{
	Timeout: 5 * time.Minute,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return errors.New("too many installer redirects")
		}
		if !trustedRedirectHost(req.URL) {
			return errors.New("installer redirect left trusted HTTPS hosts")
		}
		return nil
	},
}

func ManifestURL(channel string) string {
	if channel == "preview" {
		return "https://blobbyofficial.github.io/fartclock/updates/preview.json"
	}
	return "https://blobbyofficial.github.io/fartclock/updates/stable.json"
}

func Check(ctx context.Context, current, channel string) (Result, error) {
	return checkManifest(ctx, current, channel, ManifestURL(channel), manifestHTTPClient)
}

func checkManifest(ctx context.Context, current, channel, feedURL string, client *http.Client) (Result, error) {
	if channel != "stable" && channel != "preview" {
		return Result{}, errors.New("unknown update channel")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return Result{}, err
	}
	req.Header.Set("User-Agent", "FartClock-Updater/1.0")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("Pragma", "no-cache")
	resp, err := client.Do(req)
	if err != nil {
		return Result{}, fmt.Errorf("contact update feed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Result{}, fmt.Errorf("update feed returned HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxManifestBytes+1))
	if err != nil {
		return Result{}, fmt.Errorf("read update manifest: %w", err)
	}
	if len(body) > maxManifestBytes {
		return Result{}, errors.New("update manifest exceeds the 64 KB safety limit")
	}
	var m Manifest
	decoder := json.NewDecoder(bytes.NewReader(body))
	if err := decoder.Decode(&m); err != nil {
		return Result{}, fmt.Errorf("invalid update manifest: %w", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return Result{}, errors.New("update manifest contains multiple JSON values")
		}
		return Result{}, fmt.Errorf("invalid trailing data in update manifest: %w", err)
	}
	if m.Channel != channel {
		return Result{}, errors.New("update manifest channel does not match the requested channel")
	}
	if !m.Published {
		return Result{Current: current, Latest: current, Channel: channel, FeedPublished: false, Manifest: m}, nil
	}
	if !versionMatchesChannel(m.Version, channel) ||
		!trustedInstallerURLForVersion(m.InstallerURL, m.Version) || !validSHA256(m.SHA256) {
		return Result{}, errors.New("update manifest version does not match its channel or is missing a trusted HTTPS installer URL or SHA-256 digest")
	}
	return Result{Available: compareVersion(m.Version, current) > 0, Current: current, Latest: m.Version, Channel: channel, FeedPublished: true, Notes: m.Notes, Manifest: m}, nil
}

// CleanupStaleDownloads removes only old regular installer files created by
// DownloadVerified. It never walks subdirectories or removes user sounds,
// settings, unrelated executables, or files younger than the retention window.
// Missing staging directories are normal on a fresh installation.
func CleanupStaleDownloads(targetDir string) error {
	return cleanupStaleDownloadsAt(targetDir, StaleInstallerMaxAge, time.Now())
}

func cleanupStaleDownloadsAt(targetDir string, maxAge time.Duration, now time.Time) error {
	if strings.TrimSpace(targetDir) == "" {
		return errors.New("update staging directory is empty")
	}
	if maxAge <= 0 {
		return errors.New("update staging cleanup age must be positive")
	}
	dirInfo, err := os.Lstat(targetDir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("inspect update staging directory: %w", err)
	}
	if dirInfo.Mode()&os.ModeSymlink != 0 || !dirInfo.IsDir() {
		return errors.New("update staging path is not a real directory")
	}
	entries, err := os.ReadDir(targetDir)
	if err != nil {
		return fmt.Errorf("read update staging directory: %w", err)
	}

	var cleanupErrors []error
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasPrefix(strings.ToLower(name), strings.ToLower(stagedInstallerPrefix)) ||
			!strings.EqualFold(filepath.Ext(name), ".exe") {
			continue
		}
		if entry.Type()&os.ModeSymlink != 0 {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			cleanupErrors = append(cleanupErrors, fmt.Errorf("inspect staged installer %q: %w", name, err))
			continue
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			continue
		}
		if now.Sub(info.ModTime()) < maxAge {
			continue
		}
		if err := os.Remove(filepath.Join(targetDir, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
			cleanupErrors = append(cleanupErrors, fmt.Errorf("remove stale staged installer %q: %w", name, err))
		}
	}
	return errors.Join(cleanupErrors...)
}

func DownloadVerified(ctx context.Context, m Manifest, targetDir string) (string, error) {
	return downloadVerified(ctx, m, targetDir, downloadHTTPClient)
}

func downloadVerified(ctx context.Context, m Manifest, targetDir string, client *http.Client) (string, error) {
	if !m.Published || !versionMatchesChannel(m.Version, m.Channel) || !trustedInstallerURLForVersion(m.InstallerURL, m.Version) || !validSHA256(m.SHA256) {
		return "", errors.New("manifest is not suitable for installation")
	}
	if err := os.MkdirAll(targetDir, 0o700); err != nil {
		return "", err
	}
	dirInfo, err := os.Lstat(targetDir)
	if err != nil {
		return "", fmt.Errorf("inspect update staging directory: %w", err)
	}
	if dirInfo.Mode()&os.ModeSymlink != 0 || !dirInfo.IsDir() {
		return "", errors.New("update staging path is not a real directory")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, m.InstallerURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "FartClock-Updater/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("installer download returned HTTP %d", resp.StatusCode)
	}
	if resp.ContentLength > MaxInstallerBytes {
		return "", errors.New("installer exceeds the 120 MB safety limit")
	}
	f, err := os.CreateTemp(targetDir, stagedInstallerPrefix+"*.exe")
	if err != nil {
		return "", err
	}
	path := f.Name()
	ok := false
	defer func() {
		_ = f.Close()
		if !ok {
			_ = os.Remove(path)
		}
	}()
	h := sha256.New()
	written, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(resp.Body, MaxInstallerBytes+1))
	if err != nil {
		return "", err
	}
	if written > MaxInstallerBytes {
		return "", errors.New("installer exceeds the 120 MB safety limit")
	}
	if err := f.Sync(); err != nil {
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	want := strings.ToLower(strings.TrimSpace(m.SHA256))
	got := hex.EncodeToString(h.Sum(nil))
	if got != want {
		return "", errors.New("installer SHA-256 verification failed")
	}
	ok = true
	return filepath.Clean(path), nil
}

type semanticVersion struct {
	core [3]string
	pre  []string
}

func parseVersion(raw string) (semanticVersion, bool) {
	var out semanticVersion
	s := strings.TrimSpace(raw)
	if strings.HasPrefix(s, "v") {
		s = s[1:]
	}
	if s == "" || strings.ContainsAny(s, " \t\r\n") {
		return out, false
	}
	if plus := strings.IndexByte(s, '+'); plus >= 0 {
		build := s[plus+1:]
		if !validIdentifiers(build, false) {
			return out, false
		}
		s = s[:plus]
	}
	if dash := strings.IndexByte(s, '-'); dash >= 0 {
		pre := s[dash+1:]
		if !validIdentifiers(pre, true) {
			return out, false
		}
		out.pre = strings.Split(pre, ".")
		s = s[:dash]
	}
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return out, false
	}
	for i, part := range parts {
		if part == "" || (len(part) > 1 && part[0] == '0') {
			return out, false
		}
		for _, c := range part {
			if c < '0' || c > '9' {
				return out, false
			}
		}
		out.core[i] = part
	}
	return out, true
}

func validIdentifiers(s string, rejectNumericLeadingZero bool) bool {
	if s == "" {
		return false
	}
	for _, id := range strings.Split(s, ".") {
		if id == "" {
			return false
		}
		numeric := true
		for _, c := range id {
			if !((c >= '0' && c <= '9') || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || c == '-') {
				return false
			}
			if c < '0' || c > '9' {
				numeric = false
			}
		}
		if rejectNumericLeadingZero && numeric && len(id) > 1 && id[0] == '0' {
			return false
		}
	}
	return true
}

// versionMatchesChannel keeps preview prereleases out of the stable feed
// and prevents a stable version being advertised as a preview build.
func versionMatchesChannel(version, channel string) bool {
	parsed, ok := parseVersion(version)
	if !ok {
		return false
	}
	switch channel {
	case "stable":
		return len(parsed.pre) == 0
	case "preview":
		return len(parsed.pre) > 0
	default:
		return false
	}
}

func validVersion(s string) bool { _, ok := parseVersion(s); return ok }
func validSHA256(s string) bool {
	if len(strings.TrimSpace(s)) != 64 {
		return false
	}
	_, err := hex.DecodeString(strings.TrimSpace(s))
	return err == nil
}
func trustedInstallerURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.RawQuery != "" || u.Fragment != "" || u.User != nil || u.Port() != "" || u.RawPath != "" {
		return false
	}
	// The manifest is allowed to point only at this project's GitHub release
	// asset. Redirects may then move to GitHub's signed asset CDN hosts.
	if !strings.EqualFold(u.Scheme, "https") || !strings.EqualFold(u.Hostname(), "github.com") || strings.ContainsAny(u.Path, "\\%") {
		return false
	}
	parts := strings.Split(u.Path, "/")
	if len(parts) != 7 || parts[0] != "" || parts[1] != "blobbyofficial" || parts[2] != "fartclock" ||
		parts[3] != "releases" || parts[4] != "download" || parts[6] != "FartClock-Setup.exe" || !strings.HasPrefix(parts[5], "v") {
		return false
	}
	return validVersion(parts[5][1:])
}

func trustedInstallerURLForVersion(raw, version string) bool {
	if !trustedInstallerURL(raw) || !validVersion(version) {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	parts := strings.Split(strings.ToLower(u.Path), "/")
	if len(parts) != 7 {
		return false
	}
	manifestVersion := strings.TrimPrefix(strings.TrimSpace(version), "v")
	return parts[5][1:] == manifestVersion
}

func trustedRedirectHost(u *url.URL) bool {
	if u == nil || !strings.EqualFold(u.Scheme, "https") || u.User != nil {
		return false
	}
	if port := u.Port(); port != "" && port != "443" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return host == "github.com" || host == "objects.githubusercontent.com" ||
		host == "release-assets.githubusercontent.com" || host == "github-releases.githubusercontent.com"
}

func isNumericIdentifier(value string) bool {
	if value == "" {
		return false
	}
	for _, c := range value {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func compareNumericIdentifier(a, b string) int {
	// Semantic-version numeric identifiers are unbounded; compare their
	// decimal representations without converting them to a machine integer.
	if len(a) < len(b) {
		return -1
	}
	if len(a) > len(b) {
		return 1
	}
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

func compareVersion(a, b string) int {
	x, okX := parseVersion(a)
	y, okY := parseVersion(b)
	if !okX || !okY {
		return 0
	}
	for i := 0; i < 3; i++ {
		if cmp := compareNumericIdentifier(x.core[i], y.core[i]); cmp != 0 {
			return cmp
		}
	}
	if len(x.pre) == 0 && len(y.pre) > 0 {
		return 1
	}
	if len(x.pre) > 0 && len(y.pre) == 0 {
		return -1
	}
	for i := 0; i < len(x.pre) && i < len(y.pre); i++ {
		a, b := x.pre[i], y.pre[i]
		aNumeric, bNumeric := isNumericIdentifier(a), isNumericIdentifier(b)
		if aNumeric && bNumeric {
			if cmp := compareNumericIdentifier(a, b); cmp != 0 {
				return cmp
			}
			continue
		}
		if aNumeric && !bNumeric {
			return -1
		}
		if !aNumeric && bNumeric {
			return 1
		}
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
	}
	if len(x.pre) < len(y.pre) {
		return -1
	}
	if len(x.pre) > len(y.pre) {
		return 1
	}
	return 0
}
