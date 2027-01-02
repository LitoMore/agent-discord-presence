package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// Thin outline controls share the system foreground in both appearances.
func outlineIcon(path string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8"><path d="` + path + `"/></svg>`))
}

var (
	shirtIcon = outlineIcon("M8 3L2 6L4 11L7 10V21H17V10L20 11L22 6L16 3C15.4 7 8.6 7 8 3Z")
	gearIcon  = outlineIcon("M9.5 4.5L10.2 2.5H13.8L14.5 4.5L16.7 5.8L18.8 5.4L20.7 8.6L19.2 10.2V13.8L20.7 15.4L18.8 18.6L16.7 18.2L14.5 19.5L13.8 21.5H10.2L9.5 19.5L7.3 18.2L5.2 18.6L3.3 15.4L4.8 13.8V10.2L3.3 8.6L5.2 5.4L7.3 5.8ZM8.6 12A3.4 3.4 0 1 0 15.4 12A3.4 3.4 0 1 0 8.6 12")
	powerIcon = outlineIcon("M12 2V12M6.2 5.9A9 9 0 1 0 17.8 5.9")
)

func cardButton(c *ui.Context, label string) ui.Element {
	t := c.Theme()
	b := ui.ButtonBase(c).Label(label).Tooltip(label).Cursor(ui.CursorPointer).Height(32).Padding(0, 7).Center().Gap(6).Radius(8).TextColor(t.TextMuted)
	if b.Pressed() {
		b.Background(t.SurfacePressed)
	} else if b.Hovered() {
		b.Background(t.SurfaceHover).TextColor(t.Text)
	}
	return b
}

func (a *nativeApp) defaultHeader(c *ui.Context, compact bool) {
	t := c.Theme()
	if windowChrome.defaultCaption {
		a.defaultTitleBar(c)
	} else if !windowChrome.skinControls {
		ui.Box(c).Height(max(c.TitleBar().Bottom, float32(cardCaptionHeight()))).Shrink(0)
	}
	// Reserve the left side for the native macOS traffic lights.
	ui.Row(c).Height(47).Shrink(0).DragWindow().Padding(0, 12).AlignItems(ui.Center).Children(func() {
		ui.Box(c).Width(104)
		ui.Row(c).Grow(1).MinWidth(0).Center().Children(func() {
			if a.data != nil {
				a.skinStatus(c, t.TextMuted, 12)
			}
		})
		ui.Row(c).Width(104).Justify(ui.End).Children(func() {
			cardButton(c.Key("tools"), a.t("Skins & settings")).Tooltip(a.skinSwitchHint()).Children(func() {
				ui.Icon(c, shirtIcon).Size(17, 17)
				ui.Text(c, a.t("Skins")).FontSize(12).FontWeight(500)
			}).OnClick(func() { a.toolsOpen = true })
			if !compact {
				a.cardPower(c)
				return
			}
			cardButton(c.Key("preferences"), a.t("Preferences")).Children(func() {
				ui.Icon(c, gearIcon).Size(18, 18)
			}).OnClick(func() { a.openPage("Preferences") })
		})
	})
}

func (a *nativeApp) cardPower(c *ui.Context) {
	t := c.Theme()
	label := a.t("Start service")
	if a.running() {
		label = a.t("Stop service")
	}
	b := cardButton(c.Key("power"), label).Disabled(a.busy || a.data == nil)
	if !a.running() {
		b.Background(t.Accent.Alpha(.1)).TextColor(t.Accent)
	}
	b.Children(func() {
		if a.running() {
			ui.Icon(c, powerIcon).Size(18, 18)
		} else {
			ui.Icon(c, skinSymbols["play"]).Size(13, 13)
			if a.page == "Overview" {
				ui.Text(c, label).FontSize(12)
			}
		}
	}).OnClick(a.power)
}
func (a *nativeApp) defaultOverview(c *ui.Context) {
	t := c.Theme()
	list := a.sessions()
	ui.Column(c).Fill().Background(t.Background).DragWindow().Children(func() {
		a.defaultHeader(c, true)
		ui.Column(c).Grow(1).MinHeight(0).Padding(0, 23, 5, 23).Gap(10).Justify(ui.Center).Children(func() {
			if msg := a.skinError(); msg != "" {
				ui.Text(c, msg).SingleLine().Tooltip(msg).Role(ui.RoleAlert).TextColor(t.Danger).FontSize(12)
			}
			switch s := a.selected(); {
			case s != nil:
				a.defaultActivity(c, *s)
			case a.data == nil:
				muted(c, a.t("Connecting to the local service…"))
			case !a.running():
				ui.Text(c, a.t("The local service is stopped")).FontSize(18).FontWeight(600)
				muted(c, a.t("Start the service to receive activity from your agents."))
			case len(list) == 0:
				ui.Text(c, a.t("Waiting for your agent")).FontSize(18).FontWeight(600)
				ui.Row(c).Children(func() {
					ui.Button(c, a.t("Set up an agent")).OnClick(func() { a.openPage("Agents") })
				})
			default:
				ui.Text(c, a.t("Choose a session")).FontSize(18).FontWeight(600)
			}
		})
		a.defaultFooter(c, list)
	})
}

