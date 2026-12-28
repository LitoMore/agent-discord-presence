import test from 'node:test';
import assert from 'node:assert/strict';
import {mkdtemp,mkdir,writeFile,readFile,rm} from 'node:fs/promises';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {parseRegistryNpmSource,refreshGlobalNpmPlugins} from '../dist/npm-plugins.js';
import {getPlugin,listPlugins,changePlugin,installPlugin,pluginStatePath} from '../dist/agent-plugins.js';
import {handleDesktopRequest} from '../dist/desktop.js';

test('bare, npm: and legacy npm-registry: specs resolve to the same registry package and version', () => {
  for (const prefix of ['', 'npm:', 'npm-registry:']) {
    assert.deepEqual(parseRegistryNpmSource(prefix + 'foo'), {name: 'foo', version: undefined});
    assert.deepEqual(parseRegistryNpmSource(prefix + '@example/foo@0.2.0'), {name: '@example/foo', version: '0.2.0'});
  }
  for (const path of ['./foo', 'folder@v1/plugin', 'folder@v1\\plugin']) {
    assert.equal(parseRegistryNpmSource(path), undefined);
  }
  for (const prefix of ['npm:', 'npm-registry:']) {
    for (const invalid of ['', '../pkg', '@scope/../pkg', '--global', 'pkg;echo', 'pkg@file:../other', 'pkg@^1.0.0', 'pkg@latest', 'pkg@', 'https://example.com/pkg']) {
      assert.throws(() => parseRegistryNpmSource(prefix + invalid));
    }
  }
});

