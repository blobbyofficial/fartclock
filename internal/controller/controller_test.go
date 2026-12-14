package controller

import (
	"context"
	"strings"
	"time"
	"testing"

	"github.com/blobbyofficial/fartclock/internal/config"
	"github.com/blobbyofficial/fartclock/internal/discovery"
)

func TestAllowedControllerRoutesAreNarrow(t *testing.T) {
	cases := []struct {
		method string
		route string
		allowed bool
	}{
		{"GET", "/api/state", true},
		{"POST", "/api/settings", true},
		{"POST", "/api/command", true},
		{"GET", "/api/sounds", true},
		{"POST", "/api/sounds", true},
		{"DELETE", "/api/sounds/custom.wav", true},
		{"GET", "/api/update/status", true},
		{"POST", "/api/update/check", true},
		{"POST", "/api/update/install", true},
		{"GET", "/api/host/devices", false},
		{"POST", "/api/host/devices/rename", false},
		{"GET", "/api/host/diagnostics", false},
		{"POST", "/api/host/remote-control", false},
		{"POST", "/api/pair/request", false},
		{"POST", "/api/logout", false},
		{"GET", "/api/state?redirect=https://example.invalid", false},
		{"GET", "https://example.invalid/api/state", false},
		{"GET", "/api/command", false},
		{"DELETE", "/api/sounds/%2e%2e", false},
		{"DELETE", "/api/sounds/folder%2fsecret.wav", false},
		{"DELETE", "/api/sounds/", false},
	}
	for _, test := range cases {
		t.Run(test.method+" "+test.route, func(t *testing.T) {
			if got := allowedControllerRoute(test.method, test.route); got != test.allowed {
				t.Fatalf("allowedControllerRoute(%q,%q)=%t, want %t", test.method, test.route, got, test.allowed)
			}
		})
	}
}

func TestNewHostClientRequiresValidatedTLSAdvertisement(t *testing.T) {
	ad := discovery.Advertisement{
		ID: "0123456789abcdef01234567",
		Name: "Office PC",
		Host: "192.168.1.20",
		HTTPPort: config.DefaultHTTPPort,
		HTTPSPort: config.DefaultHTTPSPort,
		TLSName: discovery.HostnameForID("0123456789abcdef01234567"),
		TLSFingerprint: strings.Repeat("a", 64),
		Version: "0.1.0",
	}
	if _, err := NewHostClient(ad, "", ""); err != nil {
		t.Fatalf("valid discovery advertisement rejected: %v", err)
	}
	for _, length := range []int{32, 128} {
		client, err := NewHostClient(ad, "", strings.Repeat("t", length))
		if err != nil {
			t.Fatalf("valid %d-byte saved controller credential rejected: %v", length, err)
		}
		client.Close()
	}
	for _, length := range []int{31, 129} {
		if _, err := NewHostClient(ad, "", strings.Repeat("t", length)); err == nil {
			t.Fatalf("invalid %d-byte saved controller credential was accepted", length)
		}
	}
	cases := []struct {
		name string
		edit func(*discovery.Advertisement)
	}{
		{"missing HTTPS port", func(a *discovery.Advertisement) { a.HTTPSPort = 0 }},
		{"invalid TLS name", func(a *discovery.Advertisement) { a.TLSName = "attacker.local" }},
		{"invalid host address", func(a *discovery.Advertisement) { a.Host = "host-name.local" }},
		{"invalid certificate pin", func(a *discovery.Advertisement) { a.TLSFingerprint = "not-a-pin" }},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			bad := ad
			test.edit(&bad)
			if _, err := NewHostClient(bad, "", ""); err == nil {
				t.Fatal("invalid TLS discovery data was accepted")
			}
		})
	}
}

func TestNewHostClientRejectsCertificatePinChanges(t *testing.T) {
	ad := discovery.Advertisement{
		ID: "0123456789abcdef01234567",
		Name: "Office PC",
		Host: "192.168.1.20",
		HTTPPort: config.DefaultHTTPPort,
		HTTPSPort: config.DefaultHTTPSPort,
		TLSName: discovery.HostnameForID("0123456789abcdef01234567"),
		TLSFingerprint: strings.Repeat("a", 64),
		Version: "0.1.0",
	}
	if _, err := NewHostClient(ad, strings.Repeat("b", 64), ""); err == nil {
		t.Fatal("changed certificate fingerprint was accepted")
	}
}

func TestVaultUpsertFindAndRemove(t *testing.T) {
	vault := NewVault()
	host := SavedHost{
		ID: "0123456789abcdef01234567",
		Name: "Office PC",
		Address: "192.168.1.20",
		HTTPSPort: config.DefaultHTTPSPort,
		TLSName: discovery.HostnameForID("0123456789abcdef01234567"),
		Fingerprint: strings.Repeat("a", 64),
		Token: strings.Repeat("b", 64),
	}
	if err := vault.Upsert(host); err != nil {
		t.Fatal(err)
	}
	saved, ok := vault.Find(host.ID)
	if !ok || saved != host {
		t.Fatalf("vault lookup=(%#v,%t), want saved host", saved, ok)
	}
	if err := vault.Upsert(host); err != nil {
		t.Fatal(err)
	}
	if len(vault.Hosts) != 1 {
		t.Fatalf("upserting one ID created %d entries", len(vault.Hosts))
	}
	if !vault.Remove(host.ID) || len(vault.Hosts) != 0 {
		t.Fatal("vault did not remove the selected host")
	}
}

