package main

import (
	"runtime"
	"sync"

	"github.com/egoist/mygo/ui"
)

// The surfaces belong to the same shell as Overview. Use opaque palette
// colors for floating menus, and let the physical display show through the
// editor. Discord's profile card keeps its own light/dark preview theme.
type panelPalette struct {
	background, surface, ink, muted, border, accent string
	dark                                            bool
	radius                                          float32
}

var panelPalettes = map[string]panelPalette{
	pagerSkin:  {"#bce89e", "#d9f5ba", "#132f1b", "#335836", "#7da06a", "#20512e", false, 3},
	laserSkin:  {"#101318", "#1b222a", "#ecf6ff", "#adc2cc", "#3b4b54", "#ceff58", true, 5},
	canopySkin: {"#19391f", "#2a5032", "#fff7da", "#dfd9af", "#668051", "#ffd079", true, 8},
	orbitSkin:  {"#17082c", "#301449", "#faf3ff", "#d4bde8", "#674588", "#d1ff57", true, 12},
	signalSkin: {"#fffdf8", "#f1eee7", "#292626", "#605953", "#d6cec1", "#b13c08", false, 5},
	litoSkin:   {"#fff8ff", "#f3e7ff", "#301444", "#674576", "#d3b7eb", "#792dbf", false, 4},
}

func (a *nativeApp) skinTheme(c *ui.Context, t *ui.Theme) *ui.Theme {
	name := a.prefs.Skin
	p, ok := panelPalettes[name]
	if !ok {
		if pack := a.userSkins[name]; pack != nil {
			t = t.WithAccent(ui.Hex(pack.Accent))
			t.Surface = t.Surface.Mix(ui.Hex(pack.Header), .2)
			t.Font = a.skinFont()
		}
		return t
	}
	// Match the physical screen by default. Explicit lighting overrides
	// get a contrasting insert on top of that screen.
	if a.prefs.Theme == "Light" && p.dark {
		switch name {
		case canopySkin:
			p = panelPalette{"#f9efd3", "#fff9e6", "#37220e", "#715736", "#be9d66", "#386225", false, p.radius}
		case laserSkin:
			p = panelPalette{"#e3e7ed", "#f6f8fa", "#10151d", "#354852", "#99a6b2", "#ab3a00", false, p.radius}
		case orbitSkin:
			p = panelPalette{"#f4e9ff", "#fff9ff", "#2b1048", "#5e4077", "#bd99d8", "#7623ae", false, p.radius}
		}
	} else if a.prefs.Theme == "Dark" && !p.dark {
		switch name {
		case pagerSkin:
			p = panelPalette{"#102a21", "#1c402d", "#d2f8ab", "#afd196", "#527655", "#b4ed83", true, p.radius}
		case litoSkin:
			p = panelPalette{"#29133c", "#432459", "#fff8ff", "#dfbff4", "#8553a3", "#a0f6e5", true, p.radius}
		default:
			p = panelPalette{"#232123", "#302e30", "#fff8ee", "#d7c9bc", "#66605b", "#ff9d5f", true, p.radius}
		}
	}
	base := ui.LightTheme()
	if p.dark {
		base = ui.DarkTheme()
	}
	base.Background = ui.Hex(p.background)
	base.Surface = ui.Hex(p.surface)
	base.Text = ui.Hex(p.ink)
	base.TextMuted = ui.Hex(p.muted)
	base.Border = ui.Hex(p.border)
	accent := ui.Hex(p.accent)
	base.SurfaceHover = base.Surface.Mix(accent, .14)
	base.SurfacePressed = base.Surface.Mix(accent, .24)
	base.InactiveAccent = accent
	base.Scrollbar = base.TextMuted.Alpha(.6)
	base.FontSize = 13
	base.Radius = p.radius
	base.Font = a.skinFont()
	if name == pagerSkin {
		base.Font = "Menlo"
		base.Success = base.Text
		if !p.dark {
			base.Danger = ui.Hex("#84270e")
		}
	}
	return base.WithPreferences(c.Preferences()).WithAccent(accent)
}

