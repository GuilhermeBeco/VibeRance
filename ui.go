package main

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

type UI struct {
	cfg      *Config
	monitor  *Monitor
	status   *widget.Label
	list     *widget.List
	selected int
	tray     *trayController
	window   fyne.Window
}

func NewUI(cfg *Config, mon *Monitor) *UI {
	return &UI{cfg: cfg, monitor: mon, selected: -1}
}

func (u *UI) Run(trayMode bool) {
	a := app.New()
	w := a.NewWindow("VibeRance — Saturation / VRR Toggle")
	w.Resize(fyne.NewSize(920, 680))
	u.window = w

	icon, iconPath := loadIcon()
	if icon != nil {
		a.SetIcon(icon)
	}

	showWindow := func() { w.Show() }
	quitApp := func() { a.Quit() }
	u.tray = newTrayController(showWindow, quitApp, iconPath)
	go u.tray.run()

	if trayMode {
		w.Hide()
	}

	w.SetCloseIntercept(func() {
		if u.cfg.CloseToTray {
			w.Hide()
			return
		}
		w.Close()
	})

	enableSat := widget.NewEntry()
	enableSat.SetPlaceHolder("/path/to/enable-saturation.sh")
	disableSat := widget.NewEntry()
	disableSat.SetPlaceHolder("/path/to/disable-saturation.sh")
	enableVRR := widget.NewEntry()
	enableVRR.SetPlaceHolder("/path/to/enable-vrr.sh")
	disableVRR := widget.NewEntry()
	disableVRR.SetPlaceHolder("/path/to/disable-vrr.sh")

	enableSat.SetText(u.cfg.Scripts.ColorSaturationEnable)
	disableSat.SetText(u.cfg.Scripts.ColorSaturationDisable)
	enableVRR.SetText(u.cfg.Scripts.VariableRefreshRateEnable)
	disableVRR.SetText(u.cfg.Scripts.VariableRefreshRateDisable)

	u.status = widget.NewLabel("Click \"Save config\" to apply.")
	u.status.Wrapping = fyne.TextWrapWord

	u.list = widget.NewList(
		func() int { return len(u.cfg.Apps) },
		func() fyne.CanvasObject {
			return widget.NewLabel("")
		},
		func(id widget.ListItemID, o fyne.CanvasObject) {
			if int(id) >= len(u.cfg.Apps) {
				return
			}
			e := u.cfg.Apps[int(id)]
			o.(*widget.Label).SetText(fmt.Sprintf("%s  —  saturation=%v  vrr=%v", e.Binary, e.ColorSaturation, e.VariableRefreshRate))
		},
	)
	u.list.OnSelected = func(id widget.ListItemID) {
		u.selected = int(id)
	}
	u.list.OnUnselected = func(widget.ListItemID) {
		u.selected = -1
	}

	var bin *widget.Entry

	scanButton := widget.NewButton("Scan running apps", func() {
		procs := RunningProcesses()
		scanWin := a.NewWindow("Running apps")
		scanWin.Resize(fyne.NewSize(520, 420))

		scanList := widget.NewList(
			func() int { return len(procs) },
			func() fyne.CanvasObject {
				return widget.NewLabel("")
			},
			func(id widget.ListItemID, o fyne.CanvasObject) {
				if int(id) >= len(procs) {
					return
				}
				p := procs[int(id)]
				m := fmt.Sprintf("%d MB", p.RSSKB/1024)
				if p.RSSKB < 1024 {
					m = fmt.Sprintf("%d KB", p.RSSKB)
				}
				o.(*widget.Label).SetText(fmt.Sprintf("%-40s  pid %-8d  %s", p.Name, p.PID, m))
			},
		)
		scanList.OnSelected = func(id widget.ListItemID) {
			if int(id) >= len(procs) {
				return
			}
			bin.SetText(procs[int(id)].Name)
			scanWin.Close()
		}

		scanWin.SetContent(container.NewBorder(nil, nil, nil, nil,
			container.NewPadded(scanList),
			widget.NewLabel("Click an app to pick it"),
		))
		scanWin.Show()
	})

	addBtn := widget.NewButton("Add / edit app", func() {
		w2 := a.NewWindow("Add app")
		w2.Resize(fyne.NewSize(440, 260))
		bin = widget.NewEntry()
		bin.SetPlaceHolder("binary name or path, e.g. firefox")
		sat := widget.NewCheck("Enable color saturation", nil)
		vrr := widget.NewCheck("Enable variable refresh rate", nil)
		w2.SetContent(container.NewVBox(
			widget.NewLabel("Binary:"),
			bin,
			scanButton,
			sat, vrr,
			widget.NewButton("Save", func() {
				pat := bin.Text
				if pat == "" {
					return
				}
				for i, e := range u.cfg.Apps {
					if e.Binary == pat {
						u.cfg.Apps[i].ColorSaturation = sat.Checked
						u.cfg.Apps[i].VariableRefreshRate = vrr.Checked
						u.saveAndRefresh()
						w2.Close()
						return
					}
				}
				u.cfg.Apps = append(u.cfg.Apps, AppEntry{
					Binary:              pat,
					ColorSaturation:     sat.Checked,
					VariableRefreshRate: vrr.Checked,
				})
				u.saveAndRefresh()
				w2.Close()
			}),
		))
		w2.Show()
	})

	delBtn := widget.NewButton("Remove selected", func() {
		if u.selected < 0 || u.selected >= len(u.cfg.Apps) {
			return
		}
		u.cfg.Apps = append(u.cfg.Apps[:u.selected], u.cfg.Apps[u.selected+1:]...)
		u.selected = -1
		u.saveAndRefresh()
	})

	saveBtn := widget.NewButton("Save config", func() {
		u.cfg.Scripts.ColorSaturationEnable = enableSat.Text
		u.cfg.Scripts.ColorSaturationDisable = disableSat.Text
		u.cfg.Scripts.VariableRefreshRateEnable = enableVRR.Text
		u.cfg.Scripts.VariableRefreshRateDisable = disableVRR.Text
		u.saveAndRefresh()
	})

	scriptsGroup := container.NewVBox(
		widget.NewLabel("Color saturation enable"),
		enableSat,
		widget.NewLabel("Color saturation disable"),
		disableSat,
		widget.NewLabel("Variable refresh rate enable"),
		enableVRR,
		widget.NewLabel("Variable refresh rate disable"),
		disableVRR,
	)

	appsGroup := container.NewVBox(
		widget.NewLabel("Configured apps (select to remove):"),
		container.NewPadded(u.list),
		container.NewHBox(addBtn, delBtn),
	)

	closeTrayCheck := widget.NewCheck("Keep running in system tray when the window is closed", nil)
	closeTrayCheck.SetChecked(u.cfg.CloseToTray)

	startupCheck := widget.NewCheck("Start at login", nil)
	startupCheck.SetChecked(u.cfg.RunAtStartup)

	startupTrayCheck := widget.NewCheck("Start in system tray", nil)
	startupTrayCheck.SetChecked(u.cfg.StartupInTray)

	updateSubState := func() {
		if startupCheck.Checked {
			startupTrayCheck.Enable()
		} else {
			startupTrayCheck.Disable()
		}
	}
	startupCheck.OnChanged = func(checked bool) {
		if !checked {
			startupTrayCheck.SetChecked(false)
		}
		updateSubState()
	}
	updateSubState()

	settingsGroup := container.NewVBox(
		closeTrayCheck,
		startupCheck,
		startupTrayCheck,
		widget.NewButton("Apply settings", func() {
			u.cfg.CloseToTray = closeTrayCheck.Checked
			u.cfg.RunAtStartup = startupCheck.Checked
			u.cfg.StartupInTray = startupCheck.Checked && startupTrayCheck.Checked
			if err := SaveConfig(u.cfg); err != nil {
				u.status.SetText("Error saving: " + err.Error())
				return
			}
			if err := ApplyAutostart(u.cfg); err != nil {
				u.status.SetText("Error writing autostart entry: " + err.Error())
				return
			}
			u.monitor.UpdateConfig(u.cfg)
			u.status.SetText("Settings saved.")
		}),
	)

	tabs := container.NewAppTabs(
		container.NewTabItem("Scripts", container.NewPadded(scriptsGroup)),
		container.NewTabItem("Apps", container.NewPadded(appsGroup)),
		container.NewTabItem("Settings", container.NewPadded(settingsGroup)),
	)

	w.SetContent(container.NewVBox(
		tabs,
		container.NewPadded(saveBtn),
		u.status,
	))

	w.ShowAndRun()
}

func (u *UI) saveAndRefresh() {
	if err := SaveConfig(u.cfg); err != nil {
		u.status.SetText("Error saving: " + err.Error())
		return
	}
	u.monitor.UpdateConfig(u.cfg)
	if u.list != nil {
		u.list.Refresh()
	}
	u.status.SetText("Saved and applied.")
}
