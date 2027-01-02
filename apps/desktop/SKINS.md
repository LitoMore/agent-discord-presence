# Presence skin API v1

The JSON layers define the compact Overview. Agents, Appearance, Summaries and Preferences use a shared expanded panel with five navigation keys. The menu bar uses a two-part device with a status display and session selector. The panel, dialogs and menu bar device inherit the pack’s header color, accent and optional font. No extra artwork is required for v1 packs. The Discord preview keeps its own colors. Skin files stay on the device. The app supplies drag handling, navigation, window actions and error messages. Use the skin switch or press **Cmd+K** (**Ctrl+K** on other desktops) on any skinned page to open the picker. Choose **Default** to return to the compact activity card.

## Design and preview a skin

Contributors can use the repository skill [`$design-presence-skin`](../../.agents/skills/design-presence-skin/SKILL.md) to plan the controls, design matching surfaces and review a skin at its actual window sizes. To render a pack with mock sessions from the repository root, run the following command with the [desktop toolchain](README.md#run).

```sh
node .agents/skills/design-presence-skin/scripts/preview.mjs apps/desktop/examples/skins/studio.json
```

The command prints a temporary directory containing English and Chinese PNGs. It also accepts a built-in name such as `"Pocket pager"`. It leaves your installed skins and preferences untouched.

## Try a skin

The optional Studio example illustrates how to label a switch within your own artwork.

1. Open **Preferences → Skin folder**. Copy [studio.json](examples/skins/studio.json) into that folder, next to any other skin files.
2. Click **Reload skins**, choose **Studio** in the picker and open **Overview**. Edit the file and reload to see changes.
3. To remove it, delete its files and reload. If the selected skin is missing or invalid the app returns to Default. The folder is scanned at startup and on reload.

The app reads regular lowercase `.json` files directly inside the skins folder beside `appearance.json`. Each file can use one optional transparent PNG or still WebP with the same stem. PNG takes priority if both exist. For example, add `studio.png` and change the template's `logo` layer to `image`. Use a unique name for each skin.

## Optional app and menu bar icons

Place either or both files next to the manifest and click **Reload skins**. The file stem comes from the manifest filename. For `studio.json` the app looks for these files.

| File | Artwork |
| --- | --- |
| `studio.app.png` | A square color icon, ideally 512 × 512 or 1024 × 1024. Leave transparent space around the silhouette. |
| `studio.menu.png` | A small transparent template. The app uses its alpha channel and fits it to 36 × 36 pixels for an 18-point menu bar item. |

Each optional file must be a regular square PNG up to 1 MiB and 1024 pixels per side. A missing icon falls back to Default when following this skin. A malformed icon produces a warning and leaves the other icon and skin available. Users can independently select either icon with another window skin in **Preferences**. If a pinned icon disappears on reload, that choice returns to **Follow skin**.

## Agent icon packs

In **Preferences → Appearance → Agent icons**, keep **Follow skin**, select **Original icons**, or mix any built-in or imported set with the current window. Under **Apply to**, choose a single agent to override it. **Use icon pack** removes that override. **Reset icons** restores following for all agents, leaving the window, app and menu icons alone. Overrides stay in effect when changing the global set.

For a single agent, **Import PNG** makes a local copy of the selected image with the correct agent ID. For **All agents**, use **Import icon folder** to copy a set. Imports preserve the originals and refuse to overwrite an existing folder. For manual installation or updates, put a folder ending in `.agents` directly inside the skin folder and click **Reload skins**.

Pair the folder with a skin by using the same filename stem. A standalone folder also works without a manifest. For example, a designer can ship just the following files.

```text
studio.json
studio.agents/
  codex.png
  codex.selected.dark.png
  claude-code.png
  claude-code.inactive.png
  opencode.dark.png
  pi.png
  deepseek-harness.png
```

Use the agent ID, including for installed plugins. Each file is a regular square PNG up to 1024 pixels per side and 1 MiB. A folder can hold up to 64 matching files. Leave the background transparent and check the result at 16–32 points. A malformed matching image prevents that icon pack from loading. Its window skin remains available.

For each agent, the app tries the state and background together, then state alone, background alone, then the plain filename. State is `selected` or `inactive` and refers to the current session selection. The background is `light` or `dark` for the display behind the mark. Missing artwork falls back to the window skin's treatment. The main device, Agents page and quick panel use local icons. Discord's profile preview and published images stay independent.

## Manifest

| Field | Meaning |
| --- | --- |
| `version` | Integer 1 |
| `name` | Unique picker label and saved identifier, 1–22 characters without surrounding spaces or control characters |
| `header`, `ink`, `accent` | Window controls background, default foreground and highlighted controls, each in `#RRGGBB` |
| `chrome` | Optional window key positions, skin switch and font. See the example below. |
| `layers` | Up to 128 layers in paint order. The host places native controls above decorations. |

Use a **1000 × 640** design area. Coordinates start at the top left. Layout scales uniformly and centers on resize. All boxes use `[x, y, width, height]`. Unpainted areas show the desktop on macOS and a solid backdrop on other systems. Place controls across the edges of your painted shapes while keeping them inside the design area. The OS window is still rectangular.

### Window controls and typography

Studio places the macOS controls in the upper left and labels its own switch in the upper right.

```json
"chrome": {
  "keys": [105, 82, 44],
  "keyInk": "#f8f5ee",
  "switch": [815, 60, 135, 44],
  "motif": "art",
  "font": "Avenir Next"
}
```

`keys` specifies the center of the middle key and the horizontal spacing between keys, with a minimum spacing of 36 units. In order, the keys close the main window, minimize it and toggle full screen. The Dock and menu bar follow the visibility settings in Preferences. `switch` is a box at least 42 units on each side. Pick `bow`, `leaf`, `planet`, `firefly` or `mod` (minimum width 112) for the switch. Keep both areas clear of other controls. The optional font names a local family. Omitting the entire `chrome` object reserves a strip above the design for the default controls. The compact layout uses these coordinates. The expanded panel positions its own keys. Default retains the system window buttons.

If you draw your own key faces in a layer, set `keyInk` to a `#RRGGBB` color. The app draws the three symbols over your artwork and handles input in a 30-unit circle at each center. Omit `keyInk` for complete buttons. Use `"motif": "art"` for a skin switch painted directly into a layer. The app adds a hover highlight and tooltip to the rounded `switch` area. Place these controls on opaque artwork so they can receive clicks on macOS.

### Pointer behavior

On macOS a click or scroll through a hole reaches the window behind the skin. Drag any visible, non-interactive part of the shell to move the window. Buttons and scrollbars keep their normal behavior. Opening the skin or session chooser temporarily restores the full window input area. Other platforms use a solid background and keep normal window input.

The app combines the shapes of visible layers. Filled panels, polygons and discs capture their interiors. An unfilled panel with just a stroke captures only its rim. For a PNG or WebP, pixels below 20% opacity pass through, unless another layer occupies that point. Keep text, agent icons and native control boxes clear of holes, since their layout bounds receive input. The power button uses a circle. Place an image over an empty area to preserve its holes. A filled panel underneath will close them.

### Native layers

Place exactly one each of `output`, `sessions` and `power`. Their boxes and optional button boxes must not overlap. The app supplies localized labels, live data, keyboard interaction and all service commands.

| Type | Properties and behavior |
| --- | --- |
| `output` | At least 260 × 145. Connection, activity title and details. Optional title `size` and text `color`. |
| `sessions` | At least 320 × 330. Auto selection, scrollable sessions and pin controls. Optional text `color`. |
| `power` | Square of at least 132 units. Starts or stops the shared service. Optional background `color`. Stopping clears Discord activity. |
| `button` | At least 150 × 50. Set `action` to `Appearance`, `Summaries`, `Preferences` or `Agents` to navigate. |

### Artwork

| Type | Properties |
| --- | --- |
| `panel` | Rounded rectangle. Optional `color`, gradient end `to`, `radius`, `stroke` and stroke `width`. Use a square with half its width as radius for a circle. |
| `polygon` | Set `points` to 3–64 pairs of design coordinates in place of `box`. Uses the same fill and stroke properties as a panel. |
| `text` | Static `text` (up to 128 bytes), optional `color` and `size`. |
| `agent`, `logo`, `image` | Current agent artwork, the Presence mascot or the pack's image. Artwork fits inside the box. |
| `disc` | Record grooves in a square box. |

Artwork and navigation buttons can include `when` with one of `running`, `stopped`, `pinned` or `auto`. Auto means no pinned session. Omit the field for always visible. Numeric style values start at zero. Maximum radius is 500, stroke width 30 and text size 96.

Manifests are limited to 128 KiB. Image files can be at most 4 MiB and 2,048,000 pixels. Only the selected external skin's image is decoded. No scripts, event handlers, remote resources, arbitrary commands or custom file paths are supported. Test with both languages, a small window, long session names and a stopped service.
