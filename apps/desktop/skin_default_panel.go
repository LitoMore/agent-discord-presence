package main

import "github.com/egoist/mygo/ui"

var backIcon = outlineIcon("M15 5L8 12L15 19")

// Keep the system controls and connection indicator in the same place as
// Overview. Only the contents between navigation and save actions scroll.
func (a *nativeApp) defaultPanel(c *ui.Context) {
	t := c.Theme()
	w, _ := c.Size()
	inset := max(24, (w-704)/2)
	ui.Column(c).Fill().Background(t.Background).Children(func() {
		a.defaultHeader(c, false)
		ui.Row(c).Padding(3, inset-6, 12, inset-6).Gap(6).AlignItems(ui.Center).Shrink(0).BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
			for _, page := range panelPages {
				active := a.page == page
				b := cardButton(c.Key("nav-"+page), a.t(page)).AccessSelected(active).Height(35).Padding(0, 4).Gap(5)
				glyph := icons[page]
				if page == "Overview" {
					glyph = backIcon
				} else {
					b.Grow(1)
				}
				if active {
					b.Background(t.Accent.Alpha(.1)).TextColor(t.Accent)
				}
				b.Children(func() {
					ui.Icon(c, glyph).Size(17, 17)
					ui.Text(c, a.t(page)).SingleLine().FontSize(13).FontWeight(560)
				}).OnClick(func() { a.openPage(page) })
				if page == "Overview" {
					ui.Box(c).Width(1).Height(18).Background(t.Border).Margin(0, 3)
				}
			}
		})
		ui.Scroll(c.Key("default-" + a.page)).Grow(1).MinHeight(0).Children(func() {
			ui.Column(c).FillWidth().Padding(19, inset, 23, inset).Children(func() { a.pageView(c) })
		})
		if msg := a.skinError(); msg != "" {
			ui.Text(c, msg).MaxLines(2).Tooltip(msg).FontSize(12).Padding(9, inset).TextColor(t.Danger).Background(t.Danger.Alpha(.07)).Role(ui.RoleAlert).Shrink(0)
		} else if a.notice != "" {
			text := a.t(a.notice)
			ui.Text(c, text).SingleLine().Tooltip(text).FontSize(12).Padding(9, inset).TextColor(t.Success).Background(t.Success.Alpha(.07)).Role(ui.RoleStatus).Shrink(0)
		}
		if a.data != nil && (a.page == "Appearance" || a.page == "Summaries") {
			e := a.editor()
			if a.page == "Summaries" && e.Scope == "antigravity" {
				return
			}
			ui.Row(c).Padding(0, inset).Height(60).Shrink(0).Gap(12).AlignItems(ui.Center).Disabled(a.busy || a.data.ConfigurationError != nil).BorderWidth(1, 0, 0, 0).BorderColor(t.Border).Children(func() {
				reset := "Restore defaults"
				if e.Scope != "global" {
					reset = "Inherit global"
				}
				cardButton(c.Key("reset"), a.t(reset)).Children(func() {
					ui.Icon(c, icons["refresh"]).Size(15, 15)
					ui.Text(c, a.t(reset)).FontSize(12)
				}).OnClick(a.resetEditor)
				ui.Spacer(c)
				if e.Dirty {
					muted(c, a.t("Unsaved changes"))
				}
				ui.PrimaryButton(c, a.t("Save changes")).Disabled(!e.Dirty).Height(34).FontWeight(600).OnClick(a.saveEditor)
			})
		}
	})
}

func sectionTitle(c *ui.Context, title string) {
	ui.Text(c, title).FontSize(17).FontWeight(620).Margin(0, 0, 13, 0)
}

func sectionBreak(c *ui.Context) {
	ui.Box(c).Height(1).Background(c.Theme().Border).Margin(22, 0, 19, 0)
}

func (a *nativeApp) defaultPreferences(c *ui.Context) {
	sectionTitle(c, a.t("Interface"))
	a.interfaceSettings(c)
	sectionBreak(c)
	sectionTitle(c, a.t("Skin & icons"))
	a.iconSettings(c)
	a.connectionSettings(c)
	if a.data != nil {
		a.recentEvents(c)
	}
}

