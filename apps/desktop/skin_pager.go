package main

import (
	"fmt"
	"slices"
	"sync"

	"github.com/egoist/mygo/ui"
)

var pagerArt = sync.OnceValue(func() *cutout { return mustCutout("skins/pager.webp") })

// Browse by stable key. New activity can change the sort order between
// key presses. A disappearing preview returns to the live page.
func (a *nativeApp) pagerIndex(list []session) int {
	if a.windowPreview != "" {
		if i := slices.IndexFunc(list, func(s session) bool { return s.Key == a.windowPreview }); i >= 0 {
			return i
		}
		a.windowPreview = ""
	}
	if a.running() && a.data.Status.Selected != nil {
		return slices.IndexFunc(list, func(s session) bool { return s.Key == *a.data.Status.Selected })
	}
	return -1
}

func (a *nativeApp) pagerView(c *ui.Context, r ui.Rect) {
	// All coordinates refer to the 1536 x 1024 shell. The labels sit on
	// the five molded keys, with only the pressed/hovered state painted.
	s := a.mount(c, r, pagerArt())
	x, y, k := s.x, s.y, s.k
	a.shellWindows(c, s, centers{{302, 164}, {382, 164}, {461, 164}}, 54, ui.Hex("#deffed"))
	list := a.sessions()
	index := a.pagerIndex(list)
	preview := a.windowPreview != ""
	var page *session
	title, detail := a.skinTitle()
	if index >= 0 {
		page = &list[index]
		if preview || a.data.Status.Activity == nil {
			title = a.agentLabel(page.agent())
			detail = a.sessionTitle(*page)
			if state := stateLabels[page.State]; state != "" {
				detail += " · " + a.t(state)
			}
		}
	}
	locked := page != nil && a.pinned() && *a.data.Status.Pinned == page.Key
	ink := ui.Hex("#183819")
	lcd := ui.Hex("#bdeb99")
	place := func(e ui.Element, left, top, width, height float32) ui.Element {
		return e.Absolute().Left(x+k*left).Top(y+k*top).Size(k*width, k*height)
	}
	status := a.connection()
	if !a.running() {
		status = "PRESENCE"
	}
	connected := a.running() && a.data.Status.Discord == "connected"
	if a.data == nil {
		status = a.t("Connecting to the local service…")
	}
	if connected && a.data.Status.Activity != nil && a.data.Status.ActivityAcknowledged != nil && *a.data.Status.ActivityAcknowledged {
		status = a.t("Synced to Discord")
	}
	if preview {
		status = a.t("Session preview")
	}
	place(ui.Row(c), 215, 271, 605, 59).AlignItems(ui.Center).Gap(19 * k).Children(func() {
		ui.Box(c).Size(k*58, k*44).Shrink(0).Draw(func(p *ui.Painter, b ui.Rect) {
			for i := range 4 {
				height := k * (14 + float32(i)*10)
				color := ink
				if !connected && i > 0 {
					color = ink.Alpha(.19)
				}
				p.Fill(ui.Rect{X: b.X + float32(i)*k*15, Y: b.Y + b.H - height, W: k * 10, H: height}, color, 0)
			}
		})
		ui.Text(c, status).SingleLine().FontSize(max(10.5, 32*k)).FontWeight(660).TextColor(ink)
	})
	// A dedicated automatic mode key stays available during preview.
	mode := a.t("Auto")
	if a.pinned() {
		mode = a.t("Pinned")
	}
	if !a.running() {
		mode = "– – –"
	}
	var badge ui.Element
	if !locked && a.running() {
		action := ui.ButtonBase(c.Key("pager-auto")).Label(a.t("Use automatic")).Tooltip(a.t("Use automatic")).Disabled(a.busy)
		action.OnClick(func() { a.windowPreview = ""; a.toggleAuto() })
		badge = action
		if a.pinned() {
			if k >= .4 {
				mode = a.t("Resume auto")
			} else {
				mode = a.t("Auto")
			}
		}
	} else {
		badge = ui.Box(c)
	}
	bg, fg := ink, lcd
	if !a.running() {
		bg, fg = ink.Alpha(.10), ink
	}
	if badge.Hovered() {
		bg = bg.Mix(fg, .19)
	}
	place(badge, 814, 273, 213, 55).Center().Radius(5 * k).Background(bg).Children(func() {
		ui.Text(c, mode).Font("monospace").FontSize(max(10, 26*k)).TextColor(fg).FontWeight(670).SingleLine()
	})
	count := fmt.Sprintf("%02d/%02d", index+1, len(list))
	counter := place(ui.ButtonBase(c.Key("pager-count")), 1048, 273, 221, 55).Center().Radius(5 * k).Gap(13 * k).Label(a.t("All sessions")).Tooltip(a.t("All sessions")).Disabled(len(list) == 0)
	if counter.Hovered() {
		counter.Background(ink.Alpha(.15))
	}
	counter.Children(func() {
		ui.Box(c).Size(51*k, 36*k).Border(4*k, ink).Draw(func(p *ui.Painter, r ui.Rect) {
			for i := range 6 {
				offset := float32(i) * k * 4
				y := r.Y + (4+float32(i)*3)*k
				p.Fill(ui.Rect{X: r.X + offset, Y: y, W: 6 * k, H: 5 * k}, ink, 0)
				p.Fill(ui.Rect{X: r.X + r.W - offset - 6*k, Y: y, W: 6 * k, H: 5 * k}, ink, 0)
			}
		})
		ui.Text(c, count).Font("monospace").FontSize(max(10, 34*k)).FontWeight(700).TextColor(ink).SingleLine()
	}).OnClick(func() { a.windowPreview = ""; a.sessionsOpen = true })
	place(ui.Box(c), 215, 348, 1045, 4).Background(ink.Alpha(.62))
	face := place(ui.Box(c), 212, 396, 167, 134)
	if page == nil {
		face.Draw(func(p *ui.Painter, r ui.Rect) { drawPagerBot(p, r, ink, connected) })
	} else {
		face.Center().Children(func() {
			a.sessionMark(c, page.agent(), 134*k, ink, a.data.Status.Selected != nil && *a.data.Status.Selected == page.Key, false)
		})
	}
	titleWidth := float32(845)
	if page != nil && page.StartedAt > 0 {
		timer := elapsed(page.StartedAt)
		timerWidth := float32(len(timer)) * 34
		titleWidth -= timerWidth + 18
		place(ui.Box(c), 1260-timerWidth, 402, timerWidth, 50).Draw(func(p *ui.Painter, b ui.Rect) { drawPagerTime(p, b, timer, ink) })
	}
	titleSize := 74 * k
	if width, _ := c.MeasureText(0, ui.Span{Text: title, Font: "monospace", Size: titleSize, Weight: 740}); width > titleWidth*k {
		titleSize = max(42*k, titleSize*(titleWidth-10)*k/width)
	}
	place(ui.Column(c), 419, 368, titleWidth, 108).Justify(ui.Center).Children(func() {
		ui.Text(c, title).SingleLine().Font("monospace").FontWeight(740).FontSize(titleSize).TextColor(ink).Tooltip(title)
	})
	place(ui.Column(c), 421, 477, 842, 75).Justify(ui.Center).Children(func() {
		ui.Text(c, detail).MaxLines(2).FontSize(max(10.5, 32*k)).FontWeight(580).TextColor(ink).Tooltip(detail)
	})

	key := func(i int, label, caption, icon string, disabled bool, action func()) {
		left := [5]float32{155, 397, 635, 879, 1120}[i]
		b := s.key(c, fmt.Sprint(i), label, left+108, 719, 216, 102, 46, disabled).Gap(9 * k)
		if k < .4 && a.prefs.Language == languageEnglish {
			// Retain the full action in the tooltip and accessibility label.
			switch caption {
			case "Start sharing":
				caption = "Start"
			case "Stop sharing":
				caption = "Stop"
			case "Resume auto":
				caption = "Auto"
			case "Connect agent":
				caption = "Set up"
			case "All sessions":
				caption = "Sessions"
			}
		}
		if i == 0 {
			b.Cursor(ui.CursorPointer).Tooltip(a.skinSwitchHint())
		}
		tint := ui.Hex("#f5f5e9")
		if i == 2 {
			tint = ui.Hex("#442108")
		}
		if disabled {
			tint = tint.Alpha(.43)
		}
		b.Children(func() {
			if icon != "" {
				ui.Icon(c, icons[icon]).Size(max(11, 35*k), max(11, 35*k)).TextColor(tint)
			}
			size := max(10.5, 27*k)
			if width, _ := c.MeasureText(0, ui.Span{Text: caption, Size: size, Weight: 670}); width > 184*k && icon == "" {
				size *= 184 * k / width
			}
			ui.Text(c, caption).FontSize(size).FontWeight(670).SingleLine().TextColor(tint)
		}).OnClick(action)
	}
	turn := func(step int) {
		if len(list) == 0 {
			return
		}
		next := (index + step + len(list)) % len(list)
		if index < 0 && step < 0 {
			next = len(list) - 1
		}
		a.windowPreview = list[next].Key
		if a.data.Status.Selected != nil && *a.data.Status.Selected == a.windowPreview {
			a.windowPreview = ""
		}
	}
	key(0, a.t("Skins & settings"), a.t("Skins"), "adjust", false, func() { a.toolsOpen = true })
	key(1, a.t("Previous session"), "◀ "+a.t("Prev"), "", len(list) == 0 || len(list) == 1 && index == 0 || a.busy, func() { turn(-1) })
	switch {
	case locked:
		key(2, a.t("Use automatic"), a.t("Resume auto"), "", a.busy, func() { a.windowPreview = ""; a.toggleAuto() })
	case page != nil:
		key(2, a.t("Pin %s: %s", a.agentLabel(page.agent()), a.sessionTitle(*page)), a.t("Pin"), "pin", a.busy, func() { a.pinSession(*page); a.windowPreview = "" })
	case len(list) > 0:
		key(2, a.t("All sessions"), a.t("All sessions"), "", false, func() { a.sessionsOpen = true })
	default:
		key(2, a.t("Set up an agent"), a.t("Connect agent"), "", false, func() { a.openPage("Agents") })
	}
	key(3, a.t("Next session"), a.t("Next")+" ▶", "", len(list) == 0 || len(list) == 1 && index == 0 || a.busy, func() { turn(1) })
	key(4, a.toggleLabel(), a.toggleLabel(), "", a.busy || a.data == nil, func() { a.windowPreview = ""; a.power() })
}

