# Agent Discord Presence

![](assets/readme-cover.webp)

Discord Rich Presence for Codex, Claude Code, OpenCode, Pi, and DeepSeek Harness, powered by one local service that keeps your active work visible in Discord.

> [!NOTE]\
> This project is in early development, so expect frequent changes.

### Features

- Generates a summary title, subtitle, activity state, and elapsed session time for your active agent work.
- Selects the active session across supported agents, reconnects to Discord, and clears stale sessions automatically.
- Uses the current agent model by default for summaries, with optional custom model, service, language, and prompt styling.
- Summarizes completed replies by defavult, with optional tool-call summaries for Codex and Claude Code using tool names only.
- Sends up to 4,000 characters of the completed assistant reply to the summarization model and includes model usage metadata.
- Allows automatic summaries to be disabled while keeping lifecycle updates enabled.
- Runs multiple agents together with [independent model, prompt, and display settings](USAGE.md#independent-configuration-for-each-agent).

## Quick start

The easiest way to get started is to let your agent handle the setup. Paste this repository link into your agent, or copy the prompt below:

```text
Install and configure agent-discord-presence for the agent I'm using:
https://github.com/LitoMore/agent-discord-presence

Read the README and USAGE.md, check the prerequisites, install the package,
and set up the hooks or plugin for my agent while preserving my existing
configuration. Start the service in the background, check its status, and
let me know if I need to restart my agent or take any other steps.
```

You'll need Node.js 22+ and the Discord desktop app. Open Discord and sign in before checking your presence. A default Discord Application ID is included; no bot token is needed.

**Using Pi?** Run `pi install npm:agent-discord-presence` and restart Pi. The [Pi package](USAGE.md#pi) starts the shared service automatically. Type `/adp` to check your session or `/adp clear` to pause sharing.

For manual setup, install the CLI and start the shared service.

```sh
npm install --global agent-discord-presence
adp start -b
```

Then follow the setup instructions for your agent:

- [Codex](USAGE.md#codex)
- [Claude Code](USAGE.md#claude-code)
- [OpenCode](USAGE.md#opencode)
- [Pi](USAGE.md#pi)
- [DeepSeek Harness](USAGE.md#deepseek-harness)

Once connected, give your agent a task and check Discord for its activity. Run `adp status` to check the service and Discord connection.

Stop the service with `adp stop` to clear its Discord activity. To run in the foreground, use `adp start` and stop it with Ctrl+C. After restarting your computer, run `adp start -b` if you use integrations that require a running service.

## ChatGPT and Codex plugin

The [local plugin](USAGE.md#chatgpt-desktop) includes a ChatGPT skill and eight Codex hooks. It requires Node.js 22+ and a signed-in Discord desktop app.

- **ChatGPT** — Try “Show ‘Planning a trip’ as my ChatGPT activity on Discord.” You can check or clear this activity from any local thread.
- **Codex** — Start the shared ADP service and review the plugin hooks in `/hooks` for automatic status updates and reply summaries. Use one set of ADP hooks per event. If you prefer [manual setup](USAGE.md#codex), leave the plugin hooks disabled.

## Desktop app

A native Go desktop app built with MyGo provides live session selection, per-agent appearance and summary settings, a Discord profile-card preview, and a tray quick panel. Both windows use MyGo's GPU-rendered UI toolkit, with no webview or JavaScript frontend.

From a source checkout, install [Go 1.27.4+](https://go.dev/dl/) and Node.js 22+, then run:

```sh
npm install
npm run desktop:install
npm run desktop
```

Use **Agents → Setup → Direct configuration** to choose update scenarios, including summaries after replies or during tool calls (Codex/Claude Code), waiting status, and cleanup on session closure. Scenarios select the necessary event combinations automatically. **Advanced: individual events** keeps profiles and individual hook overrides available. Preview the changes, then apply them. **Agent prompt** and **Manual configuration** copy the selected setup instead. **Agents → ⋯ → Remove integration…** can remove the whole integration or just selected events. Existing files are backed up before changes. The CLI provides `adp setup` and `adp uninstall AGENT --interactive` wizards, plus `--profile`, `--events`, `--dry-run`, and `--path` for scripts; see [event selection](USAGE.md#choose-integration-events) and [removal details](USAGE.md#remove-an-agent-integration). The app shares the CLI's configuration and local socket. Closing the window keeps the app in the tray; quitting the app leaves the background service running. Use **Stop service** to stop it and clear its Discord activity.

See the [desktop development guide](apps/desktop/README.md) for builds and the project structure.

## Documentation

See the [usage guide](USAGE.md) for installation, configuration, and operation:

- [Images and display settings](USAGE.md#images-and-display-settings)
- [Prompts and language](USAGE.md#default-presence-prompts)
- [Model and service selection](USAGE.md#automatic-generation-and-model-selection)
- [Presence layout and manual summaries](USAGE.md#summary-title-layout)
- [Session selection and lifecycle](USAGE.md#session-selection-and-lifecycle)
- [Configuration and platform notes](USAGE.md#configuration-and-platform-notes)

## External Agent plugins

Use **Agents → Install local plugin…** in the desktop app to add optional Agent
packages distributed separately from the app. Core agents, including Pi, retain
their built-in upstream integrations. No external Agent plugin is installed by default.
Their metadata, icons and settings scopes come from the installed package.

In **Agents → Install from GitHub or npm…** or with `adp plugin install`, use
`PACKAGE` or `npm:PACKAGE` to install the same ADP-managed copy from the npm
registry. Append `@VERSION` to either form for a specific release. Refresh
Agents to find updates and use **Update** to install them.

ADP automatically discovers global packages installed with `npm install -g PACKAGE`
when they contain a valid `adp-plugin.json`. See the
[external plugin guide](external-plugins/README.md) for discovery, updates and removal.

## Privacy

See the [privacy policy](PRIVACY.md) for the information shared with Discord and model providers, local storage and how to clear your activity.

## License

MIT
