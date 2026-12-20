package main

import (
	"log"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	d := &Desktop{}
	a := newNativeApp(d)
	quitting := false
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { quitting = true })
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
		a.closed.Store(true)
		if a.cancel != nil {
			a.cancel()
		}
		d.close()
	})
	mygo.App.OnActivate(func(bool) {
		if d.main != nil {
			d.OpenMain()
		}
	})
	mygo.App.OnSecondInstance(func([]string, string) {
		if d.main != nil {
			d.OpenMain()
		}
	})
	mygo.App.WhenReady(func() {
		a.loadInitialPreferences()
		a.sizedFor = a.windowMode()
		size := windowSizeFor(a.sizedFor)
		d.main = mygo.NewWindow(mygo.WindowOptions{
			Title: "Agent Discord Presence", Content: ui.View(a.view),
			Width: size.width, Height: size.height, MinWidth: size.minWidth, MinHeight: size.minHeight,
			TitleBarStyle: mygo.TitleBarHiddenInset, TitleBarHeight: 52,
			Transparent: runtime.GOOS == "darwin",
			Vibrancy:    mygo.VibrancySidebar,
		})
		// A hidden window does not need to monitor global pointer motion.
		d.main.OnHide(func() { a.input.hidden = true; a.resetInput() })
		d.main.OnShow(func() { a.input.hidden = false; d.main.Invalidate() })
		d.main.OnLeaveFullScreen(func() {
			a.resizeForSkin()
			if a.nativeButtonsHidden {
				setNativeButtonsHidden(d.main, true)
			}
		})
		d.main.OnClose(func(e *mygo.CloseEvent) {
			if !quitting {
				e.PreventDefault()
				d.main.Hide()
			}
		})
		a.iconTargets[appIcon].set = d.main.SetIcon
		if runtime.GOOS == "darwin" {
			a.iconTargets[appIcon].set = mygo.App.Dock.SetIcon
		}
		a.start()
		initial := a.selectedIcon(menuIcon)
		tray, err := mygo.NewTray(mygo.TrayOptions{Icon: initial.png(), IconIsTemplate: true, ToolTip: "Agent Discord Presence"})
		if err != nil {
			log.Println("tray:", err)
			return
		}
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
		mygo.App.OnWillQuit(func(*mygo.QuitEvent) { tray.Destroy() })
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
