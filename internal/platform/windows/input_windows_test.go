//go:build windows

package windows

import "testing"

func TestVirtualKeyCodeOnlyAcceptsConfiguredFunctionKeys(t *testing.T) {
	valid := map[string]uint32{
		"F1":  0x70,
		"F8":  0x77,
		"F11": 0x7A,
		"F13": 0x7C,
		"F24": 0x87,
	}
	for key, want := range valid {
		if got := virtualKeyCode(key); got != want {
			t.Errorf("virtualKeyCode(%q) = %#x, want %#x", key, got, want)
		}
	}
	for _, key := range []string{"", "A", "SPACE", "ENTER", "F0", "F12", "F25", "F8x"} {
		if got := virtualKeyCode(key); got != 0 {
			t.Errorf("virtualKeyCode(%q) = %#x, want unsupported key 0", key, got)
		}
	}
}
