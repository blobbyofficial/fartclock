package controller

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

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


func TestReplaceVaultFileReplacesExistingFileSafely(t *testing.T) {
	dir:=t.TempDir()
	target:=dir+"/controller-vault.bin"
	tmp:=dir+"/controller-vault.tmp"
	if err:=os.WriteFile(target,[]byte("old-protected-vault"),0o600);err!=nil{t.Fatal(err)}
	if err:=os.WriteFile(tmp,[]byte("new-protected-vault"),0o600);err!=nil{t.Fatal(err)}
	if err:=replaceVaultFile(tmp,target);err!=nil{t.Fatalf("replace vault: %v",err)}
	got,err:=os.ReadFile(target)
	if err!=nil{t.Fatal(err)}
	if string(got)!="new-protected-vault"{t.Fatalf("vault contents=%q, want new protected data",got)}
	if _,err:=os.Stat(target+".bak");!os.IsNotExist(err){t.Fatalf("recovery backup remains after successful replacement: %v",err)}
	if _,err:=os.Stat(tmp);!os.IsNotExist(err){t.Fatalf("temporary file remains after successful replacement: %v",err)}
}

func TestReplaceVaultFileRestoresOldFileWhenReplacementFails(t *testing.T) {
	dir:=t.TempDir()
	target:=dir+"/controller-vault.bin"
	if err:=os.WriteFile(target,[]byte("old-protected-vault"),0o600);err!=nil{t.Fatal(err)}
	missingTemp:=dir+"/missing-vault.tmp"
	if err:=replaceVaultFile(missingTemp,target);err==nil{t.Fatal("replacement with a missing temporary file unexpectedly succeeded")}
	got,err:=os.ReadFile(target)
	if err!=nil{t.Fatalf("previous vault was not restored: %v",err)}
	if string(got)!="old-protected-vault"{t.Fatalf("restored vault contents=%q, want original protected data",got)}
	if _,err:=os.Stat(target+".bak");!os.IsNotExist(err){t.Fatalf("rollback left a recovery backup behind: %v",err)}
}

func TestSelectHostSwitchesSavedHostsWithoutCrossingCredentialsOrHeartbeatState(t *testing.T) {
	const officeID = "0123456789abcdef01234567"
	const kitchenID = "1123456789abcdef01234567"
	makeHost := func(id, name, address, fingerprint, token string) SavedHost {
		return SavedHost{
			ID: id, Name: name, Address: address,
			HTTPSPort: config.DefaultHTTPSPort,
			TLSName: discovery.HostnameForID(id),
			Fingerprint: fingerprint, Token: token,
		}
	}
	office := makeHost(officeID, "Office PC", "192.168.1.20",
		strings.Repeat("a", 64), strings.Repeat("b", 64))
	kitchen := makeHost(kitchenID, "Kitchen PC", "192.168.1.21",
		strings.Repeat("c", 64), strings.Repeat("d", 64))
	vault := NewVault()
	for _, host := range []SavedHost{office, kitchen} {
		if err := vault.Upsert(host); err != nil {
			t.Fatal(err)
		}
	}
	app := &Application{
		vaultPath: "unused",
		vault: vault,
		discovered: map[string]discovery.Advertisement{},
	}
	t.Cleanup(app.Disconnect)

	if saved := app.SavedHosts(); len(saved) != 2 || saved[0].ID == saved[1].ID {
		t.Fatalf("saved host list did not preserve both devices: %#v", saved)
	}
	if err := app.SelectHost(officeID); err != nil {
		t.Fatalf("select Office PC: %v", err)
	}
	officeClient := app.selected
	if officeClient == nil || officeClient.token != office.Token ||
		officeClient.fingerprint != strings.ToUpper(office.Fingerprint) ||
		app.selectedAd.ID != officeID || !app.selectedPaired {
		t.Fatalf("Office PC selection used the wrong identity or credential: client=%#v advertisement=%#v paired=%t",
			officeClient, app.selectedAd, app.selectedPaired)
	}

	// Simulate live state from the first host. Selecting another saved host
	// must clear it before the new host's own heartbeat is checked.
	app.mu.Lock()
	app.connected = true
	app.remoteControlDisabled = true
	app.heartbeatFailures = 4
	app.lastHeartbeatAttemptAt = time.Now().UTC()
	app.lastHeartbeatAt = app.lastHeartbeatAttemptAt.Add(-2 * time.Second)
	app.mu.Unlock()

	if err := app.SelectHost(kitchenID); err != nil {
		t.Fatalf("switch to Kitchen PC: %v", err)
	}
	kitchenClient := app.selected
	if kitchenClient == nil || kitchenClient == officeClient ||
		kitchenClient.token != kitchen.Token ||
		kitchenClient.fingerprint != strings.ToUpper(kitchen.Fingerprint) ||
		app.selectedAd.ID != kitchenID || app.selectedAd.Host != kitchen.Address || !app.selectedPaired {
		t.Fatalf("Kitchen PC selection crossed host identity or credentials: client=%#v advertisement=%#v paired=%t",
			kitchenClient, app.selectedAd, app.selectedPaired)
	}
	if app.connected || app.remoteControlDisabled || app.heartbeatFailures != 0 ||
		!app.lastHeartbeatAttemptAt.IsZero() || !app.lastHeartbeatAt.IsZero() {
		t.Fatalf("switching hosts leaked previous heartbeat state: connected=%t disabled=%t failures=%d attempt=%v success=%v",
			app.connected, app.remoteControlDisabled, app.heartbeatFailures,
			app.lastHeartbeatAttemptAt, app.lastHeartbeatAt)
	}

	if err := app.SelectHost(officeID); err != nil {
		t.Fatalf("switch back to Office PC: %v", err)
	}
	if app.selected == nil || app.selected.token != office.Token ||
		app.selected.fingerprint != strings.ToUpper(office.Fingerprint) ||
		app.selectedAd.ID != officeID {
		t.Fatalf("switching back did not restore Office PC's own credentials: client=%#v advertisement=%#v",
			app.selected, app.selectedAd)
	}
	for _, want := range []SavedHost{office, kitchen} {
		got, ok := app.vault.Find(want.ID)
		if !ok || got != want {
			t.Fatalf("host %q was changed while switching: got=%#v exists=%t want=%#v", want.ID, got, ok, want)
		}
	}
}

