# Built-in skin implementation

Work in `apps/desktop`. Start with the nearest interaction model. Pocket pager has a small display with separate browse and pin controls. Canopy FM has a shaped hanging switch. Signal desk draws its console in code. Follow the relevant paths and reuse the existing commands, session model and form views.

## Map the design to the renderer

| Surface | Implementation |
| --- | --- |
| Picker and Overview | Register a stable name in `skins.go`, keep Default first and route `skinView` to the compact view. Default uses `skin_default.go` and standard window controls. Check `skin_controls.go` and `locale.go` for the picker, labels and translations. |
| Physical size | Choose default and minimum sizes in `skin_size.go`. Compact devices remember separate sizes. Illustrated devices share an editor size. Default remembers its own settings window size. Restore the device when returning to Overview. Account for the non-macOS title area. |
| Live controls | Use `skin_hardware.go` for mounting and key faces, `skin_chrome.go` for window actions, and `skin_switch.go` or a dedicated embedded key for the picker. Check `skin_marks.go` and `skin_symbols.go` for font, agent silhouettes and controls. Preserve Cmd/Ctrl+K. |
| Expanded panel | Default uses `skin_default_panel.go` with horizontal tabs, fixed actions and a separate profile sheet. For illustrated devices, set the palette and explicit light/dark behavior in `skin_panel.go`. Map the display and navigation keys in `panelFrames` or use the drawn console. Follow `panelPages` order. Keep the shared scrollable editors, fixed save actions and dialogs functional. |
| Quick panel | Default shares its activity and session rows with Overview in `skin_default.go`. For devices in `skin_tray.go`, choose `traySize`, the shell, display and key geometry. Keep session pinning, resume auto, open main and start/stop reachable. Test with both short and overflowing lists. |
| Icons | Register `builtInIcons` in `skin_icons.go`. The color app icon and monochrome menu template can each follow the skin or stay pinned independently. The popup follows the window skin. |
| Agent icons | Design the treatment in `skin_marks.go`. Route local marks through `sessionMark` with the selection state and actual background. Respect the per-agent and pack choices in `agent_packs.go`. Keep the Discord profile card on its original artwork. |

### Artwork handoff

For an illustrated device, record the original bitmap dimensions, display rectangles, key centers, hit boundaries and intentional holes before laying out live UI. Use one transform from source pixels to screen points for the bitmap, labels, hit tests and input mask. In `shell.key`, positions are centers. Display rects use top-left origins. Re-measure after any crop or regeneration.

Under `assets/skins/`, illustrated shells use `<stem>.webp`, `<stem>-panel.webp` and `<stem>-tray.webp`. The picker loads `thumbs/<exact skin name>.webp`. Stock icons use `icons/<stem>.webp` and `icons/<stem>.svg`. Check the embed patterns in `agent_icons.go`. Keep source renders outside embedded paths. Reuse lazy decoders and measure actual added bytes when size matters.

Inspect the color icon at Dock size and the template at 18 points on both backgrounds. Simplify the template to the device's most recognizable outline and negative space. A shrunken rendering often loses the distinguishing details.

### Interaction and first frame

- Keep the shell draggable through `view.go`. Interactive keys and scrollbars take precedence. Use `skin_input.go` to combine visible shapes. A bitmap pixel below 20% opacity passes through on macOS only when no other layer occupies that point. A filled backing layer or oversized control can close a hole. Check the gap between a charm and its mount.
- Let the main window and popup maintain separate masks. Opening a modal needs full input. Closing it restores the shell mask. Check the solid fallback on other desktops.
- In `tray_window.go`, hidden MyGo windows can retain the previous frame. Invalidate the cached window when its visual identity changes, even for equal sizes. Create the replacement hidden at its final dimensions and show it from `OnReadyToShow`. Preserve cancellation when clicked again before readiness. Reuse a matching window for ordinary reopen.
- Exercise a same-size switch such as Pocket pager → Orbital radio, a width change such as Signal desk → Laser pop, and a quick second click during opening. Check the **first visible frame**, including its size and mask. Repeat with independently pinned icons.

### Regression checks

From the repository root, run the focused tests, then the full desktop checks for an implementation change.

```sh
go -C apps/desktop test -count=1 -run 'Test(Skin|Tray|Icon|IndependentIcon|PackIcons|AgentIcon)' .
go -C apps/desktop test -count=1 ./...
go -C apps/desktop vet ./...
go -C apps/desktop tool mygo vet
```

Extend the per-skin cases in `skins_test.go` for a known hole, real key centers and the visible skin switch. Check the size, navigation, draft retention, tray and icon tests in `skin_*_test.go`. Use mocked dispatch for commands. Confirm the picker still fits the smallest device as the list grows. For a native launch, `ADP_DESKTOP_SKIN` accepts the exact name at startup. Saving appearance settings can persist the override.
