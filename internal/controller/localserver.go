package controller

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/blobbyofficial/fartclock/internal/apicapability"
	winplatform "github.com/blobbyofficial/fartclock/internal/platform/windows"
)

//go:embed ui/* ui/assets/*
var controllerUI embed.FS

const (
	localSessionCookie = "fartclock_villain_local"
	maxLocalBodyBytes = 11 << 20
	controllerHeartbeatBaseInterval = 10 * time.Second
	controllerHeartbeatBackoffStep = 5 * time.Second
	controllerHeartbeatMaxInterval = 25 * time.Second
)

type LocalServer struct {
	app *Application
	listener net.Listener
	server *http.Server
	origin string
	url string
	sessionToken string
	heartbeatCancel context.CancelFunc
	heartbeatWake chan struct{}
	villainStartupEnabled func() (bool, error)
	setVillainStartupEnabled func(bool) error
	villainVersion string
}

func StartLocalServer(app *Application) (*LocalServer,error) {
	if app==nil{return nil,errors.New("controller application is required")}
	listener,err:=net.Listen("tcp4","127.0.0.1:0")
	if err!=nil{return nil,fmt.Errorf("start Villain local interface: %w",err)}
	port:=listener.Addr().(*net.TCPAddr).Port
	origin:="http://127.0.0.1:"+strconv.Itoa(port)
	tokenBytes:=make([]byte,32)
	if _,err:=rand.Read(tokenBytes);err!=nil{_ = listener.Close();return nil,err}
	token:=base64.RawURLEncoding.EncodeToString(tokenBytes)
	for i:=range tokenBytes{tokenBytes[i]=0}
	local:=&LocalServer{
		app:app,listener:listener,origin:origin,url:origin,sessionToken:token,
		villainStartupEnabled: winplatform.VillainStartupEnabled,
		setVillainStartupEnabled: winplatform.SetVillainStartupEnabled,
		villainVersion: "0.0.0-dev",
	}
	heartbeatCtx, heartbeatCancel := context.WithCancel(context.Background())
	local.heartbeatCancel = heartbeatCancel
	local.heartbeatWake = make(chan struct{}, 1)
	local.server=&http.Server{
		Handler:local,
		ReadHeaderTimeout:4*time.Second,
		ReadTimeout:20*time.Second,
		WriteTimeout:30*time.Second,
		IdleTimeout:60*time.Second,
		MaxHeaderBytes:1<<20,
	}
	go func(){
		if err:=local.server.Serve(listener);err!=nil&&!errors.Is(err,http.ErrServerClosed){
			// The owning desktop process observes shutdown through its context.
		}
	}()
	go local.heartbeatLoop(heartbeatCtx)
	return local,nil
}

// SetVersion records the version of the standalone Villain executable.
func (s *LocalServer) SetVersion(version string) {
	if s == nil {
		return
	}
	version = strings.TrimSpace(version)
	if version == "" {
		version = "0.0.0-dev"
	}
	s.villainVersion = version
}

func (s *LocalServer) URL()string{return s.url}

func (s *LocalServer) Close(ctx context.Context)error{
	if ctx==nil{ctx=context.Background()}
	if s.heartbeatCancel != nil {
		s.heartbeatCancel()
	}
	return s.server.Shutdown(ctx)
}

// wakeHeartbeat coalesces immediate checks after selecting or pairing a host.
func (s *LocalServer) wakeHeartbeat() {
	if s.heartbeatWake == nil {
		return
	}
	select {
	case s.heartbeatWake <- struct{}{}:
	default:
	}
}

// controllerHeartbeatRetryDelay keeps healthy checks at 10 seconds and
// gradually backs off failed checks without allowing the gap to exceed the
// host's 30-second live-session expiry window.
func controllerHeartbeatRetryDelay(failures int) time.Duration {
	if failures < 0 {
		failures = 0
	}
	delay := controllerHeartbeatBaseInterval + time.Duration(failures)*controllerHeartbeatBackoffStep
	if delay > controllerHeartbeatMaxInterval {
		return controllerHeartbeatMaxInterval
	}
	return delay
}

