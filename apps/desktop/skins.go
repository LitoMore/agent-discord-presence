package main

import (
	"maps"
	"math"
	"slices"
	"sync"

	"github.com/egoist/mygo/ui"
)

const (
	defaultSkin = "Default"
	legacySkin  = "Classic"
	pagerSkin   = "Pocket pager"
	laserSkin   = "Laser pop"
	canopySkin  = "Canopy FM"
	orbitSkin   = "Orbital radio"
	signalSkin  = "Signal desk"
	litoSkin    = "LitoMore Live"
)

var skins = []string{defaultSkin, pagerSkin, laserSkin, canopySkin, orbitSkin, signalSkin, litoSkin}

// Skins only change the local controls. Never substitute skin art for an
// activity asset or make a service request when the user changes skins.
func currentSkinName(name string) string {
	if name == legacySkin {
		return defaultSkin
	}
	return name
}

func (a *nativeApp) validSkin(name string) string {
	if slices.Contains(skins, name) || a.userSkins[name] != nil {
		return name
	}
	return defaultSkin
}

var orbitArt = sync.OnceValue(func() *cutout { return mustCutout("skins/orbit.webp") })

func (a *nativeApp) applySkin() {
	a.windowPreview = ""
	a.skinMarks = nil
	a.toolsOpen, a.sessionsOpen = false, false
	a.resetInput()
	img, err := a.loadSkinImage(a.prefs.Skin)
	if err != nil {
		a.skinWarning = err.Error()
		a.prefs.Skin = defaultSkin
	}
	a.skinImage = img
	a.retireStaleTray()
	if frame, ok := trayFrames[a.prefs.Skin]; ok && a.live {
		// Decode the selected shell off the UI thread, before its first click.
		go frame.art()
	}
	a.validateIcons()
	a.syncIcons()
	a.resizeForSkin()
	if w := a.bridge.main; w != nil {
		syncSkinWindowAppearance(w, a.validSkin(a.prefs.Skin) != defaultSkin)
	}
}

func (a *nativeApp) skinPicker(c *ui.Context) {
	skin := a.validSkin(a.prefs.Skin)
	names := append(slices.Clone(skins), slices.Sorted(maps.Keys(a.userSkins))...)
	var caption ui.Element
	if a.prefs.Skin == defaultSkin {
		caption = ui.Text(c, a.t("Window skin")).FontSize(12).FontWeight(550)
	}
	picker := a.selectValue(c.Key("skin-picker"), &skin, names).MaxWidth(187).Tooltip(a.t("Window skin"))
	if a.prefs.Skin == defaultSkin {
		picker.LabelledBy(caption)
	} else {
		picker.Label(a.t("Window skin"))
	}
	if picker.Changed() {
		a.prefs.Skin = skin
		a.applySkin()
		a.savePreferences()
	}
}

func (a *nativeApp) openPage(page string) {
	a.toolsOpen, a.sessionsOpen = false, false
	if a.page == page {
		return
	}
	a.page = page
	a.resizeForSkin()
	a.notice = ""
	a.edit = nil
}

