package main

import (
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// MyGo can hold redraws while a window is hidden. Never present a cached
// frame from a different shell, even when both have the same dimensions.
type trayStyle struct {
	markRevision          uint64
	skin, theme, language string
	pack                  *skinPack
	badge                 *desktopIcon
}

func (a *nativeApp) trayStyle() trayStyle {
	name := a.validSkin(a.prefs.Skin)
	style := trayStyle{skin: name, markRevision: a.markRevision, theme: a.prefs.Theme, language: a.prefs.Language, pack: a.userSkins[name]}
	if name == classicSkin {
		style.badge = a.selectedIcon(appIcon)
	}
	return style
}

func (a *nativeApp) retireStaleTray() {
	d := a.bridge
	if d.panel != nil && d.panelStyle != a.trayStyle() {
		d.panel.Destroy()
	}
}

func (a *nativeApp) trayWindowOptions(anchor, area mygo.Rectangle) mygo.WindowOptions {
	width, height := a.traySize()
	var x, y int
	if anchor.Width != 0 {
		x = max(area.X, min(anchor.X+(anchor.Width-width)/2, area.X+area.Width-width))
		y = anchor.Y + anchor.Height + 6
		if y+height > area.Y+area.Height {
			y = anchor.Y - height - 6
		}
		y = max(area.Y, y)
	}
	return mygo.WindowOptions{
		Title: "Presence", Content: ui.View(a.trayView), Width: width, Height: height, X: x, Y: y,
		Transparent: runtime.GOOS == "darwin", Hidden: true, Frameless: true,
		DisableResize: true, DisableMaximize: true, DisableMinimize: true,
		DisableFullScreen: true, AlwaysOnTop: true, SkipTaskbar: true,
	}
}

func (a *nativeApp) toggleTrayPanel(anchor mygo.Rectangle) {
	d := a.bridge
	a.retireStaleTray()
	if d.panelOpening || d.panel != nil && d.panel.IsVisible() {
		d.DismissPanel()
		return
	}
	var area mygo.Rectangle
	if anchor.Width != 0 {
		area = mygo.Screen.DisplayNearestPoint(mygo.Point{X: anchor.X, Y: anchor.Y}).WorkArea
	}
	opts := a.trayWindowOptions(anchor, area)
	if w := d.panel; w != nil {
		if anchor.Width == 0 {
			w.Center()
		} else {
			w.SetPosition(opts.X, opts.Y)
		}
		a.trayInput.hidden = false
		w.SetInputRegion(a.trayInput.rects)
		w.Show()
		w.Invalidate()
		return
	}

	// OnReadyToShow fires once, after the hidden window has actually
	// presented a frame. Create it at its final size, never resize on show.
	a.trayInput = skinInput{}
	d.panelOpening = true
	d.panelStyle = a.trayStyle()
	w := mygo.NewWindow(opts)
	d.panel = w
	w.OnBlur(w.Hide)
	w.OnHide(func() {
		if d.panel == w {
			a.trayInput.hidden = true
			w.SetInputRegion(nil)
		}
	})
	w.OnClosed(func() {
		if d.panel == w {
			d.panel = nil
			d.panelOpening = false
			d.panelStyle = trayStyle{}
		}
	})
	w.OnReadyToShow(func() {
		if d.panel != w || a.closed.Load() {
			return
		}
		d.panelOpening = false
		w.Show()
	})
}