func TestSelectHostRefreshesSavedEndpointAfterPinnedRediscovery(t *testing.T) {
	const id="0123456789abcdef01234567"
	host:=SavedHost{ID:id,Name:"Office PC",Address:"192.168.1.20",HTTPSPort:config.DefaultHTTPSPort,TLSName:discovery.HostnameForID(id),Fingerprint:strings.Repeat("a",64),Token:strings.Repeat("b",64)}
	vault:=NewVault()
	if err:=vault.Upsert(host);err!=nil{t.Fatal(err)}
	advertisement:=host.Advertisement()
	advertisement.Name="Office PC renamed"
	advertisement.Host="192.168.1.21"
	app:=&Application{
		vaultPath:"unused",
		vault:vault,
		discovered:map[string]discovery.Advertisement{id:advertisement},
		persistVault:func(_ string,_ *Vault)error{return nil},
	}
	if err:=app.SelectHost(id);err!=nil{t.Fatalf("select rediscovered host: %v",err)}
	t.Cleanup(func(){app.Disconnect()})
	refreshed,ok:=app.vault.Find(id)
	if !ok{t.Fatal("saved host disappeared after rediscovery")}
	if refreshed.Name!=advertisement.Name||refreshed.Address!=advertisement.Host||refreshed.Fingerprint!=host.Fingerprint||refreshed.Token!=host.Token{
		t.Fatalf("saved host was not safely refreshed: %#v",refreshed)
	}
}

func TestSelectHostKeepsOldSavedEndpointWhenRefreshCannotBePersisted(t *testing.T) {
	const id="0123456789abcdef01234567"
	host:=SavedHost{ID:id,Name:"Office PC",Address:"192.168.1.20",HTTPSPort:config.DefaultHTTPSPort,TLSName:discovery.HostnameForID(id),Fingerprint:strings.Repeat("a",64),Token:strings.Repeat("b",64)}
	vault:=NewVault()
	if err:=vault.Upsert(host);err!=nil{t.Fatal(err)}
	advertisement:=host.Advertisement()
	advertisement.Host="192.168.1.22"
	app:=&Application{
		vaultPath:"unused",vault:vault,
		discovered:map[string]discovery.Advertisement{id:advertisement},
		persistVault:func(_ string,_ *Vault)error{return os.ErrPermission},
	}
	if err:=app.SelectHost(id);err==nil{t.Fatal("host selection succeeded despite vault persistence failure")}
	refreshed,_:=app.vault.Find(id)
	if refreshed.Address!=host.Address{t.Fatalf("failed persistence changed in-memory endpoint to %q",refreshed.Address)}
	if app.Status()["selectedHost"]!=nil{t.Fatal("failed persistence left a selected connection active")}
}

