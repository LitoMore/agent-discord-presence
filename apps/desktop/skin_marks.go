package main

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"math"
	"sync"

	"github.com/egoist/mygo/ui"
	xdraw "golang.org/x/image/draw"
)

// The font belongs to the shell only. Modal dialogs use the app font.
func (a *nativeApp) skinFont() string {
	p := a.userSkins[a.prefs.Skin]
	if p != nil && p.Chrome != nil && p.Chrome.Font != "" {
		return p.Chrome.Font
	}
	switch a.skinMotif() {
	case laserSkin:
		return "DIN Alternate"
	case canopySkin:
		return "Georgia"
	case orbitSkin:
		return "Arial Rounded MT Bold"
	case signalSkin:
		return "Helvetica Neue"

	}
	return ""
}

// The local presence views can use the same agent silhouette as an engraved
// mark, a printed label or a pixel sprite. Published assets are untouched.
type markKey struct {
	pack, id       string
	ink            ui.Color
	selected, dark bool
}

var markSources = sync.OnceValue(func() map[string]image.Image {
	sources := make(map[string]image.Image)
	for id, file := range map[string]string{"codex": "codex-light.png", "claude-code": "claude-code.png", "deepseek-harness": "deepseek-color.png", "antigravity": "antigravity-color.png"} {
		im, _, err := image.Decode(bytes.NewReader(mustIconData("agents/" + file)))
		if err != nil {
			panic(err)
		}
		sources[id] = im
	}
	for _, id := range []string{"pi", "opencode"} {
		sources[id] = brandArt[id].Light.(*ui.SVG).Image(128, 128, color.Black)
	}
	return sources
})

// At 16 dots, preserve the terminal prompt, eye slits and other counters
// explicitly. Downsampling a full-size logo can close them altogether.
var lcdGlyphs = map[string][16]uint16{
	"codex":            {0x03c0, 0x0ff8, 0x1ffc, 0x3ffe, 0x77fe, 0x73ff, 0xf9ff, 0xfcff, 0xfcff, 0xf9ff, 0xf381, 0x7781, 0x7ffe, 0x3ffc, 0x1ff0, 0x03c0},
	"claude-code":      {0, 0, 0x3ffc, 0x3ffc, 0x399c, 0x399c, 0x399c, 0xffff, 0xffff, 0x3ffc, 0x3ffc, 0x1a58, 0x1a58, 0x1a58, 0, 0},
	"opencode":         {0x3ffc, 0x3ffc, 0x3ffc, 0x381c, 0x381c, 0x381c, 0x381c, 0x381c, 0x399c, 0x3a5c, 0x399c, 0x3a5c, 0x381c, 0x3ffc, 0x3ffc, 0x3ffc},
	"pi":               {0, 0x3ff0, 0x3ff0, 0x3ff0, 0x3830, 0x3830, 0x3830, 0x3ff0, 0x3fce, 0x3fce, 0x380e, 0x380e, 0x380e, 0x380e, 0, 0},
	"antigravity":      {0, 0x03c0, 0x07e0, 0x07e0, 0x0ff0, 0x0ff0, 0x1ff8, 0x1ff8, 0x1ff8, 0x3c3c, 0x381c, 0x381c, 0x700e, 0x6006, 0xc003, 0},
	"deepseek-harness": {0, 0, 0x01a0, 0x1fe3, 0x3fb7, 0x7f1e, 0xffce, 0xc7ec, 0xc3fc, 0x61fc, 0x30f8, 0x1cf8, 0x0ffc, 0x03c0, 0, 0},
}

func (a *nativeApp) sessionMark(c *ui.Context, id string, d float32, ink ui.Color, selected, dark bool) {
	a.drawMark(c, a.markChoice(id), id, d, ink, selected, dark)
}

func (a *nativeApp) drawMark(c *ui.Context, key, id string, d float32, ink ui.Color, selected, dark bool) {
	pack, custom := a.resolveMark(key, id, selected, dark)
	var art ui.ImageSource
	switch {
	case custom != nil:
		art = custom
	case pack == classicSkin && brandArt[id].Light != nil:
		art = brandArt[id].Light
		if dark {
			art = brandArt[id].Dark
		}
	case markSources()[id] != nil:
		k := markKey{pack: pack, id: id, selected: selected, dark: dark}
		if pack == "" {
			k.ink = ink
		} // The shared external skin uses its own accent.
		if a.skinMarks == nil {
			a.skinMarks = map[markKey]*ui.Bitmap{}
		}
		if a.skinMarks[k] == nil {
			a.skinMarks[k] = k.render()
		}
		art = a.skinMarks[k]
	default:
		art = a.pluginIcons[id]
	}
	if art == nil {
		ui.Icon(c, icons["game"]).Size(d, d).Shrink(0).TextColor(ink)
		return
	}
	ui.Image(c, art).Size(d, d).Shrink(0).Fit(ui.Contain).TextColor(ink)
}

func (a *nativeApp) sourceMark(c *ui.Context, id string, fg, accent ui.Color, selected bool) {
	ink := fg
	if selected {
		ink = accent
	}
	a.sessionMark(c, id, 27, ink, selected, c.Theme().Dark)
}

