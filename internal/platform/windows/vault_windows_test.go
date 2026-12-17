//go:build windows

package windows

import (
	"bytes"
	"testing"
)

func TestDPAPIProtectAndUnprotectRoundTrip(t *testing.T) {
	secret := []byte("controller-session-token-that-must-not-be-stored-in-plaintext")
	protected, err := ProtectUserData(secret)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(protected, secret) {
		t.Fatal("protected vault data is plaintext")
	}
	opened, err := UnprotectUserData(protected)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(opened, secret) {
		t.Fatalf("unprotected value=%q; want original secret", opened)
	}
	wrongData := append([]byte(nil), protected...)
	wrongData[len(wrongData)-1] ^= 0xff
	if _, err := UnprotectUserData(wrongData); err == nil {
		t.Fatal("tampered DPAPI data was accepted")
	}
}
