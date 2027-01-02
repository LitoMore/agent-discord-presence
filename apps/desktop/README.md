# Presence desktop

The desktop app uses MyGo 0.9.0's native Go UI toolkit. Both the main window and tray panel are drawn directly by the toolkit, without HTML, React, a webview, or a JavaScript frontend. The existing Node service remains shared with the CLI and agent adapters.

## Window skins

**Default** opens a compact card with the current agent, task, elapsed time and Discord status. It replaces Classic and is the initial skin for new users. Existing skin choices are preserved. Saved Classic window and icon choices now use Default.

Click the session count to browse. Select a row, then **Pin session** to change what Discord shows. **Resume auto** follows the most recently active working session. The power button starts or stops the local service. Open the gear for **Preferences**, including recent events under the service settings.

Click **Skins** or press **Cmd+K** on macOS (**Ctrl+K** on other desktops) to choose a skin or open Agents, Appearance, Summaries or Preferences. In Default, all four pages share a tab bar and keep the service controls in the header. Appearance shows a live draft. Select **Discord preview** for the full profile card. Save and reset stay at the bottom of Appearance and Summaries as you scroll. **Overview** restores the compact window's size and position. Resizing the editor leaves the compact window alone.

The six other built-in designs use device controls for navigation. The gold leaf on Canopy FM and the planet on Orbital radio also open the picker. On macOS, drag the visible shell to move it and click through cutouts to the desktop.

