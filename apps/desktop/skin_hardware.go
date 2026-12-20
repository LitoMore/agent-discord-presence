package main

import (
	"runtime"
	"strconv"

	"github.com/egoist/mygo/ui"
)

// The shell is a single, illuminated object. All coordinates below refer to
// its source pixels. Fit the art, labels, and input mask with one transform.
type shell struct {
	x, y, k float32
	art     *cutout
}

func (a *nativeApp) mount(c *ui.Context, area ui.Rect, art *cutout) shell {
	return a.input.mount(c, area, art, 16, 8)
}

func (in *skinInput) mount(c *ui.Context, area ui.Rect, art *cutout, marginX, marginY float32) shell {
	iw, ih := art.bitmap.Size()
	w, h := float32(iw), float32(ih)
	k := min((area.W-2*marginX)/w, (area.H-2*marginY)/h)
	s := shell{area.X + (area.W-w*k)/2, area.Y + (area.H-h*k)/2, k, art}
	in.skinArt(c, art, s.x, s.y, w*k, h*k)
	return s
}

// Key faces, bezels, highlights and cast shadows are already in the art.
// Only the legends and interaction lighting belong to the UI. Resting keys
// have no background. Let the shell mask own the silhouette at all times.
func (s shell) key(c *ui.Context, id, label string, cx, cy, width, height, rad float32, disabled bool) ui.Element {
	w, h := width*s.k, height*s.k
	x, y := s.x+cx*s.k-w/2, s.y+cy*s.k-h/2
	b := ui.ButtonBase(c.Key(id)).Absolute().Left(x).Top(y).Size(w, h).Center().Radius(rad * s.k).Label(label).Tooltip(label).Disabled(disabled)
	b.HitTest(roundedHit(rad * s.k))
	if !disabled {
		switch {
		case b.Pressed():
			b.InsetShadow(0, 3, 4, 1, ui.RGBA(0, 0, 0, .55)).Background(ui.RGBA(0, 0, 0, .22)).Translate(0, 1)
		case b.Hovered():
			b.InsetShadow(0, 1, 4, 1, ui.RGBA(255, 251, 222, .42)).Background(ui.RGBA(255, 255, 255, .1))
		}
	}
	return b
}

func roundedHit(r float32) func(float32, float32, ui.Rect) bool {
	return func(x, y float32, box ui.Rect) bool {
		radius := min(r, box.W/2, box.H/2)
		dx := max(box.X+radius-x, x-box.X-box.W+radius, 0)
		dy := max(box.Y+radius-y, y-box.Y-box.H+radius, 0)
		return box.Contains(x, y) && dx*dx+dy*dy <= radius*radius
	}
}

type centers [3][2]float32

func (a *nativeApp) shellWindows(c *ui.Context, s shell, keys centers, d float32, ink ui.Color) {
	if runtime.GOOS != "darwin" {
		return
	}
	for i, pt := range keys {
		label := a.t(windowLabels[i])
		// The smallest controls keep a slightly wider hit target than the ink.
		target := max(d, 18/s.k)
		if a.prefs.Skin == laserSkin {
			target = min(target, 44)
		}
		b := s.key(c, "window-"+windowLabels[i], label, pt[0], pt[1], target, target, target/2, false)
		tint := ink
		if i == 0 && b.Hovered() {
			tint = ui.Hex("#ff9783")
		}
		size := max(9, min(d*s.k*.51, 21))
		b.Children(func() { ui.Icon(c, windowSymbols[i]).Size(size, size).TextColor(tint) }).OnClick(func() { a.windowAction(i) })
	}
}

