package main

import (
	"maps"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
)

func (a *nativeApp) packLabel(key string) string {
	switch key {
	case "":
		return a.t("Follow skin")
	case defaultSkin:
		return a.t("Original icons")
	}
	if stem, ok := strings.CutPrefix(key, "file:"); ok {
		return stem + " · PNG"
	}
	return a.t(key)
}

func (a *nativeApp) agentIconPicker(c *ui.Context) {
	t := c.Theme()
	title := a.t("Agent icons")
	ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Text(c, title).FontSize(12).FontWeight(600)
		ui.Spacer(c)
		if n := len(a.prefs.AgentIcons); n > 0 {
			if n == 1 {
				muted(c, a.t("1 override")).FontSize(11)
			} else {
				muted(c, a.t("%d overrides", n)).FontSize(11)
			}
		}
	})
	b := ui.ButtonBase(c.Key("agent-icons")).Label(a.t("Choose icons")).Tooltip(a.t("Choose icons")).
		Margin(6, 0, 0, 0).Padding(8, 10).FillWidth().AlignItems(ui.Center).Gap(9).Radius(t.Radius + 2).Cursor(ui.CursorPointer).Background(t.Surface)
	if b.Hovered() {
		b.Background(t.SurfaceHover)
	}
	b.Children(func() {
		ui.Text(c, a.packLabel(a.prefs.AgentIconPack)).SingleLine().MinWidth(0).Grow(1).FontSize(12)
		for _, id := range agentIDs {
			a.sessionMark(c, id, 21, t.Text, false, t.Dark)
		}
		ui.Icon(c, icons["chevron"]).Size(12, 12).TextColor(t.TextMuted)
	}).OnClick(func() { a.markTarget = ""; a.markError = ""; a.markPickerOpen = true })
}

func (a *nativeApp) agentIconDialog(c *ui.Context) {
	if !a.markPickerOpen {
		return
	}
	t := c.Theme()
	a.appModal(c.Key("agent-icons"), &a.markPickerOpen, func() {
		ui.Column(c).Width(490).MaxWidthPercent(100).Gap(12).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
				ui.Text(c, a.t("Agent icon pack")).Grow(1).FontSize(18).FontWeight(680)
				ui.Button(c, a.t("Done")).OnClick(func() { a.markPickerOpen = false })
			})
			ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
				caption := ui.Text(c, a.t("Apply to")).FontSize(12).FontWeight(600)
				ids := []string{""}
				for _, agent := range a.agents() {
					ids = append(ids, agent.ID)
				}
				a.selectLabeled(c.Key("agent-target"), &a.markTarget, ids, func(id string) string {
					if id == "" {
						return a.t("All agents")
					}
					return a.agentLabel(id)
				}).LabelledBy(caption).Grow(1)
				ui.Button(c, a.t("Reset icons")).OnClick(func() { a.prefs.AgentIcons = nil; a.markTarget = ""; a.chooseAgentPack("", "") })
			})
			id := a.markTarget
			current := a.prefs.AgentIconPack
			if id != "" {
				current = a.prefs.AgentIcons[id]
			}
			keys := append([]string{""}, slices.Sorted(maps.Keys(a.agentPacks))...)
			keys = append(keys, skins...)
			ui.Scroll(c.Key("mark-list-" + id)).Height(336).FillWidth().Children(func() {
				ui.Column(c).FillWidth().Gap(4).Padding(0, 8, 0, 0).Children(func() {
					for _, key := range keys {
						if p := a.agentPacks[key]; p != nil && id != "" && p[id] == nil {
							continue
						}
						a.markOption(c, id, key, current == key)
					}
				})
			})
			if a.markError != "" {
				ui.Text(c, a.markError).FontSize(12).TextColor(t.Danger).MaxLines(2).Role(ui.RoleAlert)
			}
			ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
				button, hint := "Import icon folder", "Use PNG filenames like codex.png or claude-code.png."
				if id != "" {
					button, hint = "Import PNG", "Choose a square PNG up to 1024 px and 1 MiB."
				}
				ui.Button(c, a.t(button)).OnClick(a.importAgentIcons)
				muted(c, a.t(hint)).Grow(1).MinWidth(0).FontSize(11)
			})
		})
	})
}

func (a *nativeApp) markOption(c *ui.Context, id, key string, checked bool) {
	t := c.Theme()
	label := a.packLabel(key)
	source := key
	if id != "" && key == "" {
		label = a.t("Use icon pack")
		source = a.prefs.AgentIconPack
	}
	b := ui.ButtonBase(c.Key("pack-"+key)).Label(a.t("Agent icons")+" · "+label).Tooltip(label).AccessSelected(checked).
		FillWidth().Height(44).Gap(13).Padding(0, 14).Radius(t.Radius + 2).Cursor(ui.CursorPointer).AlignItems(ui.Center).Background(t.Surface)
	if checked {
		b.Background(t.Accent.Alpha(.12)).Border(1.5, t.Accent)
	} else if b.Hovered() {
		b.Background(t.SurfaceHover)
	}
	b.Children(func() {
		dotInk := t.Border
		if checked {
			dotInk = t.Accent
		}
		ui.Box(c).Size(13, 13).Shrink(0).Radius(7).Border(1.5, dotInk).Center().Children(func() {
			if checked {
				ui.Box(c).Size(7, 7).Radius(4).Background(dotInk)
			}
		})
		ui.Text(c, label).FontSize(13).FontWeight(580).Grow(1).MinWidth(0).SingleLine()
		if id == "" {
			for _, agent := range agentIDs {
				a.drawMark(c, source, agent, 26, t.Text, agent == "codex", t.Dark)
			}
		} else {
			muted(c, a.t("Inactive")).FontSize(11)
			a.drawMark(c, source, id, 26, t.Text, false, t.Dark)
			muted(c, a.t("Selected")).FontSize(11)
			a.drawMark(c, source, id, 26, t.Accent, true, t.Dark)
		}
	}).OnClick(func() { a.chooseAgentPack(id, key) })
}
