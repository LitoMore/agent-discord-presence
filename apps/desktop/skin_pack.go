package main

import (
	"bytes"

	"encoding/json"
	"fmt"
	"image"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Version 1 is purely declarative. All actions, state and text bindings are
// rendered by the host. A pack never gets a reference to a session or bridge.
type skinPack struct {
	Version   int         `json:"version"`
	Name      string      `json:"name"`
	Header    string      `json:"header"`
	Ink       string      `json:"ink"`
	Accent    string      `json:"accent"`
	Chrome    *packChrome `json:"chrome,omitempty"`
	Layers    []skinLayer `json:"layers"`
	agentPack string
	imageFile string
	icons     [2]*desktopIcon
}

// A layout can keep the host's window actions while choosing where the
// controls live. Coordinates use the same space as the painted layers.
type packChrome struct {
	Keys   []float32 `json:"keys"`
	KeyInk string    `json:"keyInk,omitempty"`
	Switch []float32 `json:"switch"`
	Motif  string    `json:"motif"`
	Font   string    `json:"font,omitempty"`
}

func (c *packChrome) validate() error {
	if c.KeyInk != "" && !skinColor.MatchString(c.KeyInk) {
		return fmt.Errorf("invalid window key ink")
	}
	if !slices.Contains([]string{"art", "bow", "firefly", "mod", "leaf", "planet"}, c.Motif) {
		return fmt.Errorf("unknown switch motif")
	}
	if len(c.Font) > 64 || strings.IndexFunc(c.Font, unicode.IsControl) >= 0 {
		return fmt.Errorf("invalid font")
	}
	k, b := c.Keys, c.Switch
	if len(k) != 3 || k[2] < 36 || k[0]-k[2] < 19 || k[0]+k[2] > 981 || k[1] < 19 || k[1] > 621 {
		return fmt.Errorf("invalid window keys")
	}
	if len(b) != 4 || b[0] < 0 || b[1] < 0 || b[2] < 42 || b[3] < 42 || b[0]+b[2] > 1000 || b[1]+b[3] > 640 || c.Motif == "mod" && b[2] < 112 {
		return fmt.Errorf("invalid skin switch")
	}
	if b[0] < k[0]+k[2]+19 && b[0]+b[2] > k[0]-k[2]-19 && b[1] < k[1]+19 && b[1]+b[3] > k[1]-19 {
		return fmt.Errorf("skin switch overlaps window keys")
	}
	return nil
}

// Optional ornaments for external packs are independent of built-in skins.
const (
	bowMotif     = "bow"
	modMotif     = "mod"
	fireflyMotif = "firefly"
)

func (a *nativeApp) skinMotif() string {
	name := a.prefs.Skin
	if p := a.userSkins[name]; p != nil && p.Chrome != nil {
		switch p.Chrome.Motif {
		case bowMotif, modMotif, fireflyMotif:
			return p.Chrome.Motif
		case "leaf":
			return canopySkin
		case "planet":
			return orbitSkin
		}
	}
	return name
}

type skinLayer struct {
	Type   string      `json:"type"`
	Box    []float32   `json:"box,omitempty"`
	Points [][]float32 `json:"points,omitempty"`
	Color  string      `json:"color,omitempty"`
	To     string      `json:"to,omitempty"`
	Stroke string      `json:"stroke,omitempty"`
	Width  float32     `json:"width,omitempty"`
	Radius float32     `json:"radius,omitempty"`
	Size   float32     `json:"size,omitempty"`
	Text   string      `json:"text,omitempty"`
	When   string      `json:"when,omitempty"`
	Action string      `json:"action,omitempty"`
}

var skinColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func parsePack(data []byte) (*skinPack, error) {
	var pack skinPack
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&pack); err != nil {
		return nil, err
	}
	if dec.Decode(new(any)) != io.EOF {
		return nil, fmt.Errorf("trailing data")
	}
	if pack.Version != 1 {
		return nil, fmt.Errorf("unsupported skin version %d", pack.Version)
	}
	if pack.Name == "" || strings.TrimSpace(pack.Name) != pack.Name || utf8.RuneCountInString(pack.Name) > 22 || strings.IndexFunc(pack.Name, unicode.IsControl) >= 0 {
		return nil, fmt.Errorf("invalid skin name")
	}
	if !skinColor.MatchString(pack.Ink) || !skinColor.MatchString(pack.Header) || !skinColor.MatchString(pack.Accent) {
		return nil, fmt.Errorf("expected #RRGGBB palette")
	}
	if pack.Chrome != nil {
		if err := pack.Chrome.validate(); err != nil {
			return nil, err
		}
	}
	if len(pack.Layers) > 128 {
		return nil, fmt.Errorf("more than 128 layers")
	}
	controls := map[string]bool{}
	var slots []skinLayer
	for i, l := range pack.Layers {
		if err := l.validate(); err != nil {
			return nil, fmt.Errorf("layer %d: %w", i+1, err)
		}
		if l.control() {
			for _, other := range slots {
				a, b := l.Box, other.Box
				if a[0] < b[0]+b[2] && b[0] < a[0]+a[2] && a[1] < b[1]+b[3] && b[1] < a[1]+a[3] {
					return nil, fmt.Errorf("%s overlaps %s", l.Type, other.Type)
				}
			}
			slots = append(slots, l)
		}
		switch l.Type {
		case "output", "power", "sessions":
			if controls[l.Type] || l.When != "" {
				return nil, fmt.Errorf("%s must occur once, unconditionally", l.Type)
			}
			controls[l.Type] = true
		}
	}
	if len(controls) != 3 {
		return nil, fmt.Errorf("expected output, sessions and power")
	}
	// Draw chrome last so decorative artwork cannot cover a control.
	pack.Layers = slices.DeleteFunc(pack.Layers, func(l skinLayer) bool {
		return l.control()
	})
	pack.Layers = append(pack.Layers, slots...)
	return &pack, nil
}