func (a *nativeApp) skinView(c *ui.Context) {
	w, h := c.Size()
	skin := a.prefs.Skin
	pack := a.userSkins[skin]
	a.beginShape(w, h, pack, c.TitleBar())
	head := float32(12)
	if skin == signalSkin {
		head = 64
	}
	if pack != nil && pack.Chrome == nil {
		head = 50
	}
	if !windowChrome.skinControls {
		head += 42
	}
	if msg := a.skinError(); msg != "" {
		if pack == nil && skin != signalSkin && h < 600 {
			ui.Text(c, msg).Absolute().Left(12).Right(12).Top(head).Height(24).Padding(4, 8).SingleLine().Tooltip(msg).Background(ui.Hex("#842643")).TextColor(ui.Hex("#ffffff")).Radius(6).FontSize(11).Role(ui.RoleAlert)
			a.input.building.round(12, head, w-24, 24, 6)
			head += 24
		} else {
			head = max(head, 48)
			a.input.building.round(24, head, w-48, 45, 8)
			ui.Text(c, msg).Absolute().Left(24).Right(24).Top(head).Padding(7, 12).MaxLines(2).Tooltip(msg).Background(ui.Hex("#842643")).TextColor(ui.Hex("#ffffff")).Radius(8).FontSize(12).Role(ui.RoleAlert)
			head += 49
		}
	}
	area := ui.Rect{X: 0, Y: head, W: w, H: h - head}
	if pack != nil {
		a.packView(c, area, pack)
		return
	}
	switch skin {
	case pagerSkin:
		a.pagerView(c, area)
	case laserSkin:
		a.laserView(c, area)
	case canopySkin:
		a.canopyView(c, area)
	case orbitSkin:
		a.orbitView(c, area)
	case signalSkin:
		a.signalView(c, area)
	case litoSkin:
		a.litoView(c, area)
	}
}

func (a *nativeApp) skinError() string {
	if a.err != "" {
		return a.t(a.err)
	}
	if a.data == nil {
		return ""
	}
	if a.data.ConfigurationError != nil {
		return a.t("Configuration file error: %s", *a.data.ConfigurationError)
	}
	if a.data.ServiceError != nil {
		return *a.data.ServiceError
	}
	if a.running() && a.data.Status.SettingsError != nil {
		return a.t("The service is using its last valid configuration.")
	}
	return ""
}

func (a *nativeApp) skinStatus(c *ui.Context, fg ui.Color, size float32) {
	label := a.connection()
	color := fg.Alpha(.6)
	if a.running() && a.data.Status.Discord == "connected" {
		st := a.data.Status
		if st.Activity != nil && st.ActivityAcknowledged != nil && *st.ActivityAcknowledged {
			label = a.t("Synced to Discord")
		}
		color = ui.Hex("#29c78e")
	}
	ui.Row(c).AlignItems(ui.Center).Gap(7).Children(func() {
		dot(c, color)
		if a.pinned() {
			label += " · " + a.t("Pinned")
		}
		ui.Text(c, label).SingleLine().FontSize(size).FontWeight(500).TextColor(fg)
	})
}

func (a *nativeApp) skinPower(c *ui.Context, x, y, d float32, bg, fg ui.Color) {
	label := a.t("Start sharing")
	hint := a.t("Start service")
	if a.running() {
		label = a.t("Stop sharing")
		hint = a.t("Stop service")
	}
	a.input.building.round(x-d/2, y-d/2, d, d, d/2)
	b := ui.ButtonBase(c.Key("power")).Absolute().Left(x-d/2).Top(y-d/2).Size(d, d).Radius(d / 2).Center().Label(label).Tooltip(hint).Disabled(a.busy || a.data == nil)
	if b.Hovered() {
		b.Border(4, fg.Alpha(.82))
	} else {
		b.Border(2, fg.Alpha(.46))
	}
	tactile(b, bg, fg, d/2).Children(func() {
		ui.Column(c).Center().Gap(6).Children(func() {
			ui.Icon(c, a.skinSymbol("radio")).Size(25, 25).TextColor(fg)
			ui.Text(c, label).FontSize(11).FontWeight(650).TextColor(fg)
		})
	}).OnClick(a.power)
}

func (a *nativeApp) skinTitle() (string, string) {
	if a.data == nil {
		return "Presence", a.t("Connecting to the local service…")
	}
	if !a.running() {
		return a.t("Service stopped"), a.t("Start the service to receive activity from your agents.")
	}
	if act := a.data.Status.Activity; act != nil {
		sub := act.Details
		if act.State != "" {
			if sub != "" {
				sub += "  ·  "
			}
			sub += act.State
		}
		return act.Name, sub
	}
	return a.t("Waiting for an agent"), a.t("Connect an agent and start a task. Your session will appear here.")
}