test('global npm discovery handles upgrades, user choices and uninstall/reinstall without executing package code',async t=>{
  const dir=await mkdtemp(join(tmpdir(),'adp-npm-'));
  const keys=['ADP_CONFIG','ADP_NPM_ROOT','ADP_NPM_AUTOLOAD','AGENT_PRESENCE_SOCKET','npm_execpath'];
  const previous=Object.fromEntries(keys.map(key=>[key,process.env[key]]));
  process.env.ADP_CONFIG=join(dir,'config.json');process.env.ADP_NPM_ROOT=join(dir,'global');process.env.ADP_NPM_AUTOLOAD='1';
  process.env.AGENT_PRESENCE_SOCKET=join(dir,'unused.sock');
  t.after(async()=>{for(const[key,value]of Object.entries(previous)){if(value===undefined)delete process.env[key];else process.env[key]=value;}await rm(dir,{recursive:true,force:true});});
  const latest = join(dir, 'latest.json');
  const npmCli = join(dir, 'npm-cli.js');
  process.env.npm_execpath = npmCli;
  await writeFile(npmCli, `
    const {readFileSync} = require('node:fs');
    if (process.argv.slice(2, 5).join(' ') !== 'view @example/orbit@latest version') process.exit(1);
    process.stdout.write(readFileSync(${JSON.stringify(latest)}));
  `);
  await writeFile(latest, JSON.stringify('1.10.0'));
  const source=join(process.env.ADP_NPM_ROOT,'@example','orbit');
  async function packageVersion(version){
    await mkdir(source,{recursive:true});
    await writeFile(join(source,'package.json'),JSON.stringify({name:'@example/orbit',version}));
    await writeFile(join(source,'adp-plugin.json'),JSON.stringify({apiVersion:1,id:'orbit',name:'Orbit Agent',version,extension:'adapter.mjs'}));
    await writeFile(join(source,'adapter.mjs'),'throw new Error("Discovery must not execute this module")');
  }
  const initial = await handleDesktopRequest({action: 'snapshot'});
  assert.equal(initial.ok, true);
  assert.deepEqual(initial.snapshot.plugins, []);
  await packageVersion('1.0.0');
  const ordinary=join(process.env.ADP_NPM_ROOT,'ordinary');await mkdir(ordinary);await writeFile(join(ordinary,'package.json'),'{"name":"ordinary","version":"1.0.0"}');
  const cached = await handleDesktopRequest({action: 'snapshot'});
  assert.equal(cached.ok, true);
  assert.deepEqual(cached.snapshot.plugins, []);
  const refreshed = await handleDesktopRequest({action: 'plugin-refresh'});
  assert.equal(refreshed.ok, true);
  assert.deepEqual(refreshed.snapshot.plugins.map(plugin => plugin.id), ['orbit']);
  assert.deepEqual(refreshed.snapshot.pluginUpdates.orbit, {status: 'available', version: '1.10.0'});
  assert.deepEqual(listPlugins().map(plugin=>plugin.id),['orbit']);
  let plugin=getPlugin('orbit');assert.equal(plugin.enabled,true);assert.notEqual(plugin.root,source);
  assert.equal(plugin.source.package,'@example/orbit');
  assert.ok(JSON.parse(await readFile(join(plugin.root,'.adp-runtime.json'),'utf8')).sdk);
  await changePlugin('orbit','disable');await refreshGlobalNpmPlugins(true);assert.equal(getPlugin('orbit').enabled,false);
  await packageVersion('1.1.0-rc.9');await refreshGlobalNpmPlugins(true);
  assert.equal((await handleDesktopRequest({action: 'snapshot'})).snapshot.pluginUpdates.orbit, undefined);
  await writeFile(latest, JSON.stringify(['1.1.0', '1.2.0']));
  assert.deepEqual((await handleDesktopRequest({action: 'plugin-refresh'})).snapshot.pluginUpdates.orbit, {status: 'failed'});
  await writeFile(latest, JSON.stringify(['1.1.0-rc.10']));
  const prerelease = await handleDesktopRequest({action: 'plugin-refresh'});
  assert.deepEqual(prerelease.snapshot.pluginUpdates.orbit, {status: 'available', version: '1.1.0-rc.10'});
  await packageVersion('1.1.0');await refreshGlobalNpmPlugins(true);
  assert.equal(getPlugin('orbit').manifest.version,'1.1.0');assert.equal(getPlugin('orbit').enabled,false);
  await assert.rejects(changePlugin('orbit', 'remove'), /uninstall it with npm/);
  assert.equal(getPlugin('orbit').enabled, false);

  const catalogPath = pluginStatePath();
  const legacy = JSON.parse(await readFile(catalogPath, 'utf8'));
  legacy.plugins.orbit.installed = false;
  legacy.plugins.orbit.npmSuppressed = true;
  await writeFile(catalogPath, JSON.stringify(legacy));
  assert.equal(getPlugin('orbit'), undefined);
  const restored = await handleDesktopRequest({action: 'plugin-refresh'});
  assert.equal(restored.ok, true);
  assert.equal(restored.snapshot.agents.find(agent => agent.id === 'orbit').enabled, false);
  assert.deepEqual(restored.snapshot.pluginUpdates.orbit, {status: 'current'});
  assert.equal(JSON.parse(await readFile(catalogPath, 'utf8')).plugins.orbit.npmSuppressed, undefined);

  await rm(source,{recursive:true});await refreshGlobalNpmPlugins(true);assert.equal(getPlugin('orbit'),undefined);
  await packageVersion('1.1.0');await refreshGlobalNpmPlugins(true);assert.equal(getPlugin('orbit').enabled,false);
  await changePlugin('orbit', 'enable');
  assert.equal(getPlugin('orbit').enabled, true);

  // An explicit local package takes precedence over future automatic npm scans.
  await rm(source,{recursive:true});await refreshGlobalNpmPlugins(true);
  await packageVersion('1.1.0');await installPlugin(source);
  const manual=getPlugin('orbit').root;
  await packageVersion('1.2.0');await refreshGlobalNpmPlugins(true);assert.equal(getPlugin('orbit').root,manual);

  await changePlugin('orbit', 'remove');
  const github = {type: 'github', spec: 'github:example/orbit', commit: 'a'.repeat(40)};
  await installPlugin(source, {source: github});
  await changePlugin('orbit', 'disable');
  await refreshGlobalNpmPlugins(true);
  assert.deepEqual(getPlugin('orbit').source, github);

  await changePlugin('orbit', 'remove');
  await writeFile(latest, JSON.stringify('1.3.0'));
  const switched = await handleDesktopRequest({action: 'plugin-refresh'});
  assert.equal(switched.ok, true);
  const orbit = switched.snapshot.agents.find(agent => agent.id === 'orbit');
  assert.equal(orbit.source.type, 'npm-global');
  assert.equal(orbit.enabled, true);
  assert.deepEqual(switched.snapshot.pluginUpdates.orbit, {status: 'available', version: '1.3.0'});
});