func (a *nativeApp) defaultEditor(c *ui.Context) {
	title := "Activity on Discord"
	if a.page == "Summaries" {
		title = "Automatic summaries"
	}
	ui.Row(c).Gap(12).AlignItems(ui.Center).Margin(0, 0, 17, 0).Children(func() {
		ui.Text(c, a.t(title)).FontWeight(620).FontSize(18).Grow(1)
		caption := muted(c, a.t("Settings scope")).FontSize(12)
		a.scopePicker(c, caption, 184)
	})
	e := a.editor()
	if a.page == "Summaries" && e.Scope == "antigravity" {
		muted(c, a.t("Antigravity shares activity status only. Automatic summaries are unavailable."))
		return
	}
	ui.Column(c.Key(a.page + e.Scope)).Disabled(a.busy || a.data.ConfigurationError != nil).Children(func() {
		if a.page == "Appearance" {
			a.defaultAppearance(c, e)
		} else {
			a.defaultSummaries(c, e)
		}
	})
}

func (a *nativeApp) settingSwitch(c *ui.Context, label string, value *bool) bool {
	changed := false
	ui.Row(c.Key(label)).Gap(12).AlignItems(ui.Center).Children(func() {
		caption := ui.Text(c, a.t(label)).Grow(1).FontSize(13).FontWeight(500)
		changed = ui.Switch(c, value).LabelledBy(caption).Cursor(ui.CursorPointer).Changed()
	})
	return changed
}

func (a *nativeApp) defaultAppearance(c *ui.Context, e *editor) {
	a.activityStrip(c)
	ui.Row(c).AlignItems(ui.Start).Gap(15).Children(func() {
		ui.Column(c).Width(168).Children(func() { a.activityType(c, e) })
		ui.Column(c).Grow(1).MinWidth(0).Children(func() {
			if a.field(c, "Activity name", &e.Name, "{topic}", "{topic} Work summary · {agent} Agent name", 128) {
				e.Dirty = true
			}
		})
	})
	ui.Row(c).Gap(15).AlignItems(ui.Start).Children(func() {
		ui.Column(c).Width(0).Grow(1).Children(func() {
			if a.field(c, "Details", &e.Details, "{phase}", "{phase} Activity state; leave blank to hide this line", 128) {
				e.Dirty = true
			}
		})
		ui.Column(c).Width(0).Grow(1).Children(func() {
			if a.field(c, "Subtitle", &e.Subtitle, "{subtitle}", "{subtitle} Summary subtitle; leave blank to hide this line", 128) {
				e.Dirty = true
			}
		})
	})
	ui.Row(c).Gap(24).Margin(2, 0, 12, 0).Children(func() {
		ui.Column(c).Width(0).Grow(1).Children(func() {
			if a.settingSwitch(c, "Show elapsed time", &e.Timer) {
				e.Dirty = true
			}
		})
		ui.Box(c).Size(1, 18).Background(c.Theme().Border)
		ui.Column(c).Width(0).Grow(1).Children(func() {
			if a.settingSwitch(c, "Show activity image", &e.ShowImage) {
				e.Dirty = true
			}
		})
	})
	a.imageField(c, e)
	ui.Divider(c)
	a.profileButtons(c, e)
}

func (a *nativeApp) defaultSummaries(c *ui.Context, e *editor) {
	t := c.Theme()
	ui.Column(c).Gap(6).Padding(15, 16).Background(t.Surface).Radius(13).Children(func() {
		if a.settingSwitch(c, "Generate summaries automatically", &e.Enabled) {
			e.Dirty = true
		}
		muted(c, a.t("Lifecycle updates continue when automatic summaries are off."))
	})
	ui.Column(c).Disabled(!e.Enabled).Margin(20, 0, 0, 0).Children(func() {
		ui.Row(c).Gap(15).AlignItems(ui.Start).Children(func() {
			ui.Column(c).Width(0).Grow(1).Children(func() { a.modelSource(c, e) })
			ui.Column(c).Width(0).Grow(1).Children(func() { a.modelOverride(c, e) })
		})
		a.modelService(c, e)
		ui.Divider(c)
		ui.Column(c).Margin(17, 0, 0, 0).Children(func() {
			sectionTitle(c, a.t("Summary style"))
			a.promptFields(c, e)
		})
	})
}

