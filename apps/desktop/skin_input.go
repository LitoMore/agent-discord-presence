package main

import (
	"bytes"
	"image"
	"image/draw"
	"math"
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// A window input shape is expressed in content DIPs, never Retina pixels.
// Build it only when the silhouette changes. Shadows are intentionally absent.
type shapeKey struct {
	bar                            ui.TitleBar
	count                          int
	skin                           string
	w, h                           float32
	pack                           *skinPack
	expanded, running, pinned, err bool
}

type skinInput struct {
	key      shapeKey
	building *inputShape
	rects    []mygo.Rectangle
	frame    nativeFrame
	native   nativeFrameCache
	window   *mygo.Window
	applied  bool
	hidden   bool
	popup    bool
}

func (a *nativeApp) resetInput() {
	a.input.reset(a.bridge.main)
}

// Each native window owns its own input mask. The menu bar panel can
// remain interactive while the main window is hidden or showing a modal.
func (in *skinInput) reset(w *mygo.Window) {
	in.native = nativeFrameCache{}
	in.window = nil
	if in.key.skin == "" {
		return
	}
	in.key = shapeKey{}
	in.rects = nil
	in.building = nil
	in.frame = nativeFrame{}
	in.applied = false
	if w != nil {
		w.SetInputRegion(nil)
	}
}

func (a *nativeApp) modalOpen() bool {
	return a.profileOpen || a.markPickerOpen || a.toolsOpen || a.sessionsOpen || a.setupOpen || a.removalOpen || a.pluginSourceOpen || a.pluginConfirm != ""
}

func (a *nativeApp) beginShape(w, h float32, pack *skinPack, bar ui.TitleBar) {
	if !windowChrome.inputRegions || a.input.hidden || a.modalOpen() {
		return
	}
	count := 0
	if a.running() {
		count = min(5, len(a.data.Status.Sessions))
	}
	key := shapeKey{expanded: a.page != "Overview", bar: bar, count: count, skin: a.prefs.Skin, w: w, h: h, pack: pack, running: a.running(), pinned: a.pinned(), err: a.skinError() != ""}
	a.input.begin(key)
}

func (in *skinInput) begin(key shapeKey) {
	if !windowChrome.inputRegions || in.hidden || key == in.key {
		return
	}
	in.key = key
	in.building = &inputShape{rows: make([][]span, int(math.Ceil(float64(key.h))))}
}

func (a *nativeApp) endShape() {
	if a.modalOpen() || a.input.popup || a.input.hidden {
		a.resetInput()
		return
	}
	a.input.apply(a.bridge.main)
}

func (in *skinInput) apply(w *mygo.Window) {
	rebuilt := in.building != nil
	if rebuilt {
		in.rects = in.building.rectangles()
		in.building = nil
	}
	if w == nil || in.hidden || in.key.skin == "" {
		return
	}
	if in.window != w {
		in.window = w
		in.applied = false
		in.native = nativeFrameCache{}
	}
	if region, changed := in.regionFor(in.native.frameFor(w, in.key), rebuilt); changed {
		w.SetInputRegion(region)
	}
}

// Recompose native hit testing even when the artwork has not changed:
// monitor DPI, maximization and fullscreen can alter the sizing frame.
func (in *skinInput) regionFor(frame nativeFrame, rebuilt bool) ([]mygo.Rectangle, bool) {
	if in.applied && !rebuilt && frame == in.frame {
		return nil, false
	}
	in.frame, in.applied = frame, true
	return frame.appendTo(in.rects), true
}

type span struct{ lo, hi int }
type inputShape struct{ rows [][]span }

func (m *inputShape) add(y int, left, right float32) {
	if y < 0 || y >= len(m.rows) {
		return
	}
	lo, hi := max(0, int(left+.5)), int(right+.5)
	if hi > lo {
		m.rows[y] = append(m.rows[y], span{lo, hi})
	}
}

func (m *inputShape) round(x, y, w, h, r float32) {
	m.ring(x, y, w, h, r, 0)
}
func (m *inputShape) ring(x, y, w, h, r, edge float32) {
	if m == nil {
		return
	}
	r = min(r, w/2, h/2)
	for j := int(y + .5); j < int(y+h+.5); j++ {
		d := float32(j) + .5 - y
		dy := max(0, r-min(d, h-d))
		offset := r - float32(math.Sqrt(float64(max(0, r*r-dy*dy))))
		if edge <= 0 || min(d, h-d) <= edge || edge*2 >= w {
			m.add(j, x+offset, x+w-offset)
			continue
		}
		inside := max(0, r-edge)
		cut := max(edge, r-float32(math.Sqrt(float64(max(0, inside*inside-dy*dy)))))
		m.add(j, x+offset, x+cut)
		m.add(j, x+w-cut, x+w-offset)
	}
}

func (m *inputShape) polygon(x, y, s float32, pts [][]float32) {
	if m == nil {
		return
	}
	var crossings []float32
	for j := int(y); j < int(y+640*s+.5); j++ {
		row := (float32(j) + .5 - y) / s
		crossings = crossings[:0]
		prev := pts[len(pts)-1]
		for _, pt := range pts {
			if (prev[1] > row) != (pt[1] > row) {
				crossings = append(crossings, x+s*(prev[0]+(row-prev[1])*(pt[0]-prev[0])/(pt[1]-prev[1])))
			}
			prev = pt
		}
		slices.Sort(crossings)
		for i := 1; i < len(crossings); i += 2 {
			m.add(j, crossings[i-1], crossings[i])
		}
	}
}

// Alpha is kept only for artwork with a non-rectangular outline. A hit on
// a soft fringe (less than 20% opacity) goes to the window underneath.
type cutout struct {
	bitmap *ui.Bitmap
	alpha  *image.Alpha
}

func decodeCutout(data []byte) (*cutout, error) {
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	mask := image.NewAlpha(src.Bounds())
	draw.Draw(mask, mask.Bounds(), src, src.Bounds().Min, draw.Src)
	return &cutout{ui.NewBitmap(src), mask}, nil
}
func mustCutout(name string) *cutout {
	a, err := decodeCutout(mustIconData(name))
	if err != nil {
		panic(err)
	}
	return a
}

func (m *inputShape) art(img *cutout, x, y, w, h float32) {
	if m == nil || img == nil {
		return
	}
	a := img.alpha
	iw, ih := a.Bounds().Dx(), a.Bounds().Dy()
	scale := min(w/float32(iw), h/float32(ih))
	x += (w - scale*float32(iw)) / 2
	y += (h - scale*float32(ih)) / 2
	for j := int(y + .5); j < int(y+float32(ih)*scale+.5); j++ {
		row := min(ih-1, max(0, int((float32(j)+.5-y)/scale))) * a.Stride
		start := -1
		for i, v := range a.Pix[row : row+iw] {
			if v >= 51 {
				if start < 0 {
					start = i
				}
			} else if start >= 0 {
				m.add(j, x+float32(start)*scale, x+float32(i)*scale)
				start = -1
			}
		}
		if start >= 0 {
			m.add(j, x+float32(start)*scale, x+float32(iw)*scale)
		}
	}
}

// Union overlapping horizontal intervals, then merge identical runs on
// adjacent rows so a rectangular panel costs one native rectangle.
func (m *inputShape) rectangles() []mygo.Rectangle {
	var out []mygo.Rectangle
	prev, next := map[span]int{}, map[span]int{}
	for y, row := range m.rows {
		clear(next)
		slices.SortFunc(row, func(a, b span) int { return a.lo - b.lo })
		for len(row) > 0 {
			run := row[0]
			row = row[1:]
			for len(row) > 0 && row[0].lo <= run.hi {
				run.hi = max(run.hi, row[0].hi)
				row = row[1:]
			}
			idx, ok := prev[run]
			if ok {
				out[idx].Height++
			} else {
				idx = len(out)
				out = append(out, mygo.Rectangle{X: run.lo, Y: y, Width: run.hi - run.lo, Height: 1})
			}
			next[run] = idx
		}
		prev, next = next, prev
	}
	return out
}

// A platform can add non-artwork input rectangles (for example, native
// resize handles). The zero value adds nothing; a fixed array is comparable
// and lets the native cache be checked without rebuilding the skin.
type nativeFrame [4]mygo.Rectangle

func (f nativeFrame) appendTo(region []mygo.Rectangle) []mygo.Rectangle {
	if f == (nativeFrame{}) {
		return region
	}
	region = slices.Clone(region)
	for _, r := range f {
		if r.Width > 0 && r.Height > 0 {
			region = append(region, r)
		}
	}
	return region
}
