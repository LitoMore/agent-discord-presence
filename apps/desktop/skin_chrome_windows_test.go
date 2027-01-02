package main

import (
	"testing"

	"github.com/egoist/mygo"
)

func TestResizeFramePreservesSkinHoles(t *testing.T) {
	shape := []mygo.Rectangle{{X: 20, Y: 30, Width: 400, Height: 260}}
	in := skinInput{rects: nativeFrameFor(mygo.Rectangle{X: 10, Y: 20, Width: 460, Height: 316}, mygo.Rectangle{X: 18, Y: 20, Width: 444, Height: 307}).appendTo(shape)}
	for _, p := range [][2]int{{-3, 100}, {446, 100}, {200, 309}, {200, 1}, {222, 150}} {
		if !in.acceptsPoint(p[0], p[1]) {
			t.Fatalf("resize frame or skin rejected %v", p)
		}
	}
	for _, p := range [][2]int{{4, 4}, {440, 4}, {10, 100}} {
		if in.acceptsPoint(p[0], p[1]) {
			t.Fatalf("transparent skin hole blocked %v", p)
		}
	}
	if len(shape) != 1 {
		t.Fatal("changed pure skin mask")
	}
}

func TestDwmAttributeFailure(t *testing.T) {
	for _, tc := range []struct {
		hr               uint32
		optional, report bool
	}{
		{0, false, false},
		{1, false, false},
		{0x80070057, true, false},
		{0x80004001, true, false},
		{0x80070057, false, true},
		{0x80004001, false, true},
		{0x80070005, true, true},
		{0x80004005, false, true},
	} {
		if got := reportDwmFailure(tc.hr, tc.optional); got != tc.report {
			t.Fatalf("HRESULT 0x%08x optional=%v: got %v want %v", tc.hr, tc.optional, got, tc.report)
		}
	}
}

func TestDefaultCaptionInsetClearsNativeResizeStrip(t *testing.T) {
	for _, tc := range []struct {
		dpi, border int
		want        float32
	}{
		{96, 8, 9},
		{120, 9, 8},
		{120, 10, 9},
		{144, 11, 8},
		{144, 12, 9},
		{144, 20, 14},
		{192, 13, 7},
		{192, 17, 9},
		{96, 0, 0},
	} {
		got := captionInsetDIP(tc.border, tc.dpi)
		if got != tc.want {
			t.Fatalf("dpi=%d native pixels=%d: inset=%v want=%v", tc.dpi, tc.border, got, tc.want)
		}
		if tc.border > 0 && int(got*float32(tc.dpi)/96) <= tc.border {
			t.Fatalf("caption inset overlaps native edge at dpi=%d", tc.dpi)
		}
	}
}

func TestNativeFrameCache(t *testing.T) {
	window := &mygo.Window{}
	key := nativeFrameKey{window: window, w: 444, h: 307, dpi: 96}
	normal := nativeFrame{{X: -8, Y: 0, Width: 8, Height: 315}}
	scaled := nativeFrame{{X: -10, Y: 0, Width: 10, Height: 317}}
	in := skinInput{
		key:   shapeKey{skin: pagerSkin, w: key.w, h: key.h},
		rects: []mygo.Rectangle{{X: 20, Y: 30, Width: 400, Height: 260}},
	}
	artwork := in.key
	reads := 0
	next := normal
	read := func() nativeFrame { reads++; return next }
	check := func(label string, sizing, rebuilt, changed bool, wantReads int, want nativeFrame) {
		t.Helper()
		frame := in.native.get(key, sizing, read)
		if reads != wantReads || frame != want {
			t.Fatalf("%s: frame=%v want=%v reads=%d want=%d", label, frame, want, reads, wantReads)
		}
		region, gotChanged := in.regionFor(frame, rebuilt)
		if gotChanged != changed {
			t.Fatalf("%s: changed=%v want=%v", label, gotChanged, changed)
		}
		if changed {
			effective := skinInput{rects: region}
			if effective.acceptsPoint(-9, 100) != (frame == scaled) ||
				effective.acceptsPoint(-4, 100) != (frame != (nativeFrame{})) ||
				!effective.acceptsPoint(50, 50) || effective.acceptsPoint(4, 4) {
				t.Fatalf("%s: incorrect native edge or skin input region", label)
			}
		}
		if in.key != artwork || len(in.rects) != 1 {
			t.Fatalf("%s: invalidated pure artwork", label)
		}
	}
	check("initial", true, true, true, 1, normal)
	for i := 0; i < 120; i++ {
		check("steady UI frames", true, false, false, 1, normal)
	}
	check("artwork rebuilt without geometry change", true, true, true, 1, normal)

	// Move/resize/display events mark the frame dirty; multiple events can
	// coalesce before the next draw. A different edge need not alter the skin.
	next = scaled
	in.native.invalidate()
	in.native.invalidate()
	check("dirty geometry", true, false, true, 2, scaled)
	check("steady after event", true, false, false, 2, scaled)

	// A DPI transition without any geometry event or change to artwork size.
	key.dpi = 144
	next = normal
	check("same DIPs, different DPI", true, false, true, 3, normal)
	key.w++
	check("layout resize before native event", true, false, false, 4, normal)

	// Native style/state guard is checked even if a callback was missed.
	check("maximized", false, false, true, 4, nativeFrame{})
	check("fullscreen", false, false, false, 4, nativeFrame{})
	next = scaled
	check("restored", true, false, true, 5, scaled)
	check("not resizable or minimized", false, false, true, 5, nativeFrame{})
	next = normal
	check("resizable or restored", true, false, true, 6, normal)

	// A fresh native window and an unknown DPI cannot reuse the old frame.
	key.window = &mygo.Window{}
	check("new window", true, false, false, 7, normal)
	key.dpi = 0
	check("unknown DPI", true, false, false, 8, normal)
	check("unknown DPI fallback", true, false, false, 9, normal)
	key.dpi = 96
	check("known DPI again", true, false, false, 10, normal)
	in.reset(nil)
	if in.native.valid || in.window != nil || in.applied {
		t.Fatal("native geometry cache survived input reset")
	}
}
