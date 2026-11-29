//go:build !windows

package main

import "fmt"

func main() {
	fmt.Println("FartClock is a Windows 10/11 tray application. Build with GOOS=windows GOARCH=amd64.")
}
