package controller

import (
	"bytes"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/blobbyofficial/fartclock/internal/config"
	"github.com/blobbyofficial/fartclock/internal/discovery"
)

func TestConfirmPairingCodeRequiresExactMatch(t *testing.T) {
	app:=&Application{
		vaultPath:"unused",
		vault:NewVault(),
		discovered:map[string]discovery.Advertisement{},
		pairing:&PairingProgress{
			Session:PairingSession{RequestID:"0123456789abcdef0123456789abcdef",VerificationCode:"ABCD-EFGH"},
			ExpiresAt:time.Now().Add(time.Minute),
		},
	}
	if err:=app.ConfirmPairingCode("ABCD-EFGx");err==nil{
		t.Fatal("mismatched host verification code was accepted")
	}
	if app.PairingStatus().Verified{
		t.Fatal("mismatched code marked the pairing as verified")
	}
	if err:=app.ConfirmPairingCode("abcd efgh");err!=nil{
		t.Fatalf("case/spacing-normalised matching code rejected: %v",err)
	}
	if !app.PairingStatus().Verified{
		t.Fatal("matching host code did not verify the pairing")
	}
}

func TestConfirmPairingCodeRejectsExpiredRequest(t *testing.T) {
	app:=&Application{
		vault:NewVault(),
		pairing:&PairingProgress{
			Session:PairingSession{VerificationCode:"ABCD-EFGH"},
			ExpiresAt:time.Now().Add(-time.Second),
		},
	}
	if err:=app.ConfirmPairingCode("ABCD-EFGH");err==nil{
		t.Fatal("expired pairing request was accepted")
	}
	if app.PairingStatus()!=nil{
		t.Fatal("expired pairing request remained active")
	}
}

func TestPublicStatusNeverIncludesControllerToken(t *testing.T) {
	secret:=strings.Repeat("s",64)
	app:=&Application{vault:NewVault(),discovered:map[string]discovery.Advertisement{}}
	host:=SavedHost{
		ID:"0123456789abcdef01234567",Name:"Office PC",Address:"192.168.1.20",
		HTTPSPort:config.DefaultHTTPSPort,TLSName:discovery.HostnameForID("0123456789abcdef01234567"),
		Fingerprint:strings.Repeat("a",64),Token:secret,
	}
	if err:=app.vault.Upsert(host);err!=nil{t.Fatal(err)}
	encoded,err:=json.Marshal(app.Status())
	if err!=nil{t.Fatal(err)}
	if strings.Contains(string(encoded),secret)||strings.Contains(string(encoded),"\"token\""){
		t.Fatalf("controller secret leaked in local status response: %s",encoded)
	}
	saved,err:=json.Marshal(app.SavedHosts())
	if err!=nil{t.Fatal(err)}
	if strings.Contains(string(saved),secret)||strings.Contains(string(saved),"\"token\""){
		t.Fatalf("controller secret leaked in saved-host listing: %s",saved)
	}
}

