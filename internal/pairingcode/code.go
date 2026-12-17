package pairingcode

import (
	"crypto/tls"
	"encoding/base32"
	"errors"
	"fmt"
)

const (
	exporterLabel = "EXPORTER-FartClock-Pairing-v1"
	codeAlphabet  = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"
)

// FromTLSState derives a short comparison string from the current TLS session
// and pairing request ID. Both endpoints independently calculate the same
// value; an active TLS-terminating intermediary creates different values on
// the two legs. The code is for human verification, not a replacement for
// explicit host approval or the controller's subsequent certificate pin.
func FromTLSState(state *tls.ConnectionState, requestID string) (string, error) {
	if state == nil {
		return "", errors.New("TLS connection state is unavailable")
	}
	if len(requestID) < 16 || len(requestID) > 128 {
		return "", errors.New("pairing request ID has an invalid length")
	}
	for _, r := range requestID {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == '-' || r == '_') {
			return "", errors.New("pairing request ID contains an invalid character")
		}
	}
	material, err := state.ExportKeyingMaterial(exporterLabel, []byte(requestID), 5)
	if err != nil {
		return "", fmt.Errorf("derive TLS pairing verification code: %w", err)
	}
	encoded := base32.NewEncoding(codeAlphabet).WithPadding(base32.NoPadding).EncodeToString(material)
	if len(encoded) != 8 {
		return "", errors.New("internal pairing-code encoding error")
	}
	return encoded[:4] + "-" + encoded[4:], nil
}
