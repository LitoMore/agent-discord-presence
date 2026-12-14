import test from 'node:test';
import assert from 'node:assert/strict';
import {mkdtemp, readFile, rm} from 'node:fs/promises';
import {join} from 'node:path';
import {tmpdir} from 'node:os';
import {ipcPath} from './ipc-path.js';
import {request} from '../dist/client.js';
import {startDaemon} from '../dist/daemon.js';
import presence from '../dist/adapters/pi.js';

test('Pi package advertises its compiled extension and skips summary workers', async t => {
  const pkg = JSON.parse(await readFile('package.json', 'utf8'));
  assert.ok(pkg.keywords.includes('pi-package'));
  assert.deepEqual(pkg.pi.extensions, ['./dist/adapters/pi.js']);
  assert.ok(pkg.files.includes('dist'));
  const prior = process.env.ADP_SUMMARY_WORKER;
  t.after(() => {
    if (prior === undefined) delete process.env.ADP_SUMMARY_WORKER; else process.env.ADP_SUMMARY_WORKER = prior;
  });
  process.env.ADP_SUMMARY_WORKER = '1';
  presence({on: assert.fail, registerCommand: assert.fail});
});

async function fixture(t) {
  const dir = await mkdtemp(join(tmpdir(), 'adp-pi-'));
  const env = {AGENT_PRESENCE_SOCKET: ipcPath(dir), DISCORD_IPC_PATH: ipcPath(dir, 'absent.sock'),
    ADP_CONFIG: join(dir, 'config.json'), ADP_NODE: process.execPath, TMPDIR: dir, TEMP: dir, TMP: dir};
  const previous = {...process.env};
  Object.assign(process.env, env);
  t.after(async () => {
    await event('session_shutdown');
    await request({type: 'stop'}, env.AGENT_PRESENCE_SOCKET).catch(() => {});
    for (const key of Object.keys(env)) {
      if (previous[key] === undefined) delete process.env[key]; else process.env[key] = previous[key];
    }
    await rm(dir, {recursive: true, force: true});
  });
  const handlers = new Map(), commands = new Map(), notifications = [];
  presence({on: (name, fn) => handlers.set(name, fn), registerCommand: (name, command) => commands.set(name, command)});
  const ctx = {sessionManager: {getSessionId: () => 'current'}, isIdle: () => true,
    ui: {notify: text => notifications.push(text)}};
  const event = (name, data = {}) => handlers.get(name)(data, ctx);
  const command = async args => {
    await commands.get('adp').handler(args, ctx);
    return notifications.pop();
  };
  return {event, command, path: env.AGENT_PRESENCE_SOCKET};
}

test('Pi starts the packaged service on session start and respects a stop until explicit resume', async t => {
  const {event, command, path} = await fixture(t);
  assert.match(await command('status'), /stopped/);
  await event('session_start');
  assert.match(await command(''), /idle \(selected\).*\n.*\/adp clear/);
  const status = await request({type: 'status'}, path);
  assert.notEqual(status.pid, process.pid);
  assert.equal(status.selected, 'pi:current');
  await request({type: 'stop'}, path);
  await event('agent_start');
  assert.match(await command('status'), /stopped/);
  assert.match(await command('resume'), /idle \(selected\)/);
  await request({type: 'stop'}, path);
  await command('clear');
  await assert.rejects(request({type: 'status'}, path), {code: /^(ENOENT|ECONNREFUSED)$/});
});

test('Pi commands reuse the service, respect pins and pause only this session until resumed', async t => {
  const {event, command, path} = await fixture(t);
  const daemon = await startDaemon({path, dryRun: true, log() {}});
  daemon.store.update({version: 1, agent: 'pi', sessionId: 'private', state: 'working', updatedAt: Date.now()});
  daemon.store.pin('pi:private');
  await event('session_start');
  const status = await command('status');
  assert.match(status, /dry-run.*idle/);
  assert.doesNotMatch(status, /private|selected/);
  assert.match(await command('unknown'), /Use \/adp/);
  await event('agent_start');
  await event('message_end', {message: {role: 'assistant', content: 'Partial reply'}});
  assert.match(await command('clear'), /paused/);
  await event('agent_settled', {aborted: false});
  await event('agent_start');
  await event('agent_settled', {aborted: false});
  assert.match(await command('status'), /inactive/);
  assert.deepEqual([...daemon.store.sessions.keys()], ['pi:private']);
  assert.match(await command('resume'), /idle/);
  assert.ok(daemon.store.sessions.has('pi:current'));
  await event('session_shutdown');
  assert.deepEqual([...daemon.store.sessions.keys()], ['pi:private']);
  assert.equal(daemon.store.pinned, 'pi:private');
});
