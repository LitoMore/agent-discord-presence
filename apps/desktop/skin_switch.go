package main

import (
	"image"
	"image/color"
	"image/draw"
	"runtime"

	"github.com/egoist/mygo/ui"
)

// The irregular switches supply an alpha mask too, so their corners don't
// create an invisible handle where they overhang the artwork.
func ornament(body string) *cutout {
	v := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100">` + body + `</svg>`))
	img := v.Image(192, 192, color.Black)
	alpha := image.NewAlpha(img.Bounds())
	draw.Draw(alpha, alpha.Bounds(), img, image.Point{}, draw.Src)
	return &cutout{bitmap: ui.NewBitmap(img), alpha: alpha}
}

var ornaments = map[string]*cutout{
	canopySkin: ornament(`<path fill="#8f5824" stroke="#432612" stroke-width="5" d="M18 90Q13 65 50 35Q68 24 73 7L85 23L92 19Q95 92 27 82L15 99Z"/>
    <path fill="#ffd773" d="M17 76Q6 33 52 24L73 5L76 23L92 16Q93 68 49 80L28 80Z"/>
    <path fill="#e88b2b" d="M24 78Q48 52 81 24Q76 75 24 78"/>
    <path fill="none" stroke="#78401d" stroke-linecap="round" stroke-width="4" d="M10 93L76 26M32 69L31 48M45 57L65 57M55 45L56 33"/>
    <path fill="#ffffcc" d="M13 8L17 19L29 23L17 27L13 39L9 27L0 23L9 19Z"/>`),
	orbitSkin: ornament(`<circle cx="50" cy="50" r="33" fill="#47278d" stroke="#c1a4ff" stroke-width="3"/>
    <circle cx="51" cy="44" r="27" fill="#9764f8"/><circle cx="40" cy="31" r="8" fill="#e4dbff"/>
    <path d="M20 49Q-9 77 28 63Q61 51 84 35Q94 26 79 30" fill="none" stroke="#392174" stroke-width="13"/>
    <path d="M20 49Q-9 77 28 63Q61 51 84 35Q94 26 79 30" fill="none" stroke="#d4ff43" stroke-width="7"/>
    <path d="M80 5L83 14L92 17L83 20L80 29L77 20L68 17L77 14Z" fill="#f7ffba"/>`),
	bowMotif: ornament(`<g stroke="#592140" stroke-width="4" stroke-linejoin="round">
    <path fill="#ff8aaa" d="M49 48Q6 5 6 36Q-3 94 48 59Q94 89 94 60Q98 6 49 48Z"/>
    <path d="M30 46L47 53L29 59M73 44L52 53L74 58" fill="#ed5084"/>
    <circle cx="50" cy="53" r="13" fill="#ffda63"/></g>
    <path d="M14 40Q14 30 24 34" fill="none" stroke="#fff6f2" stroke-width="5" stroke-linecap="round"/>`),
	fireflyMotif: ornament(`<g stroke="#0b252b" stroke-width="3">
    <path d="M50 42C77 -6 118 50 53 53C106 78 61 97 50 58C26 102 2 69 46 52C-17 45 24 -3 50 42" fill="#88ddbb"/>
    <ellipse cx="50" cy="61" rx="14" ry="22" fill="#e6ff71"/><circle cx="50" cy="40" r="11" fill="#31535c"/></g>
    <circle cx="45" cy="38" r="3" fill="#fff"/><circle cx="55" cy="38" r="3" fill="#fff"/>`),
}

func (a *nativeApp) skinSwitchHint() string {
	shortcut := "Ctrl+K"
	if runtime.GOOS == "darwin" {
		shortcut = "⌘K"
	}
	return a.t("Skins & settings") + "  ·  " + shortcut
}

func (a *nativeApp) skinSwitch(c *ui.Context, x, y, w, h float32) {
	label := a.t("Skins & settings")
	b := ui.ButtonBase(c.Key("tools")).Absolute().Left(x).Top(y).Size(w, h).Center().Label(label).Tooltip(a.skinSwitchHint()).Cursor(ui.CursorPointer)
	if b.Pressed() {
		b.Translate(0, 2).Opacity(.83)
	} else if b.Hovered() {
		b.Scale(1.06, 1.06)
	}
	b.OnClick(func() { a.toolsOpen = true })
	skin := a.skinMotif()
	if art := ornaments[skin]; art != nil {
		a.input.building.art(art, x, y, w, h)
		b.Children(func() { ui.Image(c, art.bitmap).Size(w, h).Fit(ui.Contain) })
		return
	}
	var radius float32
	switch skin {
	case signalSkin:
		radius = 4
		b.Background(ui.Hex("#ff923d")).Border(2, ui.Hex("#181719")).Shadow(0, 2, 0, 0, ui.Hex("#151314")).Gap(6).Children(func() {
			ui.Icon(c, icons["adjust"]).Size(16, 16).TextColor(ui.Hex("#30251d"))
			ui.Text(c, a.t("Skins")).Font("monospace").FontSize(13).FontWeight(750).TextColor(ui.Hex("#30251d"))
		})
	case modMotif:
		radius = 3
		neon := ui.Hex("#b3fc6c")
		b.Background(ui.Hex("#17292c")).Border(1.5, neon).Children(func() {
			ui.Text(c, "[ MOD ]").Font("monospace").FontSize(13).FontWeight(700).TextColor(neon)
		})
	default:
		radius = 8
		pack := a.userSkins[skin]
		b.Background(ui.Hex(pack.Header)).Border(1, ui.Hex(pack.Accent)).Children(func() {
			ui.Text(c, a.t("Skins")).FontSize(13).TextColor(ui.Hex(pack.Ink)).FontWeight(650)
		})
	}
	b.Radius(radius)
	a.input.building.round(x, y, w, h, radius)
}
