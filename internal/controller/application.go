package controller

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/blobbyofficial/fartclock/internal/discovery"
)

type PairingProgress struct {
	Session PairingSession `json:"session"`
	Verified bool `json:"verified"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type PublicSavedHost struct {
	ID string `json:"id"`
	Name string `json:"name"`
	Address string `json:"address"`
	HTTPSPort int `json:"httpsPort"`
	TLSName string `json:"tlsName"`
	Fingerprint string `json:"tlsFingerprint"`
}

type Application struct {
	heartbeatMu sync.Mutex
	scanMu sync.Mutex
	mu sync.Mutex
	vaultPath string
	vault *Vault
	discovered map[string]discovery.Advertisement
	selected *HostClient
	selectedAd discovery.Advertisement
	selectedPaired bool
	connected bool
	remoteControlDisabled bool
	heartbeatFailures int
	lastHeartbeatAt time.Time
	lastHeartbeatAttemptAt time.Time
	pairing *PairingProgress
	discoverHosts func(time.Duration) ([]discovery.Advertisement,error)
	// persistVault can be replaced by tests to exercise vault mutation without
	// requiring the Windows DPAPI provider on non-Windows test runners.
	persistVault func(string,*Vault) error
}

func NewApplication(vaultPath string) (*Application,error) {
	vault,err:=LoadVault(vaultPath)
	if err!=nil{return nil,err}
	return &Application{
		vaultPath:vaultPath,
		vault:vault,
		discovered:make(map[string]discovery.Advertisement),
		discoverHosts:DiscoverHosts,
	},nil
}

func (a *Application) Scan(timeout time.Duration) ([]discovery.Advertisement,error) {
	a.scanMu.Lock()
	defer a.scanMu.Unlock()
	if timeout<=0||timeout>10*time.Second{timeout=1500*time.Millisecond}
	discover:=a.discoverHosts
	if discover==nil{discover=DiscoverHosts}
	found,err:=discover(timeout)
	if err!=nil{
		// A failed or interrupted scan must not leave old unpaired
		// advertisements available for selection as if they were current.
		a.mu.Lock()
		a.discovered=make(map[string]discovery.Advertisement)
		a.mu.Unlock()
		return nil,err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.discovered=make(map[string]discovery.Advertisement,len(found))
	for _,ad:=range found{a.discovered[ad.ID]=ad}
	sort.Slice(found,func(i,j int)bool{
		left,right:=strings.ToLower(found[i].Name),strings.ToLower(found[j].Name)
		if left==right{return found[i].ID<found[j].ID}
		return left<right
	})
	return found,nil
}

func (a *Application) SavedHosts() []PublicSavedHost {
	a.mu.Lock()
	defer a.mu.Unlock()
	return publicSavedHostList(a.vault.Hosts)
}

func publicSavedHostList(hosts []SavedHost) []PublicSavedHost {
	out:=make([]PublicSavedHost,0,len(hosts))
	for _,host:=range hosts {
		out=append(out,PublicSavedHost{
			ID:host.ID,Name:host.Name,Address:host.Address,HTTPSPort:host.HTTPSPort,
			TLSName:host.TLSName,Fingerprint:host.Fingerprint,
		})
	}
	return out
}

func (a *Application) SelectHost(id string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.pairing!=nil{return errors.New("finish or abandon the current pairing request first")}
	ad,ok:=a.discovered[id]
	if !ok {
		if saved,exists:=a.vault.Find(id);exists{
			ad=saved.Advertisement()
		}else{
			return errors.New("selected host is no longer in the discovery list; scan again")
		}
	}
	saved,paired:=a.vault.Find(id)
	pin,token:="",""
	if paired{
		pin=saved.Fingerprint
		token=saved.Token
	}
	client,err:=NewHostClient(ad,pin,token)
	if err!=nil{return err}
	if paired {
		// A rediscovered host has already passed the saved certificate-pin
		// check above. Persist its current address/name so DHCP changes do not
		// leave the next Villain launch pointing at an obsolete IP address.
		refreshed:=saved
		refreshed.Name=ad.Name
		refreshed.Address=ad.Host
		refreshed.HTTPSPort=ad.HTTPSPort
		refreshed.TLSName=ad.TLSName
		if refreshed!=saved {
			if err:=a.vault.Upsert(refreshed);err!=nil{client.Close();return err}
			if err:=a.saveVaultLocked();err!=nil {
				_ = a.vault.Upsert(saved)
				client.Close()
				return fmt.Errorf("host was verified, but its refreshed network address could not be saved: %w",err)
			}
		}
	}
	if a.selected!=nil{a.selected.Close()}
	a.selected=client
	a.selectedAd=ad
	a.selectedPaired=paired
	a.resetHeartbeatLocked()
	a.pairing=nil
	return nil
}

func (a *Application) StartPairing(ctx context.Context,deviceName string)(PairingSession,error){
	a.mu.Lock()
	client:=a.selected
	paired:=a.selectedPaired
	a.mu.Unlock()
	if client==nil{return PairingSession{},errors.New("select a FartClock host first")}
	if paired{return PairingSession{},errors.New("this host is already paired with this Villain installation")}
	session,err:=client.StartPairing(ctx,deviceName)
	if err!=nil{return PairingSession{},err}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.selected!=client || a.selectedPaired {
		return PairingSession{},errors.New("the selected host changed while pairing was starting; scan and select the host again")
	}
	expires:=time.Now().Add(time.Duration(session.ExpiresInMS)*time.Millisecond)
	a.pairing=&PairingProgress{Session:session,ExpiresAt:expires}
	return session,nil
}

func (a *Application) ConfirmPairingCode(code string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.pairing==nil{return errors.New("there is no active pairing request")}
	if time.Now().After(a.pairing.ExpiresAt){
		a.pairing=nil
		return errors.New("pairing request expired; send a new request")
	}
	normalise:=func(value string)string{
		value=strings.ToUpper(strings.TrimSpace(value))
		value=strings.ReplaceAll(value,"-","")
		value=strings.ReplaceAll(value," ","")
		return value
	}
	provided,expected:=normalise(code),normalise(a.pairing.Session.VerificationCode)
	if len(provided)!=len(expected)||subtle.ConstantTimeCompare([]byte(provided),[]byte(expected))!=1{
		return errors.New("the codes do not match; do not approve this pairing. Check both screens and try again")
	}
	a.pairing.Verified=true
	return nil
}

func (a *Application) PairingStatus() *PairingProgress {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.pairing==nil{return nil}
	copy:=*a.pairing
	return &copy
}

// CancelPairing clears the local pairing flow and asks the host to remove
// that exact pending request over the already pinned HTTPS connection. If the
// host is unreachable, the local flow is still cleared and the host request
// will expire under its normal short TTL.
func (a *Application) CancelPairing(ctx context.Context) bool {
	a.mu.Lock()
	if a.pairing == nil {
		a.mu.Unlock()
		return true
	}
	requestID := a.pairing.Session.RequestID
	client := a.selected
	a.mu.Unlock()

	hostNotified := false
	if client != nil {
		if ctx == nil {
			ctx = context.Background()
		}
		cancelCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
		hostNotified = client.CancelPairing(cancelCtx, requestID) == nil
		cancel()
	}

	a.mu.Lock()
	if a.pairing != nil && a.pairing.Session.RequestID == requestID {
		a.pairing = nil
	}
	a.mu.Unlock()
	return hostNotified
}

// PollPairing checks host approval only after the user has entered the matching
// code. The token is persisted with DPAPI before the app reports success.
func (a *Application) PollPairing(ctx context.Context)(bool,error){
	a.mu.Lock()
	if a.pairing==nil||a.selected==nil{
		a.mu.Unlock()
		return false,errors.New("there is no active pairing request")
	}
	if !a.pairing.Verified{
		a.mu.Unlock()
		return false,errors.New("verification code has not been confirmed")
	}
	if time.Now().After(a.pairing.ExpiresAt){
		a.pairing=nil
		a.mu.Unlock()
		return false,errors.New("pairing request expired; send a new request")
	}
	client:=a.selected
	session:=a.pairing.Session
	ad:=a.selectedAd
	a.mu.Unlock()

	approved,token,err:=client.CompletePairing(ctx,session,true)
	if err!=nil{return false,err}
	if !approved{return false,nil}

	saved:=SavedHostFromAdvertisement(ad,session.Fingerprint,token)
	a.mu.Lock()
	if a.selected!=client || a.pairing==nil || a.pairing.Session.RequestID!=session.RequestID {
		a.mu.Unlock()
		// The local pairing flow was cancelled while the host was responding.
		// The returned token is never persisted; explicitly revoke it if possible.
		cause := errors.New("the selected host changed while approval was completing; the controller credential was not saved")
		return false, revokeUnstoredCredential(ctx, client, cause)
	}
	if err:=a.vault.Upsert(saved);err!=nil{
		a.mu.Unlock()
		return false, revokeUnstoredCredential(ctx, client, err)
	}
	if err:=a.vault.Save(a.vaultPath);err!=nil{
		a.vault.Remove(saved.ID)
		a.mu.Unlock()
		cause := fmt.Errorf("host approved the pairing, but the protected credential could not be saved: %w", err)
		return false, revokeUnstoredCredential(ctx, client, cause)
	}
	a.selectedPaired=true
	a.resetHeartbeatLocked()
	a.pairing=nil
	a.mu.Unlock()
	return true,nil
}

type credentialRevoker interface {
	Logout(context.Context) error
}

// revokeUnstoredCredential prevents a successfully issued host credential from
// being silently orphaned when the controller cannot persist it locally.
func revokeUnstoredCredential(ctx context.Context, revoker credentialRevoker, cause error) error {
	if ctx == nil {
		ctx = context.Background()
	}
	revokeCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	if err := revoker.Logout(revokeCtx); err != nil {
		return fmt.Errorf("%w; automatic host-side revocation also failed, so open the host's local Devices page and revoke this controller before pairing again (%v)", cause, err)
	}
	return cause
}

func (a *Application) Status() map[string]any {
	a.mu.Lock()
	defer a.mu.Unlock()
	status:=map[string]any{
		"paired":a.selectedPaired,
		"savedHosts":publicSavedHostList(a.vault.Hosts),
		"connection": map[string]any{
			"connected": a.connected,
			"remoteControlDisabled": a.remoteControlDisabled,
			"heartbeatFailures": a.heartbeatFailures,
			"lastAttemptAt": heartbeatTimestamp(a.lastHeartbeatAttemptAt),
			"lastSuccessAt": heartbeatTimestamp(a.lastHeartbeatAt),
		},
	}
	if a.selected!=nil{
		status["selectedHost"]=map[string]any{
			"id":a.selectedAd.ID,"name":a.selectedAd.Name,"address":a.selectedAd.Host,
			"tlsName":a.selectedAd.TLSName,"httpsPort":a.selectedAd.HTTPSPort,
			"paired":a.selectedPaired,
		}
	}
	if a.pairing!=nil{
		pairingCopy:=*a.pairing
		status["pairing"]=&pairingCopy
	}
	return status
}

// resetHeartbeatLocked prevents a previous host's live status from leaking
// into a newly selected, disconnected or revoked session.
func (a *Application) resetHeartbeatLocked() {
	a.connected = false
	a.remoteControlDisabled = false
	a.heartbeatFailures = 0
	a.lastHeartbeatAt = time.Time{}
	a.lastHeartbeatAttemptAt = time.Time{}
}

// Heartbeat checks the selected host over its pinned HTTPS client. The local
// controller service calls this independently of the browser dashboard.
func (a *Application) Heartbeat(ctx context.Context) error {
	a.heartbeatMu.Lock()
	defer a.heartbeatMu.Unlock()
	a.mu.Lock()
	client := a.selected
	paired := a.selectedPaired
	selectedID := a.selectedAd.ID
	a.mu.Unlock()
	if client == nil || !paired {
		return errors.New("select and pair a FartClock host first")
	}
	a.mu.Lock()
	if a.selected == client {
		a.lastHeartbeatAttemptAt = time.Now().UTC()
	}
	a.mu.Unlock()
	if ctx == nil {
		ctx = context.Background()
	}
	requestCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	response, err := client.Request(requestCtx, http.MethodPost, "/api/heartbeat", "", nil)
	receivedResponse := response != nil
	remoteControlDisabled := response != nil && response.StatusCode == http.StatusForbidden
	if response != nil {
		body, readErr := io.ReadAll(response.Body)
		_ = response.Body.Close()
		if err == nil {
			if readErr != nil {
				err = readErr
			} else if response.StatusCode != http.StatusOK {
				err = remoteError(response.StatusCode, body)
			}
		}
		if response.StatusCode == http.StatusUnauthorized {
			a.clearSelectedCredential(client, selectedID)
		}
	}

	a.mu.Lock()
	if a.selected == client {
		if err == nil {
			a.connected = true
			a.remoteControlDisabled = false
			a.heartbeatFailures = 0
			a.lastHeartbeatAt = time.Now().UTC()
		} else {
			a.connected = false
			// A 403 from the pinned host means the host owner disabled remote
			// control. Keep the pairing, explain the policy state, and do not
			// mislabel it as a generic network outage.
			if receivedResponse {
				a.remoteControlDisabled = remoteControlDisabled
			}
			if a.heartbeatFailures < 1000 {
				a.heartbeatFailures++
			}
		}
	}
	a.mu.Unlock()
	return err
}
func heartbeatTimestamp(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.UTC().Format(time.RFC3339Nano)
}

func (a *Application) Request(ctx context.Context,method,route,contentType string,body io.Reader)(*http.Response,error){
	a.mu.Lock()
	client:=a.selected
	paired:=a.selectedPaired
	selectedID:=a.selectedAd.ID
	a.mu.Unlock()
	if client==nil||!paired{return nil,errors.New("select and pair a FartClock host first")}
	response,err:=client.Request(ctx,method,route,contentType,body)
	if err!=nil{return nil,err}
	if response.StatusCode==http.StatusUnauthorized{
		a.clearSelectedCredential(client,selectedID)
	}
	return response,nil
}

func (a *Application) Logout(ctx context.Context)error{
	a.mu.Lock()
	client:=a.selected
	ad:=a.selectedAd
	paired:=a.selectedPaired
	a.mu.Unlock()
	if client==nil||!paired{return errors.New("no paired host is selected")}
	if err:=client.Logout(ctx);err!=nil {
		return fmt.Errorf("Victim did not confirm logout. Villain has kept the saved pairing and local credential; the host-side approval status is unknown until it can be checked again. Forget only removes the credential from this computer and does not revoke approval on Victim: %w", err)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.vault.Remove(ad.ID)
	saveErr := a.vault.Save(a.vaultPath)
	if a.selected==client {
		a.selected.Close()
		a.selected=nil
		a.selectedAd=discovery.Advertisement{}
		a.selectedPaired=false
		a.resetHeartbeatLocked()
		a.pairing=nil
	}
	if saveErr != nil {
		return fmt.Errorf("host access was revoked and this controller was disconnected, but the local protected vault could not be updated; the stale saved entry may reappear after restart: %w", saveErr)
	}
	return nil
}

func (a *Application) Disconnect(){
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.selected!=nil{a.selected.Close()}
	a.selected=nil
	a.selectedAd=discovery.Advertisement{}
	a.selectedPaired=false
	a.resetHeartbeatLocked()
	a.pairing=nil
}

// ForgetHost removes one saved host and its local credential from this
// Villain installation. It does not revoke the host-side trust record; users
// should use Logout while connected, or revoke the controller on Victim.
func (a *Application) ForgetHost(id string) error {
	id=strings.TrimSpace(id)
	if id=="" { return errors.New("a saved host ID is required") }
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.pairing!=nil && a.selectedAd.ID==id {
		return errors.New("cancel the active pairing request before forgetting this host")
	}
	previous:=append([]SavedHost(nil),a.vault.Hosts...)
	if !a.vault.Remove(id) {
		return errors.New("this host is not saved in Villain")
	}
	if err:=a.saveVaultLocked();err!=nil {
		a.vault.Hosts=previous
		return fmt.Errorf("could not remove the saved host from the protected Villain vault: %w",err)
	}
	if a.selected!=nil && a.selectedAd.ID==id {
		a.selected.Close()
		a.selected=nil
		a.selectedAd=discovery.Advertisement{}
		a.selectedPaired=false
		a.resetHeartbeatLocked()
		a.pairing=nil
	}
	return nil
}

func (a *Application) saveVaultLocked() error {
	if a.persistVault!=nil { return a.persistVault(a.vaultPath,a.vault) }
	return a.vault.Save(a.vaultPath)
}

func (a *Application) clearSelectedCredential(client *HostClient, hostID string){
	a.mu.Lock()
	defer a.mu.Unlock()
	a.vault.Remove(hostID)
	if err:=a.vault.Save(a.vaultPath);err!=nil{
		// The in-memory credential is still cleared. The persisted stale token
		// cannot authenticate because the host rejected it and will be checked
		// against the same certificate pin on the next connection.
	}
	if a.selected==client {
		a.selected.Close()
		a.selected=nil
		a.selectedAd=discovery.Advertisement{}
		a.selectedPaired=false
		a.resetHeartbeatLocked()
		a.pairing=nil
	}
}