// The charm, mounts and key face are part of the shell image. Only the
// localized legend changes. Follow the art's alpha, including chain gaps.
func (a *nativeApp) charmSwitch(c *ui.Context, s shell, box ui.Rect, textX, textY float32, ink ui.Color) {
	b := ui.ButtonBase(c.Key("tools")).Absolute().Left(s.x+box.X*s.k).Top(s.y+box.Y*s.k).
		Size(box.W*s.k, box.H*s.k).Cursor(ui.CursorPointer).Label(a.t("Skins & settings")).Tooltip(a.skinSwitchHint())
	b.HitTest(func(x, y float32, _ ui.Rect) bool {
		u, v := (x-s.x)/s.k, (y-s.y)/s.k
		// Keep the adjacent wooden boards and the roof draggable.
		if a.prefs.Skin == canopySkin && v < 1105 && (u < 1029 || u > 1134) {
			return false
		}
		return s.art.alpha.AlphaAt(int(u), int(v)).A >= 51
	})
	b.Children(func() {
		size := max(12, min(21, 27*s.k))
		if b.Hovered() {
			ink = ui.Hex("#ffffff")
			size *= 1.07
		}
		line := ui.Row(c).Absolute().Left((textX-box.X-74)*s.k).Top((textY-box.Y-29)*s.k).Size(148*s.k, 58*s.k).Center().IgnoreInput(true)
		if b.Pressed() {
			line.Translate(0, 1.5)
			ink = ink.Alpha(.78)
		}
		uiLabel := a.t("Skins")
		line.Children(func() { ui.Text(c, uiLabel).SingleLine().FontSize(size).FontWeight(700).TextColor(ink) })
	}).OnClick(func() { a.toolsOpen = true })
}

func (a *nativeApp) ejectSwitch(c *ui.Context, s shell) {
	b := s.key(c, "tools", a.t("Skins & settings"), 750, 841, 100, 59, 29, false)
	ink := ui.Hex("#322727")
	b.Cursor(ui.CursorPointer).Tooltip(a.skinSwitchHint()).Gap(3 * s.k).Children(func() {
		size := min(17, max(10, 25*s.k))
		if a.prefs.Language == languageChinese && s.k >= .4 || s.k >= .65 {
			ui.Icon(c, ejectSymbol).Size(size, size).TextColor(ink)
		}
		ui.Text(c, a.t("Skins")).FontWeight(720).FontSize(size).TextColor(ink).SingleLine()
	}).OnClick(func() { a.toolsOpen = true })
}

var ejectSymbol = symbol("M2 15L12 4L22 15ZM2 17H22V20H2Z")

// Three sockets have fixed positions even when the live session list changes.
// With overflow, the last socket opens a chooser rather than hiding sessions.
func (a *nativeApp) shellSessions(c *ui.Context, s shell, keys centers, d float32, fg, accent ui.Color) {
	list := a.sessions()
	if len(list) == 0 {
		if a.running() {
			p := keys[0]
			b := s.key(c, "setup", a.t("Set up an agent"), p[0], p[1], d, d, d/2, false)
			b.Children(func() { ui.Text(c, "+").TextColor(fg).FontSize(d * s.k * .53).FontWeight(650) }).OnClick(func() { a.openPage("Agents") })
		}
		return
	}
	for i, session := range list[:min(len(list), len(keys))] {
		more := i == len(keys)-1 && len(list) > len(keys)
		active := !more && a.data.Status.Selected != nil && *a.data.Status.Selected == session.Key
		tint := fg
		label := a.t("Pin %s: %s", a.agentLabel(session.agent()), a.sessionTitle(session))
		if more {
			label = a.t("All sessions")
		}
		if active {
			tint = accent
		}
		p := keys[i]
		b := s.key(c, "key-"+session.Key, label, p[0], p[1], d, d, d/2, a.busy)
		b.Children(func() {
			if more {
				ui.Text(c, "+"+strconv.Itoa(len(list)-i)).FontSize(d * s.k * .34).FontWeight(700).TextColor(tint)
			} else {
				a.sessionMark(c, session.agent(), d*s.k*.63, tint, active, true)
				if active {
					ui.Box(c).Absolute().Left(d*s.k*.41).Bottom(d*s.k*.085).Size(d*s.k*.18, 2.5).Radius(2).Background(tint)
				}
			}
		}).OnClick(func() {
			if more {
				a.sessionsOpen = true
			} else {
				a.pinSession(session)
			}
		})
	}
}

