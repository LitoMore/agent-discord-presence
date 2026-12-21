import test from 'node:test';
import assert from 'node:assert/strict';
import {execFile} from 'node:child_process';
import {mkdtemp, readFile, rm, writeFile} from 'node:fs/promises';
import {homedir, tmpdir} from 'node:os';
import {join} from 'node:path';
import {hookConfig, hookEvent} from '../dist/adapters/hooks.js';
import {request} from '../dist/client.js';
import {startDaemon} from '../dist/daemon.js';
import {handleDesktopRequest} from '../dist/desktop.js';
import {scenarioSelection, selectEvents} from '../dist/integration-events.js';
import {applySetup, planSetup} from '../dist/setup.js';
import {integrationPath, planUninstall, uninstallIntegration} from '../dist/uninstall.js';
import {ipcPath} from './ipc-path.js';

const agent = 'antigravity';
const group = 'agent-discord-presence';
async function fixture(t) {
  const dir = await mkdtemp(join(tmpdir(), 'adp-agy-'));
  const previous = process.env.ADP_CONFIG;
  process.env.ADP_CONFIG = join(dir, 'config.json');
  t.after(async () => {
    if (previous === undefined) delete process.env.ADP_CONFIG;
    else process.env.ADP_CONFIG = previous;
    await rm(dir, {recursive: true, force: true});
  });
  return dir;
}

test('Antigravity native events forward only lifecycle metadata', () => {
  const payload = {conversationId: 'top', rootConversationId: 'top', modelName: 'gemini-test',
    lastUserInput: 'private', workspacePaths: ['private'], cwd: 'private', transcriptPath: 'private',
    toolCall: {name: 'run_command', args: {command: 'private'}}, result: 'private', error: 'private',
    last_assistant_message: 'private'};
  for (const [hookEventName, state, extra] of [
    ['SessionStart', 'idle'], ['PreInvocation', 'working'], ['PreToolUse', 'working'], ['PostToolUse', 'working'],
    ['Stop', 'working', {fullyIdle: false}], ['Stop', 'idle', {fullyIdle: true, terminationReason: 'NO_TOOL_CALL'}],
    ['Stop', 'idle', {terminationReason: 'USER_CANCELED'}], ['Stop', 'error', {terminationReason: 'ERROR'}],
  ]) {
    assert.deepEqual(hookEvent(agent, {...payload, hookEventName, ...extra}, 123),
      {version: 1, agent, sessionId: 'top', updatedAt: 123, state, model: 'gemini-test'});
  }
  for (const extra of [{conversationId: 'child'}, {conversationId: ''}, {hookEventName: 'unknown'}]) {
    assert.equal(hookEvent(agent, {...payload, hookEventName: 'Stop', ...extra}), undefined);
  }
  assert.equal(hookEvent(agent, {session_id: 'wrong', hook_event_name: 'Stop'}), undefined);
});

test('Antigravity CLI hooks update independent local sessions and expire without a host PID', async t => {
  const dir = await fixture(t), path = ipcPath(dir);
  const daemon = await startDaemon({path, dryRun: true, log() {}});
  try {
    async function hook(conversationId, hookEventName, extra = {}) {
      await new Promise((resolve, reject) => {
        const child = execFile(process.execPath, ['dist/cli.js', 'hook', agent], {env: {...process.env, AGENT_PRESENCE_SOCKET: path}},
          (err, stdout, stderr) => err || stdout || stderr ? reject(err ?? new Error(stdout + stderr)) : resolve());
        child.stdin.end(JSON.stringify({conversationId, hookEventName, ...extra}));
      });
    }
    await hook('one', 'PreInvocation', {modelName: 'gemini-test'});
    await hook('two', 'SessionStart');
    await hook('one', 'Stop', {fullyIdle: false});
    const status = await request({type: 'status'}, path);
    assert.equal(status.sessions.length, 2);
    assert.equal(status.selected, 'antigravity:one');
    assert.equal(status.sessions.find(s => s.key === status.selected).model, 'gemini-test');
    assert.equal(status.activity.name, 'Coding with Antigravity');
    assert.equal(status.activity.assets.large_text, 'Antigravity');
    await hook('one', 'Stop', {fullyIdle: true});
    assert.equal(daemon.store.select().state, 'idle');
    daemon.store.sweep(Date.now() + 31 * 60_000);
    assert.equal(daemon.store.sessions.size, 0);
  } finally { await daemon.close(); }
});

