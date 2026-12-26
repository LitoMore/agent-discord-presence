package main

import (
	"fmt"
	"runtime"
	"sync"

	"github.com/egoist/mygo/ui"
)

// The menu bar accessory has its own silhouette, independent of the size,
// current page and modal state of the main window.
func (a *nativeApp) traySize() (int, int) {
	name := a.validSkin(a.prefs.Skin)
	if name == classicSkin {
		return 400, 550
	}
	if _, ok := trayFrames[name]; ok {
		return 360, 540
	}
	return 346, 462
}

type trayFrame struct {
	art             func() *cutout
	display, header ui.Rect
	keys            [2]ui.Rect
	ink             [2]string
}

func trayArt(name string) func() *cutout {
	return sync.OnceValue(func() *cutout { return mustCutout("skins/" + name + "-tray.webp") })
}

// Measured in source pixels on each shell. The same transform
// positions the live screens, key legends, and corresponding hit targets.
var trayFrames = map[string]trayFrame{
	litoSkin: {art: trayArt("litomore"), display: ui.Rect{X: 68, Y: 204, W: 568, H: 652},
		keys: [2]ui.Rect{{X: 44, Y: 920, W: 310, H: 92}, {X: 376, Y: 920, W: 284, H: 92}},
		ink:  [2]string{"#301444", "#301444"}},
	pagerSkin: {
		art: trayArt("pager"), display: ui.Rect{X: 104, Y: 213, W: 786, H: 951},
		keys: [2]ui.Rect{{X: 72, Y: 1244, W: 412, H: 139}, {X: 510, Y: 1244, W: 410, H: 139}},
		ink:  [2]string{"#fcf9eb", "#3e1e08"},
	},
	laserSkin: {
		art: trayArt("laser"), display: ui.Rect{X: 90, Y: 532, W: 844, H: 848},
		keys: [2]ui.Rect{{X: 54, Y: 356, W: 447, H: 103}, {X: 522, Y: 355, W: 446, H: 105}},
		ink:  [2]string{"#201f1e", "#252003"},
	},
	canopySkin: {
		art: trayArt("canopy"), display: ui.Rect{X: 148, Y: 276, W: 732, H: 811},
		keys: [2]ui.Rect{{X: 50, Y: 1303, W: 430, H: 159}, {X: 541, Y: 1303, W: 427, H: 159}},
		ink:  [2]string{"#fff3c8", "#fff3c8"},
	},
	orbitSkin: {
		art: trayArt("orbit"), display: ui.Rect{X: 116, Y: 459, W: 792, H: 715}, header: ui.Rect{X: 107, Y: 184, W: 496, H: 114},
		keys: [2]ui.Rect{{X: 65, Y: 1313, W: 422, H: 111}, {X: 543, Y: 1313, W: 418, H: 111}},
		ink:  [2]string{"#fff5ff", "#ceff55"},
	},
}

func (s shell) rect(r ui.Rect) ui.Rect {
	return ui.Rect{X: s.x + r.X*s.k, Y: s.y + r.Y*s.k, W: r.W * s.k, H: r.H * s.k}
}

func (a *nativeApp) deviceTray(c *ui.Context) {
	w, h := c.Size()
	name := a.prefs.Skin
	if runtime.GOOS == "darwin" {
		c.Root().Background(ui.Transparent)
	} else {
		c.Root().Background(c.Theme().Background)
	}
	a.trayInput.begin(shapeKey{skin: name, w: w, h: h})
	defer a.trayInput.apply(a.bridge.panel)
	frame, ok := trayFrames[name]
	if !ok {
		a.signalTray(c, w, h)
		return
	}
	s := a.trayInput.mount(c, ui.Rect{W: w, H: h}, frame.art(), 3, 3)
	alternate := c.Theme().Dark != panelPalettes[name].dark
	// The pager bezel has a translucent aperture. The LCD underneath
	// must accept input even where the bezel bitmap has zero alpha.
	if name == pagerSkin {
		lcd := s.rect(ui.Rect{X: 65, Y: 177, W: 864, H: 1029})
		a.trayInput.building.round(lcd.X, lcd.Y, lcd.W, lcd.H, 11)
		bg := c.Theme().Background
		ui.Box(c).Absolute().Left(lcd.X).Top(lcd.Y).Size(lcd.W, lcd.H).Radius(11).Gradient(bg, bg.Mix(c.Theme().Text, .08), 145).InsetShadow(0, 3, 7, 0, ui.RGBA(0, 0, 0, .27))
		alternate = false
	}
	screen := func(r ui.Rect) ui.Element {
		rect := s.rect(r)
		if alternate {
			ui.Box(c).Absolute().Left(rect.X-5).Top(rect.Y-5).Size(rect.W+10, rect.H+10).Radius(10).Background(c.Theme().Background).InsetShadow(0, 2, 4, 0, ui.RGBA(0, 0, 0, .25))
		}
		return ui.Column(c).Absolute().Left(rect.X).Top(rect.Y).Size(rect.W, rect.H).Clip()
	}
	split := frame.header.W > 0
	if split {
		screen(frame.header).Justify(ui.Center).Children(func() { a.trayNow(c) })
	}
	gap := float32(9)
	if name == canopySkin {
		gap = 6
	}
	screen(frame.display).Gap(gap).Children(func() {
		if !split {
			a.trayNow(c)
			ui.Divider(c)
		}
		a.traySources(c)
	})
	for i, r := range frame.keys {
		label, disabled, action := a.trayAction(i)
		b := s.key(c, fmt.Sprintf("tray-%d", i), label, r.X+r.W/2, r.Y+r.H/2, r.W, r.H, r.H*.42, disabled)
		a.trayLegend(c, b, label, ui.Hex(frame.ink[i]), r.W*s.k, action)
	}
}