func (s *LocalServer) heartbeatLoop(ctx context.Context) {
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.heartbeatWake:
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
		case <-timer.C:
		}
		if ctx.Err() != nil {
			return
		}
		if s.app.Status()["paired"] == true {
			_ = s.app.Heartbeat(ctx)
		}
		status := s.app.Status()
		failures := 0
		if connection, ok := status["connection"].(map[string]any); ok {
			if value, ok := connection["heartbeatFailures"].(int); ok {
				failures = value
			}
		}
		timer.Reset(controllerHeartbeatRetryDelay(failures))
	}
}
func (s *LocalServer) ServeHTTP(w http.ResponseWriter,r *http.Request){
	s.securityHeaders(w)
	if !s.isLoopbackRequest(r)||!s.validHost(r){
		http.Error(w,"local Villain interface only",http.StatusForbidden)
		return
	}
	if r.Method!=http.MethodGet&&r.Method!=http.MethodHead&&r.Method!=http.MethodPost&&r.Method!=http.MethodDelete{
		w.Header().Set("Allow","GET, HEAD, POST, DELETE")
		http.Error(w,"method not allowed",http.StatusMethodNotAllowed)
		return
	}
	if r.URL.Path=="/"{
		if r.Method!=http.MethodGet&&r.Method!=http.MethodHead{http.Error(w,"method not allowed",http.StatusMethodNotAllowed);return}
		s.serveIndex(w,r)
		return
	}
	if strings.HasPrefix(r.URL.Path,"/assets/"){
		if !s.validSession(r){http.Error(w,"local app session required",http.StatusForbidden);return}
		if r.Method!=http.MethodGet&&r.Method!=http.MethodHead{
			w.Header().Set("Allow","GET, HEAD")
			http.Error(w,"method not allowed",http.StatusMethodNotAllowed)
			return
		}
		s.serveAsset(w,r)
		return
	}
	if !strings.HasPrefix(r.URL.Path,"/api/")||!s.validSession(r){
		writeLocalError(w,http.StatusForbidden,"a valid local Villain session is required")
		return
	}
	if r.Method!=http.MethodGet&&r.Header.Get("Origin")!=s.origin{
		writeLocalError(w,http.StatusForbidden,"the local request origin is invalid")
		return
	}
	if r.Header.Get("Origin")!=""&&r.Header.Get("Origin")!=s.origin{
		writeLocalError(w,http.StatusForbidden,"cross-origin local requests are not permitted")
		return
	}
	r.Body=http.MaxBytesReader(w,r.Body,maxLocalBodyBytes)
	s.routeAPI(w,r)
}

func (s *LocalServer) securityHeaders(w http.ResponseWriter){
	w.Header().Set("X-Content-Type-Options","nosniff")
	w.Header().Set("Referrer-Policy","no-referrer")
	w.Header().Set("X-Frame-Options","DENY")
	w.Header().Set("Permissions-Policy","camera=(), microphone=(), geolocation=()")
	w.Header().Set("Cross-Origin-Resource-Policy","same-origin")
	w.Header().Set("X-Permitted-Cross-Domain-Policies","none")
	w.Header().Set("Origin-Agent-Cluster","?1")
	w.Header().Set("Content-Security-Policy","default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; font-src 'self'; connect-src 'self'; base-uri 'none'; object-src 'none'; form-action 'self'; frame-ancestors 'none'")
	w.Header().Set("Cache-Control","no-store")
}

func (s *LocalServer) isLoopbackRequest(r *http.Request)bool{
	host,_,err:=net.SplitHostPort(r.RemoteAddr)
	if err!=nil{return false}
	ip:=net.ParseIP(host)
	return ip!=nil&&ip.IsLoopback()
}

