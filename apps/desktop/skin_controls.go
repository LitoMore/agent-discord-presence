package main

import (
	"maps"
	"slices"
	"sync"

	"github.com/egoist/mygo/ui"
)

var (
	logoShape = sync.OnceValue(func() *cutout { return mustCutout("brand/logo.webp") })
	laserArt  = sync.OnceValue(func() *cutout { return mustCutout("skins/laser.webp") })
	canopyArt = sync.OnceValue(func() *cutout { return mustCutout("skins/canopy.webp") })
)

func tactile(b ui.Element, base, ink ui.Color, r float32) ui.Element {
	b.HitTest(roundedHit(r))
	white, black := ui.Hex("#ffffff"), ui.Hex("#080712")
	if b.Hovered() {
		base = base.Mix(white, .11)
	}
	if b.Pressed() {
		return b.Radius(r).Background(base.Mix(black, .18)).Border(1, ink.Alpha(.46)).
			InsetShadow(0, 3, 5, 1, black.Alpha(.52)).Translate(0, 2)
	}
	return b.Radius(r).LinearGradient(ui.LinearGradient{Angle: 176, Stops: []ui.GradientStop{
		{Color: base.Mix(white, .32), At: 0}, {Color: base.Mix(white, .07), At: .46}, {Color: base, At: .5}, {Color: base.Mix(black, .18), At: 1},
	}}).Border(1.5, ink.Alpha(.6)).InsetShadow(0, 2, 2, 0, white.Alpha(.66)).
		Shadow(0, 4, 0, 0, base.Mix(black, .64)).Shadow(0, 6, 9, 0, black.Alpha(.4))
}

func (a *nativeApp) skinDialogs(c *ui.Context) {
	if !a.toolsOpen && !a.sessionsOpen {
		return
	}
	if a.prefs.Skin == defaultSkin {
		if a.toolsOpen {
			a.cardDialog(c.Key("skins"), &a.toolsOpen, a.t("Skins & settings"), func(w, h float32) {
				a.skinGrid(c, w, h-90, min(50, (h-102)/4), 4)
				ui.Spacer(c)
				ui.Box(c).Height(44).Justify(ui.Center).Children(func() { a.skinPageButtons(c) })
			})
		} else {
			a.defaultSessions(c)
		}
		return
	}
	// Modal has a five-unit outer margin and five units of inner padding.
	w, h := c.Size()
	w, h = w-c.Theme().Space(20), h-c.Theme().Space(20)
	gap, rowHeight := float32(14), float32(46)
	if h < 285 {
		gap, rowHeight = 7, 37
	}
	if a.toolsOpen {
		width := min(w, 490)
		if a.appModal(c.Key("skins"), &a.toolsOpen, func() {
			ui.Column(c).Width(width).Gap(gap).Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(9).Children(func() {
					a.skinBadge(c, 25)
					ui.Text(c, a.t("Skins & settings")).FontWeight(670).FontSize(18).Grow(1)
					ui.Button(c, a.t("Done")).OnClick(func() { a.toolsOpen = false })
				})
				a.skinGrid(c, width, h-64-3*gap, rowHeight, 6)
				ui.Divider(c)
				a.skinPageButtons(c)
			})
		}).Dismissed() {
			a.toolsOpen = false
		}
	}
	if a.sessionsOpen {
		if a.appModal(c.Key("sessions"), &a.sessionsOpen, func() {
			ui.Column(c).Width(min(w, 380)).Height(min(h, 395)).Gap(gap).Children(func() {
				ui.Row(c).AlignItems(ui.Center).Children(func() {
					ui.Text(c, a.t("Choose a session")).FontWeight(650).FontSize(18).Grow(1)
					ui.Button(c, a.t("Done")).OnClick(func() { a.sessionsOpen = false })
				})
				a.autoButton(c, c.Theme().Accent)
				a.sourceList(c, c.Theme().Text, c.Theme().Accent, false)
			})
		}).Dismissed() {
			a.sessionsOpen = false
		}
	}
}

