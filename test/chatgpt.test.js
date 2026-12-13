import test from 'node:test';
import assert from 'node:assert/strict';
import {exec, execFile} from 'node:child_process';
import {promisify} from 'node:util';
import {mkdtemp, readFile, rm} from 'node:fs/promises';
import {stageChatGPT} from '../scripts/stage-chatgpt.mjs';
import {join} from 'node:path';
import {tmpdir} from 'node:os';
import {ipcPath} from './ipc-path.js';
import {startDaemon} from '../dist/daemon.js';
import {request} from '../dist/client.js';
import {SessionStore, chatgptKey} from '../dist/store.js';
import {handleDesktopRequest} from '../dist/desktop.js';
import {hookConfig, hookEvents} from '../dist/adapters/hooks.js';

const runFile = promisify(execFile);
const runCommand = promisify(exec);
async function fixture(t) {
  const dir = await mkdtemp(join(tmpdir(), 'adp-chat-'));
  const path = ipcPath(dir);
  const env = {...process.env, ADP_CONFIG: join(dir, 'config.json'), AGENT_PRESENCE_SOCKET: path,
    DISCORD_IPC_PATH: ipcPath(dir, 'absent.sock'), TMPDIR: dir, TEMP: dir, TMP: dir};
  const prior = process.env.ADP_CONFIG;
  process.env.ADP_CONFIG = env.ADP_CONFIG;
  t.after(async () => {
    if (prior === undefined) delete process.env.ADP_CONFIG; else process.env.ADP_CONFIG = prior;
    await rm(dir, {recursive: true, force: true});
  });
  async function run(...args) {
    const {stdout} = await runFile(process.execPath, ['dist/cli.js', 'chatgpt', ...args], {env});
    return JSON.parse(stdout);
  }
  return {path, run, dir, env};
}

test('source plugin exposes the skill and Codex hooks without a separate ChatGPT setup plan', async () => {
  const catalog = JSON.parse(await readFile('.agents/plugins/marketplace.json', 'utf8'));
  const entry = catalog.plugins.find(p => p.name === 'agent-discord-presence');
  const manifest = JSON.parse(await readFile(join(entry.source.path, 'plugin.json'), 'utf8'));
  assert.equal(entry.name, manifest.name);
  assert.equal(manifest.extensions['com.openai'].requires_local_executor, true);
  const hooks = manifest.extensions['com.openai'].hooks;
  assert.equal(hooks, './hooks/hooks.json');
  assert.deepEqual(JSON.parse(await readFile(join(entry.source.path, hooks), 'utf8')), hookConfig('codex', 'adp'));
  const listing = manifest.extensions['com.openai'].interface;
  assert.ok(listing.displayName.length <= 30 && listing.shortDescription.length <= 30);
  assert.ok(listing.defaultPrompt.length <= 3 && listing.defaultPrompt.every(p => p.length <= 128));
  for (const url of [listing.websiteURL, listing.supportURL, listing.privacyPolicyURL]) {
    assert.equal(new URL(url).protocol, 'https:');
  }
  for (const file of [listing.logo, listing.composerIcon, 'skills/discord-presence/SKILL.md']) {
    assert.ok((await readFile(join(entry.source.path, file))).length);
  }
  const result = await handleDesktopRequest({action: 'integration', agent: 'chatgpt'});
  assert.equal(result.integration.agent, 'chatgpt');
  assert.equal(result.setupPlan, undefined);
});

test('manual activity expires, keeps elapsed time on edit and can be reopened immediately', () => {
  const store = new SessionStore(1000);
  const summary = {topic: 'Planning', subtitle: ''};
  store.updateChatGPT('set', summary, 1000);
  store.updateChatGPT('set', {...summary, topic: 'Writing'}, 1200);
  assert.equal(store.select().startedAt, 1000);
  assert.equal(store.select().summary.topic, 'Writing');
  store.pin(chatgptKey);
  store.updateChatGPT('clear', undefined, 1500);
  assert.equal(store.pinned, null);
  store.updateChatGPT('set', summary, 1500);
  assert.equal(store.select().summary.topic, 'Planning');
  store.updateChatGPT('status', undefined, 2200);
  store.sweep(2501);
  assert.equal(store.select(), undefined);
});

