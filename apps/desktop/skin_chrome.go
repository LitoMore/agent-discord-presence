package main

import (
	"runtime"

	"github.com/egoist/mygo/ui"
)

func (a *nativeApp) syncWindowChrome(skinned bool) {
	if runtime.GOOS != "darwin" || a.bridge.main == nil || skinned == a.nativeButtonsHidden {
		return
	}
	setNativeButtonsHidden(a.bridge.main, skinned)
	a.nativeButtonsHidden = skinned
}

type chromeStyle struct {
	base, ink string
	radius    float32
	raised    bool
}

// Controls are located by each shell in its own coordinates. Keep the
// macOS action order and accessible labels even on the tiny hardware keys.
func (a *nativeApp) windowKeys(c *ui.Context, cx, cy, d, pitch float32) {
	if runtime.GOOS != "darwin" {
		return
	}
	style := chromeStyle{"#14282b", "#d4ffde", .5, true}
	motif := a.skinMotif()
	if p := a.userSkins[a.prefs.Skin]; p != nil {
		style.base, style.ink = p.Header, p.Ink
	}
	switch motif {
	case canopySkin:
		style = chromeStyle{"#623015", "#ffdb79", .5, true}
	case orbitSkin:
		style = chromeStyle{"#251653", "#c2ff43", .5, false}
	case signalSkin:
		style = chromeStyle{"#e8e5dc", "#363435", .17, false}
	case bowMotif:
		style = chromeStyle{"#ffb4a5", "#5b2947", .5, false}
	case modMotif:
		style = chromeStyle{"#24323e", "#b8fc6a", .08, true}
	}
	// Recess the keys into a shared channel in the console housing.
	if motif == signalSkin {
		channel := ui.Box(c).Absolute().Left(cx-pitch-d/2-4).Top(cy-d/2-4).Size(2*pitch+d+8, d+8).IgnoreInput(true)
		channel.Radius(6).Background(ui.Hex("#d1cec6")).InsetShadow(0, 2, 2, 0, ui.Hex("#a6a49d"))
	}
	radius := d * style.radius
	for i, label := range windowLabels {
		x, y := cx+float32(i-1)*pitch-d/2, cy-d/2
		bg, fg := ui.Hex(style.base), ui.Hex(style.ink)
		if motif == bowMotif {
			bg = ui.Hex([3]string{"#ffabae", "#ffdb8a", "#a5e4bd"}[i])
		}
		a.input.building.round(x, y, d, d, radius)
		b := ui.ButtonBase(c.Key("window-"+label)).Absolute().Left(x).Top(y).Size(d, d).Radius(radius).Label(a.t(label)).Tooltip(a.t(label)).Center()
		if b.Hovered() {
			bg = bg.Mix(fg, .18)
			if i == 0 {
				bg = ui.Hex("#c23750")
				fg = ui.Hex("#ffffff")
			}
		}
		if b.Pressed() {
			bg = bg.Mix(ui.Hex("#000000"), .27)
		}
		if style.raised {
			b.Gradient(bg.Mix(ui.Hex("#ffffff"), .22), bg, 167).Border(1, ui.Hex("#130c19").Alpha(.72)).InsetShadow(0, 1, 1, 0, fg.Alpha(.34)).Shadow(0, 1.5, 1, 0, ui.Hex("#0b0917").Alpha(.62))
		} else {
			b.Background(bg).Border(1.3, fg.Alpha(.65))
		}
		b.Children(func() {
			ui.Icon(c, windowSymbols[i]).Size(d*.56, d*.56).TextColor(fg)
		}).OnClick(func() {
			a.windowAction(i)
		})
	}
}

var windowLabels = [...]string{"Close window", "Minimize window", "Toggle full screen"}

func (a *nativeApp) windowAction(i int) {
	if w := a.bridge.main; w != nil {
		switch i {
		case 0:
			w.Close()
		case 1:
			w.Minimize()
		case 2:
			w.ToggleFullScreen()
		}
	}
}