func TestForgetHostRemovesOnlyLocalSavedCredential(t *testing.T) {
	const idA="0123456789abcdef01234567"
	const idB="1123456789abcdef01234567"
	makeHost:=func(id,name string)SavedHost{return SavedHost{ID:id,Name:name,Address:"192.168.1.20",HTTPSPort:config.DefaultHTTPSPort,TLSName:discovery.HostnameForID(id),Fingerprint:strings.Repeat("a",64),Token:strings.Repeat("b",64)}}
	vault:=NewVault()
	if err:=vault.Upsert(makeHost(idA,"Office PC"));err!=nil{t.Fatal(err)}
	if err:=vault.Upsert(makeHost(idB,"Kitchen PC"));err!=nil{t.Fatal(err)}
	app:=&Application{vaultPath:"unused",vault:vault,persistVault:func(_ string,_ *Vault)error{return nil}}
	if err:=app.ForgetHost(idA);err!=nil{t.Fatalf("forget saved host: %v",err)}
	if _,ok:=app.vault.Find(idA);ok{t.Fatal("forgotten host credential remains in the local vault")}
	if _,ok:=app.vault.Find(idB);!ok{t.Fatal("forgetting one host removed a different saved host")}
}

func TestForgetHostRestoresInMemoryVaultWhenSaveFails(t *testing.T) {
	const id="0123456789abcdef01234567"
	host:=SavedHost{ID:id,Name:"Office PC",Address:"192.168.1.20",HTTPSPort:config.DefaultHTTPSPort,TLSName:discovery.HostnameForID(id),Fingerprint:strings.Repeat("a",64),Token:strings.Repeat("b",64)}
	vault:=NewVault()
	if err:=vault.Upsert(host);err!=nil{t.Fatal(err)}
	app:=&Application{vaultPath:"unused",vault:vault,persistVault:func(_ string,_ *Vault)error{return os.ErrPermission}}
	if err:=app.ForgetHost(id);err==nil{t.Fatal("forget succeeded despite vault persistence failure")}
	if saved,ok:=app.vault.Find(id);!ok||saved!=host{t.Fatalf("failed forget did not restore the in-memory credential: %#v, %t",saved,ok)}
}

func TestForgetHostDoesNotClearAnActivePairingRequest(t *testing.T) {
	const id="0123456789abcdef01234567"
	app:=&Application{
		vault:NewVault(),
		selectedAd:discovery.Advertisement{ID:id},
		pairing:&PairingProgress{Session:PairingSession{RequestID:"pending"},ExpiresAt:time.Now().Add(time.Minute)},
		persistVault:func(_ string,_ *Vault)error{return nil},
	}
	if err:=app.ForgetHost(id);err==nil{t.Fatal("forget was allowed while a pairing request was active")}
	if app.pairing==nil{t.Fatal("forget unexpectedly cleared the pending pairing request")}
}


func TestApplicationStatusReportsHeartbeatFreshnessWithoutCredentialData(t *testing.T) {
	attempt:=time.Date(2026,12,20,12,0,0,0,time.UTC)
	success:=attempt.Add(-9*time.Second)
	app:=&Application{
		vault:NewVault(),
		lastHeartbeatAttemptAt:attempt,
		lastHeartbeatAt:success,
		connected:false,
		heartbeatFailures:2,
	}
	connection,ok:=app.Status()["connection"].(map[string]any)
	if !ok{t.Fatal("connection status was not returned")}
	if got:=connection["lastAttemptAt"];got!=heartbeatTimestamp(attempt){t.Fatalf("lastAttemptAt=%v, want %q",got,heartbeatTimestamp(attempt))}
	if got:=connection["lastSuccessAt"];got!=heartbeatTimestamp(success){t.Fatalf("lastSuccessAt=%v, want %q",got,heartbeatTimestamp(success))}
	if connection["heartbeatFailures"]!=2||connection["connected"]!=false{t.Fatalf("heartbeat state=%#v",connection)}
	encoded,err:=json.Marshal(app.Status())
	if err!=nil{t.Fatal(err)}
	if strings.Contains(string(encoded),"\"token\"")||strings.Contains(string(encoded),"controller-session-token"){
		t.Fatalf("connection status included credential material: %s",encoded)
	}
}


