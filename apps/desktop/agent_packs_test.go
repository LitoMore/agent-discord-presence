package main

import (
	"bytes"
	"image"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestAgentIconPicker(t *testing.T) {
	a := skinFixture(pagerSkin)
	a.prefsPath = filepath.Join(t.TempDir(), "appearance.json")
	a.prefs.Language = languageEnglish
	a.dispatch = func(map[string]any, string) { t.Fatal("icon change sent a service request") }
	a.openPage("Preferences")
	tt := ui.NewTester(a.view, 1120, 820)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	saveTestImage(t, tt, "prefs.png")
	click("Choose icons")
	if !a.markPickerOpen || a.input.rects != nil {
		t.Fatal("missing icon chooser or input mask still active")
	}
	saveTestImage(t, tt, "picker.png")
	before := a.trayStyle()
	click("Agent icons · Canopy FM")
	if a.prefs.AgentIconPack != canopySkin || a.trayStyle() == before {
		t.Fatal("pack or popup not updated", a.prefs)
	}
	click("All agents")
	saveTestImage(t, tt, "dropdown.png")
	click("Claude Code")
	tt.Frame()
	saveTestImage(t, tt, "override.png")
	click("Agent icons · Orbital radio")
	if a.markChoice("claude-code") != orbitSkin || a.markChoice("pi") != canopySkin {
		t.Fatal(a.prefs)
	}
	click("Done")
	a.prefs.Skin = laserSkin
	a.applySkin()
	a.savePreferences()
	other := newNativeApp(&Desktop{})
	other.prefsPath = a.prefsPath
	other.loadPreferences()
	if !reflect.DeepEqual(other.prefs, a.prefs) {
		t.Fatal(other.prefs, a.prefs)
	}
	a.prefs.Language = languageChinese
	tt.Frame()
	a.markPickerOpen = true
	tt.SetSize(760, 620)
	tt.Frame()
	saveTestImage(t, tt, "picker-zh.png")
	click(a.t("Reset icons"))
	if a.markChoice("claude-code") != "" || a.markChoice("pi") != "" {
		t.Fatal(a.prefs)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.markPickerOpen {
		t.Fatal("Escape did not dismiss picker")
	}
}

func TestAgentIconRenders(t *testing.T) {
	for _, name := range skins[1:] {
		a := skinFixture(name)
		size := windowSizeFor(name)
		tt := ui.NewTester(a.view, size.width, size.height)
		saveTestImage(t, tt, name+".png")
		w, h := a.traySize()
		saveTestImage(t, ui.NewTester(a.trayView, w, h), name+"-tray.png")
		a.openPage("Agents")
		tt.SetSize(1120, 820)
		tt.Frame()
		for _, id := range agentIDs {
			if !tt.HasText(a.agentLabel(id)) {
				t.Errorf("%s missing %s", name, id)
			}
		}
	}
}

func TestAgentIconImport(t *testing.T) {
	a := skinFixture(orbitSkin)
	a.prefsPath = filepath.Join(t.TempDir(), "appearance.json")
	source := filepath.Join(t.TempDir(), "studio")
	if err := os.Mkdir(source, 0700); err != nil {
		t.Fatal(err)
	}
	write := func(file string, data []byte) {
		t.Helper()
		if err := os.WriteFile(file, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"codex", "codex.selected", "codex.dark", "codex.selected.dark", "codex.inactive.light", "example-plugin"} {
		write(filepath.Join(source, name+".png"), builtInIcons[pagerSkin][menuIcon]().png())
	}
	write(filepath.Join(source, "claude-code.png"), mustIconData("agents/claude-code.png"))
	write(filepath.Join(source, "other.txt"), []byte("ignore"))
	key, err := a.importAgentPack(source, "")
	if err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(a.skinDir(), "studio.agents")
	if _, err = os.Stat(filepath.Join(dest, "other.txt")); !os.IsNotExist(err) {
		t.Fatal("unrelated file copied")
	}
	if _, err = a.importAgentPack(source, ""); err == nil {
		t.Fatal("existing pack replaced")
	}
	a.chooseAgentPack("", key)
	p := a.agentPacks[key]
	for _, tc := range []struct {
		selected, dark bool
		want           string
	}{
		{false, false, ".inactive.light"}, {true, false, ".selected"}, {true, true, ".selected.dark"}, {false, true, ".dark"},
	} {
		chosen, art := a.resolveMark(a.markChoice("codex"), "codex", tc.selected, tc.dark)
		if chosen != key || art == nil || art != p["codex"][tc.want] {
			t.Fatalf("wrong variant %s", tc.want)
		}
	}
	if chosen, art := a.resolveMark(key, "example-plugin", false, true); chosen != key || art == nil {
		t.Fatal("no plugin fallback")
	}
	if chosen, art := a.resolveMark(key, "pi", true, true); chosen != orbitSkin || art != nil {
		t.Fatal("missing icon did not follow active skin")
	}
	// An arbitrarily named image can be assigned to one agent.
	file := filepath.Join(t.TempDir(), "My stamp.png")
	data := builtInIcons[signalSkin][appIcon]().png()
	write(file, data)
	override, err := a.importAgentPack(file, "pi")
	if err != nil {
		t.Fatal(err)
	}
	a.chooseAgentPack("pi", override)
	b := newNativeApp(&Desktop{})
	b.prefsPath = a.prefsPath
	b.loadPreferences()
	if k, img := b.resolveMark(b.markChoice("pi"), "pi", true, false); k != override || img == nil || b.markChoice("codex") != key {
		t.Fatal(b.prefs, b.skinWarning)
	}
	if got, err := os.ReadFile(file); err != nil || !bytes.Equal(got, data) {
		t.Fatal("import changed original PNG")
	}
	// A matching manifest pairs by filename, independently of its display name.
	studio, err := os.ReadFile("examples/skins/studio.json")
	if err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(a.skinDir(), "studio.json"), studio)
	a.reloadPacks()
	a.prefs.Skin = "Studio"
	a.chooseAgentPack("", "")
	if k, img := a.resolveMark("", "codex", true, false); k != key || img == nil {
		t.Fatal("paired icons not used", k, a.skinWarning)
	}
	if err := os.RemoveAll(dest); err != nil {
		t.Fatal(err)
	}
	a.chooseAgentPack("", key)
	a.reloadPacks()
	a.applySkin()
	if a.prefs.AgentIconPack != "" || a.markChoice("pi") != override || a.prefs.Skin != "Studio" {
		t.Fatal(a.prefs)
	}
}

func TestAgentIconBadImport(t *testing.T) {
	a := skinFixture(classicSkin)
	a.prefsPath = filepath.Join(t.TempDir(), "appearance.json")
	source := t.TempDir()
	file := filepath.Join(source, "codex.png")
	for _, data := range [][]byte{[]byte("not png"), iconPNG(image.NewRGBA(image.Rect(0, 0, 16, 17))), iconPNG(image.NewRGBA(image.Rect(0, 0, 1025, 1025))), make([]byte, (1<<20)+1)} {
		if err := os.WriteFile(file, data, 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := a.importAgentPack(source, ""); err == nil {
			t.Fatal("invalid pack accepted")
		}
		if _, err := a.importAgentPack(file, "codex"); err == nil {
			t.Fatal("invalid icon accepted")
		}
		if entries, err := os.ReadDir(a.skinDir()); err != nil || len(entries) != 0 {
			t.Fatal("broken files left in skin folder", entries)
		}
	}
	if _, err := a.importAgentPack(file, "../test"); err == nil {
		t.Fatal("invalid agent id accepted")
	}
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(a.prefsPath, file); err == nil {
		if _, err := a.importAgentPack(source, ""); err == nil {
			t.Fatal("link accepted")
		}
	}
}
