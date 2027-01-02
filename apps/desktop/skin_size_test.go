package main

import (
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestSkinWindowPlacement(t *testing.T) {
	work := mygo.Rectangle{X: -1440, Y: 30, Width: 1440, Height: 850}
	device := mygo.Rectangle{X: -480, Y: 35, Width: 460, Height: 316}
	expanded := windowSizeFor(expandedMode).centered(device, work)
	if expanded.X+expanded.Width != 0 || expanded.Y != work.Y {
		t.Fatal(expanded)
	}
	a := skinFixture(pagerSkin)
	a.openPage("Preferences")
	if a.windowMode() != expandedMode {
		t.Fatal("settings stayed compact")
	}
	a.openPage("Overview")
	if a.windowMode() != pagerSkin {
		t.Fatal("lost pager")
	}
}

func TestSkinDeviceSizes(t *testing.T) {
	for _, name := range skins[1:] {
		t.Run(name, func(t *testing.T) {
			s := windowSizeFor(name)
			for _, bounds := range [][2]int{{s.width, s.height}, {s.minWidth, s.minHeight}} {
				for _, lang := range []string{languageEnglish, languageChinese} {
					a := skinFixture(name)
					a.prefs.Language = lang
					tt := ui.NewTester(a.view, bounds[0], bounds[1])
					if !tt.HasText("Codex") {
						t.Fatal("missing activity", bounds)
					}
					for _, label := range []string{"Skins & settings", "Stop sharing", "Use automatic"} {
						b, ok := tt.Find(a.t(label))
						if !ok || !a.acceptsPoint(int(b.X+b.W/2), int(b.Y+b.H/2)) {
							t.Errorf("%s %v %s not clickable at %v", lang, bounds, label, b)
						}
					}
					if err := tt.Click(a.t("Skins & settings")); err != nil || !a.toolsOpen {
						t.Fatalf("%s %v picker: %v", lang, bounds, err)
					}
					for _, item := range append([]string{"Preferences", "Done"}, skins...) {
						b, ok := tt.Find(a.t(item))
						if !ok || b.X < 0 || b.Y < 0 || b.X+b.W > float32(bounds[0]) || b.Y+b.H > float32(bounds[1]) {
							t.Errorf("%s %v %s outside picker: %v", lang, bounds, item, b)
						}
					}
					if err := tt.Click(a.t("Preferences")); err != nil || a.page != "Preferences" {
						t.Fatalf("settings inaccessible %s %v: %v", lang, bounds, err)
					}
				}
			}
		})
	}
}

func TestSkinSmallPagerSessionList(t *testing.T) {
	a := skinFixture(pagerSkin)
	s := windowSizeFor(pagerSkin)
	var request map[string]any
	a.dispatch = func(req map[string]any, _ string) { request = req }
	tt := ui.NewTester(a.view, s.minWidth, s.minHeight)
	if err := tt.Click(a.t("All sessions")); err != nil || !a.sessionsOpen {
		t.Fatal("counter", err)
	}
	tt.Scroll(170, 190, 0, 500)
	tt.Frame()
	last := a.sessions()[2]
	if err := tt.Click(a.t("Pin %s: %s", a.agentLabel(last.agent()), a.sessionTitle(last))); err != nil || request["key"] != last.Key {
		t.Fatal("last session unreachable", err, request)
	}
}