func TestVaultSaveReplacementAndInterruptedWriteRecovery(t *testing.T) {
	if runtime.GOOS!="windows" {
		t.Skip("DPAPI vault persistence is Windows-only")
	}
	path:=filepath.Join(t.TempDir(),"controller-vault.bin")
	first:=NewVault()
	firstHost:=SavedHost{ID:"0123456789abcdef01234567",Name:"Office PC",Address:"192.168.1.20",HTTPSPort:config.DefaultHTTPSPort,TLSName:discovery.HostnameForID("0123456789abcdef01234567"),Fingerprint:strings.Repeat("a",64),Token:strings.Repeat("b",64)}
	if err:=first.Upsert(firstHost);err!=nil{t.Fatal(err)}
	if err:=first.Save(path);err!=nil{t.Fatalf("initial protected vault save failed: %v",err)}

	second:=NewVault()
	secondHost:=SavedHost{ID:"1123456789abcdef01234567",Name:"Kitchen PC",Address:"192.168.1.21",HTTPSPort:config.DefaultHTTPSPort,TLSName:discovery.HostnameForID("1123456789abcdef01234567"),Fingerprint:strings.Repeat("c",64),Token:strings.Repeat("d",64)}
	if err:=second.Upsert(secondHost);err!=nil{t.Fatal(err)}
	if err:=second.Save(path);err!=nil{t.Fatalf("replacing an existing protected vault failed: %v",err)}
	loaded,err:=LoadVault(path)
	if err!=nil{t.Fatalf("load replaced protected vault: %v",err)}
	if len(loaded.Hosts)!=1||loaded.Hosts[0]!=secondHost{t.Fatalf("replaced vault contents=%#v, want only the new host",loaded.Hosts)}

	// Simulate a process interruption after moving the previous primary to
	// the recovery name but before the new primary is installed.
	if err:=os.Rename(path,path+".bak");err!=nil{t.Fatal(err)}
	recovered,err:=LoadVault(path)
	if err!=nil{t.Fatalf("recover a vault with a missing primary: %v",err)}
	if len(recovered.Hosts)!=1||recovered.Hosts[0]!=secondHost{t.Fatalf("recovered vault contents=%#v, want last valid host",recovered.Hosts)}
	if _,err:=os.Stat(path);err!=nil{t.Fatalf("recovery did not restore the primary vault: %v",err)}
	if _,err:=os.Stat(path+".bak");!os.IsNotExist(err){t.Fatalf("recovery backup remains after restore: %v",err)}
}

func TestLoadVaultPreservesCorruptPrimaryAndRestoresValidBackup(t *testing.T) {
	if runtime.GOOS!="windows" {
		t.Skip("DPAPI vault persistence is Windows-only")
	}
	path:=filepath.Join(t.TempDir(),"controller-vault.bin")
	vault:=NewVault()
	host:=SavedHost{ID:"0123456789abcdef01234567",Name:"Office PC",Address:"192.168.1.20",HTTPSPort:config.DefaultHTTPSPort,TLSName:discovery.HostnameForID("0123456789abcdef01234567"),Fingerprint:strings.Repeat("a",64),Token:strings.Repeat("b",64)}
	if err:=vault.Upsert(host);err!=nil{t.Fatal(err)}
	if err:=vault.Save(path);err!=nil{t.Fatal(err)}
	protected,err:=os.ReadFile(path)
	if err!=nil{t.Fatal(err)}
	if err:=os.WriteFile(path+".bak",protected,0o600);err!=nil{t.Fatal(err)}
	if err:=os.WriteFile(path,[]byte("corrupt protected bytes"),0o600);err!=nil{t.Fatal(err)}

	loaded,err:=LoadVault(path)
	if err!=nil{t.Fatalf("load did not recover the valid backup: %v",err)}
	if len(loaded.Hosts)!=1||loaded.Hosts[0]!=host{t.Fatalf("recovered hosts=%#v, want original saved host",loaded.Hosts)}
	if _,err:=os.Stat(path+".corrupt");err!=nil{t.Fatalf("corrupt primary was not preserved for diagnosis: %v",err)}
	if _,err:=os.Stat(path);err!=nil{t.Fatalf("valid backup was not restored to the primary path: %v",err)}
}