func (a *nativeApp) skinOutput(c *ui.Context, fg ui.Color, size float32) {
	title, sub := a.skinTitle()
	a.skinStatus(c, fg, 12)
	ui.Text(c, title).FontWeight(700).FontSize(size).TextColor(fg).MaxLines(1).Tooltip(title).TextAlign(ui.Center)
	if sub != "" {
		ui.Text(c, sub).FontSize(14).TextColor(fg.Alpha(.87)).MaxLines(2).Tooltip(sub).TextAlign(ui.Center)
	}
}

func (a *nativeApp) autoButton(c *ui.Context, accent ui.Color) {
	active := !a.pinned()
	b := ui.ButtonBase(c.Key("auto")).FillWidth().Height(42).Padding(0, 13).Gap(8).Radius(11).AlignItems(ui.Center).
		Label(a.t("Use automatic")).Tooltip(a.t("Shows the most recently active working session")).Disabled(a.busy || !a.running())
	if active || b.Hovered() {
		b.Background(accent.Alpha(.12))
	} else {
		b.Border(1, accent.Alpha(.36))
	}
	b.Children(func() {
		ui.Icon(c, a.skinSymbol("refresh")).Size(16, 16).TextColor(accent)
		ui.Text(c, a.t("Auto")).FontSize(13).TextColor(accent).FontWeight(600).Grow(1)
		if active && a.running() {
			ui.Text(c, a.t("Enabled")).FontSize(11).TextColor(accent)
		}
	}).OnClick(a.toggleAuto)
}

func (a *nativeApp) sourceList(c *ui.Context, fg, accent ui.Color, compact bool) {
	list := a.sessions()
	if len(list) == 0 {
		ui.Column(c).Grow(1).Center().Gap(12).Children(func() {
			ui.Icon(c, a.skinSymbol("radio")).Size(32, 32).TextColor(fg.Alpha(.55))
			ui.Text(c, a.t("No active sessions")).TextColor(fg).FontSize(13)
			if a.running() {
				ui.Button(c, a.t("Set up an agent")).OnClick(func() {
					a.openPage("Agents")
					if a.bridge.main != nil && a.bridge.panel != nil && a.bridge.panel.IsVisible() {
						a.bridge.OpenMain()
					}
				})
			}
		})
		return
	}
	ui.Scroll(c.Key("sources")).Grow(1).MinHeight(0).Children(func() {
		gap := float32(8)
		if compact {
			gap = 4
		}
		ui.Column(c).Gap(gap).FillWidth().Children(func() {
			for _, s := range list {
				sel := a.data.Status.Selected != nil && *a.data.Status.Selected == s.Key
				name, title := a.agentLabel(s.agent()), a.sessionTitle(s)
				label := a.t("Pin %s: %s", name, title)
				b := ui.ButtonBase(c.Key(s.Key)).Label(label).Tooltip(title).Disabled(a.busy).Height(74).Radius(13).Padding(0, 12).AlignItems(ui.Center).Gap(11)
				if sel {
					b.Background(accent.Alpha(.12)).Border(1, accent.Alpha(.62))
				} else if b.Hovered() {
					b.Background(fg.Alpha(.1))
				} else {
					b.Background(fg.Alpha(.045))
				}
				switch a.skinMotif() {
				case litoSkin:
					b.Height(67).Radius(4).Cursor(ui.CursorPointer)
				case modMotif:
					b.Radius(4)
				case bowMotif:
					b.Radius(22)
				case fireflyMotif:
					b.Radius(24)
				}
				if compact {
					b.Height(54).Padding(0, 8).Gap(9).Radius(c.Theme().Radius).Cursor(ui.CursorPointer)
				}
				b.Children(func() {
					a.sourceMark(c, s.agent(), fg, accent, sel)
					if compact {
						a.traySource(c, s, name, title, sel)
						return
					}
					ui.Column(c).Grow(1).MinWidth(0).Gap(4).Children(func() {
						ui.Text(c, name).SingleLine().FontSize(14).FontWeight(630).TextColor(fg)
						ui.Text(c, title).SingleLine().FontSize(12).TextColor(fg.Alpha(.8))
						ui.Text(c, a.t(stateLabels[s.State])+" · "+elapsed(s.StartedAt)).SingleLine().FontSize(10).TextColor(fg.Alpha(.71))
					})
					if sel {
						tag := "Showing"
						if a.pinned() {
							tag = "Pinned"
						}
						ui.Text(c, a.t(tag)).FontSize(11).TextColor(accent).FontWeight(600)
					} else {
						ui.Icon(c, a.skinSymbol("pin")).Size(15, 15).TextColor(fg.Alpha(.7))
					}
				}).OnClick(func() {
					a.pinSession(s)
				})
			}
		})
	})
}