func TestLocalServerRequiresLoopbackAndSession(t *testing.T) {
	app,err:=NewApplication(t.TempDir()+"/vault.bin")
	if err!=nil{t.Fatal(err)}
	local,err:=StartLocalServer(app)
	if err!=nil{t.Fatal(err)}
	t.Cleanup(func(){_ = local.Close(nil)})

	client:=&http.Client{Timeout:2*time.Second}
	root,err:=client.Get(local.URL())
	if err!=nil{t.Fatal(err)}
	defer root.Body.Close()
	if root.StatusCode!=http.StatusOK{t.Fatalf("root status=%d",root.StatusCode)}
	if root.Header.Get("Content-Security-Policy")=="" || root.Header.Get("X-Frame-Options")!="DENY" ||
		root.Header.Get("Cross-Origin-Resource-Policy")!="same-origin" ||
		root.Header.Get("X-Permitted-Cross-Domain-Policies")!="none" {
		t.Fatal("Villain UI is missing required browser security headers")
	}
	rootBody,err:=io.ReadAll(root.Body)
	if err!=nil{t.Fatal(err)}
	if !strings.Contains(string(rootBody), "STANDALONE VILLAIN CONTROLLER") ||
		!strings.Contains(string(rootBody), "/assets/controller-config.js") ||
		!strings.Contains(string(rootBody), `id="controllerConnectionMeta"`) ||
		!strings.Contains(string(rootBody), "Forget removes the saved credential") ||
		!strings.Contains(string(rootBody), `id="deviceActionGuide"`) ||
		!strings.Contains(string(rootBody), "is a recovery action shown only when local trust data cannot be read") {
		t.Fatal("local server did not serve the expected standalone Villain UI")
	}
	var sessionCookie *http.Cookie
	for _,cookie:=range root.Cookies(){if cookie.Name==localSessionCookie{sessionCookie=cookie}}
	if sessionCookie==nil||!sessionCookie.HttpOnly||sessionCookie.SameSite!=http.SameSiteStrictMode{
		t.Fatal("local UI did not set an HttpOnly, SameSite=Strict session cookie")
	}

	for _,asset:=range []struct{name,contains string}{
		{"controller-config.js","FARTCLOCK_ROLE = 'controller'"},
		{"dashboard.js","/api/local/pair/confirm"},
		{"dashboard.js","data-controller-forget"},
		{"dashboard.js","requires every controller to pair and be approved again"},
		{"dashboard.js","Forget this host from this Villain installation"},
		{"dashboard.js","lastSuccessAt"},
		{"dashboard.js","function renderEventTriggerControls(settings)"},
		{"dashboard.js","eventTriggers.keyboard.enabled=s.keyboardEnabled"},
		{"dashboard.js","data-trigger-override"},
		{"dashboard.js","applicationTriggerExcludedApps"},
		{"dashboard.css","event-trigger-groups"},
		{"dashboard.css","trigger-override-row"},
		{"dashboard.css","controller-host-list"},
		{"dashboard.css","controller-host-actions"},
		{"dashboard.css",".device-action-guide"},
		{"icon.svg","<svg"},
	}{
		request,err:=http.NewRequest(http.MethodGet,local.URL()+"/assets/"+asset.name,nil)
		if err!=nil{t.Fatal(err)}
		request.AddCookie(sessionCookie)
		response,err:=client.Do(request)
		if err!=nil{t.Fatal(err)}
		body,readErr:=io.ReadAll(response.Body)
		_ = response.Body.Close()
		if readErr!=nil{t.Fatal(readErr)}
		if response.StatusCode!=http.StatusOK||!strings.Contains(string(body),asset.contains){
			t.Fatalf("Villain UI asset %s did not load correctly: status=%d",asset.name,response.StatusCode)
		}
	}

	for _,method:=range []string{http.MethodPost,http.MethodDelete}{
		request,err:=http.NewRequest(method,local.URL()+"/assets/dashboard.js",nil)
		if err!=nil{t.Fatal(err)}
		request.AddCookie(sessionCookie)
		response,err:=client.Do(request)
		if err!=nil{t.Fatal(err)}
		_ = response.Body.Close()
		if response.StatusCode!=http.StatusMethodNotAllowed{
			t.Fatalf("static asset %s returned %d, want 405",method,response.StatusCode)
		}
		if response.Header.Get("Allow")!="GET, HEAD"{
			t.Fatalf("static asset %s advertised Allow=%q, want GET, HEAD",method,response.Header.Get("Allow"))
		}
	}

	request,err:=http.NewRequest(http.MethodGet,local.URL()+"/api/local/status",nil)
	if err!=nil{t.Fatal(err)}
	request.AddCookie(sessionCookie)
	response,err:=client.Do(request)
	if err!=nil{t.Fatal(err)}
	defer response.Body.Close()
	if response.StatusCode!=http.StatusOK{t.Fatalf("local status returned %d",response.StatusCode)}

	badOrigin,err:=http.NewRequest(http.MethodPost,local.URL()+"/api/local/disconnect",strings.NewReader("{}"))
	if err!=nil{t.Fatal(err)}
	badOrigin.AddCookie(sessionCookie)
	badOrigin.Header.Set("Content-Type","application/json")
	badOrigin.Header.Set("Origin","http://attacker.invalid")
	blocked,err:=client.Do(badOrigin)
	if err!=nil{t.Fatal(err)}
	defer blocked.Body.Close()
	if blocked.StatusCode!=http.StatusForbidden{t.Fatalf("cross-origin POST status=%d, want 403",blocked.StatusCode)}

	cancelRequest,err:=http.NewRequest(http.MethodPost,local.URL()+"/api/local/pair/cancel",strings.NewReader("{}"))
	if err!=nil{t.Fatal(err)}
	cancelRequest.AddCookie(sessionCookie)
	cancelRequest.Header.Set("Content-Type","application/json")
	cancelRequest.Header.Set("Origin",local.URL())
	cancelled,err:=client.Do(cancelRequest)
	if err!=nil{t.Fatal(err)}
	defer cancelled.Body.Close()
	if cancelled.StatusCode!=http.StatusOK{t.Fatalf("local pairing cancel returned %d, want 200",cancelled.StatusCode)}
}

