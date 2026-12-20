package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

// This test runs as an overlay in apps/desktop. Use the same loader, mock
// sessions, dimensions and views as the app's own UI tests.
func TestPresenceSkinPreview(t *testing.T) {
	name := os.Getenv("ADP_PREVIEW_SKIN")
	a := skinFixture(name)
	a.prefsPath = filepath.Join(os.Getenv("ADP_PREVIEW_ROOT"), "appearance.json")
	if name == "" {
		a.reloadPacks()
		if a.skinWarning != "" || len(a.userSkins) != 1 {
			t.Fatalf("cannot load skin pack: %s", a.skinWarning)
		}
		for name = range a.userSkins {
			a.prefs.Skin = name
		}
		if dir := os.Getenv("ADP_PREVIEW_MARKS"); dir != "" {
			icons, err := readAgentPack(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			a.agentPacks[a.userSkins[name].agentPack] = icons
		}
	}
	if a.validSkin(name) != name {
		t.Fatalf("unknown skin %q, built-ins are %v", name, skins)
	}
	a.applySkin()
	if a.skinWarning != "" || a.prefs.Skin != name {
		t.Fatalf("cannot render %s: %s", name, a.skinWarning)
	}

	device, panel := windowSizeFor(name), windowSizeFor(classicSkin)
	w, h := a.traySize()
	for _, lang := range []struct{ code, label string }{{"en", languageEnglish}, {"zh", languageChinese}} {
		a.prefs.Language = lang.label
		save := func(page string, width, height int) {
			a.openPage(page)
			saveTestImage(t, ui.NewTester(a.view, width, height), lang.code+"-"+page+".png")
		}
		a.openPage("Overview")
		saveTestImage(t, ui.NewTester(a.view, device.width, device.height), lang.code+"-overview.png")
		saveTestImage(t, ui.NewTester(a.view, device.minWidth, device.minHeight), lang.code+"-minimum.png")
		saveTestImage(t, ui.NewTester(a.trayView, w, h), lang.code+"-tray.png")
		for _, page := range panelPages[1:] {
			save(page, panel.width, panel.height)
		}
	}
}
