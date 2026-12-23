package controller

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/blobbyofficial/fartclock/internal/apicapability"
	"github.com/blobbyofficial/fartclock/internal/config"
	"github.com/blobbyofficial/fartclock/internal/discovery"
	"github.com/blobbyofficial/fartclock/internal/pairingcode"
)

const (
	controllerCookieName = "fartclock_controller"
	maxControllerResponse = 12 << 20
)

type PairingSession struct {
	RequestID string `json:"requestId"`
	VerificationCode string `json:"verificationCode"`
	ExpiresInMS int64 `json:"expiresInMs"`
	Fingerprint string `json:"fingerprint"`
}

type HostClient struct {
	mu sync.RWMutex
	advertisement discovery.Advertisement
	fingerprint string
	token string
	httpClient *http.Client
}

// NewHostClient accepts only a complete TLS-capable discovery record. A saved
// fingerprint, when supplied, must still agree with discovery and the actual
// certificate presented on every connection.
func NewHostClient(ad discovery.Advertisement, savedFingerprint, token string) (*HostClient, error) {
	if ad.HTTPSPort < 1024 || ad.HTTPSPort > 65535 ||
		ad.TLSName != discovery.HostnameForID(ad.ID) ||
		ad.Host == "" || net.ParseIP(ad.Host) == nil ||
		len(ad.TLSFingerprint) != 64 {
		return nil, errors.New("selected host does not advertise a valid secure controller endpoint")
	}
	if _, err := hex.DecodeString(ad.TLSFingerprint); err != nil {
		return nil, errors.New("selected host advertises an invalid certificate fingerprint")
	}
	fingerprint := strings.ToUpper(ad.TLSFingerprint)
	if savedFingerprint != "" && !strings.EqualFold(savedFingerprint, fingerprint) {
		return nil, errors.New("the host certificate has changed since it was paired; reconnecting is blocked")
	}
	if token != "" && (len(token) < 32 || len(token) > 128) {
		return nil, errors.New("saved controller credential has an invalid length")
	}

	hostPort := net.JoinHostPort(ad.TLSName, strconv.Itoa(ad.HTTPSPort))
	tlsConfig := &tls.Config{
		MinVersion: tls.VersionTLS12,
		ServerName: ad.TLSName,
		InsecureSkipVerify: true, // The complete pin/identity checks are in VerifyConnection.
		VerifyConnection: func(state tls.ConnectionState) error {
			return validatePeerCertificate(state, ad.TLSName, fingerprint)
		},
	}
	transport := &http.Transport{
		Proxy: nil,
		TLSClientConfig: tlsConfig,
		ForceAttemptHTTP2: false,
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{Timeout: 4 * time.Second, KeepAlive: 30 * time.Second}).DialContext(
				ctx, network, net.JoinHostPort(ad.Host, strconv.Itoa(ad.HTTPSPort)),
			)
		},
	}
	client := &http.Client{
		Transport: transport,
		Timeout: 20 * time.Second,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	_ = hostPort // Used as the explicit Host/Origin below, never resolved by DNS.
	return &HostClient{advertisement: ad, fingerprint: fingerprint, token: token, httpClient: client}, nil
}

func validatePeerCertificate(state tls.ConnectionState, hostname, fingerprint string) error {
	if len(state.PeerCertificates) != 1 {
		return errors.New("host presented an unexpected TLS certificate chain")
	}
	cert := state.PeerCertificates[0]
	if err := cert.VerifyHostname(hostname); err != nil {
		return fmt.Errorf("host certificate identity mismatch: %w", err)
	}
	now := time.Now()
	if now.Before(cert.NotBefore) || !now.Before(cert.NotAfter) {
		return errors.New("host TLS certificate is outside its validity period")
	}
	if cert.IsCA || !cert.BasicConstraintsValid ||
		cert.KeyUsage&x509.KeyUsageDigitalSignature == 0 {
		return errors.New("host TLS certificate has invalid server identity constraints")
	}
	serverAuth := false
	for _, usage := range cert.ExtKeyUsage {
		if usage == x509.ExtKeyUsageServerAuth || usage == x509.ExtKeyUsageAny {
			serverAuth = true
		}
	}
	if !serverAuth {
		return errors.New("host TLS certificate is not valid for server authentication")
	}
	if cert.Subject.CommonName != hostname || !bytes.Equal(cert.RawSubject, cert.RawIssuer) {
		return errors.New("host TLS certificate is not self-issued for the advertised identity")
	}
	if err := cert.CheckSignature(cert.SignatureAlgorithm, cert.RawTBSCertificate, cert.Signature); err != nil {
		return fmt.Errorf("host TLS certificate self-signature failed: %w", err)
	}
	key, ok := cert.PublicKey.(*ecdsa.PublicKey)
	if !ok || key.Curve != elliptic.P256() {
		return errors.New("host TLS certificate must use an ECDSA P-256 key")
	}
	sum := sha256.Sum256(cert.Raw)
	actual := strings.ToUpper(hex.EncodeToString(sum[:]))
	if !strings.EqualFold(actual, fingerprint) {
		return errors.New("host TLS certificate fingerprint does not match the discovery or saved pin")
	}
	return nil
}

