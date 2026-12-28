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