func (k markKey) render() *ui.Bitmap {
	if rows, ok := lcdGlyphs[k.id]; ok && k.pack == litoSkin {
		return k.litoMark(rows)
	}
	if rows, ok := lcdGlyphs[k.id]; ok && k.pack == pagerSkin {
		ink := color.NRGBA{23, 57, 32, 255}
		if k.dark {
			ink = color.NRGBA{193, 245, 142, 255}
		}
		if !k.selected {
			ink.A = 198
		}
		tile := image.NewNRGBA(image.Rect(0, 0, 16, 16))
		for y, row := range rows {
			for x := range 16 {
				if row&(0x8000>>x) != 0 {
					tile.SetNRGBA(x, y, ink)
				}
			}
		}
		art := ui.NewBitmap(tile)
		art.Pixelated()
		return art
	}
	const side = 96
	key := k.id
	if k.pack == signalSkin {
		key += ":dial"
	}
	mask := markMask()[key]
	tile := image.NewNRGBA(mask.Bounds())
	// Use the local edge slope for relief. The light falls from the upper left.
	alpha := func(x, y int) float32 { return float32(mask.AlphaAt(x, y).A) / 255 }
	for y := range side {
		for x := range side {
			coverage := alpha(x, y)
			col := k.ink
			switch k.pack {
			case canopySkin:
				rise := alpha(x+2, y+3) - alpha(x-2, y-3)
				if coverage == 0 {
					coverage = alpha(x, y-4) * .9
					col = ui.RGB(70, 31, 6)
				} else {
					col = ui.RGB(255, 236, 165).Mix(ui.RGB(210, 124, 26), float32(y)/side)
					if !k.dark {
						col = ui.RGB(168, 92, 16).Mix(ui.RGB(98, 44, 4), float32(y)/side)
					}
					if !k.selected {
						col = col.Mix(ui.RGB(109, 59, 20), .27)
					}
					if k.selected && k.dark {
						col = col.Mix(ui.RGB(255, 241, 136), .35)
					}
					if rise > 0 {
						col = col.Mix(ui.RGB(255, 255, 215), rise)
					} else {
						col = col.Mix(ui.RGB(99, 44, 4), -rise)
					}
				}
			case orbitSkin:
				// An illuminated phosphor face and a second, offset violet rim.
				glow := ui.RGB(49, 244, 255)
				if k.selected {
					glow = ui.RGB(204, 255, 28)
				}
				if !k.dark {
					glow = ui.RGB(85, 32, 194)
					if k.selected {
						glow = ui.RGB(0, 93, 120)
					}
				}
				if coverage == 0 {
					coverage = .8*alpha(x-3, y-4) + .2*alpha(x+4, y+4)
					col = ui.RGB(188, 61, 255)
				} else {
					col = glow.Mix(ui.RGB(255, 255, 255), .55*max(0, alpha(x+2, y+2)-alpha(x-2, y-2)))
				}
			case laserSkin:
				// Cross the CD foil with a narrow diagonal reflection.
				t := float32(x+y*2) / side
				col = ui.RGB(109, 231, 255).Mix(ui.RGB(242, 156, 250), min(1, t/1.5))
				if t > 1.5 {
					col = col.Mix(ui.RGB(255, 210, 106), min(1, (t-1.5)/.95))
				}
				col = col.Mix(ui.RGB(255, 255, 255), max(0, 1-float32(math.Abs(float64(t-1.25)))*4))
				if !k.dark {
					col = col.Mix(ui.RGB(13, 8, 58), .60)
				}
				if !k.selected {
					col = col.Mix(ui.RGB(127, 140, 158), .45)
				}
			case signalSkin:
				// A dial with a zero mark, index ticks and an orange needle tip.
				col = ui.RGB(41, 38, 38)
				if k.dark {
					col = ui.RGB(255, 250, 232)
				}
				if k.selected {
					col = ui.RGB(168, 55, 0)
					if k.dark {
						col = ui.RGB(255, 161, 98)
					}
				}
				dx, dy := float64(x)-47.5, float64(y)-47.5
				r := math.Hypot(dx, dy)
				if r >= 36 && r < 46 {
					angle := math.Atan2(dx, -dy)
					if math.Abs(angle) < .16 && k.selected {
						col = ui.RGB(255, 101, 22)
						coverage = 1
					} else if r >= 41 || math.Cos(12*angle) > .91 {
						coverage = 1
					}
				}
			}
			if coverage > 0 {
				tile.SetNRGBA(x, y, color.NRGBA{col.R, col.G, col.B, uint8(coverage*255 + .5)})
			}
		}
	}
	return ui.NewBitmap(tile)
}

// Normalize padding once per silhouette so Pi and OpenCode have similar
// visual weight to the other agents. Retain the original aspect ratio.
var markMask = sync.OnceValue(func() map[string]*image.Alpha {
	masks := map[string]*image.Alpha{}
	for id, src := range markSources() {
		bounds := src.Bounds()
		var crop image.Rectangle
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				if _, _, _, a := src.At(x, y).RGBA(); a > 0 {
					crop = crop.Union(image.Rect(x, y, x+1, y+1))
				}
			}
		}
		for _, size := range []int{84, 54} {
			mask := image.NewAlpha(image.Rect(0, 0, 96, 96))
			scale := float64(size) / float64(max(crop.Dx(), crop.Dy()))
			w, h := int(float64(crop.Dx())*scale), int(float64(crop.Dy())*scale)
			box := image.Rect(0, 0, w, h).Add(image.Pt((96-w)/2, (96-h)/2))
			xdraw.ApproxBiLinear.Scale(mask, box, src, crop, draw.Src, nil)
			key := id
			if size == 54 {
				key += ":dial"
			}
			masks[key] = mask
		}
	}
	return masks
})