func TestLocalServerRejectsHostHeaderAndRemotePeer(t *testing.T) {
	app,err:=NewApplication(t.TempDir()+"/vault.bin")
	if err!=nil{t.Fatal(err)}
	local,err:=StartLocalServer(app)
	if err!=nil{t.Fatal(err)}
	t.Cleanup(func(){_ = local.Close(nil)})

	port:=local.listener.Addr().(*net.TCPAddr).Port
	remote:=httptest.NewRequest(http.MethodGet,"http://attacker.invalid:"+strconv.Itoa(port)+"/",nil)
	remote.Host="attacker.invalid:"+strconv.Itoa(port)
	remote.RemoteAddr="127.0.0.1:5555"
	remoteRecorder:=httptest.NewRecorder()
	local.ServeHTTP(remoteRecorder,remote)
	if remoteRecorder.Code!=http.StatusForbidden{t.Fatalf("unexpected Host status=%d",remoteRecorder.Code)}

	nonLoopback:=httptest.NewRequest(http.MethodGet,local.URL()+"/",nil)
	nonLoopback.RemoteAddr="192.168.1.99:5555"
	peerRecorder:=httptest.NewRecorder()
	local.ServeHTTP(peerRecorder,nonLoopback)
	if peerRecorder.Code!=http.StatusForbidden{t.Fatalf("non-loopback peer status=%d",peerRecorder.Code)}
}


func TestDiscoveryFailureDoesNotBlockLocalStatusInterface(t *testing.T) {
	scanStarted := make(chan struct{})
	releaseScan := make(chan struct{})
	app := &Application{
		vaultPath: t.TempDir() + "/vault.bin",
		vault: NewVault(),
		discovered: map[string]discovery.Advertisement{},
		discoverHosts: func(timeout time.Duration) ([]discovery.Advertisement, error) {
			if timeout <= 0 || timeout > 10*time.Second {
				t.Errorf("discovery received unbounded timeout: %s", timeout)
			}
			close(scanStarted)
			<-releaseScan
			return nil, io.ErrUnexpectedEOF
		},
	}
	local, err := StartLocalServer(app)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		select {
		case <-releaseScan:
		default:
			close(releaseScan)
		}
		_ = local.Close(nil)
	}()

	client := &http.Client{Timeout: 2 * time.Second}
	root, err := client.Get(local.URL())
	if err != nil {
		t.Fatal(err)
	}
	_ = root.Body.Close()
	if root.StatusCode != http.StatusOK {
		t.Fatalf("local UI returned %d", root.StatusCode)
	}
	var sessionCookie *http.Cookie
	for _, cookie := range root.Cookies() {
		if cookie.Name == localSessionCookie {
			sessionCookie = cookie
		}
	}
	if sessionCookie == nil {
		t.Fatal("local UI did not issue a session cookie")
	}

	scanDone := make(chan *http.Response, 1)
	scanErrors := make(chan error, 1)
	go func() {
		request, requestErr := http.NewRequest(http.MethodPost, local.URL()+"/api/local/scan", strings.NewReader("{}"))
		if requestErr != nil {
			scanErrors <- requestErr
			return
		}
		request.AddCookie(sessionCookie)
		request.Header.Set("Origin", local.URL())
		request.Header.Set("Content-Type", "application/json")
		response, requestErr := client.Do(request)
		if requestErr != nil {
			scanErrors <- requestErr
			return
		}
		scanDone <- response
	}()

	select {
	case <-scanStarted:
	case <-time.After(time.Second):
		t.Fatal("discovery scan did not start")
	}

	statusRequest, err := http.NewRequest(http.MethodGet, local.URL()+"/api/local/status", nil)
	if err != nil {
		t.Fatal(err)
	}
	statusRequest.AddCookie(sessionCookie)
	statusResponse, err := client.Do(statusRequest)
	if err != nil {
		t.Fatalf("local status stopped responding while discovery was stalled: %v", err)
	}
	_ = statusResponse.Body.Close()
	if statusResponse.StatusCode != http.StatusOK {
		t.Fatalf("local status while discovery was stalled returned %d", statusResponse.StatusCode)
	}

	close(releaseScan)
	select {
	case requestErr := <-scanErrors:
		t.Fatal(requestErr)
	case response := <-scanDone:
		defer response.Body.Close()
		if response.StatusCode != http.StatusOK {
			t.Fatalf("failed scan returned HTTP %d", response.StatusCode)
		}
		var payload map[string]any
		if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		failure, _ := payload["error"].(string)
		if !strings.Contains(failure, io.ErrUnexpectedEOF.Error()) {
			t.Fatalf("scan failure was not reported to the UI: %q", failure)
		}
	case <-time.After(time.Second):
		t.Fatal("failed discovery request did not finish after the simulated network error")
	}
}


