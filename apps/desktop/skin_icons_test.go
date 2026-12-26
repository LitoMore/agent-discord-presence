package main

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestIconArtwork(t *testing.T) {
	seen := map[string]string{}
	for _, name := range skins {
		for _, kind := range []iconKind{appIcon, menuIcon} {
			art := builtInIcons[name][kind]()
			data := art.png()
			if kind == appIcon && name == classicSkin {
				if data != nil {
					t.Fatal("Classic must restore the original application icon")
				}
				continue
			}
			if other := seen[string(data)]; other != "" {
				t.Errorf("%s and %s use the same art", name, other)
			}
			seen[string(data)] = name
			im, err := png.Decode(bytes.NewReader(data))
			if err != nil {
				t.Fatal(name, err)
			}
			b := im.Bounds()
			if b.Dx() != b.Dy() || kind == appIcon && b.Dx() < 512 || kind == menuIcon && b.Dx() < 32 {
				t.Errorf("%s: bad bounds %v", name, b)
			}
			if _, _, _, a := im.At(0, 0).RGBA(); a != 0 {
				t.Errorf("%s: opaque corner", name)
			}
			if kind == menuIcon {
				opaque := 0
				for y := range b.Dy() {
					for x := range b.Dx() {
						r, g, blue, alpha := im.At(x, y).RGBA()
						if r|g|blue != 0 {
							t.Fatal("non-template color", name)
						}
						if alpha > 32767 {
							opaque++
						}
					}
				}
				if opaque < b.Dx()*b.Dy()/10 || opaque > b.Dx()*b.Dy()*3/4 {
					t.Errorf("%s: unexpected mask coverage %d", name, opaque)
				}
			}
		}
	}
}

func TestIndependentIconPreferences(t *testing.T) {
	a := skinFixture(pagerSkin)
	a.prefsPath = filepath.Join(t.TempDir(), "appearance.json")
	a.dispatch = func(map[string]any, string) { t.Fatal("icon choice changed the service") }
	calls := [2]int{}
	for i := range a.iconTargets {
		a.iconTargets[i].set = func(data []byte) error { calls[i]++; return nil }
	}
	a.applySkin()
	a.openPage("Preferences")
	tt := ui.NewTester(a.view, 1120, 820)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(label, err)
		}
		tt.Frame()
	}
	pick := func(kind iconKind, name string) {
		t.Helper()
		click(a.t(kind.label()) + " · " + a.t(name))
	}
	check := func(app, menu string, want [2]int) {
		t.Helper()
		if a.iconName(appIcon) != app || a.iconName(menuIcon) != menu || calls != want {
			t.Fatalf("expected %s / %s with calls %v, got %+v with calls %v", app, menu, want, a.prefs, calls)
		}
	}
	check(pagerSkin, pagerSkin, [2]int{1, 1})
	pick(appIcon, canopySkin)
	check(canopySkin, pagerSkin, [2]int{2, 1})
	pick(menuIcon, laserSkin)
	check(canopySkin, laserSkin, [2]int{2, 2})
	saveTestImage(t, tt, "icon-preferences.png")
	chooseOption(t, tt, a.t("Window skin"), a.t(orbitSkin))
	check(canopySkin, laserSkin, [2]int{2, 2})
	restored := newNativeApp(&Desktop{})
	restored.prefsPath = a.prefsPath
	restored.loadPreferences()
	if !reflect.DeepEqual(restored.prefs, a.prefs) || restored.prefs.Skin != orbitSkin {
		t.Fatal("lost icon preferences", restored.prefs)
	}
	click(a.t("Follow skin for %s", a.t("App icon")))
	check(orbitSkin, laserSkin, [2]int{3, 2})
	click(a.t("Follow skin for %s", a.t("Menu bar icon")))
	check(orbitSkin, orbitSkin, [2]int{3, 3})
	// Freeze the current style by turning off following, even when it
	// matches the skin. The other icon continues to follow the skin.
	click(a.t("Follow skin for %s", a.t("App icon")))
	chooseOption(t, tt, a.t("Window skin"), a.t(classicSkin))
	check(orbitSkin, classicSkin, [2]int{3, 4})
	pick(appIcon, classicSkin)
	check(classicSkin, classicSkin, [2]int{4, 4})
	if a.prefs.AppIcon != classicSkin || a.prefs.MenuBarIcon != "" {
		t.Fatal(a.prefs)
	}
	pick(appIcon, litoSkin)
	check(litoSkin, classicSkin, [2]int{5, 4})
	pick(menuIcon, litoSkin)
	check(litoSkin, litoSkin, [2]int{5, 5})
}

func TestPackIconsAndFallback(t *testing.T) {
	a := newNativeApp(&Desktop{})
	a.prefsPath = filepath.Join(t.TempDir(), "appearance.json")
	if err := os.Mkdir(a.skinDir(), 0700); err != nil {
		t.Fatal(err)
	}
	put := func(name string, data []byte) {
		if err := os.WriteFile(filepath.Join(a.skinDir(), name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	manifest, err := os.ReadFile("examples/skins/studio.json")
	if err != nil {
		t.Fatal(err)
	}
	put("studio.json", manifest)
	put("studio.app.png", builtInIcons[laserSkin][appIcon]().png())
	put("studio.menu.png", builtInIcons[orbitSkin][menuIcon]().png())
	a.reloadPacks()
	a.prefs.Skin = "Studio"
	a.applySkin()
	if a.iconName(appIcon) != "Studio" || a.iconName(menuIcon) != "Studio" {
		t.Fatal("missing pack icons", a.skinWarning)
	}
	a.chooseIcon(menuIcon, "Studio")
	a.prefs.Skin = canopySkin
	a.applySkin()
	if a.iconName(appIcon) != canopySkin || a.iconName(menuIcon) != "Studio" {
		t.Fatal(a.prefs)
	}
	put("studio.menu.png", []byte("invalid"))
	a.reloadPacks()
	a.applySkin()
	if a.skinWarning == "" || a.prefs.MenuBarIcon != "" || a.userSkins["Studio"] == nil {
		t.Fatal("invalid sidecar disabled pack or retained a stale choice")
	}
	a.prefs.Skin = "Studio"
	if a.iconName(menuIcon) != classicSkin || a.iconName(appIcon) != "Studio" {
		t.Fatal("expected per-icon fallback")
	}
}
