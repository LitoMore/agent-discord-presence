#!/usr/bin/env node
import {agentKnown, pluginPolicy} from './agent-plugins.js';
import {parseArgs} from 'node:util';
import {fileURLToPath} from 'node:url';
import {startDaemon} from './daemon.js';
import {request, summaryTarget, publishSummary} from './client.js';
import {agents, type Agent} from './protocol.js';
import {hookConfig, runHook} from './adapters/hooks.js';
import {catalogFor, selectEvents, scenariosFor} from './integration-events.js';
import {eventFlags, runManagement} from './setup-cli.js';
import {entryContent} from './integration-config.js';
import {nodeCommand} from './node-runtime.js';
import {refreshGlobalNpmPlugins} from './npm-plugins.js';
const help = `agent-discord-presence

  start                     Run the shared Discord presence service
  start --background, -b    Start in the background and return to the terminal
  stop                      Stop the service and clear Discord activity
  start --dry-run            Print activities without connecting to Discord
  status                    Show connection and sessions as JSON
  chatgpt set -- TOPIC [SUBTITLE]  Publish ChatGPT activity, starting the service if needed
  chatgpt status            Show only the ChatGPT activity and connection state
  chatgpt clear             Remove only the ChatGPT activity
  pin AGENT:SESSION_ID      Select one session
  unpin                     Resume automatic selection
  config codex|claude-code  Print hook JSON using this checkout's CLI
  config opencode|pi        Print a local plugin/extension entry file
  uninstall AGENT           Remove Presence hooks or a plugin/extension entry
  uninstall AGENT --dry-run Preview removal without changing any files
  setup [AGENT]             Configure events (interactive by default)
  plugin install SOURCE     Install PACKAGE[@VERSION] or npm:PACKAGE[@VERSION] from the npm registry
                            Also accepts github:OWNER/REPO[#REF] or a local path such as ./folder
  plugin update AGENT       Update an ADP-managed npm or GitHub plugin
  events AGENT              List supported events and dependencies
  scenarios AGENT           List activity scenarios and their event combinations
  hook codex|claude-code    Receive a lifecycle hook on stdin
  prompt [PRESET]           Print the default prompt, preferences, and output schema
  preset list              List available configuration presets
  preset show NAME...      Preview presets; later names take precedence
  preset apply NAME...     Save ordered presets to config; explicit settings win
  summary KEY TOPIC [SUBTITLE]  Set public summary text for an existing session
  clear-summary KEY        Restore the session's default title
  config show              Show summary and presence settings
  config set KEY VALUE     Save summary, model, or presence settings
  config unset KEY         Restore a setting to its default

Options: --path FILE (setup/uninstall), --profile recommended|lightweight, --events NAME,... (setup/uninstall/config), --interactive/-i (setup/uninstall)
         --scenarios NAME,... (setup), --summary-triggers reply,tool (setup; empty disables summaries)
         --agent NAME (config show/set/unset, preset apply), --client-id ID, --socket PATH, --stale-minutes N (default 30, hooks and ChatGPT)
Environment: DISCORD_CLIENT_ID, AGENT_PRESENCE_SOCKET, DISCORD_IPC_PATH, ADP_CONFIG
`;
async function main() {
  const {values, positionals} = parseArgs({allowPositionals: true, options: {
    'client-id': {type: 'string'}, 'dry-run': {type: 'boolean'}, socket: {type: 'string'},
    'stale-minutes': {type: 'string'}, help: {type: 'boolean', short: 'h'},
    background: {type: 'boolean', short: 'b'},
    agent: {type: 'string'},
    path: {type: 'string'},
    profile: {type: 'string'}, events: {type: 'string'}, scenarios: {type: 'string'}, 'summary-triggers': {type: 'string'}, interactive: {type: 'boolean', short: 'i'},
  }});
  const [command, argument] = positionals;
  if (command && !values.help && !['hook', 'plugin', 'chatgpt'].includes(command)) await refreshGlobalNpmPlugins();
  const agent = values.agent as Agent | undefined;
  if (agent !== undefined && (!agentKnown(agent) || !((command === 'config' && ['show', 'set', 'unset'].includes(argument)) || (command === 'preset' && argument === 'apply')))) throw new Error('Use --agent with config show/set/unset or preset apply and a supported agent name');
  if (values.socket) process.env.AGENT_PRESENCE_SOCKET = values.socket;
  if (!command || values.help) { console.log(help); return; }
  if (values.background && command !== 'start') throw new Error('--background is only available for start');
  if (values.path !== undefined && !['setup', 'uninstall'].includes(command)) throw new Error('--path is only available for setup or uninstall');
  const generator = command === 'config' && agents.includes(argument as Agent);
  if (values.events !== undefined && !['setup', 'uninstall'].includes(command) && !generator) throw new Error('--events is only available for setup, uninstall, or config AGENT');
  if (values.profile !== undefined && command !== 'setup' && !generator) throw new Error('--profile is only available for setup or config AGENT');
  if (values.interactive && !['setup', 'uninstall'].includes(command)) throw new Error('--interactive is only available for setup or uninstall');
  if ((values.scenarios !== undefined || values['summary-triggers'] !== undefined) && command !== 'setup') throw new Error('--scenarios and --summary-triggers are only available for setup');
  if (command === 'chatgpt') {
    if (values['dry-run']) throw new Error('Start the service with start --dry-run before previewing ChatGPT activity');
    const {chatgpt} = await import('./chatgpt.js');
    console.log(JSON.stringify(await chatgpt(positionals.slice(1))));
    return;
  }
  if (command === 'plugin') {
    if (!['install', 'update'].includes(argument) || positionals.length !== 3) throw new Error('Use plugin install SOURCE or plugin update AGENT');
    const {installPluginSource} = await import('./plugin-install.js');
    const {getPlugin, pluginSetup} = await import('./agent-plugins.js');
    const controller = new AbortController();
    const cancel = () => controller.abort();
    process.on('SIGINT', cancel); process.on('SIGTERM', cancel);
    let previous = '', reportedAt = 0;
    try {
      let spec = positionals[2];
      let update;
      if (argument === 'update') {
        const plugin = getPlugin(spec);
        if (plugin?.source?.type !== 'github' && plugin?.source?.type !== 'npm-registry') {
          throw new Error('Only GitHub and ADP-managed npm plugins can be updated here.');
        }
        const {checkPluginUpdate, managedPluginUpdate} = await import('./plugin-updates.js');
        const available = await checkPluginUpdate(plugin.source, controller.signal);
        controller.signal.throwIfAborted();
        if (available.status === 'failed') throw new Error('Could not check for updates');
        update = managedPluginUpdate({id: plugin.id, root: plugin.root, source: plugin.source}, available);
        if (!update) {console.log(`${plugin.id} is up to date.`); return;}
        spec = plugin.source.spec;
      }
      const id = await installPluginSource(spec, state => {
        if (state.phase !== previous || (state.phase === 'downloading' && Date.now() - reportedAt >= 1000)) {
          const bytes = state.bytes ? ` (${Math.ceil(state.bytes / 1024)} KB${state.total ? ` / ${Math.ceil(state.total / 1024)} KB` : ''})` : '';
          console.error(`Plugin: ${state.phase}${bytes}`); reportedAt = Date.now();
        }
        if (state.phase === 'installed' && state.error) console.error(state.error);
        previous = state.phase;
      }, controller.signal, update);
      console.log(`${update ? 'Updated' : 'Installed'} ${id}. Waiting for the Agent integration.\n${pluginSetup(id)?.content ?? ''}`);
    } finally {process.off('SIGINT', cancel); process.off('SIGTERM', cancel);}
    return;
  }
  if (command === 'scenarios') {
    if (positionals.length !== 2) throw new Error('Use scenarios AGENT');
    for (const s of scenariosFor(argument as Agent)) console.log(`${s.id}: ${s.label} — ${s.description}\n  Events: ${s.events.join(', ')}`);
    return;
  }
  if (command === 'events') {
    if (positionals.length !== 2) throw new Error('Use events AGENT');
    for (const e of catalogFor(argument as Agent)) console.log(`${e.id}${e.required ? ' [required]' : ''}: ${e.description}${e.requires.length ? ` Requires: ${e.requires.join(', ')}` : ''}${e.source ? ` (${e.source})` : ''}`);
    return;
  }
  if (command === 'setup' || command === 'uninstall') {
    if ((argument !== undefined && !agents.includes(argument as Agent) && !pluginPolicy(argument)) || positionals.length > 2) throw new Error(`Use ${command} AGENT [--events NAME,...] [--dry-run] [--path FILE]`);
    await runManagement(command, argument, values);
    return;
  }
  if (command === 'summary' || command === 'clear-summary') {
    if (!argument || (command === 'summary' && !positionals[2])) throw new Error('Use summary AGENT:SESSION_ID TOPIC [SUBTITLE]');
    const target = await summaryTarget(argument);
    await publishSummary(target, command === 'clear-summary' ? null : {topic: positionals[2], subtitle: positionals[3] ?? ''});
    return;
  }
  if (command === 'preset') {
    const {PRESETS, getPresets, applyPreset} = await import('./presets.js');
    if (argument === 'list') console.log(JSON.stringify(Object.keys(PRESETS), null, 2));
    else if ((argument === 'show' || argument === 'apply') && positionals[2]) {
      const names = positionals.slice(2);
      if (argument === 'show') console.log(JSON.stringify(getPresets(names), null, 2));
      else {
        const config = await applyPreset(names, agent);
        const {settingsPath} = await import('./settings.js');
        console.error(`Saved presets ${names.join(', ')} (${agent ?? 'global'}) to ${settingsPath()}`);
        console.log(JSON.stringify(config, null, 2));
      }
    } else throw new Error('Use preset list, preset show NAME..., or preset apply NAME...');
    return;
  }
  if (command === 'prompt') {
    const {buildPresencePrompt, DEFAULT_PROMPT_CONFIG} = await import('./prompts.js');
    const {getPreset} = await import('./presets.js');
    const preset = argument ?? 'default';
    const preferences = getPreset(preset);
    const config = {customPrompt: preferences.customPrompt ?? DEFAULT_PROMPT_CONFIG.customPrompt,
      maxLength: preferences.maxLength ?? DEFAULT_PROMPT_CONFIG.maxLength};
    const {systemPrompt, schema} = buildPresencePrompt({agent: 'codex', response: ''}, config);
    console.log(JSON.stringify({config, systemPrompt, schema}, null, 2));
    return;
  }
  if (command === 'hook') {
    if (argument === 'codex' || argument === 'claude-code') await runHook(argument);
    return;
  }
  if (command === 'config') {
    if (argument === 'show' || argument === 'set' || argument === 'unset') {
      const {loadSettings, resolveSettings, saveSetting, settingsPath} = await import('./settings.js');
      if (argument === 'set' || argument === 'unset') {
        const [key, raw] = positionals.slice(2);
        if (!key || (argument === 'set' && raw === undefined)) throw new Error('Use config set KEY VALUE');
        let value: unknown = raw;
        if (argument === 'set') {
          if (['presets', 'presence', 'presence.assets', 'presence.timestamps', 'presence.party', 'presence.buttons', 'presence.party.size'].includes(key)) value = JSON.parse(raw);
          else if (['presence.type', 'presence.status_display_type', 'presence.timestamps.end', 'maxLength'].includes(key) || (key === 'presence.timestamps.start' && raw !== 'session')) value = Number(raw);
          else if (['presence.details', 'presence.state'].includes(key) && raw === 'null') value = null;
          else if (key === 'enabled') value = raw === 'true' ? true : raw === 'false' ? false : raw;
        }
        await saveSetting(key, value, argument === 'unset', agent);
      }
      const config = loadSettings();
      console.log(JSON.stringify({path: settingsPath(), ...(agent ? {agent, ...resolveSettings(config, agent), overrides: config.agents?.[agent] ?? {}} : {...config, ...resolveSettings(config)})}, null, 2));
      return;
    }
    if (argument === 'codex' || argument === 'claude-code') {
      if (process.platform === 'win32') throw new Error('On Windows, install the CLI on PATH and use the bundled plugin hooks');
      const cli = nodeCommand(fileURLToPath(import.meta.url));
      console.log(JSON.stringify(hookConfig(argument, cli, selectEvents(argument, eventFlags(values))), null, 2));
    } else if (argument === 'opencode' || argument === 'pi') {
      console.log(entryContent(argument, selectEvents(argument, eventFlags(values))));
    } else throw new Error('Choose codex, claude-code, opencode, or pi');
    return;
  }
  if (command === 'start') {
    const minutes = Number(values['stale-minutes'] ?? 30);
    if (!Number.isFinite(minutes) || minutes < 1 || minutes > 1440) throw new Error('--stale-minutes must be between 1 and 1440');
    if (values.background) {
      const {startBackground} = await import('./background.js');
      const args = ['--stale-minutes', String(minutes)];
      if (values['client-id']) args.push('--client-id', values['client-id']);
      if (values['dry-run']) args.push('--dry-run');
      const result = await startBackground(fileURLToPath(import.meta.url), args);
      console.log(`Presence service started in background (PID ${result.pid}).\nLog: ${result.log}`);
      return;
    }
    const daemon = await startDaemon({refreshPlugins: refreshGlobalNpmPlugins, clientId: values['client-id'] ?? process.env.DISCORD_CLIENT_ID,
      dryRun: values['dry-run'], staleMs: minutes * 60_000});
    console.log(`Presence service listening at ${daemon.path}`);
    const close = () => { void daemon.close(); };
    process.once('SIGINT', close); process.once('SIGTERM', close);
    if (process.send) process.send({type: 'ready'});
    return;
  }
  if (command === 'stop') {
    try {
      await request({type: 'stop'}, undefined, 10_000);
      console.log('Presence service stopped.');
    } catch (error) {
      const code = (error as NodeJS.ErrnoException).code;
      if (code === 'ENOENT' || code === 'ECONNREFUSED') console.log('Presence service is not running.');
      else if ((error as Error).message === 'Unknown request type') throw new Error('The running service does not support stop; restart it with the updated version.');
      else throw error;
    }
  }
  else if (command === 'status') console.log(JSON.stringify(await request({type: 'status'}), null, 2));
  else if (command === 'pin' && argument) await request({type: 'pin', key: argument});
  else if (command === 'unpin') await request({type: 'pin', key: null});
  else throw new Error('Unknown command. Use --help.');
}
main().catch(error => {
  console.error((error as Error).message); process.exitCode = 1;
  if (process.send) process.send({type: 'startup-error', error: (error as Error).message});
});
