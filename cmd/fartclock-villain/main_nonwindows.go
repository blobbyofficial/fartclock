//go:build !windows

package main

import "fmt"

func main() {
	fmt.Println("FartClock Villain is a Windows desktop application. Build with GOOS=windows GOARCH=amd64.")
}