func (a *nativeApp) defaultActivity(c *ui.Context, s session) {
	t := c.Theme()
	ui.Row(c).Gap(9).AlignItems(ui.Center).Children(func() {
		a.sessionMark(c, s.agent(), 32, t.Text, true, t.Dark)
		name := a.agentLabel(s.agent())
		ui.Text(c, name).Grow(1).MinWidth(0).SingleLine().Tooltip(name).FontSize(17).FontWeight(600)
		color := t.TextMuted
		switch s.State {
		case "working":
			color = t.Accent
		case "waiting":
			color = t.Warning
		case "error":
			color = t.Danger
		}
		dot(c, color)
		ui.Text(c, a.t(stateLabels[s.State])).FontSize(13).TextColor(t.TextMuted)
		if s.StartedAt > 0 {
			ui.Text(c, "·  "+elapsed(s.StartedAt)).FontSize(13).TextColor(t.TextMuted)
		}
	})
	title := a.sessionTitle(s)
	ui.Text(c, title).MaxLines(2).Tooltip(title).FontSize(22).FontWeight(600)
}

func (a *nativeApp) defaultFooter(c *ui.Context, list []session) {
	t := c.Theme()
	ui.Row(c).Height(57).Shrink(0).BorderWidth(1, 0, 0, 0).BorderColor(t.Border).Padding(0, 14, 0, 17).Gap(9).AlignItems(ui.Center).Children(func() {
		open := func() { a.windowPreview = ""; a.sessionsOpen = true }
		if len(list) > 0 {
			count := a.t("%d sessions", len(list))
			if len(list) == 1 {
				count = a.t("1 session")
			}
			cardButton(c.Key("sessions"), a.t("All sessions")).Children(func() {
				for i, s := range list[:min(3, len(list))] {
					b := ui.Box(c).Size(23, 23).Radius(12).Border(1, t.Border).Background(t.Background).Center()
					if i > 0 {
						b.Margin(0, 0, 0, -10)
					}
					b.Children(func() { a.sessionMark(c, s.agent(), 17, t.Text, false, t.Dark) })
				}
				ui.Text(c, count).FontSize(13).FontWeight(500).TextColor(t.Text)
				ui.Icon(c, icons["chevron"]).Size(14, 14)
			}).OnClick(open)
		}
		ui.Spacer(c)
		if a.pinned() || len(list) > 0 {
			label, action := a.t("Auto follow"), open
			if a.pinned() {
				label, action = a.t("Resume auto"), a.toggleAuto
			}
			b := cardButton(c.Key("auto"), label).Disabled(a.busy)
			if a.pinned() {
				b.Background(t.Accent.Alpha(.1)).TextColor(t.Accent)
			} else {
				b.Tooltip(a.t("Shows the most recently active working session"))
			}
			b.Children(func() {
				ui.Icon(c, icons["refresh"]).Size(16, 16).TextColor(t.Accent)
				ui.Text(c, label).FontSize(12).FontWeight(500)
			}).OnClick(action)
			ui.Box(c).Size(1, 19).Background(t.Border)
		}
		a.cardPower(c)
	})
}

func (a *nativeApp) cardDialog(c *ui.Context, open *bool, title string, body func(w, h float32)) {
	w, h := c.Size()
	top := float32(cardCaptionHeight())
	w, h = min(w, 464), min(h-top, 390)
	if a.toolsOpen {
		rows := (len(skins) + len(a.userSkins) + 1) / 2
		h = min(h, 98+54*float32(rows))
	}
	t := c.Theme()
	ui.DialogBase(c, open, func(back, panel ui.Element) {
		back.Background(ui.RGBA(10, 15, 36, .24)).Padding(top, 0, 0, 0)
		panel.Width(w).Height(h).Background(t.Background).Radius(14).Padding(0, 14)
		ui.Row(c).Height(46).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Width(62)
			ui.Spacer(c)
			ui.Text(c, title).FontSize(14).FontWeight(600)
			ui.Spacer(c)
			cardButton(c.Key("done"), a.t("Done")).Children(func() { ui.Text(c, a.t("Done")).FontSize(12) }).OnClick(func() { *open = false })
		})

		body(w-28, h)
	})
}

// Keep the live selection visible while browsing. Only the explicit pin
// action changes Discord. A re-sort or expired preview must never pin a
// different session in its place.
func (a *nativeApp) defaultSessions(c *ui.Context) {
	t := c.Theme()
	list := a.sessions()
	var preview *session
	a.cardDialog(c.Key("sessions"), &a.sessionsOpen, a.t("Choose a session"), func(_, _ float32) {
		ui.Scroll(c).Grow(1).MinHeight(0).Children(func() {
			ui.Column(c).FillWidth().Gap(2).Children(func() {
				if len(list) == 0 {
					muted(c, a.t("No active sessions"))
				}
				for _, s := range list {
					live := a.data.Status.Selected != nil && *a.data.Status.Selected == s.Key
					name, title := a.agentLabel(s.agent()), a.sessionTitle(s)
					b := cardButton(c.Key(s.Key), a.t("Preview %s: %s", name, title)).Height(42).Tooltip(title).Gap(9)
					if a.windowPreview == s.Key {
						preview = &s
						b.Background(t.Accent.Alpha(.10)).Border(1, t.Accent)
					}
					b.Children(func() {
						a.sessionDescription(c, s, live)
					}).OnClick(func() { a.windowPreview = s.Key })
				}
			})
		})
		ui.Row(c).Height(48).Gap(8).AlignItems(ui.Center).Children(func() {
			if a.pinned() {
				ui.Button(c, a.t("Resume auto")).Disabled(a.busy).OnClick(a.toggleAuto)
			}
			ui.Spacer(c)
			ui.Button(c, a.t("Pin session")).Disabled(a.busy || preview == nil).OnClick(func() {
				if preview != nil {
					a.pinSession(*preview)
				}
			})
		})
	})
}

