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
	// Set the initial activation policy before AppKit creates the Dock item.
	a.loadInitialPreferences()
	if runtime.GOOS == "darwin" && !a.prefs.WindowOpen.Dock {
		mygo.App.Dock.Hide()
	}
	quitting := false
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { quitting = true })
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
		a.closed.Store(true)
		a.removeTray()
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
		a.sizedFor = a.windowMode()
		size := windowSizeFor(a.sizedFor)
		d.main = mygo.NewWindow(mygo.WindowOptions{
			Title: "Agent Discord Presence", Content: ui.View(a.view),
			Width: size.width, Height: size.height, MinWidth: size.minWidth, MinHeight: size.minHeight,
			TitleBarStyle: mygo.TitleBarHiddenInset, TitleBarHeight: 52,
			Transparent:       windowChrome.transparent,
			HideWindowButtons: windowChrome.hideNativeButtons,
			Vibrancy:          mygo.VibrancySidebar,
		})
		observeNativeInputFrame(d.main, &a.input)
		// A hidden window does not need to monitor global pointer motion.
		d.main.OnHide(func() {
			a.input.hidden = true
			a.resetInput()
			a.syncVisibility()
		})
		d.main.OnShow(func() {
			a.input.hidden = false
			a.syncVisibility()
			d.main.Invalidate()
		})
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
		a.syncVisibility()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