func (s *LocalServer) validHost(r *http.Request)bool{
	host,port,err:=net.SplitHostPort(r.Host)
	if err!=nil{return false}
	if port!=strconv.Itoa(s.listener.Addr().(*net.TCPAddr).Port){return false}
	return strings.EqualFold(host,"127.0.0.1")||strings.EqualFold(host,"localhost")
}

func (s *LocalServer) validSession(r *http.Request)bool{
	cookie,err:=r.Cookie(localSessionCookie)
	if err!=nil||len(cookie.Value)!=len(s.sessionToken){return false}
	return subtle.ConstantTimeCompare([]byte(cookie.Value),[]byte(s.sessionToken))==1
}

func (s *LocalServer) serveIndex(w http.ResponseWriter,r *http.Request){
	data,err:=fs.ReadFile(controllerUI,"ui/index.html")
	if err!=nil{http.Error(w,"Villain interface assets are missing",http.StatusInternalServerError);return}
	http.SetCookie(w,&http.Cookie{
		Name:localSessionCookie,Value:s.sessionToken,Path:"/",HttpOnly:true,
		SameSite:http.SameSiteStrictMode,MaxAge:24*60*60,
	})
	w.Header().Set("Content-Type","text/html; charset=utf-8")
	if r.Method==http.MethodHead{return}
	_,_=w.Write(data)
}

func (s *LocalServer) serveAsset(w http.ResponseWriter,r *http.Request){
	name:=strings.TrimPrefix(r.URL.Path,"/assets/")
	if name==""||strings.Contains(name,"..")||strings.ContainsAny(name,"\\"){
		http.NotFound(w,r);return
	}
	file:="ui/assets/"+path.Clean(name)
	if name=="dashboard.js"{file="ui/dashboard.js"}
	if name=="dashboard.css"{file="ui/dashboard.css"}
	if name=="controller-config.js"{file="ui/assets/controller-config.js"}
	data,err:=fs.ReadFile(controllerUI,file)
	if err!=nil{http.NotFound(w,r);return}
	contentType:=mime.TypeByExtension(path.Ext(name))
	if contentType==""{contentType="application/octet-stream"}
	if strings.HasSuffix(name,".js"){contentType="text/javascript; charset=utf-8"}
	if strings.HasSuffix(name,".css"){contentType="text/css; charset=utf-8"}
	w.Header().Set("Content-Type",contentType)
	if r.Method==http.MethodHead{return}
	_,_=w.Write(data)
}

