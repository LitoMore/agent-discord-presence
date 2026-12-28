package main

import (
	"image"
	"image/color"
	"sync"

	"github.com/egoist/mygo/ui"
)

var litoArt = sync.OnceValue(func() *cutout { return mustCutout("skins/litomore.webp") })

func (a *nativeApp) litoView(c *ui.Context, area ui.Rect) {
	s := a.input.mount(c, area, litoArt(), 0, 0)
	// The 1000 × 640 drawing is exported at 2x for Retina displays.
	s.k *= 2
	ink := ui.Hex("#301444")
	a.shellWindows(c, s, centers{{52, 80}, {100, 80}, {148, 80}}, 32, ink)
	b := s.key(c, "tools", a.t("Skins & settings"), 412, 80, 136, 48, 8, false)
	b.Cursor(ui.CursorPointer).Tooltip(a.skinSwitchHint()).Padding(0, 0, 0, 34*s.k).Children(func() {
		ui.Text(c, a.t("Skins")).TextColor(ink).FontSize(21 * s.k).FontWeight(750).SingleLine()
	}).OnClick(func() { a.toolsOpen = true })

	// The badge tracks the local service. The display reports Discord sync separately.
	label, lamp := "OFF", ui.Hex("#665c77")
	if a.running() {
		label, lamp = "LIVE", ui.Hex("#ed2493")
	}
	badge := s.rect(ui.Rect{X: 338, Y: 148, W: 108, H: 32})
	ui.Row(c).Absolute().Left(badge.X).Top(badge.Y).Size(badge.W, badge.H).Center().Gap(8 * s.k).IgnoreInput(true).Children(func() {
		ui.Box(c).Size(14*s.k, 14*s.k).Radius(4 * s.k).Background(lamp)
		ui.Text(c, label).Font("monospace").FontWeight(700).FontSize(27 * s.k).TextColor(ink)
	})

	t := c.Theme()
	list := s.rect(ui.Rect{X: 58, Y: 218, W: 392, H: 344})
	if t.Dark {
		ui.Box(c).Absolute().Left(list.X-12*s.k).Top(list.Y-10*s.k).Size(list.W+24*s.k, list.H+20*s.k).Background(t.Background).Radius(5 * s.k)
	}
	ui.Column(c).Absolute().Left(list.X).Top(list.Y).Size(list.W, list.H).Gap(8).Children(func() {
		a.sources(c, t.Text, t.Accent)
	})
	screen := s.rect(ui.Rect{X: 512, Y: 430, W: 282, H: 152})
	ui.Column(c).Absolute().Left(screen.X).Top(screen.Y).Size(screen.W, screen.H).Center().Gap(5).Clip().Children(func() {
		a.skinOutput(c, ui.Hex("#fff8ff"), min(38, 30*s.k))
	})
	a.skinPower(c, s.x+892*s.k, s.y+508*s.k, 140*s.k, ui.Hex("#fff0fc"), ui.Hex("#792dbf"))
}

// Outline the shared 16-pixel silhouettes like the stickers on the case.
func (k markKey) litoMark(rows [16]uint16) *ui.Bitmap {
	fill := map[string]string{
		"codex": "#c28cff", "claude-code": "#ff7660", "deepseek-harness": "#4cbcff",
		"opencode": "#fc83c9", "pi": "#3ed6b5", "antigravity": "#ffb833",
	}
	face := ui.Hex(fill[k.id])
	edge := ui.Hex("#301444")
	if k.dark {
		edge = ui.Hex("#fff8ff")
	}
	tile := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	for y, row := range rows {
		for x := range 16 {
			bit := uint16(0x8000 >> x)
			if row&bit == 0 {
				continue
			}
			col := edge
			if y > 0 && y < 15 && rows[y-1]&rows[y+1]&(row<<1)&(row>>1)&bit != 0 {
				col = face
				if k.selected && (y < 2 || rows[y-2]&bit == 0) {
					col = ui.Hex("#ffe8f9")
				}
			}
			tile.SetNRGBA(x, y, color.NRGBA{col.R, col.G, col.B, 255})
		}
	}
	art := ui.NewBitmap(tile)
	art.Pixelated()
	return art
}