func (a *nativeApp) skinGrid(c *ui.Context, width, height, rowHeight, gap float32) {
	cell := (width - 16) / 2
	names := append(slices.Clone(skins), slices.Sorted(maps.Keys(a.userSkins))...)
	rows := float32((len(names) + 1) / 2)
	ui.Scroll(c).Height(min(374, height, rows*(rowHeight+gap)-gap)).Children(func() {
		ui.Column(c).Gap(gap).Children(func() {
			for pair := range slices.Chunk(names, 2) {
				ui.Row(c).Gap(10).Children(func() {
					for _, name := range pair {
						b := ui.ButtonBase(c.Key(name)).Width(cell).Height(rowHeight).Label(a.t(name)).Tooltip(a.t(name)).Cursor(ui.CursorPointer).Radius(11).Padding(0, 8).Gap(6).AlignItems(ui.Center)
						t := c.Theme()
						if b.Hovered() {
							b.Background(t.SurfaceHover)
						} else {
							b.Background(t.Surface)
						}
						if name == a.prefs.Skin {
							b.Background(t.Accent.Alpha(.12)).Border(1, t.Accent)
						}
						b.Children(func() {
							a.swatch(c, name, min(48, rowHeight, cell*.22))
							ui.Text(c, a.t(name)).FontWeight(550).FontSize(13).Grow(1).SingleLine()
							if name == a.prefs.Skin {
								dot(c, t.Accent)
							}
						}).OnClick(func() { a.prefs.Skin = name; a.applySkin(); a.savePreferences() })
					}
				})
			}
		})
	})
}

func (a *nativeApp) skinPageButtons(c *ui.Context) {
	ui.Row(c).Gap(6).Children(func() {
		for _, page := range panelPages[1:] {
			ui.Button(c.Key(page), a.t(page)).Grow(1).Padding(6, 5).FontSize(12).OnClick(func() { a.openPage(page) })
		}
	})
}

// The picker only decodes the 112×82 previews. Opening it never loads
// all full-size shells or another user's external artwork.
var skinPreviews = sync.OnceValue(func() map[string]*ui.Bitmap {
	previews := make(map[string]*ui.Bitmap, len(skins))
	for _, name := range skins {
		previews[name] = mustBitmap("skins/thumbs/" + name + ".webp")
	}
	return previews
})

func (a *nativeApp) swatch(c *ui.Context, name string, width float32) {
	if art := skinPreviews()[name]; art != nil {
		ui.Image(c, art).Size(width, width*.75).Fit(ui.Contain).Shrink(0)
	} else if p := a.userSkins[name]; p != nil {
		ui.Box(c).Size(width, width*.68).Radius(9).Border(2, ui.Hex(p.Ink)).Gradient(ui.Hex(p.Header), ui.Hex(p.Accent), 140)
	}
}

func (in *skinInput) skinArt(c *ui.Context, art *cutout, x, y, w, h float32) {
	ui.Image(c, art.bitmap).Absolute().Left(x).Top(y).Size(w, h).Fit(ui.Contain).IgnoreInput(true)
	in.building.art(art, x, y, w, h)
}

func (a *nativeApp) toggleLabel() string {
	if a.running() {
		return a.t("Stop sharing")
	}
	return a.t("Start sharing")
}

func (a *nativeApp) toggleAuto() {
	a.sessionsOpen = false
	a.dispatch(map[string]any{"action": "pin", "key": nil}, "Resumed automatic selection.")
}

