package main

import (
	"runtime"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestWindowsClassicCaption(t *testing.T) {
	if !windowChrome.classicCaption {
		t.Skip("Windows draws its own Classic controls")
	}
	a := skinFixture(classicSkin)
	a.prefs.Language = languageEnglish
	tt := ui.NewTester(a.view, 1120, 820)
	for _, label := range []string{"Minimize window", "Maximize window", "Close window"} {
		r, ok := tt.Find(label)
		if !ok || r.Y < classicCaptionTopInset(nil) || r.Y+r.H > 44 || r.X < 980 {
			t.Fatalf("Classic caption %s: %v present=%v", label, r, ok)
		}
	}
	if a.input.rects != nil {
		t.Fatal("Classic has a shaped input region")
	}
	a.prefs.Skin = pagerSkin
	a.applySkin()
	s := windowSizeFor(pagerSkin)
	tt.SetSize(s.width, s.height)
	tt.Frame()
	if len(a.input.rects) == 0 {
		t.Fatal("missing shape")
	}
	for _, label := range windowLabels {
		r, ok := tt.Find(label)
		if !ok || !a.acceptsPoint(int(r.X+r.W/2), int(r.Y+r.H/2)) {
			t.Fatalf("skin key %s: %v present=%v", label, r, ok)
		}
	}
	// The user opens the skin dialog with Ctrl+K and chooses Classic.
	tt.Key(ui.Cmd, ui.KeyK)
	if err := tt.Click(classicSkin); err != nil {
		t.Fatal(err)
	}
	tt.SetSize(1120, 820)
	tt.Frame()
	if a.input.rects != nil || !tt.HasText("Overview") {
		t.Fatal("Classic after skin switch")
	}
	for _, label := range []string{"Minimize window", "Maximize window", "Close window"} {
		if _, ok := tt.Find(label); !ok {
			t.Fatal("missing Classic key", label)
		}
	}
}

func TestNativeInputFrameChangesWithoutRebuildingSkin(t *testing.T) {
	key := shapeKey{skin: pagerSkin, w: 444, h: 307}
	in := skinInput{key: key, rects: []mygo.Rectangle{{X: 20, Y: 30, Width: 400, Height: 260}}}
	normal := nativeFrame{{X: -8, Y: 0, Width: 8, Height: 315}}
	// A second monitor/scale can change the frame without changing artwork DIPs.
	scaled := nativeFrame{{X: -10, Y: 0, Width: 10, Height: 317}}
	for _, tc := range []struct {
		name                   string
		frame                  nativeFrame
		rebuilt, changed, edge bool
		x                      int
	}{
		{"initial", normal, true, true, true, -8},
		{"unchanged", normal, false, false, false, -8},
		{"other monitor", scaled, false, true, true, -10},
		{"maximized", nativeFrame{}, false, true, false, -10},
		{"fullscreen", nativeFrame{}, false, false, false, -10},
		{"restored", normal, false, true, true, -8},
		{"new artwork", normal, true, true, true, -8},
	} {
		region, changed := in.regionFor(tc.frame, tc.rebuilt)
		if changed != tc.changed {
			t.Fatalf("%s: changed = %v, want %v", tc.name, changed, tc.changed)
		}
		if changed {
			effective := skinInput{rects: region}
			if effective.acceptsPoint(tc.x, 100) != tc.edge || !effective.acceptsPoint(50, 50) || effective.acceptsPoint(4, 4) {
				t.Fatalf("%s: incorrect native edge or artwork input region", tc.name)
			}
		}
		if in.key != key || len(in.rects) != 1 {
			t.Fatalf("%s: altered artwork cache", tc.name)
		}
	}
	in.reset(nil)
	if in.applied || in.frame != (nativeFrame{}) || in.rects != nil {
		t.Fatal("leaked native frame cache after reset")
	}
}

func TestSkinChromeCapabilities(t *testing.T) {
	var want skinChromeCapabilities
	switch runtime.GOOS {
	case "darwin":
		want = skinChromeCapabilities{transparent: true, inputRegions: true, skinControls: true, switchNativeButtons: true}
	case "windows":
		want = skinChromeCapabilities{transparent: true, inputRegions: true, skinControls: true, hideNativeButtons: true, classicCaption: true}
	}
	if windowChrome != want {
		t.Fatalf("unexpected native window capabilities: %+v, want %+v", windowChrome, want)
	}
}

type fakeClassicWindow struct {
	fullscreen, maximized    bool
	exitCalls, maximizeCalls int
}

func (w *fakeClassicWindow) IsFullScreen() bool { return w.fullscreen }
func (w *fakeClassicWindow) SetFullScreen(v bool) {
	w.fullscreen = v
	w.exitCalls++
}
func (w *fakeClassicWindow) ToggleMaximize() {
	w.maximized = !w.maximized
	w.maximizeCalls++
}

func TestClassicCaptionFullScreenRestore(t *testing.T) {
	for _, tc := range []struct {
		fullscreen, maximized    bool
		label                    string
		snap, wantMaximized      bool
		exitCalls, maximizeCalls int
	}{
		{false, false, "Maximize window", true, true, 0, 1},
		{false, true, "Restore window", true, false, 0, 1},
		{true, false, "Restore window", false, false, 1, 0},
		{true, true, "Restore window", false, true, 1, 0},
	} {
		w := &fakeClassicWindow{fullscreen: tc.fullscreen, maximized: tc.maximized}
		label, icon, snap := classicCaptionState(w.fullscreen, w.maximized)
		wantIcon := classicMaximizeIcon
		if tc.fullscreen || tc.maximized {
			wantIcon = classicRestoreIcon
		}
		if label != tc.label || icon != wantIcon || snap != tc.snap {
			t.Fatalf("caption for fullscreen=%v, maximized=%v: %s snap=%v", tc.fullscreen, tc.maximized, label, snap)
		}
		toggleClassicMaximize(w)
		if w.fullscreen || w.maximized != tc.wantMaximized || w.exitCalls != tc.exitCalls || w.maximizeCalls != tc.maximizeCalls {
			t.Fatalf("wrong restore transition from fullscreen=%v, maximized=%v: %+v", tc.fullscreen, tc.maximized, w)
		}
	}
}
