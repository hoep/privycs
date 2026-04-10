package main

import (
	_ "embed"
	"log"

	"github.com/getlantern/systray"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed build/tray-icon.png
var trayIconBytes []byte

// startTray initializes the system tray icon and menu.
// Runs in a goroutine alongside the Wails app.
func (a *App) startTray() {
	systray.Run(func() {
		a.onTrayReady()
	}, func() {
		// cleanup on tray exit
	})
}

func (a *App) onTrayReady() {
	systray.SetIcon(trayIconBytes)
	systray.SetTitle("Privycs VPN")
	systray.SetTooltip("Privycs VPN Client")

	mShow := systray.AddMenuItem("Show Privycs VPN", "Show the main window")
	systray.AddSeparator()
	mConnect := systray.AddMenuItem("Connect", "Connect VPN")
	mDisconnect := systray.AddMenuItem("Disconnect", "Disconnect VPN")
	mDisconnect.Hide()
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("Quit", "Quit Privycs VPN")

	// Update menu items based on connection state
	go func() {
		for {
			select {
			case <-a.stopStats:
				return
			default:
			}

			if a.connected {
				mConnect.Hide()
				mDisconnect.Show()
				systray.SetTooltip("Privycs VPN - Connected")
			} else {
				mConnect.Show()
				mDisconnect.Hide()
				systray.SetTooltip("Privycs VPN - Disconnected")
			}

			// Wait for a menu click or status change
			select {
			case <-mShow.ClickedCh:
				log.Println("Tray: Show window")
				if a.ctx != nil {
					wailsRuntime.WindowShow(a.ctx)
					wailsRuntime.WindowSetAlwaysOnTop(a.ctx, true)
					wailsRuntime.WindowSetAlwaysOnTop(a.ctx, false)
				}
			case <-mConnect.ClickedCh:
				log.Println("Tray: Connect")
				go func() {
					a.Connect("")
				}()
			case <-mDisconnect.ClickedCh:
				log.Println("Tray: Disconnect")
				go func() {
					a.Disconnect()
				}()
			case <-mQuit.ClickedCh:
				log.Println("Tray: Quit")
				systray.Quit()
				if a.ctx != nil {
					wailsRuntime.Quit(a.ctx)
				}
			case <-a.stopStats:
				return
			}
		}
	}()
}