// All measurements are in source pixels on the 1536×1024 control panels.
// The five page keys, the window controls and the editor share one transform.
type panelFrame struct {
	art        func() *cutout
	screen     ui.Rect
	windows    centers
	diameter   float32
	keys       [len(panelPages)][2]float32
	keyW, keyH float32
}

func panelArt(name string) func() *cutout {
	return sync.OnceValue(func() *cutout { return mustCutout("skins/" + name + "-panel.webp") })
}

var panelFrames = map[string]panelFrame{
	litoSkin: {panelArt("litomore"), ui.Rect{X: 68, Y: 164, W: 1388, H: 692}, centers{{74, 88}, {142, 88}, {210, 88}}, 44,
		[len(panelPages)][2]float32{{186, 935}, {474, 935}, {762, 935}, {1050, 935}, {1338, 935}}, 264, 74},
	pagerSkin: {panelArt("pager"), ui.Rect{X: 80, Y: 152, W: 1322, H: 636}, centers{{166, 88}, {223, 88}, {281, 88}}, 43,
		[len(panelPages)][2]float32{{198, 882}, {477, 882}, {750, 882}, {1021, 882}, {1296, 882}}, 249, 90},
	laserSkin: {panelArt("laser"), ui.Rect{X: 384, Y: 237, W: 1050, H: 675}, centers{{515, 160}, {565, 160}, {614, 160}}, 40,
		[len(panelPages)][2]float32{{190, 537}, {190, 618}, {190, 699}, {190, 780}, {190, 862}}, 256, 60},
	canopySkin: {panelArt("canopy"), ui.Rect{X: 178, Y: 218, W: 1202, H: 508}, centers{{223, 109}, {316, 109}, {411, 109}}, 70,
		[len(panelPages)][2]float32{{181, 939}, {472, 939}, {765, 939}, {1057, 939}, {1352, 939}}, 244, 92},
	orbitSkin: {panelArt("orbit"), ui.Rect{X: 96, Y: 173, W: 968, H: 708}, centers{{134, 68}, {207, 68}, {282, 68}}, 47,
		[len(panelPages)][2]float32{{1333, 323}, {1333, 457}, {1333, 591}, {1333, 725}, {1333, 859}}, 302, 77},
}

func (a *nativeApp) expandedPanel(c *ui.Context) {
	w, h := c.Size()
	head := float32(0)
	if runtime.GOOS != "darwin" {
		head = 42
	}
	a.beginShape(w, h, a.userSkins[a.prefs.Skin], c.TitleBar())
	if frame, ok := panelFrames[a.prefs.Skin]; ok {
		s := a.mount(c, ui.Rect{Y: head, W: w, H: h - head}, frame.art())
		a.shellWindows(c, s, frame.windows, frame.diameter, ui.Hex("#fff7dc"))
		for i, key := range frame.keys {
			page := panelPages[i]
			b := s.key(c, "nav-"+page, a.t(page), key[0], key[1], frame.keyW, frame.keyH, frame.keyH*.46, false)
			a.pageKey(c, b, i, frame.keyW*s.k)
		}
		screen := frame.screen
		a.panelDisplay(c, ui.Rect{X: s.x + screen.X*s.k, Y: s.y + screen.Y*s.k, W: screen.W * s.k, H: screen.H * s.k})
		return
	}
	a.consolePanel(c, ui.Rect{X: 12, Y: head + 12, W: w - 24, H: h - head - 24})
}