func TestLocalServerForgetHostEndpointRequiresAndUsesLocalSession(t *testing.T) {
	const id="0123456789abcdef01234567"
	app,err:=NewApplication(t.TempDir()+"/vault.bin")
	if err!=nil{t.Fatal(err)}
	host:=SavedHost{ID:id,Name:"Office PC",Address:"192.168.1.20",HTTPSPort:config.DefaultHTTPSPort,TLSName:discovery.HostnameForID(id),Fingerprint:strings.Repeat("a",64),Token:strings.Repeat("b",64)}
	if err:=app.vault.Upsert(host);err!=nil{t.Fatal(err)}
	app.persistVault=func(_ string,_ *Vault)error{return nil}
	local,err:=StartLocalServer(app)
	if err!=nil{t.Fatal(err)}
	t.Cleanup(func(){_ = local.Close(nil)})

	client:=&http.Client{Timeout:2*time.Second}
	root,err:=client.Get(local.URL())
	if err!=nil{t.Fatal(err)}
	_ = root.Body.Close()
	var sessionCookie *http.Cookie
	for _,cookie:=range root.Cookies(){if cookie.Name==localSessionCookie{sessionCookie=cookie}}
	if sessionCookie==nil{t.Fatal("local interface did not issue a session cookie")}

	withoutSession,err:=http.NewRequest(http.MethodPost,local.URL()+"/api/local/forget",strings.NewReader(`{"id":"`+id+`"}`))
	if err!=nil{t.Fatal(err)}
	withoutSession.Header.Set("Origin",local.URL())
	withoutSession.Header.Set("Content-Type","application/json")
	blocked,err:=client.Do(withoutSession)
	if err!=nil{t.Fatal(err)}
	_ = blocked.Body.Close()
	if blocked.StatusCode!=http.StatusForbidden{t.Fatalf("forget without session returned %d, want 403",blocked.StatusCode)}
	if _,ok:=app.vault.Find(id);!ok{t.Fatal("unauthenticated forget removed a saved host")}

	request,err:=http.NewRequest(http.MethodPost,local.URL()+"/api/local/forget",strings.NewReader(`{"id":"`+id+`"}`))
	if err!=nil{t.Fatal(err)}
	request.AddCookie(sessionCookie)
	request.Header.Set("Origin",local.URL())
	request.Header.Set("Content-Type","application/json")
	response,err:=client.Do(request)
	if err!=nil{t.Fatal(err)}
	defer response.Body.Close()
	if response.StatusCode!=http.StatusOK{body,_:=io.ReadAll(response.Body);t.Fatalf("forget endpoint returned %d: %s",response.StatusCode,body)}
	if _,ok:=app.vault.Find(id);ok{t.Fatal("authenticated forget left the saved host credential in the local vault")}
}

func TestReadBoundedControllerResponseRejectsOversizedHostResponse(t *testing.T) {
	valid,err:=readBoundedControllerResponse(strings.NewReader("small response"))
	if err!=nil||string(valid)!="small response"{t.Fatalf("valid response=%q error=%v",valid,err)}
	exactLimit:=strings.Repeat("x",int(maxControllerResponse))
	atLimit,err:=readBoundedControllerResponse(strings.NewReader(exactLimit))
	if err!=nil||len(atLimit)!=int(maxControllerResponse){t.Fatalf("exact-limit response length=%d error=%v",len(atLimit),err)}
	oversized:=strings.Repeat("x",int(maxControllerResponse)+1)
	if _,err:=readBoundedControllerResponse(bytes.NewBufferString(oversized));err==nil {
		t.Fatal("controller accepted a host response larger than its configured safety limit")
	}
}
