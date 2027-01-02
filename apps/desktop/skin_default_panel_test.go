package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestDefaultPanelNavigation(t *testing.T) {
	size := windowSizeFor(defaultEditorMode)
	for _, lang := range []string{languageEnglish, languageChinese} {
		for _, theme := range []string{"Light", "Dark"} {
			t.Run(lang+"/"+theme, func(t *testing.T) {
				a := skinFixture(defaultSkin)
				a.prefs.Language, a.prefs.Theme = lang, theme
				a.dispatch = func(req map[string]any, _ string) { t.Fatalf("unexpected request: %v", req) }
				card := windowSizeFor(defaultSkin)
				tt := ui.NewTester(a.view, card.width, card.height)
				click := func(label string) {
					t.Helper()
					if err := tt.Click(a.t(label)); err != nil {
						t.Fatal(err)
					}
					tt.Frame()
				}
				snap := func(name string) { saveTestImage(t, tt, lang+"-"+theme+"-"+name+".png") }
				click("Preferences")
				if a.windowMode() != defaultEditorMode {
					t.Fatal("did not open Default settings")
				}
				for _, page := range []string{"Preferences", "Agents", "Summaries", "Appearance"} {
					tt.SetSize(size.width, size.height)
					tt.Frame()
					click(page)
					if a.page != page || a.windowMode() != defaultEditorMode || tt.HasText(a.t("YOUR WORK, VISIBLE.")) || tt.HasText(a.t("STAY IN SYNC")) {
						t.Fatal("inconsistent settings page", page)
					}
					snap(page)
					tt.SetSize(size.minWidth, size.minHeight)
					tt.Frame()
					for _, label := range append([]string{"Skins & settings", "Stop service"}, panelPages[:]...) {
						r, ok := tt.Find(a.t(label))
						if !ok || r.X < 0 || r.X+r.W > float32(size.minWidth)+1 || r.Y > 100+float32(cardCaptionHeight()) {
							t.Fatal("missing navigation", label, r)
						}
					}
					if page == "Appearance" || page == "Summaries" {
						first, ok := tt.Find(a.t("Save changes"))
						tt.Scroll(250, 320, 0, 900)
						tt.Frame()
						if after, found := tt.Find(a.t("Save changes")); !ok || !found || first != after || after.Y+after.H > float32(size.minHeight)+1 {
							t.Fatal("save moved", first, after)
						}
						snap(page + "-end")
						tt.Scroll(250, 320, 0, -900)
						tt.Frame()
					}
				}
				click("Show elapsed time")
				if !a.edit.Dirty {
					t.Fatal("switch did not edit draft")
				}
				click("View profile")
				if !a.profileOpen || !tt.HasText(a.t("Unsaved appearance preview")) {
					t.Fatal("no draft preview", tt.Texts())
				}
				snap("profile")
				click("Done")
				if a.profileOpen || !a.edit.Dirty {
					t.Fatal("closing preview discarded the draft")
				}
				click("Overview")
				if a.windowMode() != defaultSkin {
					t.Fatal("did not restore card")
				}
			})
		}
	}
}

func TestDefaultSheetsAtMinimum(t *testing.T) {
	size := windowSizeFor(defaultEditorMode)
	for _, lang := range []string{languageEnglish, languageChinese} {
		for _, kind := range []string{"setup", "advanced", "icons", "plugins", "skins"} {
			t.Run(lang+"/"+kind, func(t *testing.T) {
				a, _ := managedFixture()
				a.prefs.Language = lang
				a.setupOpen = kind == "setup" || kind == "advanced"
				a.setupAdvanced = kind == "advanced"
				a.toolsOpen = kind == "skins"
				a.markPickerOpen = kind == "icons"
				a.pluginSourceOpen = kind == "plugins"
				tt := ui.NewTester(a.view, size.minWidth, size.minHeight)
				saveTestImage(t, tt, fmt.Sprintf("%s-%s.png", lang, kind))
				closeLabel := "Close"
				if a.markPickerOpen || a.toolsOpen {
					closeLabel = "Done"
				}
				if err := tt.Click(a.t(closeLabel)); err != nil || a.modalOpen() {
					t.Fatal("dialog cannot be closed", err)
				}
			})
		}
	}
}

func TestDefaultTrayLongSessions(t *testing.T) {
	a := skinFixture(defaultSkin)
	w, h := a.traySize()
	a.data.Status.Sessions[0].Summary.Topic = strings.Repeat("title ", 40)
	tt := ui.NewTester(a.trayView, w, h)
	saveTestImage(t, tt, "tray-long.png")
	for _, label := range []string{"Open main window", "Stop service", "Use automatic"} {
		r, ok := tt.Find(a.t(label))
		if !ok || r.X < 0 || r.X+r.W > float32(w)+1 || r.Y+r.H > float32(h)+1 {
			t.Fatal("missing tray action", label, r)
		}
	}
}
