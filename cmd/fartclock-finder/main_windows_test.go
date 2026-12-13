//go:build windows

package main

import "testing"

func TestPostFinderCompleteSkipsDestroyedWindow(t *testing.T) {
	previous := mainWindow
	mainWindow = 123
	t.Cleanup(func() { mainWindow = previous })

	var posted uintptr
	postFinderComplete(func(hwnd uintptr) { posted = hwnd })
	if posted != 123 {
		t.Fatalf("post target=%d, want current window 123", posted)
	}

	mainWindow = 0
	posted = 0
	postFinderComplete(func(hwnd uintptr) { posted = hwnd })
	if posted != 0 {
		t.Fatalf("post target after destroy=%d, want no post", posted)
	}
}