// This condensed activity is rendered from the same draft as the full
// Discord profile. Only the profile uses Discord's independent palette.
func (a *nativeApp) activityStrip(c *ui.Context) {
	t := c.Theme()
	act, s, draft := a.preview()
	ui.Row(c).Gap(14).AlignItems(ui.Center).Padding(14, 16).Radius(13).Background(t.Surface).Margin(0, 0, 14, 0).Children(func() {
		if act != nil && act.Assets != nil && act.Assets.LargeImage != "" {
			a.activityImage(c, act, s, t)
		}
		ui.Column(c).Grow(1).MinWidth(0).Gap(4).Children(func() {
			if act == nil {
				muted(c, a.t("No activity to display"))
				return
			}
			ui.Text(c, act.Name).SingleLine().Tooltip(act.Name).FontSize(15).FontWeight(620)
			for _, line := range []string{act.Details, act.State} {
				if line != "" {
					muted(c, line).FontSize(12).SingleLine().Tooltip(line)
				}
			}
			if len(act.Buttons) > 0 {
				ui.Row(c).Gap(7).Children(func() {
					for _, b := range act.Buttons {
						ui.Text(c, b.Label).SingleLine().MinWidth(0).Tooltip(b.URL).FontSize(11).TextColor(t.Accent)
					}
				})
			}
		})
		ui.Column(c).Gap(3).AlignItems(ui.End).Children(func() {
			cardButton(c.Key("preview"), a.t("View profile")).TextColor(t.Accent).Children(func() {
				ui.Text(c, a.t("Discord preview")).FontSize(12).FontWeight(560)
				ui.Icon(c, backIcon).Size(14, 14).Rotate(180)
			}).OnClick(func() { a.profileOpen = true })
			if draft {
				muted(c, a.t("Unsaved appearance preview"))
			}
		})
	})
}

func (a *nativeApp) profileDialog(c *ui.Context) {
	if !a.profileOpen {
		return
	}
	_, h := c.Size()
	a.appModal(c.Key("profile"), &a.profileOpen, func() {
		ui.Column(c).Width(338).Gap(14).Children(func() {
			ui.Scroll(c).MaxHeight(h - 132).Children(func() {
				ui.Column(c).FillWidth().Padding(0, 8).Children(func() { a.profileView(c) })
			})
			ui.Button(c, a.t("Done")).OnClick(func() { a.profileOpen = false })
		})
	})
}

// All settings sheets use the same background, corners and focus handling.
// Illustrated devices keep the toolkit's standard modal and their palette.
func (a *nativeApp) appModal(c *ui.Context, open *bool, content func()) ui.Element {
	if a.prefs.Skin != defaultSkin {
		return ui.Modal(c, open, content)
	}
	t := c.Theme()
	w, h := c.Size()
	return ui.DialogBase(c, open, func(back, panel ui.Element) {
		back.Background(ui.RGBA(10, 15, 36, .24))
		panel.MaxWidth(w-32).MaxHeight(h-38).Padding(20).Gap(12).Radius(18).Background(t.Background).Border(1, t.Border).Shadow(0, 12, 38, 0, ui.RGBA(10, 15, 36, .20))
		content()
	})
}

func (a *nativeApp) agentDialogTitle(c *ui.Context, agent, title string) {
	if a.prefs.Skin != defaultSkin {
		ui.Text(c, title).FontSize(19).FontWeight(600)
		return
	}
	t := c.Theme()
	ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
		a.sessionMark(c, agent, 24, t.Text, false, t.Dark)
		ui.Text(c, title).FontSize(17).FontWeight(620).SingleLine().Tooltip(title)
	})
}
