package main

import (
	"log"

	"fyne.io/systray"
)

// trayController wraps the system tray so it can be driven from the Fyne UI.
type trayController struct {
	start func()
	end   func()
}

// newTrayController builds the tray controller. onShow is called when the user
// requests the window to be shown (tray icon tap or menu item). onQuit is
// called when the user explicitly quits from the tray.
func newTrayController(onShow, onQuit func(), iconPath string) *trayController {
	start, end := systray.RunWithExternalLoop(func() {
		if iconPath != "" {
			systray.SetIconFromFilePath(iconPath)
		}
		systray.SetTitle("VibeRance")
		systray.SetTooltip("VibeRance — Saturation / VRR Toggle")
		systray.SetRemovalAllowed(false)
		systray.SetOnTapped(onShow)
		systray.SetOnSecondaryTapped(onShow)

		showItem := systray.AddMenuItem("Show window", "")
		quitItem := systray.AddMenuItem("Quit", "")

		go func() {
			for range showItem.ClickedCh {
				onShow()
			}
		}()
		go func() {
			for range quitItem.ClickedCh {
				onQuit()
				return
			}
		}()
	}, func() {
		// systray is gone; nothing to do
	})

	return &trayController{start: start, end: end}
}

func (t *trayController) run() {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("tray unavailable: %v", r)
		}
	}()
	t.start()
}

func (t *trayController) stop() {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("tray stop failed: %v", r)
		}
	}()
	t.end()
}