func (a *nativeApp) pinSession(s session) {
	a.sessionsOpen = false
	a.dispatch(map[string]any{"action": "pin", "key": s.Key}, "Session pinned.")
}

func (a *nativeApp) sources(c *ui.Context, fg, accent ui.Color) {
	head := ui.Text(c, a.t("Choose a session")).FontSize(18).FontWeight(650).TextColor(fg).SingleLine()
	if a.prefs.Skin == signalSkin {
		head.FontSize(15).MaxWidth(128)
	}
	if a.skinMotif() == modMotif {
		head.FontSize(15).MaxWidth(159)
	}
	a.autoButton(c, accent)
	a.sourceList(c, fg, accent, false)
	ui.Text(c, a.t("Choose a session to pin.")).FontSize(12).TextColor(fg.Alpha(.72))
}

func record(p *ui.Painter, r ui.Rect) {
	d := r.W
	p.FillConicGradient(r, ui.ConicGradient{Angle: 18, Stops: []ui.GradientStop{
		{Color: ui.Hex("#17171c"), At: 0}, {Color: ui.Hex("#555259"), At: .12}, {Color: ui.Hex("#101115"), At: .22},
		{Color: ui.Hex("#232225"), At: .48}, {Color: ui.Hex("#514c48"), At: .62}, {Color: ui.Hex("#131316"), At: .74}, {Color: ui.Hex("#17171c"), At: 1},
	}}, d/2)
	for pad := float32(7); pad < d*.31; pad += 3.4 {
		p.Stroke(ui.Rect{X: r.X + pad, Y: r.Y + pad, W: d - pad*2, H: d - pad*2}, ui.RGBA(0, 0, 0, .56), d/2-pad, .83)
	}
	for i := range 48 {
		ang := math.Pi * 2 * float64(i) / 48
		x, y := float32(math.Cos(ang)), float32(math.Sin(ang))
		p.Line(r.X+d*(.5+x*.135), r.Y+d*(.5+y*.135), r.X+d*(.5+x*.16), r.Y+d*(.5+y*.16), 2, ui.Hex("#ef6f43"))
	}
}