func (a *nativeApp) pageKey(c *ui.Context, b ui.Element, i int, width float32) {
	page := panelPages[i]
	active := page == a.page
	ink := ui.Hex("#f6f7e7")
	switch a.prefs.Skin {
	case pagerSkin:
		if i == 2 {
			ink = ui.Hex("#431c02")
		}
	case laserSkin:
		ink = ui.Hex("#231e19")
	case canopySkin:
		ink = ui.Hex("#fff0c8")
	case orbitSkin:
		ink = ui.Hex("#fff0ff")
	case litoSkin:
		ink = ui.Hex("#301444")
	default:
		ink = c.Theme().Text
	}
	size := min(17, max(11, width*.087))
	if width < 141 {
		size = 11
	}
	if active && a.prefs.Skin == orbitSkin {
		ink = ui.Hex("#d1ff57")
	}
	b.Cursor(ui.CursorPointer).Gap(7).Children(func() {
		if width >= 142 || a.prefs.Language == languageChinese {
			ui.Icon(c, icons[page]).Size(size*1.2, size*1.2).TextColor(ink).Shrink(0)
		}
		ui.Text(c, a.t(page)).Font(a.skinFont()).FontSize(size).FontWeight(680).TextColor(ink).SingleLine()
		if active {
			light := ink
			if a.prefs.Skin == pagerSkin && i != 2 {
				light = ui.Hex("#9efede")
			}
			ui.Box(c).Absolute().Left(width*.37).Bottom(3).Size(width*.26, 2.5).Radius(2).Background(light).Shadow(0, 0, 5, 0, light.Alpha(.65))
		}
	}).OnClick(func() {
		if !active {
			a.openPage(page)
		}
	})
}

// Signal desk keeps its separate input module and patch cables. External
// packs get this layout using their own palette and type instead of new art.
func (a *nativeApp) consolePanel(c *ui.Context, r ui.Rect) {
	t := c.Theme()
	side := min(195, r.W*.205)
	y := r.Y + (r.H-412)/2
	a.input.building.round(r.X, y, side, 412, 19)
	ui.Box(c).Absolute().Left(r.X).Top(y).Size(side, 412).Radius(19).Background(t.Background).Border(1, t.Border).Shadow(0, 3, 0, 0, t.Border)
	a.windowKeys(c, r.X+side/2, y+26, 20, 26)
	gap := min(80, r.W*.055)
	x := r.X + side + gap
	top := r.Y + 15
	w, h := r.W-side-gap, r.H-30
	for i, page := range panelPages {
		ky := y + 61 + float32(i)*68
		wire := t.TextMuted
		if a.page == page {
			wire = t.Accent
		}
		a.input.building.round(r.X+side, ky+24, gap, 9, 0)
		ui.Box(c).Absolute().Left(r.X+side).Top(ky+24).Size(gap, 9).Background(wire).Border(2, ui.Hex("#201c1d"))
		b := ui.ButtonBase(c.Key("nav-"+page)).Absolute().Left(r.X+10).Top(ky).Size(side-20, 56).Center().Radius(9).Background(t.Surface).Label(a.t(page)).Tooltip(a.t(page))
		if a.page == page {
			b.Background(t.Accent.Alpha(.17)).Border(1.5, t.Accent)
		} else if b.Hovered() {
			b.Background(t.SurfaceHover)
		}
		a.pageKey(c, b, i, side-20)
	}
	a.input.building.round(x, top, w, h, 24)
	ui.Box(c).Absolute().Left(x).Top(top).Size(w, h).Radius(24).Gradient(ui.Hex("#494749"), ui.Hex("#181719"), 165).Border(1, ui.Hex("#181719"))
	ui.Box(c).Absolute().Left(x+10).Top(top+10).Size(w-20, h-20).Radius(15).Background(t.Background).InsetShadow(0, 2, 4, 0, ui.RGBA(0, 0, 0, .2))
	a.panelDisplay(c, ui.Rect{X: x + 27, Y: top + 25, W: w - 54, H: h - 50})
}

func (a *nativeApp) skinBadge(c *ui.Context, size float32) {
	ui.Image(c, a.selectedIcon(appIcon).preview).Size(size, size).Fit(ui.Contain)
}

func (a *nativeApp) panelMark(c *ui.Context, id string, size float32, selected bool) {
	if a.validSkin(a.prefs.Skin) == classicSkin && a.markChoice(id) == "" {
		a.agentIcon(c, id, size)
		return
	}
	a.sessionMark(c, id, size*.85, c.Theme().Accent, selected, c.Theme().Dark)
}