func (c *HostClient) Host() discovery.Advertisement { return c.advertisement }

func (c *HostClient) Close() {
	c.mu.Lock()
	c.token = ""
	c.mu.Unlock()
	if transport, ok := c.httpClient.Transport.(*http.Transport); ok {
		transport.CloseIdleConnections()
	}
}

func (c *HostClient) Fingerprint() string { return c.fingerprint }

func (c *HostClient) SetToken(token string) error {
	if len(token) < 32 || len(token) > 128 {
		return errors.New("controller credential has an invalid length")
	}
	c.mu.Lock()
	c.token = token
	c.mu.Unlock()
	return nil
}

func (c *HostClient) StartPairing(ctx context.Context, deviceName string) (PairingSession, error) {
	c.mu.RLock()
	alreadyPaired := c.token != ""
	c.mu.RUnlock()
	if alreadyPaired {
		return PairingSession{}, errors.New("this host is already paired")
	}
	if strings.TrimSpace(deviceName) == "" {
		deviceName = "FartClock Villain"
	}
	if len([]rune(deviceName)) > 48 {
		return PairingSession{}, errors.New("device name must be 48 characters or fewer")
	}
	payload, _ := json.Marshal(map[string]string{"name": deviceName})
	response, body, err := c.request(ctx, http.MethodPost, "/api/pair/request", "application/json", bytes.NewReader(payload), false)
	if err != nil {
		return PairingSession{}, err
	}
	if response.StatusCode != http.StatusAccepted {
		return PairingSession{}, remoteError(response.StatusCode, body)
	}
	var data struct {
		RequestID string `json:"requestId"`
		ExpiresInMS int64 `json:"expiresInMs"`
	}
	if err := json.Unmarshal(body, &data); err != nil || data.RequestID == "" || data.ExpiresInMS < 1 || data.ExpiresInMS > 120000 {
		return PairingSession{}, errors.New("host returned an invalid pairing response")
	}
	if response.TLS == nil {
		return PairingSession{}, errors.New("host pairing response did not use TLS")
	}
	code, err := pairingcode.FromTLSState(response.TLS, data.RequestID)
	if err != nil {
		return PairingSession{}, err
	}
	if len(response.TLS.PeerCertificates) != 1 {
		return PairingSession{}, errors.New("host returned an invalid TLS certificate chain")
	}
	sum := sha256.Sum256(response.TLS.PeerCertificates[0].Raw)
	fingerprint := strings.ToUpper(hex.EncodeToString(sum[:]))
	if !strings.EqualFold(fingerprint, c.fingerprint) {
		return PairingSession{}, errors.New("host certificate changed during pairing")
	}
	return PairingSession{
		RequestID: data.RequestID, VerificationCode: code,
		ExpiresInMS: data.ExpiresInMS, Fingerprint: fingerprint,
	}, nil
}

// CompletePairing must only be called after the local UI has made the user
// explicitly confirm that its comparison code matches the host's code.
func (c *HostClient) CompletePairing(ctx context.Context, session PairingSession, userConfirmedMatch bool) (bool, string, error) {
	if !userConfirmedMatch {
		return false, "", errors.New("compare the verification codes and confirm that they match before continuing")
	}
	payload, _ := json.Marshal(map[string]string{"requestId": session.RequestID})
	response, body, err := c.request(ctx, http.MethodPost, "/api/pair/complete", "application/json", bytes.NewReader(payload), false)
	if err != nil {
		return false, "", err
	}
	if response.StatusCode == http.StatusAccepted {
		return false, "", nil
	}
	if response.StatusCode != http.StatusOK {
		return false, "", remoteError(response.StatusCode, body)
	}
	if response.TLS == nil || len(response.TLS.PeerCertificates) != 1 {
		return false, "", errors.New("pairing completion did not return a verified TLS session")
	}
	sum := sha256.Sum256(response.TLS.PeerCertificates[0].Raw)
	actual := strings.ToUpper(hex.EncodeToString(sum[:]))
	if !strings.EqualFold(actual, session.Fingerprint) || !strings.EqualFold(actual, c.fingerprint) {
		return false, "", errors.New("host certificate changed during pairing completion")
	}
	var token string
	for _, cookie := range response.Cookies() {
		if cookie.Name == controllerCookieName {
			token = cookie.Value
			break
		}
	}
	if err := c.SetToken(token); err != nil {
		return false, "", errors.New("host approved the request but did not issue a valid controller credential")
	}
	return true, token, nil
}