func TestVaultRejectsInvalidSavedHost(t *testing.T) {
	host := SavedHost{
		ID: "0123456789abcdef01234567",
		Name: "Office PC",
		Address: "192.168.1.20",
		HTTPSPort: config.DefaultHTTPSPort,
		TLSName: discovery.HostnameForID("0123456789abcdef01234567"),
		Fingerprint: strings.Repeat("a", 64),
		Token: strings.Repeat("b", 64),
	}
	host.Token = "plaintext-too-short"
	if err := validateSavedHost(host); err == nil {
		t.Fatal("short controller credential was accepted")
	}
}

func TestDisconnectPreservesSavedPairingButClearsSelection(t *testing.T) {
	vault := NewVault()
	host := SavedHost{
		ID: "0123456789abcdef01234567",
		Name: "Office PC",
		Address: "192.168.1.20",
		HTTPSPort: config.DefaultHTTPSPort,
		TLSName: discovery.HostnameForID("0123456789abcdef01234567"),
		Fingerprint: strings.Repeat("a", 64),
		Token: strings.Repeat("b", 64),
	}
	if err := vault.Upsert(host); err != nil {
		t.Fatal(err)
	}
	app := &Application{
		vaultPath: t.TempDir() + "/vault.bin",
		vault: vault,
		discovered: map[string]discovery.Advertisement{},
	}
	if err := app.SelectHost(host.ID); err != nil {
		t.Fatal(err)
	}
	before := app.Status()
	if before["paired"] != true || before["selectedHost"] == nil {
		t.Fatalf("host was not selected as paired before disconnect: %#v", before)
	}
	app.Disconnect()
	after := app.Status()
	if after["paired"] != false || after["selectedHost"] != nil {
		t.Fatalf("disconnect did not clear current selection: %#v", after)
	}
	saved := app.SavedHosts()
	if len(saved) != 1 || saved[0].ID != host.ID {
		t.Fatalf("disconnect removed saved pairing: %#v", saved)
	}
}
 
func TestCancelPairingClearsOnlyThePendingRequest(t *testing.T) {
	host := SavedHost{
		ID: "0123456789abcdef01234567",
		Name: "Office PC",
		Address: "192.168.1.20",
		HTTPSPort: config.DefaultHTTPSPort,
		TLSName: discovery.HostnameForID("0123456789abcdef01234567"),
		Fingerprint: strings.Repeat("a", 64),
		Token: strings.Repeat("b", 64),
	}
	vault := NewVault()
	if err := vault.Upsert(host); err != nil {
		t.Fatal(err)
	}
	app := &Application{
		vault: vault,
		pairing: &PairingProgress{
			Session: PairingSession{RequestID: "0123456789abcdef0123456789abcdef", VerificationCode: "ABCD-EFGH"},
			ExpiresAt: time.Now().Add(time.Minute),
		},
	}
	if app.CancelPairing(context.Background()) {
		t.Fatal("cancel reported host notification without a selected host client")
	}
	if app.PairingStatus() != nil {
		t.Fatal("cancel left a pending pairing request")
	}
	if len(app.SavedHosts()) != 1 || app.SavedHosts()[0].ID != host.ID {
		t.Fatal("cancel removed a saved pairing")
	}
}


func TestDecodeVaultRequiresExactlyOneJSONValue(t *testing.T) {
	valid := []byte("{\"version\":1,\"hosts\":[]}\n")
	if vault, err := decodeVault(valid); err != nil {
		t.Fatalf("valid vault with trailing whitespace rejected: %v", err)
	} else if vault.Version != vaultVersion || len(vault.Hosts) != 0 {
		t.Fatalf("unexpected decoded vault: %#v", vault)
	}

	cases := []struct {
		name string
		data []byte
	}{
		{name: "second JSON object", data: []byte("{\"version\":1,\"hosts\":[]} {}")},
		{name: "trailing primitive", data: []byte("{\"version\":1,\"hosts\":[]} true")},
		{name: "trailing garbage", data: []byte("{\"version\":1,\"hosts\":[]} unexpected")},
		{name: "truncated JSON", data: []byte("{\"version\":1,\"hosts\":[]")},
		{name: "unknown field", data: []byte("{\"version\":1,\"hosts\":[],\"unexpected\":true}")},
		{name: "wrong top-level type", data: []byte("[]")},
		{name: "empty input", data: nil},
		{name: "oversized plaintext", data: append(append([]byte(nil), valid...), make([]byte, maxVaultBytes)... )},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if _, err := decodeVault(test.data); err == nil {
				t.Fatal("invalid vault payload was accepted")
			}
		})
	}
}