// Each physical display has its own aspect ratio. Keep both the navigation
// keys and the save row stationary when the editor or the preview scrolls.
func (a *nativeApp) panelDisplay(c *ui.Context, r ui.Rect) {
	t := c.Theme()
	if p, art := panelPalettes[a.prefs.Skin]; art && a.prefs.Skin != signalSkin && t.Dark != p.dark {
		ui.Box(c).Absolute().Left(r.X-8).Top(r.Y-8).Size(r.W+16, r.H+16).Radius(12).Background(t.Background).InsetShadow(0, 2, 6, 0, ui.RGBA(0, 0, 0, .24))
	}
	preview := a.page != "Agents"
	beside := preview && r.W >= 675
	ui.Column(c).Absolute().Left(r.X).Top(r.Y).Size(r.W, r.H).Clip().Gap(9).Children(func() {
		ui.Row(c).Shrink(0).Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Icon(c, icons[a.page]).Size(20, 20).TextColor(t.Accent)
			ui.Text(c, a.t(a.page)).FontSize(19).FontWeight(680).SingleLine()
			ui.Spacer(c)
			if r.W >= 570 {
				a.skinStatus(c, t.TextMuted, 11)
			}
			switcher := ui.ButtonBase(c.Key("panel-skins")).Label(a.t("Skins & settings")).Tooltip(a.skinSwitchHint()).Cursor(ui.CursorPointer).Gap(6).Padding(6, 10).Center().Border(1, t.Border).Radius(t.Radius).Background(t.Surface)
			if switcher.Hovered() {
				switcher.Background(t.SurfaceHover)
			}
			switcher.Children(func() {
				icon := a.skinSymbol("refresh")
				if a.prefs.Skin == laserSkin {
					icon = ejectSymbol
				}
				ui.Icon(c, icon).Size(14, 14).TextColor(t.Accent)
				ui.Text(c, a.t("Skins")).FontSize(12).FontWeight(600)
			}).OnClick(func() { a.toolsOpen = true })
			label := "Start service"
			if a.running() {
				label = "Stop service"
			}
			ui.Button(c.Key("power"), a.t(label)).Disabled(a.busy || a.data == nil).OnClick(a.power)
		})
		if msg := a.skinError(); msg != "" {
			ui.Text(c, msg).SingleLine().Tooltip(msg).TextColor(t.Danger).FontSize(12).Role(ui.RoleAlert).Shrink(0)
		} else if a.notice != "" {
			msg := a.t(a.notice)
			ui.Text(c, msg).SingleLine().Tooltip(msg).TextColor(t.Success).FontSize(12).Role(ui.RoleStatus).Shrink(0)
		}
		ui.Divider(c)
		ui.Row(c).Grow(1).MinHeight(0).Gap(15).AlignItems(ui.Stretch).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Children(func() {
				ui.Scroll(c.Key("panel-"+a.page)).Grow(1).MinHeight(0).Margin(0, 0, 5, 0).Children(func() {
					ui.Column(c).FillWidth().Padding(0, 10, 10, 0).Children(func() {
						a.pageView(c)
						if preview && !beside {
							ui.Column(c).Margin(20, 0, 0, 0).MaxWidth(340).FillWidth().Children(func() { a.profileView(c) })
						}
					})
				})
				if a.data != nil && (a.page == "Appearance" || a.page == "Summaries") {
					ui.Column(c).Shrink(0).Disabled(a.busy || a.data.ConfigurationError != nil).Children(func() { a.editorActions(c, a.editor(), 8) })
				}
			})
			if beside {
				ui.Scroll(c.Key("panel-preview")).Width(min(292, r.W*.38)).Shrink(0).Children(func() {
					ui.Column(c).FillWidth().Padding(0, 9, 8, 12).BorderWidth(0, 0, 0, 1).BorderColor(t.Border).Children(func() { a.profileView(c) })
				})
			}
		})
	})
}