test('CLI publishes atomically, respects pins, and keeps unrelated data out of ChatGPT', async t => {
  const {path, run} = await fixture(t);
  const cards = [];
  const transport = {status: 'connected', user: {username: 'private-user'}, acknowledged: true,
    start() {}, stop() {}, setActivity(a) { cards.push(a); }};
  const daemon = await startDaemon({path, transport, generate: async () => assert.fail('Unexpected model call')});
  t.after(() => daemon.close());
  const set = await run('set', '--', '--旅行计划', 'Day one');
  assert.equal(set.selected, true);
  assert.equal(set.acknowledged, true);
  assert.equal(cards.at(-1).name, '--旅行计划');
  assert.equal(cards.at(-1).state, 'Day one');
  assert.ok(cards.every(c => !c || c.name === '--旅行计划'));
  await assert.rejects(request({type: 'chatgpt', action: 'set', summary: {topic: 'OK', subtitle: '', prompt: 'secret'}}, path), /Unknown summary field/);
  await assert.rejects(request({type: 'chatgpt', action: 'wipe'}, path), /Unknown ChatGPT action/);
  assert.deepEqual((await run('status')).summary, set.summary);
  await request({type: 'event', event: {version: 1, agent: 'codex', sessionId: 'private-id', state: 'working', updatedAt: Date.now()}}, path);
  await request({type: 'pin', key: 'codex:private-id'}, path);
  const pinned = await run('set', 'Writing');
  assert.equal(pinned.active, true);
  assert.equal(pinned.selected, false);
  assert.equal(pinned.pinnedElsewhere, true);
  assert.equal(pinned.acknowledged, false);
  assert.doesNotMatch(JSON.stringify(pinned), /private-|generation|sessions/);
  assert.equal((await run('clear')).active, false);
  assert.equal(daemon.store.pinned, 'codex:private-id');
  assert.equal(daemon.store.sessions.size, 1);
  assert.equal(cards.at(-1).name, 'Coding with Codex');
});

test('only a valid publish starts a missing service, clear leaves the shared daemon running', async t => {
  const {path, run} = await fixture(t);
  t.after(async () => { await request({type: 'stop'}, path, 10000).catch(() => {}); });
  await assert.rejects(run('set', 'x'), /2–120/);
  await assert.rejects(run('set', 'Title', '--dry-run'), /dry-run/);
  await assert.rejects(run('clear', 'all'), /Use chatgpt/);
  assert.equal((await run('clear')).discord, 'service-stopped');
  assert.equal((await run('status')).discord, 'service-stopped');
  const result = await run('set', 'Planning');
  assert.equal(result.active, true);
  assert.equal(result.acknowledged, false);
  assert.equal((await run('status')).summary.topic, 'Planning');
  await run('clear');
  assert.equal((await request({type: 'status'}, path)).selected, null);
});

test('standalone skill starts its bundled service and exposes no unrelated management commands', async t => {
  const {path, dir, env, run} = await fixture(t);
  const plugin = join(dir, 'unpacked plugin');
  await stageChatGPT(plugin);
  const cwd = join(plugin, 'skills/discord-presence');
  const bundled = (...args) => runFile(process.execPath, ['scripts/dist/cli.js', ...args], {cwd, env});
  t.after(async () => {await request({type: 'stop'}, path, 10000).catch(() => {});});
  await assert.rejects(bundled('plugin', 'install', 'unrelated'), /Use chatgpt/);
  await assert.rejects(bundled('hook', 'claude-code'), /Use chatgpt/);
  await assert.rejects(bundled('hook', 'codex', 'extra'), /Use chatgpt/);
  await assert.rejects(bundled('setup', 'codex'), /Use chatgpt/);
  await assert.rejects(bundled('stop'), /Use chatgpt/);
  assert.equal(JSON.parse((await bundled('chatgpt', 'status')).stdout).discord, 'service-stopped');
  const {stdout} = await bundled('chatgpt', 'set', '--', 'A bundled test', 'One session');
  assert.equal(JSON.parse(stdout).selected, true);
  assert.equal((await run('status')).summary.topic, 'A bundled test');
  await bundled('chatgpt', 'clear');
  assert.equal((await run('status')).active, false);
});

test('bundled hooks report all eight Codex events from an unrelated cwd without a global CLI', async t => {
  const {path, dir, env} = await fixture(t);
  const plugin = join(dir, 'installed plugin');
  await stageChatGPT(plugin);
  const manifest = JSON.parse(await readFile(join(plugin, 'plugin.json'), 'utf8'));
  const {hooks} = JSON.parse(await readFile(join(plugin, manifest.extensions['com.openai'].hooks), 'utf8'));
  assert.deepEqual(Object.keys(hooks), hookEvents.codex);
  const daemon = await startDaemon({path, dryRun: true, log() {}});
  t.after(() => daemon.close());
  const states = {SessionStart: 'idle', UserPromptSubmit: 'working', PreToolUse: 'working',
    PermissionRequest: 'waiting', PostToolUse: 'working', Stop: 'idle', Interrupt: 'idle', SessionEnd: undefined};
  for (const [event, state] of Object.entries(states)) {
    const [{hooks: [handler]}] = hooks[event];
    assert.equal(handler.command, 'node "${PLUGIN_ROOT}/skills/discord-presence/scripts/dist/cli.js" hook codex');
    const command = handler.command.replace('${PLUGIN_ROOT}', () => plugin);
    const previous = daemon.store.sessions.get('codex:example');
    const result = runCommand(command, {cwd: dir, env: {...env, PLUGIN_ROOT: plugin}});
    result.child.stdin.end(JSON.stringify({session_id: 'example', hook_event_name: event}));
    assert.deepEqual(await result, {stdout: '', stderr: ''});
    const session = daemon.store.sessions.get('codex:example');
    assert.notEqual(session, previous, event);
    assert.equal(session?.state, state, event);
  }
  assert.equal(daemon.store.sessions.size, 0);
});
