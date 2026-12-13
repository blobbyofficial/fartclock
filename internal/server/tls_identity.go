package server

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	hostTLSCertificateFile = "host-tls-cert.pem"
	hostTLSPrivateKeyFile  = "host-tls-key.pem"
	hostTLSValidity        = 5 * 365 * 24 * time.Hour
	maxTLSIdentityFileSize = 64 << 10
)

// TLSIdentity is the persistent cryptographic identity used by the host's
// remote-control listener. The private key is never returned as text or
// exposed through an HTTP endpoint.
type TLSIdentity struct {
	Certificate tls.Certificate
	Hostname    string
	Fingerprint string
}

// LoadOrCreateTLSIdentity creates a per-installation self-signed ECDSA
// certificate on first use, then reuses that exact identity on every launch.
// A partial, malformed or mismatched identity is an error: silently generating
// a replacement would make existing controller pins ambiguous.
func LoadOrCreateTLSIdentity(dataDir, hostname string) (*TLSIdentity, error) {
	if !validTLSIdentityHostname(hostname) {
		return nil, errors.New("invalid FartClock TLS identity hostname")
	}
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return nil, fmt.Errorf("create host identity directory: %w", err)
	}
	certPath := filepath.Join(dataDir, hostTLSCertificateFile)
	keyPath := filepath.Join(dataDir, hostTLSPrivateKeyFile)

	certExists, certErr := regularFileExists(certPath)
	keyExists, keyErr := regularFileExists(keyPath)
	if certErr != nil || keyErr != nil {
		return nil, errors.Join(certErr, keyErr)
	}
	if certExists != keyExists {
		return nil, errors.New("host TLS identity is incomplete; certificate and private key must both exist")
	}
	if !certExists {
		if err := createTLSIdentityFiles(certPath, keyPath, hostname); err != nil {
			return nil, err
		}
	}

	certificate, err := tls.LoadX509KeyPair(certPath, keyPath)
	if err != nil {
		return nil, fmt.Errorf("load host TLS identity: %w", err)
	}
	leaf, err := x509.ParseCertificate(certificate.Certificate[0])
	if err != nil {
		return nil, fmt.Errorf("parse host TLS certificate: %w", err)
	}
	if err := validateHostTLSCertificate(leaf, hostname, time.Now()); err != nil {
		return nil, err
	}
	certificate.Leaf = leaf
	digest := sha256.Sum256(leaf.Raw)
	return &TLSIdentity{
		Certificate: certificate,
		Hostname: hostname,
		Fingerprint: strings.ToUpper(hex.EncodeToString(digest[:])),
	}, nil
}

func validTLSIdentityHostname(hostname string) bool {
	if len(hostname) < len("fartclock-a.local") || len(hostname) > len("fartclock-abcdefghijkl.local") ||
		!strings.HasPrefix(hostname, "fartclock-") || !strings.HasSuffix(hostname, ".local") {
		return false
	}
	label := strings.TrimSuffix(strings.TrimPrefix(hostname, "fartclock-"), ".local")
	if label == "" || len(label) > 12 {
		return false
	}
	for _, r := range label {
		if !((r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')) {
			return false
		}
	}
	return true
}

func regularFileExists(path string) (bool, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("inspect host TLS identity file: %w", err)
	}
	if !info.Mode().IsRegular() {
		return false, fmt.Errorf("host TLS identity path is not a regular file: %s", filepath.Base(path))
	}
	if info.Size() <= 0 || info.Size() > maxTLSIdentityFileSize {
		return false, fmt.Errorf("host TLS identity file has an invalid size: %s", filepath.Base(path))
	}
	return true, nil
}

func createTLSIdentityFiles(certPath, keyPath, hostname string) error {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return fmt.Errorf("generate host TLS key: %w", err)
	}
	serialLimit := new(big.Int).Lsh(big.NewInt(1), 128)
	serial, err := rand.Int(rand.Reader, serialLimit)
	if err != nil {
		return fmt.Errorf("generate host TLS certificate serial: %w", err)
	}
	now := time.Now()
	template := x509.Certificate{
		SerialNumber: serial,
		Subject: pkix.Name{CommonName: hostname, Organization: []string{"FartClock local host"}},
		DNSNames: []string{hostname},
		NotBefore: now.Add(-5 * time.Minute),
		NotAfter: now.Add(hostTLSValidity),
		KeyUsage: x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA: false,
	}
	der, err := x509.CreateCertificate(rand.Reader, &template, &template, &key.PublicKey, key)
	if err != nil {
		return fmt.Errorf("create host TLS certificate: %w", err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return fmt.Errorf("encode host TLS private key: %w", err)
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER})

	if err := writePrivateFileAtomic(certPath, certPEM); err != nil {
		return fmt.Errorf("save host TLS certificate: %w", err)
	}
	if err := writePrivateFileAtomic(keyPath, keyPEM); err != nil {
		_ = os.Remove(certPath)
		return fmt.Errorf("save host TLS private key: %w", err)
	}
	return nil
}

func writePrivateFileAtomic(path string, content []byte) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".fartclock-identity-*")
	if err != nil {
		return err
	}
	tempPath := file.Name()
	defer os.Remove(tempPath)
	if err := file.Chmod(0o600); err != nil {
		_ = file.Close()
		return err
	}
	if _, err := file.Write(content); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Rename(tempPath, path); err != nil {
		return err
	}
	return nil
}

func validateHostTLSCertificate(cert *x509.Certificate, hostname string, now time.Time) error {
	if cert == nil || cert.IsCA || !cert.BasicConstraintsValid {
		return errors.New("host TLS certificate is not a valid server identity")
	}
	if err := cert.VerifyHostname(hostname); err != nil {
		return fmt.Errorf("host TLS certificate does not match its installation hostname: %w", err)
	}
	if now.Before(cert.NotBefore) || !now.Before(cert.NotAfter) {
		return errors.New("host TLS certificate is outside its validity period")
	}
	if cert.KeyUsage&x509.KeyUsageDigitalSignature == 0 {
		return errors.New("host TLS certificate does not permit digital signatures")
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
	if !strings.EqualFold(cert.Subject.CommonName, hostname) {
		return errors.New("host TLS certificate identity does not match the configured hostname")
	}
	if !strings.EqualFold(string(cert.RawIssuer), string(cert.RawSubject)) {
		return errors.New("host TLS certificate is not self-issued")
	}
	if err := cert.CheckSignature(cert.SignatureAlgorithm, cert.RawTBSCertificate, cert.Signature); err != nil {
		return fmt.Errorf("host TLS certificate self-signature is invalid: %w", err)
	}
	if _, ok := cert.PublicKey.(*ecdsa.PublicKey); !ok {
		return errors.New("host TLS certificate does not use an ECDSA key")
	}
	return nil
}
