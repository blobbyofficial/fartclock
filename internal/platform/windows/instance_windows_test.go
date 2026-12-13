//go:build windows

package windows

import (
	"errors"
	"testing"
)

func TestAcquireSingleInstanceRejectsDuplicateAndCanBeReacquired(t *testing.T) {
	release, err := AcquireSingleInstance()
	if err != nil {
		t.Fatalf("first instance acquisition failed: %v", err)
	}
	defer func() {
		if release != nil {
			release()
		}
	}()

	secondRelease, secondErr := AcquireSingleInstance()
	if secondRelease != nil {
		secondRelease()
		t.Fatal("second acquisition unexpectedly created another instance")
	}
	if !errors.Is(secondErr, ErrAlreadyRunning) {
		t.Fatalf("second acquisition error=%v, want ErrAlreadyRunning", secondErr)
	}

	release()
	release = nil

	thirdRelease, thirdErr := AcquireSingleInstance()
	if thirdErr != nil {
		t.Fatalf("acquisition after releasing the mutex failed: %v", thirdErr)
	}
	defer thirdRelease()
}

func TestVillainInstanceCanRunBesideHostButStillRejectsDuplicates(t *testing.T) {
	hostRelease, err := AcquireSingleInstance()
	if err != nil {
		t.Fatalf("host instance acquisition failed: %v", err)
	}
	defer hostRelease()

	villainRelease, err := AcquireVillainSingleInstance()
	if err != nil {
		t.Fatalf("Villain could not run beside the host: %v", err)
	}
	defer villainRelease()

	secondVillainRelease, secondErr := AcquireVillainSingleInstance()
	if secondVillainRelease != nil {
		secondVillainRelease()
		t.Fatal("second Villain instance unexpectedly acquired the mutex")
	}
	if !errors.Is(secondErr, ErrAlreadyRunning) {
		t.Fatalf("second Villain acquisition error=%v, want ErrAlreadyRunning", secondErr)
	}
}
