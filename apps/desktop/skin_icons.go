package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"slices"
	"sync"

	"github.com/egoist/mygo/ui"
	xdraw "golang.org/x/image/draw"
)

type iconKind int

const (
	appIcon iconKind = iota
	menuIcon
)

func (kind iconKind) label() string {
	if kind == menuIcon {
		return "Menu bar icon"
	}
	return "App icon"
}

type iconTarget struct {
	last *desktopIcon
	set  func([]byte) error
	err  error
}

// Only the selected icon needs to be converted to the native PNG format.
// A nil PNG restores the app bundle's original icon.
type desktopIcon struct {
	preview, onDark *ui.Bitmap
	png             func() []byte
}

func iconPNG(src image.Image) []byte {
	var buf bytes.Buffer
	encoder := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := encoder.Encode(&buf, src); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

func appArtwork(src image.Image) *desktopIcon {
	small := image.NewRGBA(image.Rect(0, 0, 96, 96))
	xdraw.ApproxBiLinear.Scale(small, small.Bounds(), src, src.Bounds(), draw.Src, nil)
	return &desktopIcon{preview: ui.NewBitmap(small), png: sync.OnceValue(func() []byte { return iconPNG(src) })}
}

// macOS tints template images from alpha alone. Use the very same
// silhouette in the picker against light and dark skin backgrounds.
func menuArtwork(src image.Image) *desktopIcon {
	bounds := src.Bounds()
	mask := func(ink color.Color) *image.RGBA {
		im := image.NewRGBA(bounds)
		draw.DrawMask(im, bounds, image.NewUniform(ink), image.Point{}, src, bounds.Min, draw.Src)
		return im
	}
	black := mask(color.Black)
	return &desktopIcon{preview: ui.NewBitmap(black), onDark: ui.NewBitmap(mask(color.White)), png: sync.OnceValue(func() []byte { return iconPNG(black) })}
}

func stockIcons(stem string) [2]func() *desktopIcon {
	path := "skins/icons/" + stem
	return [2]func() *desktopIcon{
		sync.OnceValue(func() *desktopIcon {
			src, _, err := image.Decode(bytes.NewReader(mustIconData(path + ".webp")))
			if err != nil {
				panic(err)
			}
			return appArtwork(src)
		}),
		sync.OnceValue(func() *desktopIcon {
			return menuArtwork(mustVector(path+".svg").Image(36, 36, color.Black))
		}),
	}
}

var builtInIcons = map[string][2]func() *desktopIcon{
	classicSkin: {
		sync.OnceValue(func() *desktopIcon { return &desktopIcon{preview: presenceLogo, png: func() []byte { return nil }} }),
		sync.OnceValue(func() *desktopIcon { return menuArtwork(mustVector("brand/tray.svg").Image(32, 32, color.Black)) }),
	},
	pagerSkin:  stockIcons("pager"),
	laserSkin:  stockIcons("laser"),
	canopySkin: stockIcons("canopy"),
	orbitSkin:  stockIcons("orbit"),
	signalSkin: stockIcons("signal"),
	litoSkin:   stockIcons("litomore"),
}

func loadPackIcon(root *os.Root, file string, kind iconKind) (*desktopIcon, error) {
	data, err := readSkinFile(root, file, 1<<20)
	if err != nil {
		return nil, err
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width != cfg.Height || cfg.Width > 1024 {
		return nil, fmt.Errorf("expected a square PNG up to 1024 pixels")
	}
	src, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if kind == appIcon {
		icon := appArtwork(src)
		icon.png = func() []byte { return data }
		return icon, nil
	}
	mask := image.NewAlpha(image.Rect(0, 0, 36, 36))
	xdraw.ApproxBiLinear.Scale(mask, mask.Bounds(), src, src.Bounds(), draw.Src, nil)
	if bytes.Count(mask.Pix, []byte{255}) == len(mask.Pix) || bytes.Count(mask.Pix, []byte{0}) == len(mask.Pix) {
		return nil, fmt.Errorf("menu icon requires a visible mark and transparent background")
	}
	return menuArtwork(mask), nil
}

func (a *nativeApp) iconPref(kind iconKind) *string {
	if kind == menuIcon {
		return &a.prefs.MenuBarIcon
	}
	return &a.prefs.AppIcon
}

func (a *nativeApp) hasIcon(name string, kind iconKind) bool {
	if _, ok := builtInIcons[name]; ok {
		return true
	}
	pack := a.userSkins[name]
	return pack != nil && pack.icons[kind] != nil
}

func (a *nativeApp) validateIcons() {
	a.validateAgentIcons()
	for _, kind := range []iconKind{appIcon, menuIcon} {
		pref := a.iconPref(kind)
		if *pref != "" && !a.hasIcon(*pref, kind) {
			*pref = ""
		}
	}
}

func (a *nativeApp) iconName(kind iconKind) string {
	if name := *a.iconPref(kind); a.hasIcon(name, kind) {
		return name
	}
	if a.hasIcon(a.prefs.Skin, kind) {
		return a.prefs.Skin
	}
	return classicSkin
}

func (a *nativeApp) iconFrom(name string, kind iconKind) *desktopIcon {
	if pack := a.userSkins[name]; pack != nil {
		return pack.icons[kind]
	}
	return builtInIcons[name][kind]()
}

func (a *nativeApp) selectedIcon(kind iconKind) *desktopIcon {
	return a.iconFrom(a.iconName(kind), kind)
}

func (a *nativeApp) syncIcons() {
	for i := range a.iconTargets {
		target := &a.iconTargets[i]
		if target.set == nil {
			continue
		}
		icon := a.selectedIcon(iconKind(i))
		if icon == target.last {
			target.err = nil
			continue
		}
		target.err = target.set(icon.png())
		if target.err == nil {
			target.last = icon
		}
	}
}

func (a *nativeApp) chooseIcon(kind iconKind, name string) {
	*a.iconPref(kind) = name
	a.syncIcons()
	a.savePreferences()
}

func (a *nativeApp) iconPicker(c *ui.Context, kind iconKind) {
	t := c.Theme()
	title := a.t(kind.label())
	current := a.iconName(kind)
	follow := *a.iconPref(kind) == ""
	var extras []string
	for name, pack := range a.userSkins {
		if pack.icons[kind] != nil {
			extras = append(extras, name)
		}
	}
	slices.Sort(extras)
	names := append(slices.Clone(skins), extras...)
	side, height := float32(42), float32(50)
	if kind == menuIcon {
		side, height = 21, 37
	}
	ui.Column(c.Key(kind.label())).Gap(6).Margin(3, 0, 10, 0).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, title).FontSize(12).FontWeight(600).Shrink(0)
			ui.Text(c, a.t(current)).FontSize(11).TextColor(t.TextMuted).Grow(1).MinWidth(0).SingleLine().Tooltip(a.t(current))
			if ui.Checkbox(c.Key("follow"), &follow, a.t("Follow skin")).Label(a.t("Follow skin for %s", title)).FontSize(11).Changed() {
				if follow {
					a.chooseIcon(kind, "")
				} else {
					a.chooseIcon(kind, current)
				}
			}
		})
		const columns = 7
		for row := range slices.Chunk(names, columns) {
			ui.Row(c).Gap(6).Children(func() {
				for _, name := range row {
					img := a.iconFrom(name, kind)
					art := img.preview
					if t.Dark && img.onDark != nil {
						art = img.onDark
					}
					selected := name == current
					b := ui.ButtonBase(c.Key(name)).Label(title + " · " + a.t(name)).Tooltip(a.t(name)).
						AccessSelected(selected).Grow(1).MinWidth(0).Height(height).Center().Radius(t.Radius + 2).Cursor(ui.CursorPointer)
					if selected {
						b.Background(t.Accent.Alpha(.14)).Border(1.5, t.Accent)
					} else if b.Hovered() {
						b.Background(t.SurfaceHover)
					} else {
						b.Background(t.Surface)
					}
					if b.Pressed() {
						b.Scale(.95, .95)
					}
					b.Children(func() { ui.Image(c, art).Size(side, side).Fit(ui.Contain).IgnoreInput(true) }).OnClick(func() { a.chooseIcon(kind, name) })
				}
				for range columns - len(row) {
					ui.Box(c).Grow(1).Width(side)
				}
			})
		}
		if err := a.iconTargets[kind].err; err != nil {
			ui.Text(c, a.t("Could not change %s", title)+" · "+err.Error()).FontSize(11).TextColor(t.Danger).Role(ui.RoleAlert)
		}
	})
}