// A monochrome, low-resolution counterpart of the Presence antenna mascot.
func drawPagerBot(p *ui.Painter, b ui.Rect, color ui.Color, online bool) {
	pixels := []string{
		"             ##   ",
		"             ##   ",
		"            #     ",
		"    ##########    ",
		"  ##############  ",
		" ##            ## ",
		"##   ##    ##   ##",
		"##   ##    ##   ##",
		"##   ##    ##   ##",
		"##              ##",
		" ################ ",
		"  ##############  ",
		"   ####           ",
		"   ##             ",
	}
	for row, line := range pixels {
		for col, v := range line {
			if v != '#' || !online && (row == 6 || row == 7) && col > 2 && col < 15 {
				continue
			}
			p.Fill(ui.Rect{X: b.X + float32(col)*b.W/18, Y: b.Y + float32(row)*b.H/14, W: b.W/18 + .2, H: b.H/14 + .2}, color, 0)
		}
	}
}

func drawPagerTime(p *ui.Painter, b ui.Rect, text string, ink ui.Color) {
	digits := [10]byte{0x3f, 0x06, 0x5b, 0x4f, 0x66, 0x6d, 0x7d, 0x07, 0x7f, 0x6f}
	unit := b.H / 50
	for i, d := range text {
		x := b.X + float32(i)*34*unit
		fill := func(x1, y1, w, h float32, tint ui.Color) {
			p.Fill(ui.Rect{X: x + x1*unit, Y: b.Y + y1*unit, W: w * unit, H: h * unit}, tint, unit)
		}
		if d == ':' {
			fill(10, 12, 6, 6, ink)
			fill(10, 32, 6, 6, ink)
			continue
		}
		for bit, v := range [7][4]float32{{4, 0, 19, 5}, {22, 4, 5, 19}, {22, 27, 5, 19}, {4, 45, 19, 5}, {0, 27, 5, 19}, {0, 4, 5, 19}, {4, 22, 19, 5}} {
			tint := ink
			if digits[d-'0']&(1<<bit) == 0 {
				tint = ink.Alpha(.08)
			}
			fill(v[0], v[1], v[2], v[3], tint)
		}
	}
}