test('Antigravity uses native named definitions with flat lifecycle hooks and grouped tool hooks', async () => {
  assert.equal(integrationPath(agent), join(homedir(), '.gemini/config/hooks.json'));
  const config = hookConfig(agent);
  const command = {type: 'command', command: 'agent-discord-presence hook antigravity', timeout: 2};
  for (const id of ['SessionStart', 'PreInvocation', 'Stop']) assert.deepEqual(config[group][id], [command]);
  for (const id of ['PreToolUse', 'PostToolUse']) assert.deepEqual(config[group][id], [{matcher: '*', hooks: [command]}]);
  assert.deepEqual(scenarioSelection(agent, ['work-status', 'tools']), {events: selectEvents(agent), summaryTriggers: []});
  assert.throws(() => scenarioSelection(agent, ['reply-summary']), /Unsupported/);
  assert.deepEqual(JSON.parse(await readFile('plugins/antigravity/hooks.json', 'utf8')), config);
});

test('Antigravity setup keeps unrelated hooks and refreshes only owned commands', {skip: process.platform === 'win32'}, async t => {
  const path = join(await fixture(t), 'hooks.json');
  const keep = {command: 'echo keep'};
  const original = {lint: {enabled: false, Stop: [keep]}, [group]: {Stop: [keep], PreToolUse: [{matcher: '*', hooks: [keep]}]}};
  const initial = structuredClone(original);
  initial[group].Stop.push({command: 'adp hook antigravity', timeout: 5});
  initial[group].PreToolUse[0].hooks.push({command: 'adp hook antigravity'});
  const source = JSON.stringify(initial);
  await writeFile(path, source);
  const options = {path, profile: 'recommended'};
  const preview = await handleDesktopRequest({action: 'integration', agent, ...options});
  assert.equal(preview.ok, true);
  assert.equal(preview.setupPlan.kind, 'hooks');
  assert.deepEqual(preview.setupPlan.summaryTriggers, []);
  assert.ok(!preview.integration.summaryCommand);
  assert.ok(JSON.parse(preview.integration.content)[group]);
  assert.equal(await readFile(path, 'utf8'), source);
  const result = await applySetup(agent, options, preview.setupPlan.revision);
  assert.equal(await readFile(result.backup, 'utf8'), source);
  const installed = JSON.parse(await readFile(path, 'utf8'));
  assert.deepEqual(installed.lint, initial.lint);
  assert.match(installed[group].Stop[1].command, /^ADP_CONFIG=.* hook antigravity$/);
  assert.equal(installed[group].Stop[1].timeout, 5);
  assert.equal((await planSetup(agent, options)).status, 'unchanged');
  const tools = ['PreToolUse', 'PostToolUse'];
  const partial = await planUninstall(agent, path, tools);
  assert.equal(partial.count, 2);
  await uninstallIntegration(agent, path, partial.revision, tools);
  assert.deepEqual((await planSetup(agent, {path})).selectedEvents, selectEvents(agent, {profile: 'lightweight'}));
  await uninstallIntegration(agent, path);
  assert.deepEqual(JSON.parse(await readFile(path, 'utf8')), original);
  await writeFile(path, JSON.stringify(hookConfig(agent)));
  await uninstallIntegration(agent, path);
  assert.deepEqual(JSON.parse(await readFile(path, 'utf8')), {});
});

test('Antigravity setup leaves ambiguous or disabled registrations untouched', {skip: process.platform === 'win32'}, async t => {
  const path = join(await fixture(t), 'hooks.json');
  for (const config of [{[group]: {enabled: false}}, {[group]: {Stop: 'custom'}}, {hooks: {Stop: []}},
    {[group]: {Stop: [{command: 'adp hook antigravity | tee log'}]}}, {other: hookConfig(agent)[group]}]) {
    await writeFile(path, JSON.stringify(config));
    const plan = await planSetup(agent, {path});
    assert.equal(plan.status, 'manual');
    assert.equal((await applySetup(agent, {path}, plan.revision)).changed, false);
    assert.deepEqual(JSON.parse(await readFile(path, 'utf8')), config);
  }
});