func (a *nativeApp) signalView(c *ui.Context, r ui.Rect) {
	ink, accent := ui.Hex("#272728"), ui.Hex("#aa3f10")
	side := r.W * .313
	mid := (r.Y + r.H/2) - 10
	lx := r.W*.04 + side
	rx := r.W - lx
	h := min(472, r.H-54)
	sessions := a.sessions()
	// The modules are connected by real, draggable cables. Generate each
	// cable's center line once for both the drawing and its input mask.
	center := r.W / 2
	a.input.building.round(r.W*.04, mid-h/2, side, h, 18)
	a.input.building.round(rx, mid-148, side, 296, 19)
	a.input.building.round(center, mid-4, rx-center, 8, 0)
	count := len(sessions)
	if count == 0 || count > 3 {
		count = 1
	}
	wires := make([]ui.Path, count)
	active := -1
	for i := range wires {
		y := mid
		if len(sessions) > 0 && len(sessions) <= 3 {
			y = mid - h/2 + 140 + float32(i)*82
			if a.data.Status.Selected != nil && *a.data.Status.Selected == sessions[i].Key {
				active = i
			}
		} else if a.selected() != nil {
			active = i
		}
		wires[i].MoveTo(lx, y)
		steps := int((center - lx) + max(mid-y, y-mid))
		for k := 1; k <= steps; k++ {
			t := float32(k) / float32(steps)
			u := t * t * (3 - 2*t)
			px, py := lx+t*(center-lx), y+(mid-y)*u
			wires[i].LineTo(px, py)
			a.input.building.round(px-4, py-4, 8, 8, 4)
		}
	}
	ui.Box(c).Absolute().Left(lx).Top(mid-h/2).Size(rx-lx, h).Draw(func(p *ui.Painter, b ui.Rect) {
		charcoal, gray, orange := ui.Hex("#272427"), ui.Hex("#83828c"), ui.Hex("#ff712a")
		output := gray
		for i := range wires {
			color := gray
			if i == active {
				color = orange
				output = orange
			}
			p.StrokePath(&wires[i], 8, charcoal)
			p.StrokePath(&wires[i], 5, color)
		}
		p.Line(center, mid, rx, mid, 8, charcoal)
		p.Line(center, mid, rx, mid, 5, output)
	})
	ui.Column(c).Absolute().Left(r.W*.04).Top(mid-h/2).Size(side, h).Radius(18).Padding(14).Gap(12).
		Background(ui.Hex("#fffefb")).Border(1, ui.Hex("#ccc8c2")).Shadow(0, 3, 0, 0, ui.Hex("#cfccc6")).Children(func() {
		a.sources(c, ink, accent)
	})
	button := min(140, r.W*.142)
	a.input.building.round(center-button/2-10, mid-button/2-10, button+20, button+20, button/2+10)
	ui.Box(c).Absolute().Left(r.W/2-button/2-10).Top(mid-button/2-10).Size(button+20, button+20).Radius(button/2 + 10).Background(ink).Draw(func(p *ui.Painter, b ui.Rect) {
		for i := range 60 {
			angle := float64(i) * math.Pi / 30
			x, y := float32(math.Cos(angle)), float32(math.Sin(angle))
			d := b.W / 2
			color := ui.Hex("#646566")
			if a.running() {
				color = ui.Hex("#ff792c")
			}
			p.Line(b.X+d+x*(d-7), b.Y+d+y*(d-7), b.X+d+x*(d-3), b.Y+d+y*(d-3), 2, color)
		}
	})
	a.skinPower(c, r.W/2, mid, button, ink, ui.Hex("#ff995e"))
	ui.Column(c).Absolute().Left(rx).Top(mid-148).Size(side, 296).Gradient(ui.Hex("#48494a"), ui.Hex("#1d1e20"), 155).Border(1, ink).Radius(19).
		Shadow(0, 5, 0, 0, ink).Padding(15).Gap(16).Children(func() {
		ui.Text(c, "DISCORD   /   OUTPUT").Font("monospace").LetterSpacing(1).FontWeight(650).TextColor(ui.Hex("#fff1df")).FontSize(12)
		ui.Column(c).Radius(9).Border(2, ink).Grow(1).Gradient(ui.Hex("#ffbd64"), ui.Hex("#fb7d31"), 145).Center().Padding(12).Gap(9).Children(func() {
			a.skinOutput(c, ui.Hex("#321d10"), 23)
		})
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			if s := a.selected(); s != nil {
				ui.Text(c, elapsed(s.StartedAt)).Font("monospace").FontSize(14).TextColor(ui.Hex("#ffbd89"))
			}
			ui.Spacer(c)
			ui.Box(c).Size(40, 40)
		})
	})
	a.windowKeys(c, lx-56, mid-h/2+26, 20, 24)
	a.skinSwitch(c, rx+side-95, mid+93, 77, 37)
}
