//go:build windows

package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/blobbyofficial/fartclock/internal/controller"
	"github.com/blobbyofficial/fartclock/internal/platform/windows"
)

var version = "0.0.0-dev"

func main() {
	release,err:=windows.AcquireVillainSingleInstance()
	if errors.Is(err,windows.ErrAlreadyRunning){return}
	if err!=nil{
		windows.ShowMessage("FartClock Villain could not start: "+err.Error(),"FartClock Villain")
		return
	}
	defer release()
	if err:=run();err!=nil{
		windows.ShowMessage("FartClock Villain stopped: "+err.Error(),"FartClock Villain")
	}
}

func run()error{
	vaultPath,err:=controller.DefaultVaultPath()
	if err!=nil{return err}
	dataDir:=filepath.Dir(vaultPath)
	if err:=os.MkdirAll(dataDir,0o700);err!=nil{return err}
	logFile,err:=os.OpenFile(filepath.Join(dataDir,"villain.log"),os.O_CREATE|os.O_APPEND|os.O_WRONLY,0o600)
	if err!=nil{return err}
	defer logFile.Close()
	log.SetOutput(logFile)
	log.Printf("FartClock Villain %s starting",version)

	app,err:=controller.NewApplication(vaultPath)
	if err!=nil{return fmt.Errorf("load protected controller vault: %w",err)}
	local,err:=controller.StartLocalServer(app)
	if err!=nil{return err}
	local.SetVersion(version)
	defer func(){
		ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second)
		defer cancel()
		_ = local.Close(ctx)
		app.Disconnect()
	}()

	executable,err:=os.Executable()
	if err!=nil{return err}
	iconPath:=filepath.Join(filepath.Dir(executable),"assets","icon.ico")
	tray,err:=windows.StartVillainTray(iconPath)
	if err!=nil{return fmt.Errorf("start Villain notification-area icon: %w",err)}
	defer tray.Stop()

	if !hasArgument("--background") {
		if err := windows.OpenURL(local.URL()); err != nil {
			log.Printf("could not open local Villain interface: %v", err)
			windows.ShowMessage("FartClock Villain is still running in the notification area, but Windows could not open its local interface. Choose Open from the tray menu to retry.", "FartClock Villain")
		}
	}
	log.Printf("Villain interface is running locally at %s",local.URL())
	for action:=range tray.Events{
		switch action{
		case "open":
			if err := windows.OpenURL(local.URL()); err != nil {
				log.Printf("open Villain interface: %v", err)
				windows.ShowMessage("Windows could not open the FartClock Villain interface. Check that a default browser is configured, then try again.", "FartClock Villain")
			}
		case "scan":
			hosts, err := app.Scan(1600 * time.Millisecond)
			if err != nil {
				log.Printf("network discovery: %v", err)
				windows.ShowMessage("FartClock Villain could not scan for hosts. Check local network access and try again.", "FartClock Villain")
			} else {
				log.Printf("discovered %d FartClock host(s)", len(hosts))
			}
			if err := windows.OpenURL(local.URL()); err != nil {
				log.Printf("open Villain interface after scan: %v", err)
				windows.ShowMessage("The host scan finished, but Windows could not open the Villain interface. Choose Open from the tray menu to retry.", "FartClock Villain")
			}
		case "toggle_startup":
			enabled, startupErr := windows.VillainStartupEnabled()
			if startupErr == nil {
				startupErr = windows.SetVillainStartupEnabled(!enabled)
			}
			if startupErr != nil {
				log.Printf("change Villain startup preference: %v", startupErr)
				windows.ShowMessage("FartClock Villain could not change its Windows startup preference. Check that this Windows account can update its own startup settings.", "FartClock Villain")
			} else if enabled {
				log.Print("Villain automatic startup disabled")
				windows.ShowMessage("FartClock Villain will no longer start automatically when you sign in.", "FartClock Villain")
			} else {
				log.Print("Villain automatic startup enabled")
				windows.ShowMessage("FartClock Villain will start quietly in the notification area when you sign in. It will not open a browser automatically.", "FartClock Villain")
			}
		case "exit":
			log.Print("Villain exiting")
			return nil
		}
	}
	return nil
}

func hasArgument(argument string)bool{
	for _,value:=range os.Args[1:]{
		if strings.EqualFold(value,argument){return true}
	}
	return false
}
