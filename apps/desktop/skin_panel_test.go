package main

import (
	"os"
	"runtime"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSkinPanelNavigation(t *testing.T) {
	for _, skin := range skins[1:] {
		t.Run(skin, func(t *testing.T) {
			a := skinFixture(skin)
			a.prefs.Language = languageEnglish
			s := windowSizeFor(skin)
			tt := ui.NewTester(a.view, s.width, s.height)
			click := func(label string) {
				t.Helper()
				r, ok := tt.Find(label)
				if !ok || !a.acceptsPoint(int(r.X+r.W/2), int(r.Y+r.H/2)) {
					t.Fatalf("%s unreachable at %v on %s", label, r, a.page)
				}
				if err := tt.Click(label); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
			}
			click("Skins & settings")
			click("Agents")
			tt.SetSize(760, 620)
			tt.Frame()
			if runtime.GOOS == "darwin" && (a.acceptsPoint(0, 0) || !a.input.key.expanded) {
				t.Fatal("expected a shaped panel")
			}
			click("Install from GitHub or npm…")
			if !a.pluginSourceOpen || a.input.rects != nil {
				t.Fatal("expected a modal with full input")
			}
			click("Close")
			var request map[string]any
			a.dispatch = func(req map[string]any, _ string) { request = req }
			for _, page := range []string{"Appearance", "Summaries"} {
				click(page)
				if a.page != page || a.edit == nil || a.edit.Page != page {
					t.Fatalf("editor missing on %s", page)
				}
				start, _ := tt.Find("Save changes")
				scope, _ := tt.Find("Settings scope")
				tt.Scroll(scope.X+10, scope.Y+6, 0, 190)
				tt.Frame()
				if end, ok := tt.Find("Save changes"); !ok || end != start {
					t.Fatalf("Save button moved: %v -> %v", start, end)
				}
				if after, ok := tt.Find("Settings scope"); ok && after.Y == scope.Y {
					t.Fatal("editor did not scroll")
				}
				request = nil
				a.edit.Dirty = true
				tt.Frame()
				click("Save changes")
				if request["action"] != "save" {
					t.Fatalf("save: %v", request)
				}
			}
			click("Preferences")
			if !tt.HasText("Interface language") {
				t.Fatal("expected preferences")
			}
			click("Window skin")
			if a.input.rects != nil {
				t.Fatal("picker clipped to skin")
			}
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if runtime.GOOS == "darwin" && a.input.rects == nil {
				t.Fatal("picker left input unshaped")
			}
			click("Overview")
			if a.page != "Overview" || a.input.key.expanded || a.prefs.Skin != skin || !tt.HasText("Codex") {
				t.Fatal("lost compact device")
			}
		})
	}
}

func TestSkinPanelSwitchKeepsDraft(t *testing.T) {
	raw, err := os.ReadFile("examples/skins/studio.json")
	if err != nil {
		t.Fatal(err)
	}
	pack, err := parsePack(raw)
	if err != nil {
		t.Fatal(err)
	}
	a := skinFixture(pagerSkin)
	a.userSkins = map[string]*skinPack{pack.Name: pack}
	a.openPage("Appearance")
	tt := ui.NewTester(a.view, 1120, 820)
	draft := a.edit
	draft.Name, draft.Dirty = "My draft", true
	for _, name := range []string{orbitSkin, litoSkin, pack.Name, classicSkin} {
		tt.Key(ui.Cmd, ui.KeyK)
		if !a.toolsOpen {
			t.Fatal("picker shortcut")
		}
		if err := tt.Click(a.t(name)); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if a.prefs.Skin != name || a.page != "Appearance" || a.edit != draft || !tt.HasText("My draft") {
			t.Fatalf("lost draft switching to %s", name)
		}
		if runtime.GOOS == "darwin" && (a.input.rects == nil) != (name == classicSkin) {
			t.Fatal("wrong input shape for", name)
		}
	}
}
