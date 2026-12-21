# Agent Discord Presence

![](assets/readme-cover.webp)

Show your active Codex, Claude Code, OpenCode, Pi, DeepSeek Harness, or Antigravity session on Discord with Rich Presence. You can also share an activity on demand from ChatGPT desktop.

> [!NOTE]\
> This project is in early development, so expect frequent changes.

## Features

- Show a title, subtitle, activity state, and elapsed time on your Discord profile.
- Let the shared local service select the active session, reconnect to Discord, and clear stale activity.
- Summarize completed replies with your session model, or turn off summaries and keep status updates.
- Optionally summarize tool calls in Codex and Claude Code using only tool names.
- Customize the [model, prompts, language, and appearance for each agent](USAGE.md#independent-configuration-for-each-agent).

## Quick start

You'll need Node.js 22+ and the Discord desktop app. Sign in to Discord before you start. A default Discord Application ID is included, so you don't need a bot token.

To let your agent handle setup, paste this prompt into a local session.

```text
Install and configure agent-discord-presence for the agent I'm using.
https://github.com/LitoMore/agent-discord-presence

Read the README and USAGE.md, check prerequisites, and preserve my existing
configuration. Start the service if needed, verify the connection, and
tell me if I need to restart my agent or take any other steps.
```

Setting up manually? [Pi](#pi) and [ChatGPT desktop](#chatgpt-and-codex) can start the service automatically. For other agents, install the CLI and start the shared service.

```sh
npm install --global agent-discord-presence
adp start -b
```

Follow the [setup steps for your agent](#agent-integrations), then give it a task and check Discord. Use `adp status` to check the connection and `adp stop` to [stop the service](USAGE.md#install-and-run) and clear its activity.

## Agent integrations

### ChatGPT and Codex

The [local plugin](USAGE.md#chatgpt-desktop) includes a ChatGPT skill and optional Codex hooks.

- **ChatGPT** — In a local thread, try “Show ‘Planning a trip’ as my ChatGPT activity on Discord.”
- **Codex** — Start the shared service and review the hooks in `/hooks` for automatic updates. If you [configure Codex manually](USAGE.md#codex), leave the plugin hooks disabled to avoid duplicate updates.

### Pi

Run `pi install npm:agent-discord-presence`, then restart Pi or run `/reload`. The [Pi package](USAGE.md#pi) starts the service automatically. Use `/adp` to check your session or `/adp clear` to pause sharing.

### Antigravity

Start the shared service, run `adp setup antigravity --profile recommended` on macOS or Linux, then start a new conversation. [Antigravity hooks](USAGE.md#antigravity) share activity status without sending conversation text for summaries.

### Other agents

Start the shared service, then set up [Claude Code hooks](USAGE.md#claude-code), the [OpenCode plugin](USAGE.md#opencode), or the [DeepSeek Harness bundle](USAGE.md#deepseek-harness).

### External Agent plugins

Add support for more agents by installing [external plugins](external-plugins/README.md) from the desktop app's **Agents** page or with `adp plugin install`.

## Desktop app

Use the [native desktop app](apps/desktop/README.md#run) to choose which session appears on Discord, configure integrations, customize summaries, and preview your profile card. The tray panel gives you quick access to active sessions.

## Documentation

- [Usage guide](USAGE.md) · [Choose integration events](USAGE.md#choose-integration-events) · [Remove an integration](USAGE.md#remove-an-agent-integration)
- [Images and display settings](USAGE.md#images-and-display-settings) · [Summary layout](USAGE.md#summary-title-layout)
- [Prompts and language](USAGE.md#default-presence-prompts) · [Model selection](USAGE.md#automatic-generation-and-model-selection)
- [Session lifecycle](USAGE.md#session-selection-and-lifecycle) · [Platform notes](USAGE.md#configuration-and-platform-notes)

## Privacy

Automatic summaries are enabled by default and can send up to 4,000 characters of a completed reply to the summary model. Summaries may appear publicly on Discord. See the [privacy policy](PRIVACY.md) for details on data sharing, local storage, and clearing your activity.

## License

MIT
