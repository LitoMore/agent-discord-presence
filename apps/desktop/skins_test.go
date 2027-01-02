package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func skinFixture(skin string) *nativeApp {
	a := fixtureApp()
	a.prefs.Skin = skin
	a.prefs.Language = languageChinese
	st := a.data.Status
	st.Discord = "connected"
	yes := true
	st.ActivityAcknowledged = &yes
	st.Profile = &profile{Username: "milo.dev", GlobalName: "Milo"}
	st.Activity.Name = "Codex"
	st.Activity.Details = "重构命令行解析器"
	st.Activity.State = "工作中"
	st.Sessions[0].Summary.Topic = st.Activity.Details
	st.Sessions[0].UpdatedAt = 1
	st.Sessions[1].Summary.Topic = "检查登录流程"
	var extra session
	_ = json.Unmarshal([]byte(`{"key":"deepseek-harness:three","state":"idle","summary":{"topic":"补充接口测试"}}`), &extra)
	extra.StartedAt = st.Sessions[0].StartedAt
	st.Sessions = append(st.Sessions, extra)
	a.dispatch = func(map[string]any, string) {}
	return a
}
func TestSkinLayouts(t *testing.T) {
	for _, skin := range skins[1:] {
		t.Run(skin, func(t *testing.T) {
			a := skinFixture(skin)
			for _, size := range [][2]int{{1120, 820}, {760, 620}} {
				tt := ui.NewTester(a.view, size[0], size[1])
				prefix := "skin-"
				if size[0] == 760 {
					prefix = "small-"
				}
				saveTestImage(t, tt, prefix+skin+".png")
				if !tt.HasText("Codex") {
					t.Error("missing activity", size)
				}
				for _, info := range tt.AccessAll() {
					if info.Bounds.W > 0 && info.Bounds.H > 0 && (info.Bounds.X < 0 || info.Bounds.X+info.Bounds.W > float32(size[0])+1) {
						t.Errorf("%s overflow %v at %+v", info.Name, info.Bounds, size)
					}
				}
			}
		})
	}
}
func TestSkinStartupDefaults(t *testing.T) {
	for _, tc := range []struct{ name, saved, skin, appIcon, menuIcon string }{
		{"first launch", "", defaultSkin, defaultSkin, defaultSkin},
		{"legacy", `{"language":"zh-CN"}`, defaultSkin, defaultSkin, defaultSkin},
		{"unset", `{"skin":""}`, defaultSkin, defaultSkin, defaultSkin},
		{"explicit pager", `{"skin":"Pocket pager"}`, pagerSkin, pagerSkin, pagerSkin},
		{"explicit Classic", `{"skin":"Classic"}`, defaultSkin, defaultSkin, defaultSkin},
		{"independent icons", `{"skin":"Laser pop","appIcon":"Orbital radio","menuBarIcon":"Classic"}`, laserSkin, orbitSkin, defaultSkin},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := newNativeApp(&Desktop{})
			a.prefsPath = filepath.Join(t.TempDir(), "appearance.json")
			if tc.saved != "" {
				if err := os.WriteFile(a.prefsPath, []byte(tc.saved), 0600); err != nil {
					t.Fatal(err)
				}
			}
			a.loadPreferences()
			if a.windowMode() != tc.skin || a.trayStyle().skin != tc.skin || a.iconName(appIcon) != tc.appIcon || a.iconName(menuIcon) != tc.menuIcon {
				t.Fatalf("unexpected startup appearance: %+v", a.prefs)
			}
		})
	}
}