func (s *LocalServer) routeAPI(w http.ResponseWriter,r *http.Request){
	localPolicy, isLocalRoute := apicapability.Match(apicapability.SurfaceVillain, r.URL.Path)
	if isLocalRoute {
		if localPolicy.Access != apicapability.AccessControllerLocal {
			writeLocalError(w, http.StatusForbidden, "local API route has no Villain session capability")
			return
		}
		if !apicapability.AllowsMethod(localPolicy, r.Method) {
			localMethodNotAllowed(w)
			return
		}
	} else if !isProxyRoute(r.Method, r.URL.EscapedPath()) {
		// A newly added local handler must be listed in the capability table.
		// Otherwise it is rejected before any application method can run.
		writeLocalError(w, http.StatusNotFound, "local controller route not found")
		return
	}
	switch r.URL.Path{
	case "/api/local/status":
		if r.Method!=http.MethodGet{localMethodNotAllowed(w);return}
		status := s.app.Status()
		status["villainVersion"] = s.villainVersion
		writeLocalJSON(w,http.StatusOK,status)
		return
	case "/api/local/startup":
		switch r.Method {
		case http.MethodGet:
			if s.villainStartupEnabled == nil {
				writeLocalError(w, http.StatusInternalServerError, "Villain startup preference is unavailable")
				return
			}
			enabled, err := s.villainStartupEnabled()
			if err != nil {
				writeLocalError(w, http.StatusInternalServerError, "could not read Villain startup preference")
				return
			}
			writeLocalJSON(w, http.StatusOK, map[string]bool{"enabled": enabled})
			return
		case http.MethodPost:
			var request struct {
				Enabled *bool `json:"enabled"`
			}
			if err := decodeLocalJSON(w, r, &request, 4<<10); err != nil || request.Enabled == nil {
				writeLocalError(w, http.StatusBadRequest, "startup preference requires an enabled boolean")
				return
			}
			if s.setVillainStartupEnabled == nil {
				writeLocalError(w, http.StatusInternalServerError, "Villain startup preference is unavailable")
				return
			}
			if err := s.setVillainStartupEnabled(*request.Enabled); err != nil {
				writeLocalError(w, http.StatusInternalServerError, "could not save Villain startup preference")
				return
			}
			writeLocalJSON(w, http.StatusOK, map[string]bool{"enabled": *request.Enabled})
			return
		default:
			localMethodNotAllowed(w)
			return
		}
	case "/api/local/heartbeat":
		if r.Method!=http.MethodPost{localMethodNotAllowed(w);return}
		if err:=s.app.Heartbeat(r.Context());err!=nil {
			writeLocalError(w,http.StatusBadGateway,err.Error())
			return
		}
		writeLocalJSON(w,http.StatusOK,s.app.Status()["connection"])
		return
	case "/api/local/scan":
		if r.Method!=http.MethodPost{localMethodNotAllowed(w);return}
		hosts,err:=s.app.Scan(1600*time.Millisecond)
		response:=map[string]any{"hosts":hosts,"savedHosts":s.app.SavedHosts()}
		if err!=nil{response["error"]=err.Error()}
		writeLocalJSON(w,http.StatusOK,response)
		return
	case "/api/local/select":
		if r.Method!=http.MethodPost{localMethodNotAllowed(w);return}
		var request struct{ID string `json:"id"`}
		if err:=decodeLocalJSON(w,r,&request,4<<10);err!=nil{writeLocalError(w,http.StatusBadRequest,"invalid host selection");return}
		if err:=s.app.SelectHost(request.ID);err!=nil{writeLocalError(w,http.StatusBadRequest,err.Error());return}
		status:=s.app.Status()
		if status["paired"] == true {
			s.wakeHeartbeat()
		}
		status["paired"]=status["paired"]==true
		writeLocalJSON(w,http.StatusOK,status)
		return
	case "/api/local/pair/start":
		if r.Method!=http.MethodPost{localMethodNotAllowed(w);return}
		var request struct{DeviceName string `json:"deviceName"`}
		if err:=decodeLocalJSON(w,r,&request,4<<10);err!=nil{writeLocalError(w,http.StatusBadRequest,"invalid pairing request");return}
		session,err:=s.app.StartPairing(r.Context(),request.DeviceName)
		if err!=nil{writeLocalError(w,http.StatusBadRequest,err.Error());return}
		writeLocalJSON(w,http.StatusAccepted,session)
		return
	case "/api/local/pair/confirm":
		if r.Method!=http.MethodPost{localMethodNotAllowed(w);return}
		var request struct{VerificationCode string `json:"verificationCode"`}
		if err:=decodeLocalJSON(w,r,&request,4<<10);err!=nil{writeLocalError(w,http.StatusBadRequest,"invalid verification code");return}
		if err:=s.app.ConfirmPairingCode(request.VerificationCode);err!=nil{writeLocalError(w,http.StatusForbidden,err.Error());return}
		writeLocalJSON(w,http.StatusOK,map[string]bool{"ok":true})
		return
	case "/api/local/pair/check":
		if r.Method!=http.MethodPost{localMethodNotAllowed(w);return}
		approved,err:=s.app.PollPairing(r.Context())
		if err!=nil{writeLocalError(w,http.StatusForbidden,err.Error());return}
		if approved {
			s.wakeHeartbeat()
		}
		writeLocalJSON(w,http.StatusOK,map[string]bool{"approved":approved})
		return
	case "/api/local/pair/cancel":
		if r.Method!=http.MethodPost{localMethodNotAllowed(w);return}
		hostNotified := s.app.CancelPairing(r.Context())
		writeLocalJSON(w,http.StatusOK,map[string]bool{"ok":true,"hostNotified":hostNotified})
		return
	case "/api/local/disconnect":
		if r.Method!=http.MethodPost{localMethodNotAllowed(w);return}
		s.app.Disconnect()
		writeLocalJSON(w,http.StatusOK,map[string]bool{"ok":true})
		return
	case "/api/local/forget":
		if r.Method!=http.MethodPost{localMethodNotAllowed(w);return}
		var request struct{ID string `json:"id"`}
		if err:=decodeLocalJSON(w,r,&request,4<<10);err!=nil{writeLocalError(w,http.StatusBadRequest,"invalid saved-host request");return}
		if err:=s.app.ForgetHost(request.ID);err!=nil{writeLocalError(w,http.StatusConflict,err.Error());return}
		writeLocalJSON(w,http.StatusOK,map[string]bool{"ok":true})
		return
	case "/api/connect":
		if r.Method!=http.MethodGet{localMethodNotAllowed(w);return}
		status:=s.app.Status()
		selected,ok:=status["selectedHost"].(map[string]any)
		if !ok{writeLocalError(w,http.StatusConflict,"no host is selected");return}
		writeLocalJSON(w,http.StatusOK,map[string]string{"url":s.url,"hostname":fmt.Sprint(selected["name"])})
		return
	case "/api/logout":
		if r.Method!=http.MethodPost{localMethodNotAllowed(w);return}
		if err:=s.app.Logout(r.Context());err!=nil{writeLocalError(w,http.StatusBadGateway,err.Error());return}
		writeLocalJSON(w,http.StatusOK,map[string]bool{"ok":true})
		return
	}
	if isProxyRoute(r.Method,r.URL.EscapedPath()){
		response,err:=s.app.Request(r.Context(),r.Method,r.URL.EscapedPath(),r.Header.Get("Content-Type"),r.Body)
		if err!=nil{writeLocalError(w,http.StatusBadGateway,err.Error());return}
		defer response.Body.Close()
		body,err:=readBoundedControllerResponse(response.Body)
		if err!=nil{writeLocalError(w,http.StatusBadGateway,err.Error());return}
		w.Header().Set("Content-Type",response.Header.Get("Content-Type"))
		if disposition:=response.Header.Get("Content-Disposition");disposition!=""{w.Header().Set("Content-Disposition",disposition)}
		w.WriteHeader(response.StatusCode)
		_,_=w.Write(body)
		return
	}
	writeLocalError(w,http.StatusNotFound,"local controller route not found")
}

