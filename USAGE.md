# Usage guide

[Back to README](README.md)

- [Run the service](#install-and-run)
- [Prompts and language](#default-presence-prompts)
- [Automatic summaries and models](#automatic-generation-and-model-selection)
- [Images and display settings](#images-and-display-settings)
- [Presence layout and manual summaries](#summary-title-layout)
- [Connect your agents](#connect-your-agents)
- [ChatGPT desktop](#chatgpt-desktop)
- [Choose integration events](#choose-integration-events)
- [Remove an agent integration](#remove-an-agent-integration)
- [Session selection](#session-selection-and-lifecycle)
- [Configuration and platforms](#configuration-and-platform-notes)
- [Development](#development)

Commands below use `adp`, the short alias for `agent-discord-presence`. To run from source, see [Development](#development).

## Install and run

Requires Node.js 22 or newer and the Discord desktop app. Install from npm:

```sh
npm install --global agent-discord-presence
```

Start the service in a terminal (keep it running):

```sh
adp start
```

To start in the background and continue using the same terminal:

```sh
adp start -b
```

The command returns after the local service is listening and prints its PID and log path. Discord may still be connecting; check `adp status` for connection state. Startup failures return a nonzero exit code, including when a service is already running. The detached process continues after the terminal closes; use `adp stop` to shut it down. Background mode inherits the current environment and supports the same startup options, including `--socket` and `--dry-run`. Its output is appended to the printed log file in the per-user temporary directory.

The default Application ID, `1549160807705870418`, is defined in `src/constants.ts`. You can supply another Application ID with `--client-id` or `DISCORD_CLIENT_ID`. Create an application in the [Discord Developer Portal](https://discord.com/developers/applications) and copy its Application ID from General Information. A bot token or user token is not required. The activity explicitly sets its `name` to the session summary, independently of the application's Developer Portal name.

For a preview without Discord:

```sh
adp start --dry-run
```

In another terminal, send sample lifecycle events:

```sh
printf '%s\n' '{"session_id":"demo","hook_event_name":"UserPromptSubmit"}' | adp hook codex
adp status
printf '%s\n' '{"session_id":"demo","hook_event_name":"SessionEnd"}' | adp hook codex
```

Stop the service from another terminal:

```sh
adp stop
```

This cancels pending summary generation, clears Discord activity, and closes the service socket. If the service is already stopped, the command reports that and succeeds. For a custom socket, use `adp stop --socket PATH` or the same `AGENT_PRESENCE_SOCKET` used to start the service.

Ctrl+C in a foreground service terminal also closes it and clears its activity. Startup defaults to the foreground; use `--background` or `-b` to detach it. Background mode does not configure startup at OS login or restart after a crash. A service started with an older version must be restarted once to support the new stop command.

## Independent configuration for each agent

One daemon accepts Codex, Claude Code, OpenCode, Pi, DeepSeek Harness, Antigravity and ChatGPT desktop sessions concurrently. Install each client's hook or plugin once. Incoming events select that agent's settings. Discord shows one selected session at a time, using the existing activity priority and pinning rules.

Configuration resolves built-in defaults, shared presets, per-agent presets, explicit shared settings, and explicit `agents` overrides, in that precedence order. Existing flat configuration remains valid. Use `--agent` to change just one client:

```sh
adp config set service session --agent codex
adp config set model '' --agent codex
adp config set customPrompt 'Write summaries in English.' --agent codex
adp preset apply codex --agent codex

adp config set service session --agent deepseek-harness
adp config set model '' --agent deepseek-harness
adp config set provider '' --agent deepseek-harness
adp config set customPrompt '用中文描述当前工作。' --agent deepseek-harness
```

With `service: session` and empty model/provider overrides, each client uses its own session model. Harness also reuses its in-process provider credentials. You can independently configure `enabled`, `service`, `model`, `provider`, `baseUrl`, `apiKeyEnv`, `customPrompt`, `maxLength`, and all `presence` fields. `enabled` controls automatic summaries, not lifecycle reporting.

Inspect effective settings or remove an override:

```sh
adp config show --agent codex
adp config show --agent deepseek-harness
adp config unset customPrompt --agent codex
```

`unset --agent` restores inheritance from the global setting. Setting an empty model explicitly selects the session model even if a global model override exists. Without `--agent`, commands continue to change shared defaults. Nested objects such as `presence.assets` merge; arrays and explicit `null` replace inherited values. Saved overrides contain only fields you set, so future global changes still reach inherited fields.

For example, one configuration file can contain:

```json
{
  "service": "session",
  "agents": {
    "codex": {
      "customPrompt": "Write summaries in English.",
      "presence": {"name": "Codex: {topic}"}
    },
    "deepseek-harness": {
      "customPrompt": "用中文描述当前工作。",
      "presence": {"name": "DeepSeek: {topic}"}
    }
  }
}
```

Settings reload automatically. After upgrading the daemon code, restart it once. `adp status` includes effective `agentSettings` for connected agents. Summary-policy changes discard obsolete work for affected agents; changing only another agent's overrides leaves their work intact.

## Configuration presets

Presets in [`presets.json`](presets.json) can contain any supported settings: prompt preferences, model/service selection, summary enablement, and `presence` fields such as images, buttons, text, and timers. Each preset is a partial settings object:

```json
{
  "codex": {
    "customPrompt": "Use concise English",
    "maxLength": 60,
    "presence": {
      "assets": {
        "large_image": "https://cdn.jsdelivr.net/npm/@lobehub/icons-static-png@1.97.0/dark/codex.png",
        "large_text": "Codex"
      }
    }
  }
}
```

```sh
adp preset list
adp preset show codex minimal
adp preset apply codex minimal --agent codex
adp preset apply minimal playful
adp config set presets '["codex","minimal"]'
adp config unset presets --agent codex
```

`show` previews the combined preset fields without writing. `apply` writes directly to the configuration file and saves an ordered `presets` list, replacing the previous selection for that scope; no manual or agent edit is needed. It confirms the saved scope and file path on stderr and prints the saved configuration as JSON on stdout. Presets are applied left to right: later presets override earlier ones. For example, `codex minimal` combines the Codex image with the Minimal writing style; `minimal playful` uses the Playful style.

Configuration stores selections separately from manual settings:

```json
{
  "presets": ["codex", "minimal"],
  "presence": {"assets": {"small_image": "my-badge"}},
  "agents": {"pi": {"presets": ["pi", "playful"]}}
}
```

Precedence, from lowest to highest: built-in defaults (including each agent's icon), global presets in order, agent presets in order, explicit global settings, explicit agent settings. Manual fields always win over presets, even when presets are selected afterward. Nested objects merge, omitted fields inherit, and arrays or `null` replace the inherited value. For example, `"presence": {"assets": null}` clears images and `"presence": {"buttons": []}` clears buttons.

Use `config unset KEY` (optionally with `--agent`) to remove a manual override and reveal the preset value. Use `config unset presets` or `config set presets '[]'` to clear that scope's selection; clearing an agent's selection still inherits global presets. Invalid selections leave the config untouched. The `default` preset supplies an empty `customPrompt`; it does not reset other settings or remove manual overrides.

Existing configuration fields remain explicit overrides. Values written by older versions of `preset apply` also remain explicit because their origin was not recorded; unset any such fields you want the new preset selection to control.

The bundled presets are `default`, `minimal`, `playful`, `codex`, `claude-code`, `opencode`, `pi`, `antigravity`, and `deepseek-harness`. Each agent automatically gets its matching preset’s large image and hover label. These image defaults sit below explicit global settings and per-agent overrides; preset prompt/model fields are not applied automatically. Use `adp preset apply deepseek-harness --agent deepseek-harness` to select an agent’s image preset. Icon assets come from [Lobe Icons](https://github.com/lobehub/lobe-icons), pinned to version 1.97.0. To add bundled presets when developing from source, edit `presets.json`; the file is included in the npm package. For persistent personal settings, use `adp config set`. Existing string-valued prompt presets must be converted to objects such as `{"customPrompt": "..."}`. `adp prompt NAME` still previews only the prompt-related fields, without applying the preset. Saved presentation settings update in the running service without a restart; model settings affect new summary jobs.

## Default presence prompts

The package includes a default activity-writing prompt in [`prompts/presence.md`](prompts/presence.md), editable preferences in [`prompts/default.json`](prompts/default.json), and configuration presets in [`presets.json`](presets.json).

Automatic summaries are enabled by default for agents that provide reply text. After a completed reply, the adapter sends at most 4,000 Unicode characters of assistant text to the local service. A background worker uses this prompt to generate the activity title and subtitle. It never reads transcript files. Codex and Claude Code can also generate summaries during tool calls when the `tool-summary` scenario is enabled. These use only the tool name, without arguments or output, so descriptions can be broader than reply summaries. Rapid calls share one active worker and one latest pending context per session. These prompts generate activity text, not full plugin settings such as images, buttons, or timers.

Print the complete system prompt, configuration, and JSON output schema:

```sh
adp prompt
adp prompt minimal
adp prompt playful
```

The default produces a short English action phrase (`topic`) and a complementary `subtitle`, limited to 72 characters each. The subtitle can be empty. Language and tone can be changed through `customPrompt`; output structure, length, accuracy, and public-information constraints remain in effect. For example:

```json
{
  "customPrompt": "Use concise, natural English. Focus on the goal and avoid emoji.",
  "maxLength": 72
}
```

Expected output shape (illustrative, not generated from your current session):

```json
{
  "topic": "Debugging Discord presence updates",
  "subtitle": "Checking recovery after reconnecting"
}
```

For other model integrations, `buildPresencePrompt` is exported from `agent-discord-presence/prompts`. It accepts `{agent, response}` and optional `{customPrompt, maxLength}`, and returns `{systemPrompt, prompt, schema}` without invoking a model itself. Input is capped at 4,000 Unicode code points and output limits can be set from 20 to 120 characters. A caller must still validate model output, discard stale results from other sessions, and retain lifecycle labels on failure. Prompt instructions alone do not enforce output validity or privacy.

The action-phrase/subtitle approach and custom-style behavior were inspired by [Cola Discord Presence's generation prompt](https://github.com/LitoMore/cola-plugin-discord-presence/blob/main/src/index.ts). The defaults here are written for multiple coding agents and distinguish planning, implementation, and verified results.

### Automatic generation and model selection

Default behavior is `service: "session"` with an empty `model` override. The worker reuses the installed agent CLI, or the in-process Harness LLM service, with the model ID reported by the current session. It does not silently substitute a model if that ID is missing; the previous summary remains visible. CLI worker failures appear in `adp status`; Harness auxiliary failures are contained in the plugin. An explicit `model` overrides the session model.

| Agent | Reply source and trigger | Native generation |
| --- | --- | --- |
| Codex | `Stop.last_assistant_message`; model from hook input | Logged-in `codex exec`, ephemeral session, read-only sandbox, hooks/plugins and execution tools disabled |
| Claude Code | `Stop.last_assistant_message`; model retained from hook input | `claude -p --safe-mode`, no tools or persisted session |
| Pi | Assistant text blocks, submitted at `agent_settled`; model/provider from context | `pi --print`, no tools/extensions/skills or saved session |
| OpenCode | Text from a successfully completed assistant message when the session becomes idle, with model and provider from message metadata | `opencode run`, all tool permissions denied; summary runs appear in OpenCode session history |
| DeepSeek Harness | Completed assistant text, submitted at actual idle; model/provider from message source | In-process `ctx.llm.stream`, reusing Harness provider credentials; no tools or conversation history |

For CLI-based adapters, the native CLI must be available to the service and already authenticated. Current CLI flags are required; in particular Claude Code must support `--safe-mode`. Model definitions or credentials available only inside an agent's project may not be available in the worker's temporary working directory. Codex workers skip the user config to avoid inheriting unrelated MCP integrations; custom Codex model-provider definitions should use the explicit API service below. This follows the session model ID, not its reasoning effort or the entire original conversation.

Codex native generation has been verified live using the current session's `gpt-6-astra` model. Claude Code, Pi, and OpenCode native process invocation still need live verification on those clients; their event-to-generation paths are covered by integration tests.

Configure from a terminal, including a terminal invoked by your coding agent:

```sh
adp config show
adp config set customPrompt 'Use concise, natural English without emoji'
adp config set maxLength 72
adp config set model ''             # follow the current session model
adp config set enabled false        # stop scheduling new summaries
adp config set enabled true
```

Settings are saved to `~/.config/agent-discord-presence/config.json`, respecting `XDG_CONFIG_HOME`, or `ADP_CONFIG` when set. New generation jobs read updated settings without restarting the daemon. Already-running jobs may finish using their previous settings. The default prompt is English; the conversation language does not automatically select the summary language. Phase labels such as Working remain English.

To use a separate OpenAI-compatible Chat Completions service:

```sh
adp config set baseUrl 'https://your-provider.example/v1'
adp config set model 'your-model-id'
adp config set apiKeyEnv 'PRESENCE_API_KEY'
adp config set service 'openai-compatible'
```

Set `PRESENCE_API_KEY` in the **service process's environment**, then start/restart the service. Only the environment variable name is saved in the config, never the key. For local servers without authentication, set `apiKeyEnv` to an empty string and use a localhost HTTP URL. Remote services require HTTPS. The service must accept `/chat/completions` with `response_format: {"type":"json_object"}`. The plugin validates both returned fields and the configured length limit.

For a native Pi/OpenCode provider override, keep `service` as `session` and set `provider` and `model` to that agent's identifiers. Restore session defaults with:

```sh
adp config set service session
adp config set model ''
adp config set provider ''
```

Generation is serialized, limited to one active request with a bounded queue, and times out after 60 seconds. Duplicate completions are coalesced. New work, closed/expired sessions, or manual summary edits invalidate pending results. Generation failures keep the previous title; `adp status` includes job counts and a diagnostic without model input or provider stderr. Dry-run mode does not call models by default. Native summary subprocesses set a recursion guard so their own Presence adapters cannot create more summary jobs.

Assistant text is transient in this service: it is not stored in session state or printed by status. The chosen provider receives it, and native CLIs may maintain their own logs/history as described above. The prompt requests public wording and omission of sensitive details; text/schema validation is not a guarantee of semantic redaction.

From a built source checkout, a live generation smoke check uses public fixture text and a private dry-run service, without publishing the fixture to Discord:

```sh
node scripts/smoke-generation.mjs CURRENT_MODEL_ID
```

### Images and display settings

All display overrides live under `presence` in the same user config. Use `adp config set` with a dotted key, or provide a JSON object for a whole section. Changes are picked up by the running service within about a second, then sent at the Discord update interval (normally up to five seconds). Invalid file edits keep the last valid configuration; `adp status` reports `settingsError`.

Set large and small images and their hover text:

```sh
adp config set presence.assets.large_image 'https://example.com/presence.png'
adp config set presence.assets.large_text '{topic}'
adp config set presence.assets.small_image 'my-agent-icon'
adp config set presence.assets.small_text '{agent}'
```

Replace the example URL with a publicly accessible HTTPS image URL. Local paths and data URLs are not supported. Alternatively, use an asset key uploaded to the **same Discord application** selected by `--client-id` or `DISCORD_CLIENT_ID`. Asset keys belong to that application's owner; users of the built-in application can use external image URLs or select their own application. Discord documents [external images and application assets](https://docs.discord.com/developers/rich-presence/using-with-the-embedded-app-sdk#using-external-custom-assets). Image loading and rendering depend on the Discord client.

| Setting | Value and default behavior |
| --- | --- |
| `presence.name` | Title text or template; defaults to `{topic}` |
| `presence.details` | Detail text or template; defaults to `{phase}`; `null` hides it |
| `presence.state` | State text or template; defaults to `{subtitle}`; `null` hides it |
| `presence.type` | `0` Playing (default), `2` Listening, `3` Watching, `5` Competing |
| `presence.status_display_type` | `0` name, `1` state, or `2` details for the compact activity label |
| `presence.details_url`, `presence.state_url` | HTTPS links attached to the corresponding text |
| `presence.assets.large_image`, `presence.assets.small_image` | Public HTTPS image URL or application asset key |
| `presence.assets.large_text`, `presence.assets.small_text` | Hover text or template |
| `presence.assets.large_url`, `presence.assets.small_url` | HTTPS links attached to the images |
| `presence.timestamps` | JSON object with `start` and/or `end` in Unix **seconds**; `start` also accepts `"session"`; `null` hides the timer |
| `presence.buttons` | JSON array of up to two `{label, url}` objects; URLs must use HTTPS |
| `presence.party` | Optional JSON object with `id` and/or `size: [current, maximum]`; `null` removes it |

Text templates support `{topic}`, `{subtitle}`, `{agent}`, `{phase}`, and `{state}` (the raw lifecycle state). Only text fields and button labels expand templates; URLs and asset keys stay literal. Fixed text takes priority over generated summaries. With no summary, `{topic}` falls back to `Coding with AGENT` and `{subtitle}` to `AGENT session`. Removing an override restores the original automatic layout.

```sh
adp config set presence.name '{agent}: {topic}'
adp config set presence.details 'Working on a personal project'
adp config set presence.state null
adp config set presence.type 3
adp config set presence.timestamps null
adp config set presence.buttons '[{"label":"Project","url":"https://example.com"}]'
```

For elapsed session time or a countdown:

```sh
adp config set presence.timestamps '{"start":"session"}'
# Replace with your desired future Unix timestamp in seconds:
adp config set presence.timestamps '{"end":2000000000}'
```

Reset individual overrides or the entire display configuration:

```sh
adp config unset presence.assets.small_image
adp config unset presence.name
adp config unset presence.timestamps
adp config unset presence
```

Setting `presence.assets` to `null` removes both images; setting `presence.buttons` to `[]` removes buttons. Text is limited to 128 Unicode characters and button labels to 32; expanded templates are truncated at those limits. Configuration persists across restarts, while generated summaries remain in memory. Manual display updates do not invoke a model. The summary `customPrompt` controls generated text only; image URLs and other settings can be configured by asking your coding agent to run these commands.

These are display controls, not Discord account settings. Streaming/custom-status activity types and interactive game join/spectate actions are not implemented. Discord controls the final rendering, and newer link/display fields may vary by client version. See the [Discord activity field reference](https://docs.discord.com/developers/events/gateway-events#activity-object) for platform behavior.

### Summary title layout

The activity card uses a summary-first layout:

| Discord field | Content |
| --- | --- |
| `name` (title) | Summary `topic`, without an application-name prefix |
| `details` | Current lifecycle phase, such as Working or Waiting for input |
| `state` | Complementary `subtitle`, or e.g. Codex session when absent |
| `timestamps.start` | Observed session start time |

For example: **Debugging Discord presence updates** / Working / Checking recovery after reconnecting. Without a summary, the title falls back to `Coding with Codex` (or the current agent). A summary stays visible while the session is idle, until explicitly replaced, cleared, or the session ends. It is held in memory and does not survive a service restart.

Use the exact session key from `status` to publish text already prepared for public display:

```sh
adp status
adp summary 'codex:SESSION_ID' 'Debugging Discord presence updates' 'Checking recovery after reconnecting'
adp clear-summary 'codex:SESSION_ID'
```

The topic is required; the subtitle is optional. Duplicate subtitles are omitted. Both fields are bounded to 120 Unicode characters; the default generation prompt uses the stricter 72-character limit. Text is deliberately supplied separately from raw hooks; user prompts and assistant responses are not automatically treated as public summaries.

Model integrations can import `summaryTarget` and `publishSummary` from `agent-discord-presence`. Capture `summaryTarget(key)` **before** generation, then pass that target and validated `{topic, subtitle}` output to `publishSummary`. The daemon rejects updates after the target session has changed or closed. Summaries never change session selection priority or extend the session's liveness timeout. Use fresh source context to regenerate after a stale-target rejection.

## Connect your agents

Pi starts the shared service when a session opens. The ChatGPT desktop plugin can start it on first publication. Start the service manually for other integrations. Use one installation method per agent to avoid duplicate hooks. The `config codex|claude-code|antigravity|opencode|pi` commands only print adapter configuration; `config set` saves this plugin’s summary settings. Generated configuration uses absolute paths to the installed package. On macOS/Linux, hooks resolve Node.js at execution time: `ADP_NODE` overrides everything, followed by `node` on the agent's PATH, then the executable saved during setup. Setup preserves a matching PATH symlink instead of Node's resolved version directory, so installer upgrades do not invalidate that stable entry. This works with official installers and package/version managers without requiring a particular one. The agent must have Node.js 22+ on PATH after a version switch; GUI applications may need restarting to inherit the updated environment. If the package moves, or a saved fallback disappears while the agent has no Node on PATH, rerun setup. Reapplying setup refreshes existing recognized Presence hook commands, preserves their other options and unrelated hooks, and backs up changes.

For an interactive setup or selective event registration, see [Choose integration events](#choose-integration-events). `adp setup` can apply selected hooks or entry files directly, preserving other integrations and creating a backup before modifying an existing file.

### ChatGPT desktop

The local plugin combines a ChatGPT skill for on-demand sharing with eight optional Codex lifecycle hooks for automatic updates. It requires Node.js 22+ on PATH and Discord desktop signed in on the same computer.

Build the plugin with `npm ci` and `npm run build:chatgpt`. The build uses `zip` on macOS/Linux and `tar.exe` on Windows. It creates a local marketplace in `build/chatgpt/` and a ZIP for manual installation. Both include the skill, hooks and a limited ADP runtime. The hooks use the bundled Node.js script, so they need no global npm install. A service started by the skill uses existing agent registrations and skips discovery of new global npm plugins. Use the full CLI or desktop app to manage integrations.

To try the bundle with the Codex CLI, run these commands from the repository root.

```sh
codex plugin marketplace add ./build/chatgpt
codex plugin add agent-discord-presence@adp-local
```

Alternatively, open the built `build/chatgpt/` folder as a project in ChatGPT desktop. In Work or Codex, open **Plugins**, select the **Agent Discord Presence** local source and install the plugin. Restart the desktop app if needed, then start a new local thread. The repository root also has a source-only marketplace for developers who already have a compatible `adp` on PATH. Choose one source. See [local plugin installation](https://developers.openai.com/plugins/build/plugins).

After rebuilding an existing local installation, rerun `codex plugin add agent-discord-presence@adp-local` to refresh the cached files, even when the version stays the same. For automatic updates, follow the [Codex setup steps](#codex). For the skill alone, leave the bundled hooks untrusted or disabled.

In a new local thread, type `@` and search for **Agent Discord Presence** or the **Discord Presence** skill. If the picker is unavailable, ask for the plugin by name. Check `codex plugin list --marketplace adp-local --json` for `installed` and `enabled`. A cloud thread cannot run this local plugin.

Try “Show ‘Planning a trip’ with subtitle ‘Kyoto’ as my ChatGPT activity on Discord”, “Check my ChatGPT Discord presence” or “Clear my ChatGPT activity”. You can also run the same actions with the CLI.

```sh
adp chatgpt set -- 'Planning a trip' 'Kyoto'
adp chatgpt status
adp chatgpt clear
```

Only `set` starts a missing background service. If an older daemon is running, restart it with an updated ADP version when it is safe to interrupt other agents. The skill sends the public title (2–120 characters) and optional subtitle (up to 120 characters) to the local service. It does not forward chat history for automatic summarization. Your display settings and Discord activity sharing settings still apply.

All local threads share `chatgpt:desktop`. Publishing replaces the previous title, keeps the elapsed time and refreshes the working session. A pinned agent retains priority. Check `selected` and `acknowledged` in the status result to distinguish local selection from Discord confirmation. A disconnected client can receive the activity on reconnect.

Closing a thread leaves the activity in place until you clear it or it expires after 30 minutes without a new publication by default (controlled by `start --stale-minutes`). Clear the activity before removing the plugin in ChatGPT. Clearing leaves the shared service and all other sessions running.

### Codex

Start the shared service from the ADP desktop app or with `adp start -b`. Hooks send events to a running service and leave a stopped service alone. Choose one of these setup methods to avoid duplicate events and summaries.

**With the [local plugin](#chatgpt-desktop)**, skip `adp setup codex` and desktop direct configuration. The plugin supplies SessionStart, UserPromptSubmit, PreToolUse, PostToolUse, PermissionRequest, Stop, Interrupt and SessionEnd. It leaves user and project hook files untouched.

1. Open `/hooks` in Codex CLI or **Settings → Hooks** in the desktop app. Check that the eight hooks come from Agent Discord Presence.
2. If switching from manual setup, disable the old ADP hooks for those events first. Keep unrelated hooks. To remove the old entries later, preview with `adp uninstall codex --dry-run` or use the ADP desktop app. Check project hooks separately.
3. Review and trust the plugin hooks, then start a new session. Check the ADP desktop app or `adp status` for the Codex session. Review the hooks again if Codex requests it after an update.

The Stop hook sends completed reply text to the local service. [Automatic summaries](#automatic-generation-and-model-selection) are enabled by default. To share lifecycle state alone, run `adp config set enabled false --agent codex` before enabling the hooks.

**Without the plugin**, use the desktop app's direct configuration or run `adp setup codex`. For manual editing, generate hooks with a runtime Node lookup and an absolute package path.

```sh
adp config codex
```

Merge the generated `hooks` entries into `~/.codex/hooks.json` (or the project's `.codex/hooks.json`). Preserve existing hooks. In Codex, open `/hooks` and review/trust the new hooks, then start a new session.

For a custom marketplace, the hooks-only plugin at `plugins/codex/agent-discord-presence` is another option. It requires `agent-discord-presence` on PATH from the global npm installation. Use it by itself to avoid duplicate hooks.

### Claude Code

Claude Code 2.1.335 and later support the [`Interrupt` hook](https://code.claude.com/docs/en/hooks#interrupt). Pressing Esc returns Presence to idle without sending partial text for a summary. If you already have a custom hook selection, add `Interrupt` to that selection to enable this behavior.

```sh
adp config claude-code
```

Merge the generated `hooks` entries into `~/.claude/settings.json` (or project `.claude/settings.json`), preserving existing settings. Restart Claude Code.

Alternatively, on Claude Code 2.1.335 or later, load the bundled plugin after the global npm installation (POSIX shell):

```sh
claude --plugin-dir "$(npm root --global)/agent-discord-presence/plugins/claude-code/agent-discord-presence"
```

Older versions can reject the entire plugin when they encounter `Interrupt`. For those versions, generate the hooks below and merge them into your settings. After Esc, activity may remain working or waiting until the next lifecycle event.

```sh
adp config claude-code --events SessionStart,UserPromptSubmit,PreToolUse,PostToolUse,PostToolUseFailure,PermissionRequest,Notification,Stop,StopFailure,SessionEnd
```

### Antigravity

The built-in adapter uses [Antigravity’s native hooks](https://antigravity.google/docs/hooks/) for the App, CLI and IDE. Start the shared service, then preview and apply the setup on macOS or Linux.

```sh
adp setup antigravity --profile recommended --dry-run
adp setup antigravity --profile recommended
```

Setup adds an `agent-discord-presence` definition to `~/.gemini/config/hooks.json`. For a single trusted workspace, add `--path .agents/hooks.json` to both commands and to uninstall. Choose one location to avoid duplicate updates. To configure manually, merge the output of `adp config antigravity` into the same file. On Windows, install the CLI on PATH and merge [the bundled hook definition](plugins/antigravity/hooks.json) manually.

Start a new conversation. In the Antigravity CLI (`agy`), check `/hooks` to confirm the definition is active. Send a prompt and run `adp status` in another terminal. Look for `antigravity:<conversationId>` and the model name when available.

- `SessionStart` initializes an idle session. `PreInvocation` marks it working before each model call. The recommended profile also refreshes activity on `PreToolUse` and `PostToolUse`. Use `--profile lightweight` to omit tool hooks.
- `Stop` reports errors or returns to idle after completion or cancellation. Background work keeps the session working while `fullyIdle` is false. Sessions expire after 30 minutes of silence by default. When `rootConversationId` is available, the adapter ignores subagent events.
- The adapter shares status without collecting reply text, reading transcripts or forwarding prompts, tool arguments or results. Automatic summaries and permission-waiting status are unavailable. You can still [set a title manually](#summary-title-layout).

### OpenCode

OpenCode can report idle before it reports an interruption. Presence discards buffered text unless the assistant message has already completed successfully. This also applies when you disable error reporting.

```sh
adp config opencode
```

Save the printed export statement in `~/.config/opencode/plugins/agent-presence.ts` or `.opencode/plugins/agent-presence.ts`, creating the directory if needed. Restart OpenCode. The adapter uses OpenCode's `event` subscription and handles `session.status`, `session.idle`, `session.error`, and permission events. It works with the documented plugin API at `opencode.ai/docs/plugins/`; compatibility with a different major plugin API should be checked before upgrading.

### Pi

Install the [Pi package](https://pi.dev/docs/latest/packages) directly and restart Pi or run `/reload`. This method needs Node.js 22+ and requires no global ADP installation.

```sh
pi install npm:agent-discord-presence
```

To try it for one session, run `pi -e npm:agent-discord-presence`. Use one installation method at a time. Remove any previous ADP extension entry before installing the package.

Pi reports activity when a session opens and starts the shared local service if needed. The service stays running when Pi exits. By default, completed replies can be sent to the [summary model](#automatic-generation-and-model-selection) and summaries can appear publicly on Discord.

| Pi command | Effect |
| --- | --- |
| `/adp` | Show connection status and available commands. |
| `/adp status` | Check the Discord connection, this session’s state and whether ADP selected it. |
| `/adp clear` | Remove this session from ADP and pause reporting until you resume, reload or open a new session. Other sessions keep running. |
| `/adp resume` | Resume reporting for this session and start the service if needed. |

Remove the package with `pi remove npm:agent-discord-presence` and reload Pi. To stop the shared service for **all** agents without a global CLI, run `npx agent-discord-presence stop`. A running Pi session leaves the service stopped until you use `/adp resume`, reload or open a new session.

#### Manual Pi setup

If you already use the global CLI, you can load the extension for one session from a POSIX shell.

```sh
pi -e "$(npm root --global)/agent-discord-presence/dist/adapters/pi.js"
```

To generate a persistent extension entry with the global CLI, run the following command.

```sh
adp config pi
```

Save the printed export statement in `~/.pi/agent/extensions/agent-presence.ts`. Reload extensions or restart Pi. The npm package also declares its extension in the `pi.extensions` metadata.

Pi must provide `agent_settled`, `ui_prompt_start`, and `ui_prompt_end` events. Older Pi versions that only emit `agent_end` are not supported: that event may precede automatic retry, compaction, or queued continuation, and would report idle too early.


### DeepSeek Harness

The package is a Harness bundle containing a Cordis plugin. Build a local checkout before installing it:

```sh
npm run build
dsh plugin --profile web add /absolute/path/to/agent-discord-presence
adp start -b
```

Restart Harness using that profile. Once this package version is published, use `dsh plugin --profile web add agent-discord-presence` instead. Replace `web` with your own profile name. Remove it with `dsh plugin --profile web remove agent-discord-presence`.

The plugin tracks live `agent/status` transitions, approval audit events, errors, and agent disposal. It waits for actual idle before submitting completed assistant text, ignores reasoning and tool output, and closes all reporters on plugin unload. Concurrent sessions have independent state. Approval requests display Waiting; other interactive tools remain Working.

Automatic summaries use the default `session` service: the plugin calls Harness’s registered LLM service with the current reply’s model and provider, reusing Harness’s configured credentials. No separate API key, endpoint, or OpenAI-compatible configuration is needed. Calls contain only the bounded completed reply and presence prompt, with no tools or conversation history. Explicit `model`/`provider` overrides still apply; selecting `openai-compatible` delegates generation to the daemon’s configured service instead.

Native summaries run one at a time per plugin instance with a bounded queue and a 60-second deadline. New work, errors, agent disposal, and plugin unload cancel obsolete work. The daemon rejects results after session changes, manual summary edits, or summary configuration changes. Disabling automatic summaries preserves lifecycle presence. Native calls do not contribute to the daemon CLI worker counters.

The adapter contract was checked against official Harness commit `0d1f50007f9bca3f52b06e1c3074fa14d5fb0720`; lifecycle integration tests use a simulated host and local daemon, not a live Harness/Discord connection. See the [official bundle installation contract](https://github.com/deepseek-ai/deepseek-harness/blob/0d1f50007f9bca3f52b06e1c3074fa14d5fb0720/docs/user/develop/basic/publish.md).

## Choose integration events

Use the setup wizard to choose an agent and the scenarios you want. Each scenario selects its required event combination; enter `advanced` to choose individual event numbers or names. Required plugin callbacks and paired dependencies are included automatically:

```sh
adp setup
adp setup codex
adp scenarios codex
adp events codex
adp events pi
```

For scripts, select scenarios, a profile, or explicit events. Non-interactive setup without a selection fails immediately instead of waiting for input. Interactive setup previews changes and asks before applying them; explicit parameter-based setup applies the requested selection directly unless `--dry-run` is used.

```sh
adp setup codex --scenarios work-status,reply-summary,tool-summary,waiting,cleanup --dry-run
adp setup codex --scenarios work-status,reply-summary,cleanup
adp setup codex --profile recommended --dry-run
adp setup codex --profile lightweight
adp setup codex --events SessionStart,UserPromptSubmit,Stop,SessionEnd
adp setup claude-code --path .claude/settings.json --events UserPromptSubmit,Stop,SessionEnd
adp setup pi --profile lightweight
adp config codex --events Stop,SessionEnd
adp config opencode --profile lightweight
```

`recommended` includes every supported event. `lightweight` keeps basic lifecycle, cleanup, and available error reporting, omitting optional tool updates, waiting status, and reply collection. Hooks collect replies through `Stop`, so lightweight Codex/Claude Code integrations still support automatic summaries. Lightweight OpenCode/Pi/Harness configurations do not collect replies. Existing automatic-summary settings are preserved; the preview explains when event selection prevents new summaries.

Setup reads the actual target file and lists events to add, keep, and remove. An unchanged selection does not rewrite the file or create another backup. Existing selections are retained when no profile/events override is supplied to a preview. `config AGENT` continues to print configuration without installing it, and accepts `--profile` or `--events` too. Only events implemented by this version's adapter are offered; unsupported event names are rejected.

| Agent | Selection behavior |
| --- | --- |
| Antigravity | Track work status and optionally refresh activity during tool calls. The Stop hook covers completion, cancellation and errors. |
| Codex / Claude Code | Register individual hooks. All are optional; previews explain degraded status, summary, and cleanup behavior. |
| OpenCode | Select event processing within its unified plugin entry. Session status and cleanup callbacks remain required. |
| Pi | Select optional `pi.on()` subscriptions. `agent_settled` and the core session lifecycle remain required. |
| DeepSeek Harness | Select optional agent events and nested `session/event` payloads. Disposal, unload, and essential lifecycle callbacks remain required. |

Permission/prompt start and completion callbacks must be selected together for plugin adapters. Reply collection can also require multiple callbacks. `adp events AGENT` shows these dependencies; explicit CLI selections must include them. The desktop selector and wizard include related callbacks together.

In the desktop app, **Agents → Setup → Direct configuration** starts with scenarios. Choose **Summarize after each reply** and/or **Summarize during tool calls**, plus work status, waiting, errors, and cleanup as needed. Tool summaries are currently offered for Codex and Claude Code. **Clear activity when the session closes** removes Presence; it does not generate a final summary. A reply finishing (`Stop`) does not close the session (`SessionEnd`).

Expand **Advanced: individual events** to see every supported hook/event, its description, profiles, and individual checkboxes. Disabling a shared hook can affect several scenarios; missing summary events are shown as warnings. Advanced exclusions remain disabled after preview or reopening. Turning off a summary scenario preserves hooks still used for status or another scenario. Required plugin callbacks stay enabled, and paired callbacks are selected together.

After changing a scenario, event selection, or path, choose **Preview configuration**, review the event diff and summary timing, then **Apply configuration**. The fixed footer keeps these actions available while scrolling. **Agent prompt** includes both the selected integration and the summary timing command. **Manual configuration** copies the hook JSON/entry and provides a separate command to save timing; run both. Copying does not mark anything installed. Existing integration files receive a private backup, and changes to the integration or Presence settings require a fresh preview.

Summary timing is saved per agent as `summaryTriggers`, defaulting to `["reply"]`. `[]` disables automatic summary triggers while retaining lifecycle events. The global `enabled` switch still controls automatic generation. Raw event selection remains independent, allowing advanced exclusions:

```sh
adp setup codex --events SessionStart,UserPromptSubmit,PreToolUse,PostToolUse,Stop,SessionEnd --summary-triggers reply,tool --dry-run
adp config set summaryTriggers '["reply","tool"]' --agent codex
adp config set summaryTriggers '[]' --agent codex
```

Discord publication is coalesced to at most one update every five seconds; every tool call is an opportunity to refresh context, not a guarantee that every intermediate title will be displayed.

OpenCode and Pi store custom choices in their generated entry files; partial edits use this installation's adapter so its event-selection API is available. Reload the extension/plugin after changes. Harness stores its choices in `integrations/deepseek-harness.json` next to the Presence config file (`ADP_CONFIG` or its default). `adp setup deepseek-harness --profile lightweight` saves this policy; install/update the plugin separately using the Harness profile you use, and reload it. The Harness process must use the same `ADP_CONFIG` when that path is customized. This command does not register the plugin with Harness or confirm that it is loaded.

## Remove an agent integration

Remove Presence hooks, plugins, or extensions with the CLI:

```sh
adp uninstall codex --dry-run
adp uninstall codex
adp uninstall claude-code
adp uninstall antigravity
adp uninstall opencode
adp uninstall pi
```

To remove only some hooks or disable optional plugin events, pass `--events` or use the removal wizard:

```sh
adp uninstall codex --events PreToolUse,PostToolUse --dry-run
adp uninstall codex --events PreToolUse,PostToolUse
adp uninstall pi --events ui_prompt_start,ui_prompt_end
adp uninstall deepseek-harness --events approval/asked,approval/decided
adp uninstall codex --interactive
```

With `--events`, other registered events remain active. For plugins, the command rewrites the recognized entry or Harness policy to disable those events and preserves required callbacks. Dependent events must be disabled together. Without `--events`, the original whole-integration removal behavior is retained. The interactive wizard offers event numbers/names or `all` for the entire integration.

By default, these commands inspect the user-level files listed in the setup instructions above. To remove a project-level integration or use a custom location, specify the exact file:

```sh
adp uninstall codex --path .codex/hooks.json --dry-run
adp uninstall codex --path .codex/hooks.json
adp uninstall opencode --path .opencode/plugins/agent-presence.ts
```

`--dry-run` lists the recognized commands or entry file without writing anything. Removal creates a private, byte-for-byte backup next to the original file (`FILE.adp-backup-UUID.bak`) and prints its path. Hook removal preserves unrelated settings and other hooks, including hooks sharing the same event or matcher group. The hook file must be valid JSON; unsupported or invalid configurations are left for manual review. OpenCode and Pi entry files are deleted only when their entire content is a recognized Presence export; files containing custom code are left untouched. Repeating removal when nothing is installed succeeds without creating another backup.

Automatic recognition covers `adp hook AGENT`, `agent-discord-presence hook AGENT`, and hooks generated for the current CLI installation, including `ADP_CONFIG` and `AGENT_PRESENCE_SOCKET` assignment prefixes and an optional `env` launcher. The exact generated runtime Node launcher is recognized too; modified launchers and arbitrary shell wrappers require manual review. Hooks and entry exports referencing another checkout, npm installation, or desktop app bundle are also recognized when that installation's package metadata and target file verify its identity. Detection never executes the referenced code. Package exports `agent-discord-presence/opencode` and `agent-discord-presence/pi` are supported too. Missing or unverifiable installations and modified commands require manual review. If recognized hooks coexist with possible unrecognized Presence hooks, the recognized hooks are removed and the output asks you to review the rest. A configuration that can only be handled manually exits with status 1.

In the desktop app, open **Agents → ⋯ → Remove integration…** for an agent. The installed events appear immediately as checkboxes, initially unselected. Select the events to remove/disable, or use **Select all** / **Clear selection**. Choose **Preview again**, review the changes, then confirm **Remove selected**. Required plugin callbacks stay active for a partial removal; **Remove entire integration** is a separate option for deleting a plugin entry altogether. Changing a path or selection requires a fresh preview. The app checks that the file still matches the preview, displays any error in the dialog, and shows the backup path after modifying an existing file. **No sessions detected** does not indicate whether an integration is installed.

For DeepSeek Harness, remove Presence through Harness's plugin manager in the profile where you installed it; the desktop dialog and `adp uninstall deepseek-harness` provide this guidance. Integrations loaded through Codex/Claude Code plugin managers or command-line plugin options also need to be removed through their original installation mechanism; the command edits hook configuration, not plugin registrations. Stop passing `--plugin-dir` to Claude Code or `-e` to Pi for one-off loads.

Reload extensions, restart the agent, or begin a new session after removal. Existing activity may remain until its session ends or expires. Removal preserves Presence preferences and leaves the shared service running for your other agents.

## Session selection and lifecycle

```sh
adp status
adp pin 'codex:SESSION_ID'
adp unpin
```

Copy an exact session key from `status`. Working/waiting sessions rank above errors, then idle sessions. Within a rank, the most recently updated session wins. Heartbeats do not change that ordering. Elapsed time measures the observed session lifetime, including idle time, rather than billable agent execution time.

OpenCode, Pi, and DeepSeek Harness adapters send a heartbeat every 20 seconds with their host PID. The service removes their sessions after 90 seconds without a heartbeat or when that process exits. OpenCode disposal, Pi shutdown, and Harness plugin unload stop their timers. A daemon restart recovers extension sessions on the next heartbeat.

Command hooks are short-lived and do not provide a trustworthy host PID, so Codex and Claude Code use lifecycle end events plus a 30-minute silence timeout. Change it with `start --stale-minutes 60`. A long silent model request can exceed that timeout; increase it for long-running work. Hooks resume reporting on the next lifecycle event after a daemon restart. Focus changes are not tracked.

`PermissionRequest` reports waiting; subsequent tool/turn events restore activity. A permission rejected without a follow-up event may remain waiting until another lifecycle event or expiry. Hook start timestamps suppress older arrivals, but hooks do not expose a universal sequence number; simultaneous events and other hooks that continue a `Stop` can cause transient state inaccuracies. This adapter is an activity indicator, not a scheduler or accounting source.

## Configuration and platform notes

| Setting | Purpose |
| --- | --- |
| `--client-id` / `DISCORD_CLIENT_ID` | Discord application ID |
| `--socket` / `AGENT_PRESENCE_SOCKET` | Override the local service socket; use the same path in agents and daemon |
| `DISCORD_IPC_PATH` | Override Discord socket discovery, useful for sandboxed Discord installs |
| `ADP_NODE` | Override the Node executable used by the desktop app and generated macOS/Linux hook launchers; use an executable path, not a shell command |
| `--stale-minutes` | Hook and ChatGPT inactivity timeout, 1–1440 minutes |
| `--dry-run` | Print activity JSON instead of connecting to Discord |

The runtime has no production npm dependencies. Unix uses a per-user directory and a mode-0600 socket; Windows uses a named pipe. These interfaces are for trusted local processes. Do not expose them directly to the network. macOS/Linux socket transport is covered by automated tests; Windows pipe support needs testing on Windows. The absolute-path hook generator currently targets POSIX shells; use the bundled PATH-based hooks on Windows.

SSH, containers, and remote agent services cannot reach the desktop Discord socket automatically. Run the daemon on the desktop and arrange an explicit local socket forwarding mechanism before using remote adapters. That forwarding is outside this first version.

## Development

The optional [project website](apps/website/) uses Vite, TypeScript and React, with its own dependencies. From the repository root, run `npm --prefix apps/website ci` and `npm --prefix apps/website run dev`. Open the printed URL under `/agent-discord-presence/`. The privacy page at `/agent-discord-presence/privacy/` uses [PRIVACY.md](PRIVACY.md). To build and preview locally, run `npm --prefix apps/website run build` and `npm --prefix apps/website run preview`. Only `apps/website/dist/` contains the generated site. These commands do not deploy to GitHub Pages.

From a source checkout, install dependencies and build:

```sh
npm install
npm run build
node dist/cli.js start
```

When running from this checkout without a global installation, replace `adp` in the examples above with `node dist/cli.js`. Rebuild after source changes, and regenerate adapter configuration if you move the checkout.

Run the checks:

```sh
npm test
npm run check
npm pack --dry-run
```

Tests cover multi-session arbitration, stale events and leases, protocol validation/privacy, CLI hooks through the real service socket, adapter lifecycle contracts, and a fake Discord server (fragmentation, PING/PONG, acknowledgements, coalescing, reconnection and clearing). Contract tests do not replace live validation inside each agent version.

Run integration tests in an environment that permits local socket listening and connections. The suite covers background startup and graceful shutdown through the CLI. Live Discord returned the requested custom summary title and acknowledged clearing the activity. A repeatable live check is available (it briefly changes your activity and then clears it):

```sh
node scripts/smoke-discord.mjs
```

```text
src/
  protocol.ts       Versioned, allowlisted event protocol
  store.ts          Selection, pinning, expiry and ordering
  client.ts         Local IPC client and extension heartbeat reporter
  daemon.ts         Shared service
  discord.ts        Discord IPC framing and connection state
  cli.ts            Foreground service, status, config and hooks
  adapters/         Codex/Claude/Antigravity hooks, OpenCode/Harness plugins, Pi extension
plugins/            Distributable Codex and Claude Code plugin wrappers
```

Future adapters should emit protocol-v1 state events through `emit` or `Reporter`; they should not own a Discord connection.

Official API references reviewed on 2026-09-15:

- [Codex hooks](https://learn.chatgpt.com/docs/hooks)
- [Antigravity hooks](https://antigravity.google/docs/hooks/)
- [Claude Code hooks](https://code.claude.com/docs/en/hooks) and [plugins](https://code.claude.com/docs/en/plugins-reference)
- [OpenCode plugins](https://opencode.ai/docs/plugins/)
- [Pi extensions](https://pi.dev/docs/latest/extensions)
- [Discord IPC RPC](https://docs.discord.com/developers/topics/rpc)
