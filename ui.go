package main

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

type UI struct {
	cfg         *Config
	monitor     *Monitor
	status      *widget.Label
	selected    int
	tray        *trayController
	window      fyne.Window
	appsContent *fyne.Container
	appsScroll  *container.Scroll
	addBtn      *widget.Button
	editBtn     *widget.Button
	delBtn      *widget.Button
}

func NewUI(cfg *Config, mon *Monitor) *UI {
	return &UI{cfg: cfg, monitor: mon, selected: -1}
}

func (u *UI) renderApps() {
	if u.appsContent == nil {
		return
	}
	u.appsContent.RemoveAll()
	if len(u.cfg.Apps) == 0 {
		u.appsContent.Add(widget.NewLabel("(no apps configured yet — use “Add app”)"))
	}
	for i, e := range u.cfg.Apps {
		i, e := i, e
		marker := "[ ]"
		if u.selected == i {
			marker = "[x]"
		}
		text := fmt.Sprintf("%s  %s  —  saturation=%v  vrr=%v", marker, e.Binary, e.ColorSaturation, e.VariableRefreshRate)
		row := widget.NewButton(text, func() {
			if u.selected == i {
				u.selected = -1
			} else {
				u.selected = i
			}
			u.renderApps()
		})
		row.Alignment = widget.ButtonAlignLeading
		u.appsContent.Add(row)
	}
	u.appsContent.Refresh()
	if u.editBtn != nil {
		if u.selected >= 0 && u.selected < len(u.cfg.Apps) {
			u.editBtn.Enable()
		} else {
			u.editBtn.Disable()
		}
	}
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

	u.appsContent = container.NewVBox()
	u.appsScroll = container.NewScroll(u.appsContent)

	var bin *widget.Entry

	scanButton := widget.NewButton("Scan running apps", func() {
		procs := RunningProcesses()
		scanWin := a.NewWindow("Running apps")
		scanWin.Resize(fyne.NewSize(520, 420))

		count := len(procs)
		scanList := widget.NewList(
			func() int { return count },
			func() fyne.CanvasObject { return widget.NewLabel("") },
			func(id widget.ListItemID, o fyne.CanvasObject) {
				if int(id) >= count {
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
			if int(id) >= count {
				return
			}
			if bin != nil {
				bin.SetText(procs[int(id)].Name)
			}
			scanWin.Close()
		}

		scanWin.SetContent(container.NewBorder(nil, nil, nil, nil,
			container.NewPadded(scanList),
			widget.NewLabel("Click an app to pick it"),
		))
		scanWin.Show()
	})

	// openAppDialog opens the shared add/edit dialog. editIdx == -1 → add.
	openAppDialog := func(editIdx int) {
		title := "Add app"
		if editIdx >= 0 {
			title = "Edit app"
		}
		w2 := a.NewWindow(title)
		w2.Resize(fyne.NewSize(440, 300))
		bin = widget.NewEntry()
		bin.SetPlaceHolder("process name, e.g. cs2")
		sat := widget.NewCheck("Enable color saturation", nil)
		vrr := widget.NewCheck("Enable variable refresh rate", nil)
		if editIdx >= 0 {
			e := u.cfg.Apps[editIdx]
			bin.SetText(e.Binary)
			sat.SetChecked(e.ColorSaturation)
			vrr.SetChecked(e.VariableRefreshRate)
		}
		w2.SetContent(container.NewVBox(
			widget.NewLabel("Process name:"),
			bin,
			scanButton,
			sat, vrr,
			widget.NewButton("Save", func() {
				pat := strings.TrimSpace(bin.Text)
				if pat == "" {
					return
				}
				if editIdx >= 0 {
					e := u.cfg.Apps[editIdx]
					e.Binary = pat
					e.ColorSaturation = sat.Checked
					e.VariableRefreshRate = vrr.Checked
					u.cfg.Apps[editIdx] = e
					u.selected = editIdx
					u.saveAndRefresh()
					w2.Close()
					return
				}
				// add: update in place if a config for this name already exists
				key := binaryOf(pat)
				for i, e := range u.cfg.Apps {
					if binaryOf(e.Binary) == key {
						u.cfg.Apps[i].ColorSaturation = sat.Checked
						u.cfg.Apps[i].VariableRefreshRate = vrr.Checked
						u.selected = i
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
				u.selected = len(u.cfg.Apps) - 1
				u.saveAndRefresh()
				w2.Close()
			}),
		))
		w2.Show()
	}

	u.addBtn = widget.NewButton("Add app", func() { openAppDialog(-1) })
	u.editBtn = widget.NewButton("Edit selected", func() { openAppDialog(u.selected) })
	u.delBtn = widget.NewButton("Remove selected", func() {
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

	u.renderApps()

	appsGroup := container.NewBorder(
		widget.NewLabel("Configured apps (click a row to select; click again to deselect):"),
		container.NewHBox(u.addBtn, u.editBtn, u.delBtn),
		nil, nil,
		u.appsScroll,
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
	u.renderApps()
	u.status.SetText("Saved and applied.")
}
