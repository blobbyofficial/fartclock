//go:build !windows

package main

import "fmt"

func main() {
	fmt.Println("FartClock Finder is a Windows GUI application. Build with GOOS=windows GOARCH=amd64.")
}