func TestScanClearsStaleUnpairedAdvertisementsAfterFailure(t *testing.T) {
	const id = "0123456789abcdef01234567"
	advertisement := discovery.Advertisement{
		ID: id, Name: "Old host", Host: "192.0.2.40",
		HTTPSPort: config.DefaultHTTPSPort,
		TLSName: discovery.HostnameForID(id),
		TLSFingerprint: strings.Repeat("A", 64),
	}
	calls := 0
	app := &Application{
		vault:      NewVault(),
		discovered: make(map[string]discovery.Advertisement),
		discoverHosts: func(time.Duration) ([]discovery.Advertisement, error) {
			calls++
			if calls == 1 {
				return []discovery.Advertisement{advertisement}, nil
			}
			return nil, errors.New("discovery was interrupted")
		},
	}

	if hosts, err := app.Scan(time.Second); err != nil || len(hosts) != 1 {
		t.Fatalf("initial scan = %#v, %v; want one host and no error", hosts, err)
	}
	if _, err := app.Scan(time.Second); err == nil {
		t.Fatal("interrupted discovery unexpectedly succeeded")
	}
	app.mu.Lock()
	remaining := len(app.discovered)
	app.mu.Unlock()
	if remaining != 0 {
		t.Fatalf("failed scan retained %d stale unpaired advertisements", remaining)
	}
	if err := app.SelectHost(id); err == nil || !strings.Contains(err.Error(), "no longer in the discovery list") {
		t.Fatalf("stale unpaired host remained selectable after failed scan: %v", err)
	}
}

func TestConcurrentHostScansAreSerialized(t *testing.T) {
	const firstID = "1123456789abcdef01234567"
	const secondID = "2123456789abcdef01234567"
	first := discovery.Advertisement{ID: firstID, Name: "First host"}
	second := discovery.Advertisement{ID: secondID, Name: "Second host"}
	firstStarted := make(chan struct{})
	secondStarted := make(chan struct{})
	releaseFirst := make(chan struct{})
	var callsMu sync.Mutex
	calls := 0
	discover := func(time.Duration) ([]discovery.Advertisement, error) {
		callsMu.Lock()
		calls++
		call := calls
		callsMu.Unlock()
		if call == 1 {
			close(firstStarted)
			<-releaseFirst
			return []discovery.Advertisement{first}, nil
		}
		close(secondStarted)
		return []discovery.Advertisement{second}, nil
	}
	app := &Application{discovered: make(map[string]discovery.Advertisement), discoverHosts: discover}
	firstDone := make(chan error, 1)
	secondDone := make(chan error, 1)
	go func() {
		_, err := app.Scan(time.Second)
		firstDone <- err
	}()
	released := false
	release := func() {
		if !released {
			close(releaseFirst)
			released = true
		}
	}
	defer release()
	select {
	case <-firstStarted:
	case <-time.After(time.Second):
		t.Fatal("first discovery scan did not start")
	}
	go func() {
		_, err := app.Scan(time.Second)
		secondDone <- err
	}()
	select {
	case <-secondStarted:
		t.Fatal("second discovery scan started before the first scan finished")
	case <-time.After(30 * time.Millisecond):
	}
	release()
	select {
	case <-secondStarted:
	case <-time.After(time.Second):
		t.Fatal("second discovery scan did not start after the first finished")
	}
	if err := <-firstDone; err != nil {
		t.Fatalf("first scan failed: %v", err)
	}
	if err := <-secondDone; err != nil {
		t.Fatalf("second scan failed: %v", err)
	}
	app.mu.Lock()
	defer app.mu.Unlock()
	if _, ok := app.discovered[secondID]; !ok || len(app.discovered) != 1 {
		t.Fatalf("final discovery snapshot was not the second serialized scan: %#v", app.discovered)
	}
}
