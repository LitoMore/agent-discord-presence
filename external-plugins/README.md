# External Agent plugins

Install Agent plugins from **Agents → Install from GitHub or npm…** or **Install
local plugin…**.
External packages are distributed separately; none are installed by default or
included in the npm package or desktop resources. Core agents, including Pi,
retain their upstream built-in integrations.

Select an external package folder in the picker to import a local copy.
Presence validates `adp-plugin.json` and copies the package into a managed
directory beside its configuration. Removing the source folder does not break
an installed package. Restart the presence service after upgrading its runtime,
then reload the Agent after changing its integration.

Installed plugins appear in the Agents list. Use **⋯** to enable or disable a
plugin, or to remove a local, GitHub, or ADP-managed npm plugin. Disabling or removing a
plugin rejects new events, clears its sessions and cancels pending summaries.
Removal keeps saved settings and Agent-side files.
Local folders are imported explicitly. Globally installed npm packages with a valid
`adp-plugin.json` are discovered automatically, as described below.

Refresh Agents to check for updates. npm plugins use the configured registry's
`latest` tag. GitHub plugins check the same repository and ref used at install
time. Click **Update** on GitHub and ADP-managed npm plugins. For global npm
plugins, copy the update command from the **⋯** menu and run it in your terminal.
Open **Setup** and reload the Agent to use the updated copy. Local folder
imports have no remote update check.

**Remove integration…** previews changes to the Agent's configuration.
Custom files are preserved, and changed files require a fresh preview.
Packages that declare an event policy support scenario selection and partial
removal. Manual integrations show their package-specific setup instructions.

## Package contract (API 1)

```json
{
  "apiVersion": 1,
  "id": "orbit",
  "name": "Orbit Agent",
  "version": "1.0.0",
  "description": "Orbit activity integration",
  "icon": "icon.png",
  "presenceImage": "https://example.com/orbit.png",
  "setup": {"kind": "manual", "instructions": "Load the Orbit adapter."}
}
```

IDs begin with a lowercase letter and contain lowercase letters, digits and
hyphens (64 characters maximum). Core IDs and duplicate display names are
reserved. Files must stay inside the package: no absolute entry paths or
symlinks, at most 256 entries and 8 MB. PNG and SVG icons are limited to 128 KB.
Up to 16 local plugins may be installed. Manifest discovery does not execute code.
Agent adapters and summary workers execute with the user's local permissions.

Adapters use `Reporter` or `emit` from `agent-discord-presence/plugin-sdk` and send
protocol version 1 events using their declared ID. Installed and enabled IDs
participate in the shared session, presence, model and settings pipeline.
Adding another ID requires no Go changes or rebuild.

An optional `summaryWorker` points to JavaScript. Presence runs it with Node,
sends `{model, provider, input: {systemPrompt, prompt, schema}}` on stdin, and
validates a JSON `{topic, subtitle}` response on stdout. Output, runtime and
cancellation are bounded. Workers must honor `ADP_SUMMARY_WORKER=1` to avoid
reporting summary calls as user activity.

Manual host installers declare `setup.kind: "manual"` and an optional argv array
such as `setup.command: ["orbit", "install", "{pluginRoot}"]`.
Presence substitutes the managed package directory as one quoted argument for
the current shell and displays the command; it never executes it during discovery.
Installation writes an SDK binding into each managed copy, which native entries
can load when activated by their host. Host command names belong to packages.

Packages may declare `locales: {"zh-CN": {"English source": "翻译"}}`.
The desktop uses these messages only for that Agent's metadata, event descriptions,
setup instructions and removal instructions. Missing translations use the English
source. Application labels and other plugins' messages cannot be overridden.
Copied setup prompts use the requested language; event IDs and commands stay stable.
Saved configuration scopes may exist before installation or after removal; only
installed, enabled plugins may report events.

Plugins can opt into managed configuration by declaring `integration.kind:
"policy"`, an `integration.events` catalog, and `integration.removalInstructions`.
Each event declares `id`, `capability`, `description`, `required`, `requires`, and
an optional host `source`. The SDK's `adapterEvents(id)` reads the selected IDs
from `integrations/<id>.json` beside the Presence configuration. The plugin must
filter host events with that selection. Missing policies use all events; invalid
policies enable only required events. After applying changes, restart or reload
the Agent-side plugin. Partial removal preserves required callbacks and unrelated
policy fields, backs up existing files, and checks preview revisions. Full
uninstallation from a host plugin manager follows the package's instructions.

## Install from an npm registry

In **Agents → Install from GitHub or npm…** or with `adp plugin install`,
`PACKAGE` and `npm:PACKAGE` both install from the configured npm registry.
Either form accepts scoped names and an optional exact version, such as
`npm:@scope/adp-plugin-orbit@1.0.0`. The installer uses the `latest` tag when
you omit the version. Use `adp plugin update AGENT` to update to `latest`.
The earlier `npm-registry:PACKAGE[@VERSION]` syntax also works.

When publishing a plugin, use the `adp-plugin-` prefix for its npm package
name, such as `adp-plugin-orbit` or `@scope/adp-plugin-orbit`. This convention
makes plugins easier to spot in `npm list -g --depth=0`.

ADP uses the available npm CLI and its registry configuration to download the
self-contained package archive. It validates the archive and copies the package
into ADP's plugin directory, with no npm lifecycle scripts or dependency
installation. In Agents, `npm · ADP` identifies this copy. Installing the same
npm package that's already discovered globally switches the active source in
ADP, keeps settings and enablement, and leaves the global package in place.
After removing the managed copy, refresh to discover a matching global package
with the same enablement preference.

## Global npm packages

Install a self-contained plugin package using `npm install -g PACKAGE` or
`npm install -g PACKAGE@VERSION` for a specific release. ADP
checks the active npm global directory at startup and approximately every ten
seconds while the service or desktop is running. Only packages containing a
valid root `adp-plugin.json` are considered; scoped npm packages are supported.
The npm package and plugin manifest versions must match.

ADP creates a managed copy and supplies its SDK binding, then lists the Agent
as an enabled Plugin. It never executes the package entry during discovery.
Follow Setup for the host-side installation and reload steps. Native host
installation remains a separate operation.

A newer valid package version updates the ADP managed copy. Follow Setup again
and reload the host to adopt its new copy. Use the Agents menu to enable or
disable an npm plugin. Disabled plugins stay visible while the package is
installed, and upgrades and reinstalls preserve that choice. Plugins removed
from ADP by older versions reappear as disabled when their npm package is found.
Use `npm uninstall -g PACKAGE` to uninstall the global package. This makes the
Agent unavailable and clears its active sessions while preserving settings and
host files. Installed local, GitHub, or ADP-managed npm copies take precedence
over automatic npm discovery of the same Agent ID. Once removed from ADP, the corresponding
global npm package can be discovered at the next scan.

Set `ADP_NPM_ROOT` to override the global `node_modules` directory, or
`ADP_NPM_AUTOLOAD=0` to disable discovery. Restart ADP after changing these
variables. Packages must be self-contained within the existing size/file limits.
A package can use npm's `files` allowlist to include its manifest, adapter,
assets and license while excluding dependencies and `.adp-runtime.json`.