func isProxyRoute(method,route string)bool{return allowedControllerRoute(method,route)}

func readBoundedControllerResponse(body io.Reader) ([]byte,error) {
	data,err:=io.ReadAll(io.LimitReader(body,maxControllerResponse+1))
	if err!=nil{return nil,fmt.Errorf("read response from host: %w",err)}
	if int64(len(data))>maxControllerResponse {
		return nil,fmt.Errorf("host response exceeded the %d-byte controller safety limit",maxControllerResponse)
	}
	return data,nil
}

func decodeLocalJSON(w http.ResponseWriter,r *http.Request,target any,limit int64)error{
	defer r.Body.Close()
	decoder:=json.NewDecoder(io.LimitReader(r.Body,limit+1))
	decoder.DisallowUnknownFields()
	if err:=decoder.Decode(target);err!=nil{return err}
	var extra any
	if err:=decoder.Decode(&extra);err!=io.EOF{return errors.New("unexpected trailing JSON data")}
	return nil
}

func localMethodNotAllowed(w http.ResponseWriter){w.Header().Set("Allow","GET, POST, DELETE");writeLocalError(w,http.StatusMethodNotAllowed,"method not allowed")}

func writeLocalJSON(w http.ResponseWriter,status int,value any){
	w.Header().Set("Content-Type","application/json; charset=utf-8")
	w.Header().Set("Cache-Control","no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeLocalError(w http.ResponseWriter,status int,message string){
	writeLocalJSON(w,status,map[string]string{"error":message})
}