func (l skinLayer) control() bool {
	switch l.Type {
	case "button", "sessions", "output", "power":
		return true
	}
	return false
}

func (l skinLayer) validate() error {
	for _, s := range []string{l.Color, l.To, l.Stroke} {
		if s != "" && !skinColor.MatchString(s) {
			return fmt.Errorf("invalid color")
		}
	}
	if l.Width < 0 || l.Width > 30 || l.Radius < 0 || l.Radius > 500 || l.Size < 0 || l.Size > 96 || len(l.Text) > 128 {
		return fmt.Errorf("style out of range")
	}
	if !slices.Contains([]string{"", "running", "stopped", "pinned", "auto"}, l.When) {
		return fmt.Errorf("invalid condition")
	}
	if l.Type == "polygon" {
		if len(l.Points) < 3 || len(l.Points) > 64 {
			return fmt.Errorf("expected 3–64 vertices")
		}
		for _, pt := range l.Points {
			if len(pt) != 2 || pt[0] < 0 || pt[0] > 1000 || pt[1] < 0 || pt[1] > 640 {
				return fmt.Errorf("invalid vertex")
			}
		}
		return nil
	}
	b := l.Box
	if len(b) != 4 || b[0] < 0 || b[1] < 0 || b[2] <= 0 || b[3] <= 0 || b[0]+b[2] > 1000 || b[1]+b[3] > 640 {
		return fmt.Errorf("box outside 1000×640")
	}
	w, h := b[2], b[3]
	switch l.Type {
	case "sessions":
		if w < 320 || h < 330 {
			return fmt.Errorf("sessions too small")
		}
	case "output":
		if w < 260 || h < 145 {
			return fmt.Errorf("output too small")
		}
	case "power":
		if w < 132 || w != h {
			return fmt.Errorf("power needs a square of at least 132")
		}
	case "button":
		if !slices.Contains([]string{"Agents", "Appearance", "Summaries", "Preferences"}, l.Action) || w < 150 || h < 50 {
			return fmt.Errorf("invalid button action or size")
		}
	case "text", "panel", "logo", "agent", "image", "disc":
	default:
		return fmt.Errorf("unknown layer %q", l.Type)
	}
	if l.Type == "disc" && w != h {
		return fmt.Errorf("disc must be square")
	}
	return nil
}

func (a *nativeApp) skinDir() string {
	if a.prefsPath == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(a.prefsPath), "skins")
}

func readSkinFile(root *os.Root, name string, limit int64) ([]byte, error) {
	st, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() || st.Size() > limit {
		return nil, fmt.Errorf("%s is not a regular file under %d bytes", name, limit)
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%s too large", name)
	}
	return data, err
}

func loadPack(root *os.Root, file string) (*skinPack, error) {
	raw, err := readSkinFile(root, file, 128<<10)
	if err != nil {
		return nil, err
	}
	p, err := parsePack(raw)
	if err != nil {
		return nil, err
	}
	for _, l := range p.Layers {
		if l.Type == "image" {
			stem := strings.TrimSuffix(file, ".json")
			p.imageFile = stem + ".png"
			if _, err := root.Lstat(p.imageFile); os.IsNotExist(err) {
				if _, err := root.Lstat(stem + ".webp"); err == nil {
					p.imageFile = stem + ".webp"
				}
			}
			break
		}
	}
	return p, nil
}

