package pairingcode

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"net"
	"testing"
	"time"
)

func testCertificate(t *testing.T) tls.Certificate {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{CommonName: "test.local"},
		DNSNames: []string{"test.local"},
		NotBefore: now.Add(-time.Minute),
		NotAfter: now.Add(time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: cert}
}

func TestFromTLSStateMatchesOnBothSidesOfOneSession(t *testing.T) {
	serverConfig := &tls.Config{Certificates: []tls.Certificate{testCertificate(t)}, MinVersion: tls.VersionTLS12}
	clientConfig := &tls.Config{InsecureSkipVerify: true, ServerName: "test.local", MinVersion: tls.VersionTLS12}
	serverConn, clientConn := net.Pipe()
	serverTLS := tls.Server(serverConn, serverConfig)
	clientTLS := tls.Client(clientConn, clientConfig)
	serverDone := make(chan error, 1)
	go func() { serverDone <- serverTLS.Handshake() }()
	if err := clientTLS.Handshake(); err != nil {
		t.Fatal(err)
	}
	if err := <-serverDone; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = clientTLS.Close()
		_ = serverTLS.Close()
	})
	serverState := serverTLS.ConnectionState()
	clientState := clientTLS.ConnectionState()
	requestID := "0123456789abcdef0123456789abcdef"
	serverCode, err := FromTLSState(&serverState, requestID)
	if err != nil {
		t.Fatal(err)
	}
	clientCode, err := FromTLSState(&clientState, requestID)
	if err != nil {
		t.Fatal(err)
	}
	if serverCode != clientCode {
		t.Fatalf("server code %q does not match client code %q", serverCode, clientCode)
	}
	otherCode, err := FromTLSState(&clientState, requestID+"x")
	if err != nil {
		t.Fatal(err)
	}
	if otherCode == clientCode {
		t.Fatal("changing the pairing request ID did not change the verification code")
	}
	if len(serverCode) != 9 || serverCode[4] != '-' {
		t.Fatalf("unexpected comparison-code format %q", serverCode)
	}
}

func TestFromTLSStateRejectsInvalidRequestIDs(t *testing.T) {
	for _, id := range []string{"", "short", "contains spaces and punctuation!!!", "0123456789abcdef\n"} {
		if _, err := FromTLSState(&tls.ConnectionState{}, id); err == nil {
			t.Errorf("invalid request ID %q was accepted", id)
		}
	}
}

func TestCodeAlphabetAvoidsAmbiguousCharacters(t *testing.T) {
	if len(codeAlphabet) != 32 {
		t.Fatalf("alphabet has %d symbols; want 32", len(codeAlphabet))
	}
	for _, forbidden := range []byte{'0', '1', 'I', 'O'} {
		for i := range codeAlphabet {
			if codeAlphabet[i] == forbidden {
				t.Errorf("ambiguous symbol %q is present", forbidden)
			}
		}
	}
}