// Request exposes only the host's named controller APIs. Arbitrary URLs,
// host-management routes and proxy targets are never accepted.
func (c *HostClient) CancelPairing(ctx context.Context, requestID string) error {
	if requestID == "" {
		return errors.New("pairing request ID is required")
	}
	payload, _ := json.Marshal(map[string]string{"requestId": requestID})
	response, body, err := c.request(ctx, http.MethodPost, "/api/pair/cancel", "application/json", bytes.NewReader(payload), false)
	if err != nil {
		return err
	}
	if response.StatusCode != http.StatusOK {
		return remoteError(response.StatusCode, body)
	}
	return nil
}

func (c *HostClient) Request(ctx context.Context, method, route, contentType string, body io.Reader) (*http.Response, error) {
	if !allowedControllerRoute(method, route) {
		return nil, errors.New("controller API route is not permitted")
	}
	response, _, err := c.request(ctx, method, route, contentType, body, true)
	return response, err
}

func (c *HostClient) Logout(ctx context.Context) error {
	response, body, err := c.request(ctx, http.MethodPost, "/api/logout", "application/json", strings.NewReader(""), true)
	if err != nil {
		return err
	}
	if response.StatusCode != http.StatusOK {
		return remoteError(response.StatusCode, body)
	}
	c.mu.Lock()
	c.token = ""
	c.mu.Unlock()
	return nil
}

func (c *HostClient) request(ctx context.Context, method, route, contentType string, body io.Reader, authenticated bool) (*http.Response, []byte, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	target, err := url.ParseRequestURI(route)
	if err != nil || target.IsAbs() || target.Host != "" || target.Fragment != "" || !strings.HasPrefix(target.Path, "/api/") {
		return nil, nil, errors.New("invalid remote API route")
	}
	originHost := net.JoinHostPort(c.advertisement.TLSName, strconv.Itoa(c.advertisement.HTTPSPort))
	urlValue := "https://" + originHost + target.RequestURI()
	request, err := http.NewRequestWithContext(ctx, method, urlValue, body)
	if err != nil {
		return nil, nil, err
	}
	request.Host = originHost
	request.Header.Set("Origin", "https://"+originHost)
	request.Header.Set("Accept", "application/json")
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}
	if authenticated {
		c.mu.RLock()
		token := c.token
		c.mu.RUnlock()
		if token != "" {
			request.AddCookie(&http.Cookie{Name: controllerCookieName, Value: token, Path: "/"})
		}
	}
	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, nil, fmt.Errorf("could not connect securely to %s: %w", c.advertisement.Name, err)
	}
	defer response.Body.Close()
	limited := io.LimitReader(response.Body, maxControllerResponse+1)
	responseBody, readErr := io.ReadAll(limited)
	if readErr != nil {
		return response, nil, readErr
	}
	if len(responseBody) > maxControllerResponse {
		return response, nil, errors.New("host API response exceeded the size limit")
	}
	response.Body = io.NopCloser(bytes.NewReader(responseBody))
	return response, responseBody, nil
}

func allowedControllerRoute(method, route string) bool {
	u, err := url.ParseRequestURI(route)
	if err != nil || u.IsAbs() || u.Host != "" || u.RawQuery != "" || u.Fragment != "" || !strings.HasPrefix(u.Path, "/api/") {
		return false
	}

	policy, ok := apicapability.Match(apicapability.SurfaceVictim, u.Path)
	if !ok || policy.Access != apicapability.AccessRemoteController || !apicapability.AllowsMethod(policy, method) {
		return false
	}

	// Logout is intentionally exposed through HostClient.Logout, not the
	// generic dashboard proxy, so the local UI cannot accidentally turn it
	// into an arbitrary remote operation.
	if u.Path == "/api/logout" {
		return false
	}

	if strings.HasPrefix(u.Path, "/api/sounds/") {
		name, err := url.PathUnescape(strings.TrimPrefix(u.EscapedPath(), "/api/sounds/"))
		return err == nil && name != "" && name != "." && name != ".." &&
			!strings.ContainsAny(name, "/\\") && path.Base(name) == name && len(name) <= 128
	}
	return true
}

func remoteError(status int, body []byte) error {
	var data struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(body, &data) == nil && data.Error != "" {
		return fmt.Errorf("host rejected the request (%d): %s", status, data.Error)
	}
	return fmt.Errorf("host rejected the request (%d)", status)
}

func DiscoverHosts(timeout time.Duration) ([]discovery.Advertisement, error) {
	return discovery.Discover(timeout)
}

// Keep the shared HTTP port constant referenced here so changes to the
// advertisement's controller port never accidentally reuse the dashboard port.
var _ = config.DefaultHTTPPort