// Direct keys for a handful of live sessions, with a scrollable chooser
// for overflow. Each key binds a session key rather than its row index.
func (a *nativeApp) laserSessions(c *ui.Context, x, y, w, d float32, bg, fg, accent ui.Color) {
	list := a.sessions()
	if len(list) == 0 {
		if a.running() {
			label := a.t("Set up an agent")
			ui.ButtonBase(c.Key("setup")).Absolute().Left(x).Top(y).Size(w, d).Center().Label(label).Children(func() {
				ui.Text(c, "+ "+label).FontSize(13).TextColor(accent)
			}).OnClick(func() { a.openPage("Agents") })
		}
		return
	}
	count := min(len(list), 4)
	unit := w / float32(count)
	compact := unit < 95
	for _, s := range list[:count] {
		if float32(len(a.agentLabel(s.agent())))*7 > unit-16 {
			compact = true
		}
	}
	for i, s := range list[:count] {
		label := a.t("Pin %s: %s", a.agentLabel(s.agent()), a.sessionTitle(s))
		more := i == 3 && len(list) > count
		if more {
			label = a.t("All sessions")
		}
		active := !more && a.data.Status.Selected != nil && *a.data.Status.Selected == s.Key
		width := unit - 4
		left := x + float32(i)*unit + 2
		b := ui.ButtonBase(c.Key("key-"+s.Key)).Absolute().Left(left).Top(y).Size(width, d).Label(label).Tooltip(label).Center().Disabled(a.busy)
		face, tint := bg, fg
		if active {
			face = accent
			tint = bg
		}
		if b.Hovered() {
			face = face.Mix(fg, .17)
		}
		b.Background(face).Radius(3).InsetShadow(0, -1.5, 0, 0, tint.Alpha(.55))
		b.Children(func() {
			if more {
				ui.Icon(c, icons["Agents"]).Size(min(21, d*.65), min(21, d*.65)).TextColor(tint)
				return
			}
			if compact {
				a.sessionMark(c, s.agent(), d*.68, tint, active, !active)
			} else {
				ui.Text(c, a.agentLabel(s.agent())).FontSize(12).TextColor(tint).FontWeight(600).SingleLine().MaxWidth(width - 9)
			}
		}).OnClick(func() {
			if more {
				a.sessionsOpen = true
			} else {
				a.pinSession(s)
			}
		})
	}
}

func (a *nativeApp) laserView(c *ui.Context, r ui.Rect) {
	s := a.mount(c, r, laserArt())
	x, y, w, h := s.x, s.y, s.k*1536, s.k*1024
	dark, ice, lime := ui.Hex("#161c21"), ui.Hex("#dcf7fd"), ui.Hex("#caff58")
	u, v := x+w*.423, y+h*.37
	sw := w * .485
	small := min(13, max(10.5, 29*s.k))
	title, sub := a.skinTitle()
	ui.Column(c).Absolute().Left(u).Top(v).Width(sw).Height(h * .223).Gap(min(5, 9*s.k)).Justify(ui.Center).Children(func() {
		ui.Row(c).Gap(9).AlignItems(ui.Center).Children(func() {
			a.skinStatus(c, lime, min(12, small))
			ui.Spacer(c)
			if s := a.selected(); s != nil {
				ui.Text(c, elapsed(s.StartedAt)).Font("monospace").FontSize(small + 1).TextColor(lime)
			}
		})
		ui.Text(c, title).TextColor(ice).FontSize(min(38, h*.057)).FontWeight(710).SingleLine().Tooltip(title)
		if sub != "" {
			ui.Text(c, sub).FontSize(small).TextColor(ice.Alpha(.83)).SingleLine().Tooltip(sub)
		}
	})
	a.laserSessions(c, u, y+h*.606, sw, h*.068, dark, ice, lime)
	a.shellWindows(c, s, centers{{195, 189}, {238, 166}, {283, 150}}, 40, ui.Hex("#fffcdc"))
	a.ejectSwitch(c, s)
	a.shellLegend(c, s, 950, 841, 252, 60, 30, dark, true)
	a.shellLegend(c, s, 1223, 841, 240, 60, 30, ui.Hex("#331802"), false)
}
