package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestDefaultSkinUpgrade(t *testing.T) {
	a := newNativeApp(&Desktop{})
	a.prefsPath = filepath.Join(t.TempDir(), "appearance.json")
	data := []byte(`{"skin":"Classic","appIcon":"Classic","menuBarIcon":"Classic","agentIconPack":"Classic","agentIcons":{"codex":"Classic","pi":"Laser pop"}}`)
	if err := os.WriteFile(a.prefsPath, data, 0600); err != nil {
		t.Fatal(err)
	}
	a.loadPreferences()
	p := a.prefs
	if p.Skin != "Default" || p.AppIcon != "Default" || p.MenuBarIcon != "Default" || p.AgentIconPack != "Default" || p.AgentIcons["codex"] != "Default" || p.AgentIcons["pi"] != laserSkin {
		t.Fatalf("lost pinned choices: %+v", p)
	}
	a.savePreferences()
	saved, err := os.ReadFile(a.prefsPath)
	if err != nil || strings.Contains(string(saved), "Classic") {
		t.Fatal(err, string(saved))
	}
}

func TestDefaultCard(t *testing.T) {
	size := windowSizeFor(defaultSkin)
	if size.width != 444 || size.height != 228+cardCaptionHeight() {
		t.Fatal(size)
	}
	for _, lang := range []string{languageEnglish, languageChinese} {
		t.Run(lang, func(t *testing.T) {
			a := skinFixture(defaultSkin)
			a.prefs.Language = lang
			var requests []map[string]any
			a.dispatch = func(req map[string]any, _ string) { requests = append(requests, req) }
			st := a.data.Status
			tt := ui.NewTester(a.view, size.width, size.height)
			click := func(label string) {
				t.Helper()
				if err := tt.Click(a.t(label)); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
			}
			if !tt.HasText(a.t("Synced to Discord")) || !tt.HasText("重构命令行解析器") || tt.HasText(a.t("Recent events")) || tt.HasText("Claude Code") {
				t.Fatal("incorrect focus card")
			}
			saveTestImage(t, tt, lang+"-default.png")
			tt.SetSize(size.minWidth, size.minHeight)
			tt.Frame()
			click("Skins & settings")
			saveTestImage(t, tt, lang+"-picker.png")
			click("Done")
			click("All sessions")
			click(a.t("Preview %s: %s", "Claude Code", "检查登录流程"))
			saveTestImage(t, tt, lang+"-sessions.png")
			st.Sessions[1].UpdatedAt = 999
			tt.Frame()
			if len(requests) != 0 {
				t.Fatal("browsing changed the live activity")
			}
			click("Pin session")
			if len(requests) != 1 || requests[0]["key"] != "claude-code:two" || a.sessionsOpen {
				t.Fatal(requests)
			}
			st.Pinned = &st.Sessions[1].Key
			st.Selected = st.Pinned
			a.prefs.Theme = "Dark"
			tt.Frame()
			if !tt.HasText("检查登录流程") {
				t.Fatal("missing pinned session")
			}
			saveTestImage(t, tt, lang+"-pinned.png")
			click("Resume auto")
			if len(requests) != 2 || requests[1]["action"] != "pin" || requests[1]["key"] != nil {
				t.Fatal(requests)
			}
			st.Pinned = nil
			st.Selected = &st.Sessions[0].Key
			st.Sessions[0].Summary.Topic = strings.Repeat("重构命令行参数解析器，完善配置文件错误提示", 4)
			tt.SetSize(size.width, size.height)
			tt.Frame()
			saveTestImage(t, tt, lang+"-long.png")
			a.err = "The service is using its last valid configuration."
			tt.Frame()
			saveTestImage(t, tt, lang+"-error.png")
			a.err = ""
			click("Stop service")
			a.data.Status = nil
			tt.Frame()
			saveTestImage(t, tt, lang+"-stopped.png")
			click("Start service")
			if len(requests) != 4 || requests[2]["action"] != "stop" || requests[3]["action"] != "start" {
				t.Fatal(requests)
			}
			st.Sessions = nil
			st.Activity = nil
			a.data.Status = st
			tt.Frame()
			saveTestImage(t, tt, lang+"-empty.png")
			click("Set up an agent")
			if a.page != "Agents" || a.windowMode() != defaultEditorMode {
				t.Fatal(a.page)
			}
			panel := windowSizeFor(defaultEditorMode)
			tt.SetSize(panel.width, panel.height)
			tt.Frame()
			click("Overview")
			if a.windowMode() != defaultSkin {
				t.Fatal(a.windowMode())
			}
		})
	}
}

func TestDefaultSessionOverflowAndExpiry(t *testing.T) {
	a := skinFixture(defaultSkin)
	a.prefs.Language = languageEnglish
	a.dispatch = func(req map[string]any, _ string) { t.Fatalf("unexpected request: %v", req) }
	st := a.data.Status
	for i := range 12 {
		s := st.Sessions[2]
		s.Key = fmt.Sprintf("codex:extra-%02d", i)
		s.State = "error"
		s.Summary = nil
		st.Sessions = append(st.Sessions, s)
	}
	size := windowSizeFor(defaultSkin)
	tt := ui.NewTester(a.view, size.minWidth, size.minHeight)
	if err := tt.Click("All sessions"); err != nil {
		t.Fatal(err)
	}
	tt.Scroll(150, 120, 0, 2000)
	tt.Frame()
	if err := tt.Click("Preview DeepSeek Harness: 补充接口测试"); err != nil {
		t.Fatal(err)
	}
	if a.windowPreview != "deepseek-harness:three" {
		t.Fatal(a.windowPreview)
	}
	st.Sessions = append(st.Sessions[:2], st.Sessions[3:]...)
	tt.Frame()
	// The previewed session ended. A click must not pin its replacement.
	_ = tt.Click("Pin session")
	tt.Key(0, ui.KeyEscape)
	if a.sessionsOpen {
		t.Fatal("failed to dismiss session chooser")
	}
}

func TestDefaultCardControlsFit(t *testing.T) {
	for _, lang := range []string{languageChinese, languageEnglish} {
		a := skinFixture(defaultSkin)
		a.prefs.Language = lang
		st := a.data.Status
		st.Selected = &st.Sessions[2].Key
		st.Pinned = st.Selected
		st.Sessions[2].State = "waiting"
		size := windowSizeFor(defaultSkin)
		tt := ui.NewTester(a.view, size.minWidth, size.minHeight)
		check := func(labels []string) {
			t.Helper()
			for _, label := range labels {
				r, ok := tt.Find(a.t(label))
				if !ok || r.X < 0 || r.Y < 0 || r.X+r.W > float32(size.minWidth)+1 || r.Y+r.H > float32(size.minHeight)+1 {
					t.Fatalf("%s %s off card %v", lang, label, r)
				}
			}
		}
		check([]string{"Skins & settings", "Preferences", "All sessions", "Resume auto", "Stop service"})
		tt.Key(ui.Cmd, ui.KeyK)
		check(append([]string{"Done", "Agents", "Appearance", "Summaries", "Preferences"}, skins...))
	}
}
