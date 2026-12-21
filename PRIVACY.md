# Privacy policy

**Agent Discord Presence · Updated December 21, 2026**

Agent Discord Presence (ADP) is an independent open-source project maintained by LitoMore. This policy covers the ChatGPT desktop plugin, the local ADP service, the optional agent integrations and the project website.

## What you share on Discord

When you ask the ChatGPT skill to publish an activity, it passes a title and optional subtitle to ADP on your computer. If you ask for a summary, the skill asks you to approve the proposed text first. The skill acts only on request.

The same plugin includes eight optional Codex hooks. Once you trust them, they automatically report session activity to the running ADP service independently of the skill. They can send session identifiers, model and tool names, lifecycle state and up to 4,000 characters of a completed assistant reply. Reply summaries are enabled by default and may appear publicly on Discord. Disable the plugin hooks in Codex to use only the skill.

The service sends the selected activity to the signed-in Discord desktop app. Depending on your display settings, it can include the title, subtitle, activity state, timestamps, images, links, buttons and party information. People who can see your Discord activity may see those fields. Discord or its clients may request images from external hosts such as jsDelivr.

Treat activity text as public. Avoid personal information, private project names, credentials and file paths. A pending activity can appear when Discord reconnects or when another session loses priority.

## What stays on your computer

ADP runs a background service under your user account. It uses local sockets or named pipes to receive session updates and communicate with Discord. Publishing can start the service. ADP has no hosted user database, advertising or analytics, and the maintainer does not receive your activity through the plugin.

The service holds session identifiers, agent names, state, timing, public summaries and available process, model and provider information in memory to choose a session and display its activity. It may read the signed-in Discord account ID, username, display name and avatar identifier for the local profile preview. The plugin does not ask for a Discord password, bot token or user token.

The ChatGPT status command returns the ChatGPT activity text, expiry time, connection and selection information to your thread. It omits other agents’ summaries, session identifiers and your Discord profile. Local ADP management tools can inspect all sessions and settings. Use the service on a trusted computer.

## Other agents and model providers

For both bundled hooks and separately configured agent integrations, automatic summaries may send up to 4,000 characters of a completed assistant reply, agent information and your summary instructions to the agent’s model or a service you configure. Optional tool summaries use tool names without arguments or output. A configured API key may be read from your environment to authenticate a model request.

Antigravity hooks pass the conversation ID, model name when available, activity state and timestamp to the local service. The adapter ignores prompts, tool arguments and results, and never opens transcript files or requests automatic summaries.

The full app can contact GitHub or npm for plugin installation or updates. Installed third-party extensions can run their own code and have separate data practices. Review them before enabling them.

## Retention and controls

- All local ChatGPT threads share one activity. Publishing replaces the previous text. Ask ChatGPT to clear it or run `adp chatgpt clear`. Closing a thread does not clear the activity. By default, it expires 30 minutes after the last publication.
- Other sessions end on a close event, process exit or timeout. Hooks default to 30 minutes of inactivity. Process-backed sessions expire after 90 seconds without a heartbeat. Stopping the service with `adp stop` clears its in-memory state and affects all agents.
- ADP uses source text transiently for summary generation. Temporary model files are normally removed when a request finishes. Crashes, command history, process listings and host application logs may leave local traces. Dry-run output contains activity text.
- Settings, installed integrations and configuration backups remain until removed. The background log in your per-user temporary directory remains until you or the operating system remove it. Removing the ChatGPT plugin does not stop an already running service or delete other integrations.
- Disable automatic summaries with `adp config set enabled false`. Remove integrations you no longer want, or turn off activity sharing in Discord. Clearing a live activity does not erase chat history, previously viewed information or records held by other services.

## Website and third parties

The website serves its fonts and preview examples locally, uses no tracking cookies or analytics, and does not connect to your Discord account. The preview changes only in your browser. When hosted on GitHub Pages, [GitHub logs visitor IP addresses for security](https://docs.github.com/en/pages/getting-started-with-github-pages/what-is-github-pages).

Your use of [OpenAI](https://openai.com/policies/privacy-policy/), [Discord](https://discord.com/privacy), [GitHub](https://docs.github.com/en/site-policy/privacy-policies/github-general-privacy-statement) and any model or extension providers is subject to their respective policies and retention settings.

## Contact and changes

For privacy questions or requests, contact [LitoMore](https://github.com/LitoMore) through the [project issue tracker](https://github.com/LitoMore/agent-discord-presence/issues). Issues are public. Do not post private details, credentials or unredacted logs. We will update this page and its revision date when our practices change.
