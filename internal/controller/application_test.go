package controller

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type recordingCredentialRevoker struct {
	err      error
	called   bool
	deadline bool
}

func (r *recordingCredentialRevoker) Logout(ctx context.Context) error {
	r.called = true
	_, r.deadline = ctx.Deadline()
	return r.err
}

func TestRevokeUnstoredCredentialReportsFailedHostRevocation(t *testing.T) {
	cause := errors.New("protected vault write failed")
	revocationErr := errors.New("host is unreachable")
	revoker := &recordingCredentialRevoker{err: revocationErr}

	err := revokeUnstoredCredential(context.Background(), revoker, cause)
	if !errors.Is(err, cause) {
		t.Fatalf("returned error %v does not preserve original cause %v", err, cause)
	}
	if !strings.Contains(err.Error(), "automatic host-side revocation also failed") ||
		!strings.Contains(err.Error(), "local Devices page") {
		t.Fatalf("returned error does not explain how to revoke the orphaned pairing: %v", err)
	}
	if !strings.Contains(err.Error(), revocationErr.Error()) {
		t.Fatalf("returned error does not include the revocation failure: %v", err)
	}
	if !revoker.called {
		t.Fatal("host revocation was not attempted")
	}
	if !revoker.deadline {
		t.Fatal("host revocation did not receive a bounded context")
	}
}

func TestRevokeUnstoredCredentialPreservesCauseWhenHostRevocationSucceeds(t *testing.T) {
	cause := errors.New("protected vault write failed")
	revoker := &recordingCredentialRevoker{}

	err := revokeUnstoredCredential(context.Background(), revoker, cause)
	if err != cause {
		t.Fatalf("expected original cause to be returned unchanged, got %v", err)
	}
	if !revoker.called {
		t.Fatal("host revocation was not attempted")
	}
}

func TestRevokeUnstoredCredentialAcceptsNilContext(t *testing.T) {
	cause := errors.New("pairing state changed")
	revoker := &recordingCredentialRevoker{}

	err := revokeUnstoredCredential(nil, revoker, cause)
	if err != cause {
		t.Fatalf("expected original cause to be returned unchanged, got %v", err)
	}
	if !revoker.deadline {
		t.Fatal("nil context was not replaced with a bounded context")
	}
}