func (a *nativeApp) trayAction(i int) (string, bool, func()) {
	if i == 0 {
		return a.t("Open main window"), false, a.bridge.OpenMain
	}
	label := "Start service"
	if a.running() {
		label = "Stop service"
	}
	return a.t(label), a.busy || a.data == nil, a.power
}

func (a *nativeApp) trayLegend(c *ui.Context, b ui.Element, label string, ink ui.Color, width float32, click func()) {
	size := float32(14)
	if w, _ := c.MeasureText(0, ui.Span{Text: label, Font: c.Theme().Font, Size: size, Weight: 700}); w > width-14 {
		size = max(10, size*(width-14)/w)
	}
	b.Cursor(ui.CursorPointer).Children(func() {
		ui.Text(c, label).FontWeight(700).FontSize(size).SingleLine().TextColor(ink)
	}).OnClick(click)
}

func (a *nativeApp) trayNow(c *ui.Context) {
	t := c.Theme()
	act, selected, _ := a.preview()
	name, detail := a.skinTitle()
	if act != nil {
		name, detail = act.Name, act.Details
	}
	if !a.running() {
		name = "Presence"
		detail = ""
	}
	if detail == "" && selected != nil {
		detail = a.sessionTitle(*selected)
	}
	ui.Row(c).Gap(7).AlignItems(ui.Center).Shrink(0).Children(func() {
		if a.prefs.Skin == pagerSkin {
			connected := a.running() && a.data.Status.Discord == "connected"
			ui.Box(c).Size(18, 14).Draw(func(p *ui.Painter, r ui.Rect) {
				for i := range 4 {
					h := float32(i+1) * 3
					ink := t.Text
					if !connected && i > 0 {
						ink = ink.Alpha(.25)
					}
					p.Fill(ui.Rect{X: r.X + float32(i)*4.5, Y: r.Y + r.H - h, W: 3, H: h}, ink, 0)
				}
			})
		} else {
			ink := t.TextMuted
			if a.running() && a.data.Status.Discord == "connected" {
				ink = t.Accent
			}
			dot(c, ink)
		}
		ui.Text(c, a.connection()).FontSize(11).FontWeight(600).TextColor(t.TextMuted).SingleLine().Grow(1).MinWidth(0)
		if selected != nil && selected.StartedAt > 0 {
			time := elapsed(selected.StartedAt)
			if a.prefs.Skin == pagerSkin {
				ui.Box(c).Size(float32(len(time))*9, 14).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) { drawPagerTime(p, r, time, t.Text) })
			} else {
				ui.Text(c, time).FontSize(12).Font("monospace").TextColor(t.Accent).SingleLine().Shrink(0)
			}
		}
	})
	if a.prefs.Skin == orbitSkin {
		ui.Text(c, name).SingleLine().FontSize(15).FontWeight(700).Tooltip(name)
		return
	}
	ui.Row(c).AlignItems(ui.Center).Gap(10).Shrink(0).Children(func() {
		switch {
		case selected != nil:
			a.sessionMark(c, selected.agent(), 32, t.Accent, true, t.Dark)
		case a.prefs.Skin == pagerSkin:
			ui.Box(c).Size(40, 32).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) { drawPagerBot(p, r, t.Text, a.running()) })
		case a.prefs.Skin == canopySkin:
			ui.Icon(c, skinSymbols["leaf"]).Size(31, 31).Shrink(0).TextColor(t.Accent)
		default:
			ui.Icon(c, skinSymbols["meters"]).Size(32, 32).Shrink(0).TextColor(t.Accent)
		}
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			ui.Text(c, name).Tooltip(name).FontSize(19).FontWeight(750).SingleLine()
			if detail != "" {
				ui.Text(c, detail).Tooltip(detail).TextColor(t.TextMuted).FontSize(12).SingleLine()
			}
		})
	})
}