**LitoMore Live** pairs the [pixel streamer](https://github.com/litomore-live/assets/tree/main/characters/pixel-streamer) with a cat-ear sharing button. **LIVE** and **OFF** track the local service. The display below the character shows the Discord connection and current activity. The matching Dock and menu bar icons are available separately in **Preferences**.

The Default menu bar panel shows the current activity above the session list. Click a session to pin it and **Resume auto** to follow activity again. Use the bottom row to open the main window or start and stop the service. Other built-in skins put these actions on hardware keys. On macOS, the spaces around the device and between its parts pass clicks through. Dialogs use the selected palette. **Skin default** follows the artwork. Select **Light** or **Dark** to override the panel lighting. The Discord preview has its own light and dark controls. See [the skin API and examples](SKINS.md) to build a custom layout with JSON and optional PNG or WebP artwork.

Set `ADP_DESKTOP_SKIN` to a skin name (for example, `Pocket pager`) to override the initial selection at launch. Starting the app this way does not write preferences. Saving appearance settings persists the current selection.

## Run

Requirements: Node.js 22+, Go 1.27.4+, and the Discord desktop app for live activity. Dependencies are pinned in the npm and Go lockfiles. Bun and frontend tooling are not required.

From the repository root:

```sh
npm install
npm run desktop:install
npm run desktop
```

Use **Start service** to run the local service in the background and **Stop service** to clear activity and stop it. **Agents → Setup → Direct configuration** starts with scenarios: work status, summaries after each reply, summaries during tool calls (Codex/Claude Code), waiting for input, errors, and cleanup when sessions close. Each scenario lists and selects its event combination. A completed reply is distinct from closing a session: closing clears activity without generating a summary. Summary scenarios follow the automatic-summary toggle and model settings.

Antigravity offers work status and optional tool activity. It [uses native hooks](../../USAGE.md#antigravity) and supports appearance settings and manual titles. Automatic summaries are unavailable.

**Advanced: individual events** reveals the integration path, profiles, grouped event cards, individual checkboxes, and select-all/clear shortcuts. Required plugin callbacks stay enabled and paired events stay consistent. Shared hooks remain selected when another enabled scenario uses them. Advanced exclusions are retained on preview and reopen; incomplete summary scenarios show a warning instead of silently restoring disabled hooks. The fixed footer previews and applies the selected events and per-agent summary timing together. Existing integration files are backed up before modification.

**Agent prompt** copies a ready-to-paste prompt with local installation details, the selected events, and instructions to preserve unrelated configuration. **Manual configuration** copies the selected hook JSON, extension entry, or installation commands, and provides a separate command to save summary timing. **Agent prompt** includes that command automatically. A changed selection must be previewed again before either copying or applying. Copying does not mark the integration installed. Both copy methods confirm successful clipboard writes.

**Agents → ⋯ → Remove integration…** immediately displays checkboxes for installed events, initially unselected. Select individual events, or use **Select all** / **Clear selection**, then **Preview again → Remove selected**. Plugin dependencies remain enforced for partial removal; deleting a plugin entry altogether uses the separate **Remove entire integration** option. The default is the user-level integration path; enter an exact project/custom file path and preview again to change the target. Confirming creates a private backup of an existing file and preserves other hooks and settings. A changed file or selection requires a fresh preview, custom or unsupported code requires manual review, and missing integrations show an explicit empty state. Success displays the backup path and reload instructions. Both CLI and desktop share the same configuration and removal implementation.

Harness selection saves a policy next to the Presence configuration; install/update and reload the plugin through Harness separately. Full Harness removal still uses its plugin manager, while partial removal disables optional policy events. The dialog explains this distinction and does not claim the plugin is installed merely because a policy exists.

**Preferences → Interface language** switches the desktop interface between **English** and **简体中文** immediately, including the tray panel and menu. English is the default. Setup prompts follow the selected interface language. The selection is remembered across restarts and does not change generated summaries or published Discord activity.

On macOS, use **Preferences** to choose which icons appear **While window is open** and **After closing window**. By default, both the Dock and menu bar icons appear while the main window is open. Closing it leaves only the menu bar icon. Minimizing keeps the open-window settings. If both icons are hidden, launch Presence again from Finder or Spotlight to reopen the main window.

The tray icon opens the native quick panel. Its context menu opens the main window or quits the app. Closing the main window hides it. Quitting closes the bridge worker and leaves the independent presence service running. The macOS development app uses an ad hoc signature.

## Build and verify

```sh
npm test
npm run desktop:check
cd apps/desktop
go test ./...
go tool mygo vet
cd ../..
npm run desktop:build
```

In **Preferences**, the **App icon** and **Menu bar icon** each have a **Follow skin** checkbox. Both follow the window skin by default. Click any icon to pin it independently, or clear the checkbox to keep the current choice. Check it again to resume following. These choices survive restarts. Changing the menu bar symbol leaves the quick panel on the window skin.

Under **Agent icons**, choose a complete set or switch **Apply to** to one agent to mix styles. Import a PNG for one agent or a [folder of agent icons](SKINS.md#agent-icon-packs) for a reusable set. The default follows the window skin.

On macOS the app icon changes in the Dock while Presence runs. Finder continues to use [the packaged logo](../../assets/logo.png). The menu bar templates adapt to light and dark backgrounds. Other desktops use the window and tray icon APIs where supported. These preferences stay local and do not change Discord activity artwork.

MyGo writes packaged apps to `apps/desktop/build/`. The package includes the compiled service, prompts, presets, package metadata, setup documentation, and agent plugins. Node.js 22+ remains a runtime prerequisite for the shared service. Node discovery respects `ADP_NODE`, then PATH. On macOS/Linux, a GUI launch without Node on PATH asks the user's interactive login shell once (with a three-second timeout), allowing initialized nvm, fnm, and other managers to supply Node. Additional fallbacks cover manager environment variables, user shims, and common installer locations. Windows discovery also checks nvm-windows/fnm/Volta environment paths and official installer locations. Set `ADP_NODE` to an executable path for a custom installation; an invalid explicit override reports an error. Generated macOS/Linux hooks resolve Node again in the agent's environment, retain a stable installer symlink when available, and can be refreshed by reapplying setup. Windows hooks continue to use the bundled PATH-based plugins; direct hook configuration generation targets POSIX shells. Configure release signing and notarization separately before distribution.

On Windows, commands copied from the desktop setup dialog use PowerShell quoting
and the discovered Node executable. Hook-file generation keeps its existing
POSIX-only restriction. Node bridge and summary processes run without visible
console windows.

## Release downloads

Publishing a [GitHub release](https://github.com/LitoMore/agent-discord-presence/releases) or prerelease runs the [desktop release workflow](../../.github/workflows/release.yml) on the tagged commit. Version tags such as `v1.2.3` and `v1.2.3-beta.1` set the app and bundled service versions for that build. Other tags keep the versions in the source files.

Once the tests and all five builds pass, the workflow attaches the following files to that release.

- macOS on Apple silicon and Intel — `.dmg`
- Windows x64 — `-setup-*.exe` installer
- Linux x64 and ARM64 — `.deb`, `.rpm` and `.tar.gz`
- `SHA256SUMS` for all nine downloads

The packages require Node.js 22+. macOS builds use ad hoc signing without notarization, and Windows installers are unsigned. Both systems may warn or block the app on first launch.

Rerunning the workflow replaces release assets with matching filenames. Other attachments stay in place.

## Structure

```text
src/                       Shared Node service, CLI, adapters, and settings
  desktop-protocol.ts      Desktop request and snapshot types
  desktop.ts               Allowlisted desktop actions using the existing core
  desktop-bridge.ts        Persistent JSON-lines worker
apps/desktop/
  main.go                  MyGo windows, lifecycle, and single instance
  visibility.go            Dock and menu bar visibility, tray actions
  bridge.go                Serialized, bounded bridge to the Node worker
  state.go                 Native application model, commands, and image cache
  view.go                  Main window, shared forms and dialogs
  skin_default.go          Default card, session chooser and menu bar panel
  skin_default_panel.go    Default navigation, settings pages and profile preview
  mygo.json                Native app configuration and packaged resources
```

The backend remains the source of truth. Settings save only on request, invalid configuration files remain untouched, and reset actions preserve unrelated settings. Forms support global and individual agent scopes. The live preview shows the daemon's rendered activity; unsaved appearance changes render locally and are labeled as a preview.

**Appearance → Profile buttons** adds up to two buttons with text (up to 32 characters, including supported templates) and an HTTPS link. Buttons support global and per-agent settings, update the draft preview, and publish after saving. Removing all buttons explicitly hides inherited buttons; **Inherit global** restores the agent's inherited appearance. Discord only shows these buttons to other users, so use another account or ask a friend to check the published profile.

Discord supplies the account name and avatar through its existing RPC handshake, so no account token is needed. Profile customization and asset keys can render differently in the actual Discord client. Application language and theme preferences are stored separately in `appearance.json` in the desktop app's user-data directory.

## External Agent plugins

Optional packages are installed through **Agents → Add from disk** in Default or **Agents → Install local plugin…** in device skins and
managed in the same list as core integrations. External packages are distributed
separately and are not registered by default or copied into the desktop bundle.
Core agents, including Pi, retain their built-in integrations. The **⋯**
menu distinguishes removing a plugin from removing its Agent-side integration.
See [the external plugin guide](../../external-plugins/README.md).

In **Install from GitHub or npm…**, enter `PACKAGE` or `npm:PACKAGE` to install
the same plugin from the npm registry. Either form accepts an optional
`@VERSION`. Refresh Agents to check for updates, then use **Update** for
ADP-managed npm plugins.

ADP automatically discovers plugins installed with `npm install -g PACKAGE`
on startup and during regular refreshes. Once the plugin appears in Agents,
use its **Setup** action for host integration.
