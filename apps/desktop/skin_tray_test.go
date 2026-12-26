package main

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestTrayDevices(t *testing.T) {
	for _, name := range skins[1:] {
		t.Run(name, func(t *testing.T) {
			a := skinFixture(name)
			var req map[string]any
			a.dispatch = func(r map[string]any, _ string) { req = r }
			w, h := a.traySize()
			tt := ui.NewTester(a.trayView, w, h)
			for _, lang := range []string{languageChinese, languageEnglish} {
				a.prefs.Language = lang
				tt.Frame()
				for _, s := range a.sessions() {
					r, ok := tt.Find(a.t("Pin %s: %s", a.agentLabel(s.agent()), a.sessionTitle(s)))
					if !ok || r.H < 53 {
						t.Errorf("%s: clipped session %s at %v", lang, s.Key, r)
					}
				}
				for _, label := range []string{"Activity source", "Open main window", "Stop service", "Use automatic"} {
					r, ok := tt.Find(a.t(label))
					if !ok || r.X < 0 || r.Y < 0 || r.X+r.W > float32(w) || r.Y+r.H > float32(h) {
						t.Fatalf("%s: invalid bounds %v", label, r)
					}
					if runtime.GOOS == "darwin" && !a.trayInput.acceptsPoint(int(r.X+r.W/2), int(r.Y+r.H/2)) {
						t.Errorf("key outside input mask: %s", label)
					}
				}
			}
			saveTestImage(t, tt, "tray-"+name+".png")
			st := a.data.Status
			pin := func(s session) string { return a.t("Pin %s: %s", a.agentLabel(s.agent()), a.sessionTitle(s)) }
			if err := tt.Click(pin(st.Sessions[1])); err != nil || req["key"] != st.Sessions[1].Key {
				t.Fatal("pin", err, req)
			}
			st.Pinned = &st.Sessions[1].Key
			st.Selected = st.Pinned
			tt.Frame()
			req = nil
			if err := tt.Click("Use automatic"); err != nil || req["action"] != "pin" || req["key"] != nil {
				t.Fatal("automatic", err, req)
			}
			for i := range 10 {
				s := st.Sessions[0]
				s.Key = fmt.Sprintf("codex:log-%d", i)
				s.Summary = nil
				st.Sessions = append(st.Sessions, s)
			}
			tt.Frame()
			first, _ := tt.Find(pin(a.sessions()[0]))
			tt.Scroll(first.X+10, first.Y+10, 0, 2000)
			tt.Frame()
			list := a.sessions()
			last := list[len(list)-1]
			if err := tt.Click(pin(last)); err != nil || req["key"] != last.Key {
				t.Fatal("scroll", err, req)
			}
			if err := tt.Click("Stop service"); err != nil || req["action"] != "stop" {
				t.Fatal("stop", err, req)
			}
			a.data.Status = nil
			tt.Frame()
			if err := tt.Click("Start service"); err != nil || req["action"] != "start" {
				t.Fatal("start", err, req)
			}
		})
	}
}

func TestTrayShapeIsIndependent(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS cutouts")
	}
	a := skinFixture(pagerSkin)
	main := ui.NewTester(a.view, 460, 316)
	tray := ui.NewTester(a.trayView, 360, 540)
	if len(a.input.rects) == 0 || len(a.trayInput.rects) == 0 || !a.trayInput.acceptsPoint(180, 250) {
		t.Fatal("missing pager LCD")
	}
	if err := main.Click(a.t("Skins & settings")); err != nil {
		t.Fatal(err)
	}
	tray.Frame()
	if a.input.rects != nil || len(a.trayInput.rects) == 0 {
		t.Fatal("main modal affected the tray")
	}
	for _, tc := range []struct {
		skin string
		x, y int
	}{{laserSkin, 176, 42}, {canopySkin, 98, 440}, {signalSkin, 173, 120}, {orbitSkin, 128, 12}, {litoSkin, 146, 14}} {
		a.prefs.Skin = tc.skin
		a.applySkin()
		w, h := a.traySize()
		tray.SetSize(w, h)
		tray.Frame()
		if a.trayInput.acceptsPoint(tc.x, tc.y) {
			t.Errorf("%s: cutout intercepts pointer", tc.skin)
		}
	}
	a.prefs.Skin = classicSkin
	tray.Frame()
	if a.trayInput.rects != nil {
		t.Fatal("Classic retained a shaped input region")
	}
}

func TestTrayFirstFrame(t *testing.T) {
	a := skinFixture(classicSkin)
	area := mygo.Rectangle{X: 16, Y: 30, Width: 1200, Height: 800}
	anchor := mygo.Rectangle{X: 1180, Width: 30, Height: 30}
	seen := map[trayStyle]bool{}
	for _, name := range skins {
		a.prefs.Skin = name
		style := a.trayStyle()
		if seen[style] {
			t.Errorf("%s would reuse another skin's frame", name)
		}
		seen[style] = true
		opts := a.trayWindowOptions(anchor, area)
		w, h := a.traySize()
		if !opts.Hidden || opts.Width != w || opts.Height != h {
			t.Errorf("%s must start hidden at %d×%d, got hidden=%v %d×%d", name, w, h, opts.Hidden, opts.Width, opts.Height)
		}
		if opts.X+w != area.X+area.Width || opts.Y != anchor.Height+6 {
			t.Errorf("%s: misplaced first frame at %d,%d", name, opts.X, opts.Y)
		}
	}
}

func TestTrayStyleReuse(t *testing.T) {
	a := skinFixture(classicSkin)
	initial := a.trayStyle()
	a.prefs.MenuBarIcon = pagerSkin
	if a.trayStyle() != initial {
		t.Error("changing the menu bar icon should keep the popup")
	}
	a.prefs.AppIcon = pagerSkin
	if a.trayStyle() == initial {
		t.Error("Classic would show the previous app badge")
	}
	a.prefs.Skin = pagerSkin
	pager := a.trayStyle()
	a.prefs.AppIcon = laserSkin
	if a.trayStyle() != pager {
		t.Error("the pager does not display the app badge")
	}
	a.prefs.Language = languageEnglish
	if a.trayStyle() == pager {
		t.Error("would show the previous language")
	}
	a.prefs.Language = languageChinese
	a.prefs.Theme = "Light"
	if a.trayStyle() == pager {
		t.Error("would show the previous palette")
	}
}