func (a *nativeApp) traySources(c *ui.Context) {
	t := c.Theme()
	ui.Row(c).AlignItems(ui.Center).Gap(6).Shrink(0).Children(func() {
		ui.Text(c, a.t("Activity source")).FontSize(12).FontWeight(650).Grow(1).SingleLine()
		label := "Auto"
		if a.pinned() {
			label = "Resume auto"
		}
		b := ui.ButtonBase(c.Key("tray-auto")).Label(a.t("Use automatic")).Tooltip(a.t("Shows the most recently active working session")).
			Gap(5).Radius(t.Radius).Center().Padding(5, 9).Disabled(a.busy || !a.running())
		fg := t.Accent
		if !a.pinned() {
			b.Background(t.Accent)
			fg = t.AccentText
		} else {
			b.Background(t.Surface).Border(1, t.Accent)
			b.Cursor(ui.CursorPointer).OnClick(a.toggleAuto)
			if b.Hovered() {
				b.Background(t.SurfaceHover)
			}
		}
		b.Children(func() {
			ui.Icon(c, a.skinSymbol("refresh")).Size(13, 13).TextColor(fg)
			ui.Text(c, a.t(label)).FontSize(11).FontWeight(650).TextColor(fg).SingleLine()
		})
	})
	a.sourceList(c, t.Text, t.Accent, true)
	if msg := a.skinError(); msg != "" {
		ui.Text(c, msg).MaxLines(2).Tooltip(msg).TextColor(t.Danger).FontSize(11).Role(ui.RoleAlert).Shrink(0)
	}
}

func (a *nativeApp) traySource(c *ui.Context, s session, name, title string, sel bool) {
	t := c.Theme()
	ui.Column(c).Grow(1).MinWidth(0).Gap(4).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(4).Children(func() {
			ui.Text(c, name).FontSize(13).FontWeight(680).Grow(1).MinWidth(0).SingleLine()
			if sel {
				label := "Showing"
				if a.pinned() {
					label = "Pinned"
				}
				ui.Text(c, a.t(label)).TextColor(t.Accent).FontWeight(600).FontSize(10).Shrink(0)
			}
		})
		ui.Row(c).AlignItems(ui.Center).Gap(7).Children(func() {
			ui.Text(c, title).SingleLine().Grow(1).MinWidth(0).FontSize(11).TextColor(t.TextMuted)
			ui.Text(c, a.t(stateLabels[s.State])).TextColor(t.TextMuted).FontSize(10).Shrink(0).SingleLine()
		})
	})
}

// The two modules are connected only at the patch leads. Leave the gap
// open to the desktop, as in the full Signal desk.
func (a *nativeApp) signalTray(c *ui.Context, w, h float32) {
	t := c.Theme()
	shell := ui.Hex("#29272a")
	accent := ui.Hex("#ff923f")
	if pack := a.userSkins[a.prefs.Skin]; pack != nil {
		shell = ui.Hex(pack.Header)
		accent = ui.Hex(pack.Accent)
	}
	mask := a.trayInput.building
	x := float32(7)
	width := w - 2*x
	for _, cx := range []float32{w * .22, w * .78} {
		mask.round(cx-5, 102, 10, 37, 4)
		ui.Box(c).Absolute().Left(cx-5).Top(102).Size(10, 37).Border(2, shell).Background(accent)
	}
	mask.round(x, 4, width, 108, 17)
	ui.Box(c).Absolute().Left(x).Top(4).Size(width, 108).Radius(17).Background(shell).Border(1, shell)
	screen := ui.LightTheme().WithAccent(ui.Hex("#632a11"))
	screen.Text = ui.Hex("#241f1e")
	screen.TextMuted = ui.Hex("#47200e")
	if int(accent.R)*3+int(accent.G)*6+int(accent.B) < 1250 {
		screen = ui.DarkTheme().WithAccent(ui.Hex("#ffffff"))
	}
	screen.Font = t.Font
	ui.Themed(c, screen).Absolute().Left(x+11).Top(15).Size(width-22, 86).Radius(9).Background(accent).InsetShadow(0, 2, 4, 0, ui.RGBA(0, 0, 0, .35)).Children(func() {
		ui.Column(c).Fill().Padding(10, 15).Justify(ui.Center).Children(func() { a.trayNow(c) })
	})
	mask.round(x, 131, width, h-139, 17)
	ui.Column(c).Absolute().Left(x).Top(131).Size(width, h-139).Radius(17).Background(t.Background).Border(1, t.Border).Padding(14, 14, 18, 14).Gap(10).Children(func() {
		a.traySources(c)
		ui.Divider(c)
		ui.Row(c).Gap(12).Shrink(0).Children(func() {
			for i := range 2 {
				label, disabled, click := a.trayAction(i)
				b := ui.ButtonBase(c.Key(label)).Label(label).Disabled(disabled).Center().Height(35).Grow(1)
				base, ink := t.Surface, t.Text
				if i == 1 {
					base, ink = accent, screen.Text
				}
				a.trayLegend(c, tactile(b, base, ink, 6), label, ink, (width-42)/2, click)
			}
		})
	})
}