// Decode only the selected pack's artwork. Switching releases the last
// bitmap, irrespective of the number of skins in the user's folder.
func (a *nativeApp) loadSkinImage(name string) (*cutout, error) {
	p := a.userSkins[name]
	if p == nil || p.imageFile == "" {
		return nil, nil
	}
	root, err := os.OpenRoot(a.skinDir())
	if err != nil {
		return nil, err
	}
	defer root.Close()
	data, err := readSkinFile(root, p.imageFile, 4<<20)
	if err != nil {
		return nil, err
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || "."+format != filepath.Ext(p.imageFile) || int64(cfg.Width)*int64(cfg.Height) > 2048000 {
		return nil, fmt.Errorf("%s: invalid PNG or WebP or over 2,048,000 pixels", p.imageFile)
	}
	return decodeCutout(data)
}

func (a *nativeApp) reloadPacks() {
	a.userSkins = make(map[string]*skinPack)
	a.agentPacks = make(map[string]agentPack)
	a.markRevision++
	a.skinWarning = ""
	dir := a.skinDir()
	if dir == "" {
		return
	}
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return
	}
	if err != nil {
		a.skinWarning = err.Error()
		return
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		a.skinWarning = err.Error()
		return
	}
	defer root.Close()
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() && strings.HasSuffix(name, ".agents") {
			stem := strings.TrimSuffix(name, ".agents")
			pack, err := readAgentPack(filepath.Join(dir, name), "")
			if err != nil {
				a.skinWarning = fmt.Sprintf("%s · %v", name, err)
			} else if stem != "" {
				a.agentPacks[packKey(stem)] = pack
			}
			continue
		}
		if !strings.HasSuffix(name, ".json") {
			continue
		}
		p, err := loadPack(root, name)
		if err == nil && (slices.Contains(skins, currentSkinName(p.Name)) || a.userSkins[p.Name] != nil) {
			err = fmt.Errorf("duplicate name %q", p.Name)
		}
		if err != nil {
			a.skinWarning = fmt.Sprintf("%s · %v", name, err)
			continue
		}
		for kind, suffix := range [...]string{".app.png", ".menu.png"} {
			file := strings.TrimSuffix(name, ".json") + suffix
			icon, err := loadPackIcon(root, file, iconKind(kind))
			if err != nil && !os.IsNotExist(err) {
				a.skinWarning = fmt.Sprintf("%s · %v", file, err)
			}
			p.icons[kind] = icon
		}
		p.agentPack = packKey(strings.TrimSuffix(name, ".json"))
		a.userSkins[p.Name] = p
	}
}

func (a *nativeApp) skinSettings(c *ui.Context) {
	ui.Row(c).Gap(10).AlignItems(ui.Center).Margin(0, 0, 10, 0).Children(func() {
		a.skinPicker(c)
		if a.prefs.Skin == defaultSkin {
			ui.Spacer(c)
		}
		ui.Button(c, a.t("Skin folder")).Disabled(a.skinDir() == "").OnClick(func() {
			dir := a.skinDir()
			err := os.MkdirAll(dir, 0700)
			if err == nil {
				err = mygo.Shell.OpenPath(dir)
			}
			if err != nil {
				a.skinWarning = err.Error()
			}
		})
		ui.Button(c, a.t("Reload skins")).OnClick(func() {
			a.reloadPacks()
			a.prefs.Skin = a.validSkin(a.prefs.Skin)
			a.applySkin()
			a.savePreferences()
		})
	})
	if a.skinWarning != "" {
		ui.Text(c, a.skinWarning).FontSize(11).TextColor(c.Theme().Danger).Role(ui.RoleAlert).Margin(0, 0, 12, 0)
	}
}