func TestSkinSwitch(t *testing.T) {
	a := fixtureApp()
	a.prefsPath = filepath.Join(t.TempDir(), "appearance.json")
	a.dispatch = func(map[string]any, string) { t.Fatal("skin change sent a service request") }
	tt := ui.NewTester(a.view, 1120, 820)
	if err := tt.Click("Skins & settings"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click(orbitSkin); err != nil {
		t.Fatal(err)
	}
	restored := newNativeApp(&Desktop{})
	restored.prefsPath = a.prefsPath
	restored.loadPreferences()
	if restored.prefs.Skin != orbitSkin {
		t.Fatal(restored.prefs)
	}
	if err := tt.Click("Skins & settings"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click(defaultSkin); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Designing the desktop app") {
		t.Fatal("could not return to Default")
	}
}

func TestSkinControls(t *testing.T) {
	for _, name := range skins[1:] {
		t.Run(name, func(t *testing.T) {
			a := skinFixture(name)
			var requests []map[string]any
			a.dispatch = func(req map[string]any, _ string) { requests = append(requests, req) }
			tt := ui.NewTester(a.view, 760, 620)
			click := func(s string) {
				t.Helper()
				if err := tt.Click(s); err != nil {
					t.Fatal(err)
				}
			}
			click(a.t("Pin %s: %s", "Codex", "重构命令行解析器"))
			click(a.t("Use automatic"))
			click(a.t("Stop sharing"))
			if len(requests) != 3 || requests[0]["key"] != "codex:one" || requests[1]["action"] != "pin" || requests[1]["key"] != nil || requests[2]["action"] != "stop" {
				t.Fatal(requests)
			}
			a.data.Status = nil
			stopped := ui.NewTester(a.view, 760, 620)
			if err := stopped.Click(a.t("Start sharing")); err != nil || requests[len(requests)-1]["action"] != "start" {
				t.Fatal(err, requests)
			}
		})
	}
}

func skinExample(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("examples/skins/studio.json")
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestSkinFileDiscoveryAndFallback(t *testing.T) {
	a := fixtureApp()
	a.prefsPath = filepath.Join(t.TempDir(), "appearance.json")
	if err := os.Mkdir(a.skinDir(), 0700); err != nil {
		t.Fatal(err)
	}
	write := func(file, body string) {
		if err := os.WriteFile(filepath.Join(a.skinDir(), file), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	raw := skinExample(t)
	for _, name := range []string{"Amber", "Blue", "Citrus"} {
		write(name+".json", strings.Replace(raw, "Studio", name, 1))
	}
	write("broken.json", "{}")
	a.loadPreferences()
	if a.skinWarning == "" || len(a.userSkins) != 3 {
		t.Fatal(a.skinWarning, len(a.userSkins))
	}
	tt := ui.NewTester(a.view, 1120, 820)
	if err := tt.Click("Preferences"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Window skin"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Amber") {
		tt.Key(0, ui.KeySpace)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyEnter)
	if a.prefs.Skin != "Amber" {
		t.Fatal(a.prefs.Skin)
	}
	a.loadPreferences()
	if a.prefs.Skin != "Amber" {
		t.Fatal("custom skin did not persist")
	}
	write("Amber.json", "{}")
	a.loadPreferences()
	if a.prefs.Skin != defaultSkin {
		t.Fatal("invalid skin was not reset")
	}
}

func TestSkinInvalidPacks(t *testing.T) {
	raw := skinExample(t)
	for _, pair := range [][2]string{
		{`"keyInk":"#f8f5ee"`, `"keyInk":"invalid"`},
		{"[105,82,44]", "[105,82,0]"},
		{"[815,60,135,44]", "[100,60,135,44]"},
		{"[815,60,135,44]", "[815,60]"},
		{"\"art\"", "\"random\""},
		{"\"version\": 1", "\"version\": 2"},
		{"#263149", "not a color"},
		{"\"layers\": [", "\"layers\": [{\"type\":\"script\"},"},
		{"\"layers\": [", "\"layers\": [{\"type\":\"polygon\",\"points\":[[0],[5],[8]]},"},
		{"\"layers\": [", "\"layers\": [{\"type\":\"panel\",\"box\":[0,0,1100,400]},"},
		{"\"sessions\"", "\"output\""},
		{"\"output\"", "\"text\""},
		{"\"power\"", "\"power\",\"when\":\"running\""},
		{"\"layers\": [", "\"layers\": [{\"type\":\"button\",\"action\":\"launch\",\"box\":[0,0,200,100]},"},
		{"\"layers\": [", "\"layers\": [{\"type\":\"button\",\"action\":\"Agents\",\"box\":[0,0,1000,640]},"},
	} {
		if _, err := parsePack([]byte(strings.Replace(raw, pair[0], pair[1], 1))); err == nil {
			t.Errorf("accepted %q", pair)
		}
	}
}

func TestSkinExternalExampleAndArtwork(t *testing.T) {
	a := skinFixture(defaultSkin)
	a.prefsPath = filepath.Join(t.TempDir(), "appearance.json")
	if err := os.Mkdir(a.skinDir(), 0700); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile("examples/skins/studio.json")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(a.skinDir(), "test.json")
	if err = os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	a.reloadPacks()
	a.prefs.Skin = "Studio"
	if a.validSkin(a.prefs.Skin) != a.prefs.Skin {
		t.Fatal(a.skinWarning)
	}
	tt := ui.NewTester(a.view, 1120, 820)
	saveTestImage(t, tt, "skin-Studio.png")
	if !tt.HasText("Codex") {
		t.Fatal("external template did not render")
	}
	if err = os.WriteFile(path, []byte(strings.Replace(string(raw), "\"logo\"", "\"image\"", 1)), 0600); err != nil {
		t.Fatal(err)
	}
	a.reloadPacks()
	a.applySkin()
	if a.prefs.Skin != defaultSkin || a.skinWarning == "" {
		t.Fatal("missing PNG should fall back to Default")
	}
	if err = os.WriteFile(filepath.Join(a.skinDir(), "test.png"), mustIconData("agents/codex-color.png"), 0600); err != nil {
		t.Fatal(err)
	}
	a.reloadPacks()
	a.prefs.Skin = "Studio"
	a.applySkin()
	if a.skinImage == nil || a.skinWarning != "" {
		t.Fatal(a.skinWarning)
	}
	a.prefs.Skin = defaultSkin
	a.applySkin()
	if a.skinImage != nil {
		t.Fatal("custom artwork not released")
	}
	if err := os.Remove(filepath.Join(a.skinDir(), "test.png")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(a.skinDir(), "test.webp"), mustIconData("skins/orbit.webp"), 0600); err != nil {
		t.Fatal(err)
	}
	a.reloadPacks()
	a.prefs.Skin = "Studio"
	a.applySkin()
	if a.skinImage == nil || a.skinWarning != "" {
		t.Fatal("missing WebP", a.skinWarning)
	}
}

func (a *nativeApp) acceptsPoint(x, y int) bool { return a.input.acceptsPoint(x, y) }
func (in *skinInput) acceptsPoint(x, y int) bool {
	if in.rects == nil {
		return true
	}
	for _, r := range in.rects {
		if x >= r.X && x < r.X+r.Width && y >= r.Y && y < r.Y+r.Height {
			return true
		}
	}
	return false
}

func TestSkinWindowRegions(t *testing.T) {
	if !windowChrome.inputRegions {
		t.Skip("shaped skin windows")
	}
	cases := map[string][][2]int{
		pagerSkin:  {{722, 233}, {30, 81}, {539, 555}},
		laserSkin:  {{298, 149}, {665, 113}, {110, 497}, {40, 70}},
		canopySkin: {{254, 170}, {579, 187}, {35, 327}, {593, 533}, {633, 510}},
		orbitSkin:  {{61, 213}, {370, 168}, {175, 420}, {480, 425}},
		signalSkin: {{294, 287}, {463, 290}, {380, 521}},
		litoSkin:   {{72, 86}, {742, 181}, {330, 546}},
	}
	for _, skin := range skins[1:] {
		t.Run(skin, func(t *testing.T) {
			a := skinFixture(skin)
			tt := ui.NewTester(a.view, 760, 620)
			tt.SetTitleBar(ui.TitleBar{Left: 72, Bottom: 28, Height: 42})
			img := tt.Image()
			if len(a.input.rects) == 0 {
				t.Fatal("missing window controls or mask")
			}
			for _, pt := range cases[skin] {
				x, y := pt[0], pt[1]
				if alpha := img.RGBAAt(x, y).A; a.acceptsPoint(x, y) || alpha > 50 {
					t.Errorf("hole %d,%d has alpha %d and receives input %v", x, y, alpha, a.acceptsPoint(x, y))
				}
			}
			for _, label := range []string{"Close window", "Minimize window", "Toggle full screen", "Skins & settings", "Use automatic", "Stop sharing"} {
				b, ok := tt.Find(a.t(label))
				if !ok || !a.acceptsPoint(int(b.X+b.W/2), int(b.Y+b.H/2)) {
					t.Errorf("missing input %s at %+v", label, b)
				}
			}
			for _, label := range []string{"Close window", "Minimize window", "Toggle full screen"} {
				if err := tt.Click(a.t(label)); err != nil {
					t.Fatal(label, err)
				}
			}
			if a.acceptsPoint(20, 15) {
				t.Error("old traffic light region still blocks the desktop")
			}
			if err := tt.Click(a.t("Skins & settings")); err != nil {
				t.Fatal(err)
			}
			if !a.toolsOpen || a.input.rects != nil {
				t.Fatal("menu needs the entire window")
			}
			if err := tt.Click(a.t("Done")); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if len(a.input.rects) == 0 {
				t.Fatal("mask missing after closing menu")
			}
			a.openPage("Preferences")
			tt.Frame()
			if !a.input.key.expanded || len(a.input.rects) == 0 || a.acceptsPoint(1, 1) {
				t.Fatal("Preferences needs its own panel mask")
			}
		})
	}
}

// Centers measured on the 760 × 620 render. These must stay on the
// physical keys even if the title bar or the layout insets change.
func TestSkinKeyRegistration(t *testing.T) {
	if !windowChrome.skinControls {
		t.Skip("custom skin window keys")
	}
	for _, tc := range []struct {
		name   string
		points [6][2]int
	}{
		{pagerSkin, [6][2]int{{159, 151}, {197, 151}, {235, 151}, {141, 414}, {369, 414}, {598, 414}}},
		{laserSkin, [6][2]int{{108, 163}, {129, 152}, {150, 144}, {371, 472}, {466, 472}, {596, 472}}},
		{canopySkin, [6][2]int{{384, 206}, {420, 206}, {457, 206}, {594, 520}, {478, 517}, {470, 571}}},
		{orbitSkin, [6][2]int{{315, 384}, {365, 379}, {415, 372}, {641, 143}, {636, 389}, {639, 293}}},
		{litoSkin, [6][2]int{{40, 134}, {76, 134}, {112, 134}, {313, 134}, {193, 290}, {678, 459}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := skinFixture(tc.name)
			tt := ui.NewTester(a.view, 760, 620)
			labels := []string{a.t("Close window"), a.t("Minimize window"), a.t("Toggle full screen"), a.t("Skins & settings"), a.t("Use automatic"), a.t("Stop sharing")}
			if tc.name == pagerSkin {
				labels[4] = a.t("Pin %s: %s", "Codex", "重构命令行解析器")
			}
			for i, pt := range tc.points {
				b, ok := tt.Find(labels[i])
				dx, dy := b.X+b.W/2-float32(pt[0]), b.Y+b.H/2-float32(pt[1])
				if !ok || dx*dx+dy*dy > 9 || !a.acceptsPoint(pt[0], pt[1]) {
					t.Errorf("%s should be centered at %v, got %+v", labels[i], pt, b)
				}
			}
		})
	}
}

func TestSkinSwitchDiscoverability(t *testing.T) {
	for _, name := range skins[1:] {
		t.Run(name, func(t *testing.T) {
			a := skinFixture(name)
			for _, lang := range []string{languageEnglish, languageChinese} {
				a.prefs.Language = lang
				for _, size := range [][2]int{{760, 620}, {1120, 820}} {
					tt := ui.NewTester(a.view, size[0], size[1])
					if !tt.HasText(a.t("Skins")) {
						t.Errorf("switch caption missing in %s at %v", lang, size)
					}
				}
			}
		})
	}
}

func TestSkinCharmAndCaption(t *testing.T) {
	// Sample the charm and caption along the switch's vertical centerline.
	// Title bar insets and window size change the artwork's scale and position.
	for _, tc := range []struct {
		skin             string
		charmY, captionY float32
	}{
		{canopySkin, .36, .84},
		{orbitSkin, .26, .80},
	} {
		t.Run(tc.skin, func(t *testing.T) {
			for _, size := range [][2]int{{760, 620}, {1120, 820}} {
				for _, fraction := range []float32{tc.charmY, tc.captionY} {
					a := skinFixture(tc.skin)
					tt := ui.NewTester(a.view, size[0], size[1])
					b, ok := tt.Find(a.t("Skins & settings"))
					if !ok {
						t.Fatalf("missing skin switch at %v", size)
					}
					x, y := b.X+b.W/2, b.Y+b.H*fraction
					tt.Move(x, y)
					tt.Frame()
					if !a.acceptsPoint(int(x), int(y)) || tt.Cursor() != ui.CursorPointer {
						t.Errorf("%v: missing pointer target at (%v, %v)", size, x, y)
					}
					tt.ClickAt(x, y)
					if !a.toolsOpen {
						t.Errorf("%v: picker did not open at (%v, %v)", size, x, y)
					}
				}
			}
		})
	}
}

func TestSkinLitoMoreLiveBadge(t *testing.T) {
	a := skinFixture(litoSkin)
	s := windowSizeFor(litoSkin)
	tt := ui.NewTester(a.view, s.width, s.height)
	if !tt.HasText("LIVE") || tt.HasText("OFF") {
		t.Fatal("missing running badge")
	}
	a.data.Status = nil
	tt.Frame()
	if !tt.HasText("OFF") || tt.HasText("LIVE") {
		t.Fatal("badge did not follow the stopped service")
	}
}

func TestSkinEmbeddedSwitch(t *testing.T) {
	raw := skinExample(t)
	p, err := parsePack([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	a := skinFixture("Painted switch")
	a.userSkins = map[string]*skinPack{a.prefs.Skin: p}
	for _, size := range [][2]int{{760, 620}, {1120, 820}} {
		a.toolsOpen = false
		tt := ui.NewTester(a.view, size[0], size[1])
		if err := tt.Click(a.t("Skins & settings")); err != nil || !a.toolsOpen {
			t.Fatalf("%v switch failed: %v", size, err)
		}
	}
}

func TestSkinMoreSessions(t *testing.T) {
	for _, name := range []string{pagerSkin, laserSkin, orbitSkin, canopySkin} {
		t.Run(name, func(t *testing.T) {
			a := skinFixture(name)
			tt := ui.NewTester(a.view, 760, 620)
			st := a.data.Status
			st.Sessions = append(st.Sessions, session{Key: "codex:four"}, session{Key: "codex:five"})
			tt.Frame()
			if err := tt.Click(a.t("All sessions")); err != nil {
				t.Fatal(err)
			}
			if !a.sessionsOpen || a.input.rects != nil {
				t.Fatal("missing session chooser")
			}
			if err := tt.Click(a.t("Done")); err != nil {
				t.Fatal(err)
			}
			if a.sessionsOpen {
				t.Fatal("session chooser stayed open")
			}
		})
	}
}

func TestSkinPagerBrowseAndPin(t *testing.T) {
	a := skinFixture(pagerSkin)
	var requests []map[string]any
	a.dispatch = func(req map[string]any, _ string) { requests = append(requests, req) }
	tt := ui.NewTester(a.view, 760, 620)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(a.t(label)); err != nil {
			t.Fatal(label, err)
		}
	}
	click("Previous session")
	if a.windowPreview != "deepseek-harness:three" || !tt.HasText("03/03") {
		t.Fatal("missing wraparound", a.windowPreview)
	}
	saveTestImage(t, tt, "pager-long.png")
	click("Next session")
	if a.windowPreview != "" || !tt.HasText("01/03") {
		t.Fatal("failed to return to live page")
	}
	click("Next session")
	if a.windowPreview != "claude-code:two" || !tt.HasText(a.t("Session preview")) || len(requests) != 0 {
		t.Fatal(a.windowPreview, requests)
	}
	st := a.data.Status
	st.Sessions[1].UpdatedAt = st.Sessions[0].UpdatedAt + 1
	tt.Frame()
	if !tt.HasText("01/03") {
		t.Fatal("preview lost its place after reorder")
	}
	click(a.t("Pin %s: %s", "Claude Code", "检查登录流程"))
	if len(requests) != 1 || requests[0]["key"] != "claude-code:two" || a.windowPreview != "" {
		t.Fatal(requests)
	}
	st.Pinned = &st.Sessions[1].Key
	st.Selected = st.Pinned
	st.Activity = nil
	tt.Frame()
	saveTestImage(t, tt, "pager-locked.png")
	click("Use automatic")
	if len(requests) != 2 || requests[1]["action"] != "pin" || requests[1]["key"] != nil {
		t.Fatal(requests)
	}
	st.Pinned = nil
	click("Next session")
	st.Sessions = st.Sessions[1:]
	tt.Frame()
	if a.windowPreview != "" || len(requests) != 2 {
		t.Fatal("expired preview did not return to live session")
	}
	click("Skins & settings")
	saveTestImage(t, tt, "pager-picker.png")
	click(canopySkin)
	if a.prefs.Skin != canopySkin {
		t.Fatal(a.prefs.Skin)
	}
}

func TestSkinPagerOffline(t *testing.T) {
	a := skinFixture(pagerSkin)
	a.prefs.Language = languageEnglish
	a.data.Status.Sessions = nil
	a.data.Status.Activity = nil
	tt := ui.NewTester(a.view, 760, 620)
	saveTestImage(t, tt, "pager-empty.png")
	if !tt.HasText("00/00") {
		t.Fatal("missing empty state")
	}
	a.data.Status = nil
	tt.Frame()
	saveTestImage(t, tt, "pager-off.png")
	if !tt.HasText("Start sharing") {
		t.Fatal("missing start key")
	}
	if err := tt.Click("Set up an agent"); err != nil || a.page != "Agents" {
		t.Fatal(err, a.page)
	}
}

func TestSkinPickerShortcut(t *testing.T) {
	a := skinFixture(defaultSkin)
	a.prefsPath = filepath.Join(t.TempDir(), "appearance.json")
	tt := ui.NewTester(a.view, 760, 620)
	for _, skin := range []string{pagerSkin, canopySkin, laserSkin, defaultSkin} {
		tt.Key(ui.Cmd, ui.KeyK)
		if !a.toolsOpen {
			t.Fatalf("no picker over %s", a.prefs.Skin)
		}
		if err := tt.Click(a.t(skin)); err != nil || a.prefs.Skin != skin || a.toolsOpen {
			t.Fatal(skin, err, a.prefs.Skin)
		}
	}
}