func (a *nativeApp) shellLegend(c *ui.Context, s shell, cx, cy, w, h, r float32, ink ui.Color, automatic bool) {
	label, caption, icon := a.toggleLabel(), a.toggleLabel(), "radio"
	action := a.power
	disabled := a.busy || a.data == nil
	if automatic {
		label, caption, icon = a.t("Use automatic"), a.t("Auto"), "refresh"
		action = a.toggleAuto
		disabled = a.busy || !a.running()
	}
	b := s.key(c, icon, label, cx, cy, w, h, r, disabled)
	if disabled {
		ink = ink.Alpha(.5)
	}
	size := max(10.5, min(18, 25*s.k))
	textW, _ := c.MeasureText(0, ui.Span{Text: caption, Size: size, Weight: 660})
	if textW > w*s.k*.84 {
		size *= w * s.k * .84 / textW
	}
	b.Gap(5).Children(func() {
		if textW+size*1.35+6 < w*s.k*.89 {
			ui.Icon(c, a.skinSymbol(icon)).Size(size*1.22, size*1.22).TextColor(ink)
		}
		ui.Text(c, caption).SingleLine().FontWeight(660).FontSize(size).TextColor(ink)
	}).OnClick(action)
}

func (a *nativeApp) orbitView(c *ui.Context, r ui.Rect) {
	s := a.mount(c, r, orbitArt())
	green, white := ui.Hex("#ccff52"), ui.Hex("#f4ecff")
	a.shellWindows(c, s, centers{{630, 656}, {736, 645}, {842, 629}}, 51, white)
	a.charmSwitch(c, s, ui.Rect{X: 1189, Y: 8, W: 258, H: 280}, 1318, 231, green)
	a.shellSessions(c, s, centers{{231, 350}, {181, 488}, {213, 632}}, 115, white, green)
	a.shellLegend(c, s, 1308, 665, 273, 96, 48, white, true)
	d := 155 * s.k
	label := a.toggleLabel()
	power := s.key(c, "radio", label, 1315, 463, 155, 155, 77, a.busy || a.data == nil)
	power.Children(func() {
		ui.Column(c).Center().Gap(3).Children(func() {
			ui.Icon(c, a.skinSymbol("radio")).Size(d*.29, d*.29).TextColor(green)
			caption := label
			if d < 72 && a.prefs.Language == languageEnglish {
				if a.running() {
					caption = "Stop"
				} else {
					caption = "Start"
				}
			}
			ui.Text(c, caption).FontSize(max(10, min(15, d*.139))).FontWeight(660).TextColor(white).MaxWidth(d * .86).TextAlign(ui.Center).MaxLines(2)
		})
	}).OnClick(a.power)
	title, sub := a.skinTitle()
	ui.Column(c).Absolute().Left(s.x+s.k*312).Top(s.y+s.k*814).Size(s.k*910, s.k*162).Center().Gap(2).Children(func() {
		a.skinStatus(c, green, max(10, min(12, 27*s.k)))
		ui.Text(c, title).FontWeight(680).FontSize(min(32, 45*s.k)).TextColor(white).SingleLine().Tooltip(title)
		if sub != "" {
			ui.Text(c, sub).SingleLine().FontSize(max(10.5, min(16, 27*s.k))).TextColor(white.Alpha(.9)).Tooltip(sub)
		}
	})
}

func (a *nativeApp) canopyView(c *ui.Context, r ui.Rect) {
	s := a.mount(c, r, canopyArt())
	cream, gold := ui.Hex("#fff7d4"), ui.Hex("#ffcc62")
	a.shellWindows(c, s, centers{{636, 395}, {713, 395}, {789, 395}}, 56, cream)
	a.charmSwitch(c, s, ui.Rect{X: 989, Y: 912, W: 182, H: 296}, 1077, 1161, cream)
	a.shellSessions(c, s, centers{{201, 1115}, {363, 1115}, {524, 1114}}, 134, cream, gold)
	a.shellLegend(c, s, 836, 1051, 318, 81, 30, cream, true)
	a.shellLegend(c, s, 818, 1166, 298, 81, 30, cream, false)
	title, sub := a.skinTitle()
	ui.Column(c).Absolute().Left(s.x+s.k*425).Top(s.y+s.k*466).Size(s.k*482, s.k*142).Center().Gap(1).Children(func() {
		a.skinStatus(c, gold, max(10, min(12, 27*s.k)))
		ui.Text(c, title).FontSize(min(28, s.k*44)).FontWeight(670).TextColor(cream).SingleLine().Tooltip(title)
		if sub != "" {
			ui.Text(c, sub).FontSize(max(10.5, min(15, s.k*25))).TextColor(cream).SingleLine().Tooltip(sub)
		}
	})
}