func (a *nativeApp) packView(c *ui.Context, r ui.Rect, p *skinPack) {
	scale := min(r.W/1000, r.H/640)
	x, y := (r.W-1000*scale)/2, r.Y+(r.H-640*scale)/2
	for i, l := range p.Layers {
		if l.When == "running" && !a.running() || l.When == "stopped" && a.running() || l.When == "pinned" && !a.pinned() || l.When == "auto" && a.pinned() {
			continue
		}
		layer := c.Key(i)
		ink := ui.Hex(p.Ink)
		if l.Color != "" {
			ink = ui.Hex(l.Color)
		}
		edge := max(1, l.Width*scale)
		if l.Type == "polygon" {
			a.input.building.polygon(x, y, scale, l.Points)
			ui.Box(layer).Absolute().Left(x).Top(y).Size(1000*scale, 640*scale).IgnoreInput(true).Draw(func(painter *ui.Painter, b ui.Rect) {
				var path ui.Path
				for j, pt := range l.Points {
					px, py := b.X+pt[0]*scale, b.Y+pt[1]*scale
					if j == 0 {
						path.MoveTo(px, py)
					} else {
						path.LineTo(px, py)
					}
				}
				path.Close()
				if l.To != "" {
					painter.FillPathGradient(&path, ui.LinearGradient{From: ink, To: ui.Hex(l.To), Angle: 155})
				} else {
					painter.FillPath(&path, ink)
				}
				if l.Stroke != "" {
					painter.StrokePath(&path, edge, ui.Hex(l.Stroke))
				}
			})
			continue
		}
		left, top, w, h := x+l.Box[0]*scale, y+l.Box[1]*scale, l.Box[2]*scale, l.Box[3]*scale
		switch l.Type {
		case "image":
			a.input.building.art(a.skinImage, left, top, w, h)
		case "logo":
			a.input.building.art(logoShape(), left, top, w, h)
		case "power": // skinPower registers its circular button.
		case "button":
			a.input.building.round(left, top, w, h, h/2)
		case "disc":
			a.input.building.round(left, top, w, h, w/2)
		case "panel":
			if l.Color != "" || l.To != "" {
				a.input.building.round(left, top, w, h, l.Radius*scale)
			} else if l.Stroke != "" {
				a.input.building.ring(left, top, w, h, l.Radius*scale, edge)
			}
		default:
			a.input.building.round(left, top, w, h, l.Radius*scale)
		}
		switch l.Type {
		case "sessions":
			ui.Column(layer).Absolute().Left(left).Top(top).Size(w, h).Gap(12).Children(func() { a.sources(c, ink, ui.Hex(p.Accent)) })
		case "output":
			ui.Column(layer).Absolute().Left(left).Top(top).Size(w, h).Center().Gap(6).Clip().Children(func() { a.skinOutput(c, ink, max(18, min(38, l.Size*scale))) })
		case "power":
			a.skinPower(layer, left+w/2, top+h/2, w, ink, ui.Hex(p.Accent))
		case "button":
			name := a.t(l.Action)
			b := ui.ButtonBase(layer).Absolute().Left(left).Top(top).Size(w, h).Center().Gap(7).Label(name)
			tactile(b, ui.Hex(p.Header), ui.Hex(p.Accent), h/2).Children(func() {
				ui.Icon(c, skinSymbols["star"]).Size(16, 16).TextColor(ui.Hex(p.Accent))
				ui.Text(c, name).SingleLine().FontSize(13).FontWeight(640).TextColor(ink)
			}).OnClick(func() { a.openPage(l.Action) })
		default:
			box := ui.Box(layer).Absolute().Left(left).Top(top).Size(w, h).Radius(l.Radius * scale).Center().IgnoreInput(true)
			if l.Stroke != "" {
				box.Border(edge, ui.Hex(l.Stroke))
			}
			switch l.Type {
			case "panel":
				if l.To != "" {
					box.Gradient(ink, ui.Hex(l.To), 155)
				} else if l.Color != "" {
					box.Background(ink)
				}
			case "disc":
				box.Draw(record)
			case "text":
				box.Clip().Children(func() {
					ui.Text(c, l.Text).SingleLine().TextColor(ink).FontSize(max(10, l.Size*scale)).Font("monospace").FontWeight(650)
				})
			case "agent", "logo", "image":
				box.Clip().Children(func() {
					if s := a.selected(); l.Type == "agent" && s != nil {
						a.sessionMark(c, s.agent(), min(w, h)*.86, ui.Hex(p.Accent), true, c.Theme().Dark)
						return
					}
					art := presenceLogo
					if l.Type == "image" {
						art = a.skinImage.bitmap
					}
					ui.Image(c, art).Size(w, h).Fit(ui.Contain)
				})
			}
		}
	}
	if p.Chrome == nil {
		a.windowKeys(c, 57, r.Y-26, 21, 26)
		a.skinSwitch(c, 111, r.Y-44, 85, 36)
		return
	}
	keys, b := p.Chrome.Keys, p.Chrome.Switch
	surface := shell{x: x, y: y, k: scale}
	if p.Chrome.KeyInk != "" {
		cx, cy, spacing := keys[0], keys[1], keys[2]
		a.shellWindows(c, surface, centers{{cx - spacing, cy}, {cx, cy}, {cx + spacing, cy}}, 30, ui.Hex(p.Chrome.KeyInk))
	} else {
		a.windowKeys(c, x+keys[0]*scale, y+keys[1]*scale, 22, keys[2]*scale)
	}
	if p.Chrome.Motif == "art" {
		surface.key(c, "tools", a.t("Skins & settings"), b[0]+b[2]/2, b[1]+b[3]/2, b[2], b[3], min(b[2], b[3])/2, false).Cursor(ui.CursorPointer).Tooltip(a.skinSwitchHint()).OnClick(func() { a.toolsOpen = true })
		return
	}
	a.skinSwitch(c, x+b[0]*scale, y+b[1]*scale, b[2]*scale, b[3]*scale)
}
