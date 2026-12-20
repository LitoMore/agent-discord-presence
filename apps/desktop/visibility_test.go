package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestWindowIconDefaults(t *testing.T) {
	a := newNativeApp(&Desktop{})
	a.prefsPath = filepath.Join(t.TempDir(), "appearance.json")
	if err := os.WriteFile(a.prefsPath, []byte(`{"skin":"Laser pop","appIcon":"Orbital radio","menuBarIcon":"Classic"}`), 0600); err != nil {
		t.Fatal(err)
	}
	a.loadPreferences()
	if a.prefs.WindowOpen != (iconVisibility{Dock: true, MenuBar: true}) || a.prefs.WindowClosed != (iconVisibility{MenuBar: true}) {
		t.Fatal("unexpected visibility for existing preferences", a.prefs)
	}
	if a.iconName(appIcon) != orbitSkin || a.iconName(menuIcon) != classicSkin {
		t.Fatal("lost icon selections", a.prefs)
	}
}

func TestWindowIconPreferences(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS icon visibility")
	}
	for _, name := range []string{pagerSkin, classicSkin} {
		t.Run(name, func(t *testing.T) {
			a := skinFixture(name)
			a.prefsPath = filepath.Join(t.TempDir(), "appearance.json")
			a.dispatch = func(map[string]any, string) { t.Fatal("visibility changed the service") }
			a.openPage("Preferences")
			tt := ui.NewTester(a.view, 1120, 820)
			saveTestImage(t, tt, "visibility-"+name+".png")
			click := func(label string) {
				t.Helper()
				if err := tt.Click(label); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
			}
			click("关闭主窗口后 · 菜单栏")
			if !tt.HasText(a.t("Reopen Presence from Finder or Spotlight when both icons are hidden.")) {
				t.Fatal("missing reopen instructions")
			}
			click("主窗口打开时 · Dock")
			click("主窗口打开时 · 菜单栏")
			if !tt.HasText(a.t("Quit Presence")) {
				t.Fatal("no quit action")
			}
			saveTestImage(t, tt, "visibility-hidden-"+name+".png")
			b := newNativeApp(&Desktop{})
			b.prefsPath = a.prefsPath
			b.loadPreferences()
			if b.prefs.WindowOpen != (iconVisibility{}) || b.prefs.WindowClosed != (iconVisibility{}) {
				t.Fatal("explicitly hidden icons were reset", b.prefs)
			}
			click("关闭主窗口后 · Dock")
			click("主窗口打开时 · 菜单栏")
			b.loadPreferences()
			if b.prefs.iconVisibility(false) != (iconVisibility{MenuBar: true}) || b.prefs.iconVisibility(true) != (iconVisibility{Dock: true}) {
				t.Fatal("settings not independent", b.prefs)
			}
		})
	}
}
