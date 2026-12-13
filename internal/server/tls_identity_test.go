package server

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestLoadOrCreateTLSIdentityPersistsStableCertificate(t *testing.T) {
	dir := t.TempDir()
	hostname := "fartclock-0123456789ab.local"

	first, err := LoadOrCreateTLSIdentity(dir, hostname)
	if err != nil {
		t.Fatal(err)
	}
	second, err := LoadOrCreateTLSIdentity(dir, hostname)
	if err != nil {
		t.Fatal(err)
	}
	if first.Fingerprint != second.Fingerprint {
		t.Fatalf("certificate fingerprint changed across launches: %q != %q", first.Fingerprint, second.Fingerprint)
	}
	digest := sha256.Sum256(first.Certificate.Certificate[0])
	if got := strings.ToUpper(hex.EncodeToString(digest[:])); got != first.Fingerprint {
		t.Fatalf("fingerprint=%q; want SHA-256 %q", first.Fingerprint, got)
	}
	if first.Hostname != hostname {
		t.Fatalf("hostname=%q; want %q", first.Hostname, hostname)
	}
	for _, name := range []string{hostTLSCertificateFile, hostTLSPrivateKeyFile} {
		info, err := os.Stat(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if !info.Mode().IsRegular() {
			t.Fatalf("%s is not a regular file", name)
		}
		// Windows ACLs are inherited from the per-user AppData directory;
		// os.FileMode cannot express or inspect those ACL entries.
		if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
			t.Fatalf("%s permissions=%o; group/other permissions must be absent", name, info.Mode().Perm())
		}
	}
}

func TestLoadOrCreateTLSIdentityRejectsIncompleteIdentity(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, hostTLSCertificateFile), []byte("placeholder"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadOrCreateTLSIdentity(dir, "fartclock-0123456789ab.local"); err == nil ||
		!strings.Contains(err.Error(), "incomplete") {
		t.Fatalf("incomplete identity error=%v, want explicit incomplete-identity error", err)
	}
}

func TestLoadOrCreateTLSIdentityRejectsChangedHostname(t *testing.T) {
	dir := t.TempDir()
	if _, err := LoadOrCreateTLSIdentity(dir, "fartclock-0123456789ab.local"); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadOrCreateTLSIdentity(dir, "fartclock-fedcba987654.local"); err == nil {
		t.Fatal("identity was reused for a different hostname")
	}
}

func TestValidateHostTLSCertificateRejectsExpiredIdentity(t *testing.T) {
	dir := t.TempDir()
	identity, err := LoadOrCreateTLSIdentity(dir, "fartclock-0123456789ab.local")
	if err != nil {
		t.Fatal(err)
	}
	cert := identity.Certificate.Leaf
	if err := validateHostTLSCertificate(cert, identity.Hostname, cert.NotAfter.Add(time.Second)); err == nil {
		t.Fatal("expired identity was accepted")
	}
}

func TestValidTLSIdentityHostname(t *testing.T) {
	valid := []string{"fartclock-a.local", "fartclock-0123456789ab.local"}
	for _, hostname := range valid {
		if !validTLSIdentityHostname(hostname) {
			t.Errorf("valid hostname rejected: %q", hostname)
		}
	}
	invalid := []string{"fartclock-.local", "fartclock-abc_DEF.local", "fartclock-1234567890123.local", "example.local", "fartclock-abc.local:47823"}
	for _, hostname := range invalid {
		if validTLSIdentityHostname(hostname) {
			t.Errorf("invalid hostname accepted: %q", hostname)
		}
	}
}
