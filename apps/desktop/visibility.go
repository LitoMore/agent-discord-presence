package main

import (
	"log"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type iconVisibility struct {
	Dock    bool `json:"dock"`
	MenuBar bool `json:"menuBar"`
}

func (p preferences) iconVisibility(closed bool) iconVisibility {
	if runtime.GOOS != "darwin" {
		return iconVisibility{Dock: true, MenuBar: true}
	}
	if closed {
		return p.WindowClosed
	}
	return p.WindowOpen
}

// Only the main window changes modes. A tray popover, minimization or
// switching Spaces must not make the Dock item reappear.
func (a *nativeApp) syncVisibility() {
	if a.closed.Load() {
		return
	}
	visible := a.prefs.iconVisibility(a.input.hidden)
	if visible.MenuBar {
		if a.tray == nil {
			a.createTray()
		}
		// Keep a way back if tray creation failed.
		if a.tray == nil {
			visible.Dock = true
		}
	} else {
		a.removeTray()
	}
	if runtime.GOOS != "darwin" {
		return
	}
	dockVisible := mygo.App.ActivationPolicy() == mygo.ActivationPolicyRegular
	if visible.Dock == dockVisible {
		return
	}
	if visible.Dock {
		mygo.App.Dock.Show()
	} else {
		mygo.App.Dock.Hide()
	}
}

func (a *nativeApp) removeTray() {
	if a.tray == nil {
		return
	}
	a.bridge.DismissPanel()
	a.tray.Destroy()
	a.tray = nil
	a.updateTrayMenu = nil
	a.iconTargets[menuIcon] = iconTarget{}
}

func (a *nativeApp) createTray() {
	d := a.bridge
	initial := a.selectedIcon(menuIcon)
	opts := mygo.TrayOptions{Icon: initial.png(), IconIsTemplate: true, ToolTip: "Agent Discord Presence"}
	if runtime.GOOS == "darwin" {
		// AppKit uses the ID to restore the user's menu bar position.
		opts.ID = "com.litomore.agent-discord-presence.tray"
	}
	tray, err := mygo.NewTray(opts)
	if err != nil {
		log.Println("tray:", err)
		a.iconTargets[menuIcon].err = err
		return
	}
	a.tray = tray
	a.iconTargets[menuIcon] = iconTarget{last: initial, set: func(data []byte) error { return tray.SetIcon(data, true) }}
	showPanel := func() { a.toggleTrayPanel(tray.Bounds()) }
	menu := mygo.NewMenu([]*mygo.MenuItem{
		{Label: a.t("Open main window"), Click: func(*mygo.MenuItem, *mygo.Window) { d.OpenMain() }},
		{Label: a.t("Quick panel"), Click: func(*mygo.MenuItem, *mygo.Window) { showPanel() }},
		mygo.Separator(), {Role: mygo.RoleQuit, Label: a.t("Quit Presence")},
	})
	a.updateTrayMenu = func() {
		items := menu.Items()
		items[0].SetLabel(a.t("Open main window"))
		items[1].SetLabel(a.t("Quick panel"))
		items[3].SetLabel(a.t("Quit Presence"))
	}
	if runtime.GOOS == "linux" {
		tray.SetMenu(menu)
	} else {
		tray.OnClick(showPanel)
		tray.OnRightClick(func() { tray.SetMenu(menu); defer tray.SetMenu(nil); tray.PopUpMenu() })
	}
}

func (a *nativeApp) visibilitySettings(c *ui.Context) {
	t := c.Theme()
	changed := false
	ui.Column(c.Key("visibility")).Gap(9).Margin(0, 0, 16, 0).Children(func() {
		row := func(title string, v *iconVisibility) {
			label := a.t(title)
			ui.Row(c.Key(title)).Gap(12).AlignItems(ui.Center).Children(func() {
				ui.Text(c, label).FontSize(12).FontWeight(550).Grow(1)
				if ui.Checkbox(c.Key("dock"), &v.Dock, "Dock").FontSize(12).Width(82).Label(label + " · Dock").Changed() {
					changed = true
				}
				if ui.Checkbox(c.Key("menu-bar"), &v.MenuBar, a.t("Menu bar")).FontSize(12).Width(105).Label(label + " · " + a.t("Menu bar")).Changed() {
					changed = true
				}
			})
		}
		row("While window is open", &a.prefs.WindowOpen)
		row("After closing window", &a.prefs.WindowClosed)
		if a.prefs.WindowClosed == (iconVisibility{}) || a.prefs.WindowOpen == (iconVisibility{}) {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, a.t("Reopen Presence from Finder or Spotlight when both icons are hidden.")).TextColor(t.TextMuted).FontSize(11).Grow(1).MinWidth(0)
				if a.prefs.WindowOpen == (iconVisibility{}) {
					ui.Button(c, a.t("Quit Presence")).FontSize(11).OnClick(mygo.App.Quit)
				}
			})
		}
	})
	if changed {
		a.savePreferences()
		if a.live {
			// Apply AppKit changes after the current frame's input handlers finish.
			a.bridge.main.Update(a.syncVisibility)
		}
	}
}