// The chooser previews a row before pinning. The quick panel deliberately
// uses the same description with a one-click pin action.
func (a *nativeApp) sessionDescription(c *ui.Context, s session, live bool) {
	t := c.Theme()
	a.sessionMark(c, s.agent(), 24, t.Text, live, t.Dark)
	ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
		ui.Text(c, a.agentLabel(s.agent())).FontWeight(600).FontSize(12).SingleLine().TextColor(t.Text)
		muted(c, a.sessionTitle(s)).SingleLine()
	})
	if live {
		label := "Showing"
		if a.pinned() {
			label = "Pinned"
		}
		ui.Text(c, a.t(label)).FontSize(11).FontWeight(550).TextColor(t.Accent)
	} else {
		muted(c, a.t(stateLabels[s.State])).SingleLine().Shrink(0)
	}
}

func (a *nativeApp) defaultTray(c *ui.Context) {
	t := c.Theme()
	list := a.sessions()
	ui.Column(c).Fill().Background(t.Background).Children(func() {
		ui.Row(c).Height(50).Padding(0, 19).AlignItems(ui.Center).Gap(8).Children(func() {
			a.skinBadge(c, 24)
			ui.Text(c, "Presence").FontWeight(600).FontSize(14).Grow(1)
			a.skinStatus(c, t.TextMuted, 11)
		})
		ui.Column(c).Padding(9, 20, 18, 20).Gap(9).Children(func() {
			if s := a.selected(); s != nil {
				a.defaultActivity(c, *s)
			} else {
				title := "Waiting for an agent"
				if !a.running() {
					title = "Service stopped"
				}
				ui.Text(c, a.t(title)).FontWeight(600).FontSize(18)
			}
		})
		ui.Divider(c)
		ui.Row(c).Height(46).Padding(0, 13, 0, 20).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, a.t("Activity source")).FontSize(13).FontWeight(600)
			muted(c, fmt.Sprint(len(list))).Padding(1, 6).Radius(6).Background(t.Surface)
			ui.Spacer(c)
			label := a.t("Auto follow")
			if a.pinned() {
				label = a.t("Resume auto")
			}
			cardButton(c.Key("auto"), a.t("Use automatic")).Tooltip(label).Disabled(!a.pinned() || a.busy).Children(func() {
				ui.Icon(c, icons["refresh"]).Size(15, 15).TextColor(t.Accent)
				ui.Text(c, label).FontSize(12)
			}).OnClick(func() { a.dispatch(map[string]any{"action": "pin", "key": nil}, "Resumed automatic selection.") })
		})
		ui.Scroll(c.Key("tray-sessions")).Grow(1).MinHeight(0).Children(func() {
			ui.Column(c).Padding(0, 12, 8, 12).Gap(3).FillWidth().Children(func() {
				if len(list) == 0 {
					muted(c, a.t("No active sessions")).Padding(24, 8).TextAlign(ui.Center)
				}
				for _, s := range list {
					live := a.data.Status.Selected != nil && *a.data.Status.Selected == s.Key
					b := cardButton(c.Key(s.Key), a.t("Pin %s: %s", a.agentLabel(s.agent()), a.sessionTitle(s))).Height(51).Gap(10).Padding(0, 10).Radius(10).Disabled(a.busy)
					if live {
						b.Background(t.Accent.Alpha(.1))
					}
					b.Children(func() { a.sessionDescription(c, s, live) }).OnClick(func() { a.pinSession(s) })
				}
			})
		})
		if msg := a.skinError(); msg != "" {
			ui.Text(c, msg).Tooltip(msg).SingleLine().FontSize(11).Padding(6, 18).TextColor(t.Danger).Role(ui.RoleAlert)
		}
		ui.Row(c).Height(55).Padding(0, 13).AlignItems(ui.Center).BorderWidth(1, 0, 0, 0).BorderColor(t.Border).Children(func() {
			label := a.t("Open main window")
			cardButton(c.Key("open"), label).TextColor(t.Accent).Children(func() {
				ui.Text(c, label).FontSize(12).FontWeight(550)
				ui.Icon(c, backIcon).Size(14, 14).Rotate(180)
			}).OnClick(a.bridge.OpenMain)
			ui.Spacer(c)
			a.cardPower(c)
		})
	})
}
