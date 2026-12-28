import {execFile} from 'node:child_process';
import {realpathSync} from 'node:fs';
import {access, readFile, readdir, stat, unlink} from 'node:fs/promises';
import {basename, dirname, isAbsolute, join, resolve} from 'node:path';
import {promisify} from 'node:util';
import {installPlugin, readPlugin, pruneMissingNpmPlugins, pluginStatePath, type PluginSource, type RegistryPluginSource} from './agent-plugins.js';
import {archiveLimit, extractPluginArchive} from './plugin-archive.js';

const run = promisify(execFile);
const packageName = /^(?:@[a-z0-9][a-z0-9._-]*\/)?[a-z0-9][a-z0-9._-]*$/;
const semver = /^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-([\da-zA-Z-]+(?:\.[\da-zA-Z-]+)*))?(?:\+[\da-zA-Z-]+(?:\.[\da-zA-Z-]+)*)?$/;
export function npmVersionParts(version: string) {
  const match = version.length <= 256 ? semver.exec(version) : null;
  const prerelease = match?.[4]?.split('.') ?? [];
  if (!match || prerelease.some(part => /^0\d+$/.test(part))) throw new Error('Invalid npm version');
  return {core: match.slice(1, 4).map(part => BigInt(part)), prerelease};
}
function validPackageName(name: string): boolean {
  return name.length <= 214 && packageName.test(name);
}

type RegistryPackage = {name: string; version?: string};

export function parseRegistryNpmSource(spec: string): RegistryPackage | undefined {
  const input = spec.replace(/^npm(?:-registry)?:/, '');
  const separator = input.indexOf('@', 1);
  const name = separator > 0 ? input.slice(0, separator) : input;
  const version = separator > 0 ? input.slice(separator + 1) : undefined;
  if (!validPackageName(name) || (version !== undefined && /[/\\]/.test(version))) {
    if (input === spec) return undefined; // Unprefixed folder paths use the local installer.
    throw new Error('Use PACKAGE[@VERSION] or npm:PACKAGE[@VERSION]');
  }
  if (version !== undefined) npmVersionParts(version);
  return {name, version};
}

function npmCliPaths(): string[] {
  const executables = [process.env.ADP_NODE_HINT, process.execPath].filter((value): value is string => !!value && isAbsolute(value));
  const linkedNpm = executables.flatMap(node => {
    // Homebrew links the npm executable to a shared prefix outside Node's installation.
    try {return [realpathSync(join(dirname(node), 'npm'))];} catch {return [];}
  });
  const candidates = [process.env.npm_execpath,
    ...executables.flatMap(node => [join(dirname(node), 'node_modules/npm/bin/npm-cli.js'), join(dirname(node), '../lib/node_modules/npm/bin/npm-cli.js')]),
    ...linkedNpm,
    '/usr/share/nodejs/npm/bin/npm-cli.js',
    ...(process.env.APPDATA ? [join(process.env.APPDATA, 'npm/node_modules/npm/bin/npm-cli.js')] : [])];
  return [...new Set(candidates)].filter((path): path is string => !!path && basename(path) === 'npm-cli.js');
}

export async function globalNpmRoot(): Promise<string | undefined> {
  if (process.env.ADP_NPM_ROOT) return resolve(process.env.ADP_NPM_ROOT);
  for (const candidate of npmCliPaths()) {
    try {
      await access(candidate);
      const {stdout} = await run(process.execPath, [candidate, 'root', '--global'], {windowsHide:true,timeout:2000,maxBuffer:16384});
      const root = stdout.trim();
      if (isAbsolute(root)) return root;
    } catch { /* Try another Node/npm installation without opening a shell. */ }
  }
  const fallback = process.platform === 'win32' && process.env.APPDATA
    ? join(process.env.APPDATA, 'npm/node_modules') : resolve(dirname(process.execPath), '../lib/node_modules');
  try {await access(fallback); return fallback;} catch {return;}
}

async function npmCommand(args: string[], signal: AbortSignal) {
  for (const path of npmCliPaths()) {
    try {await access(path);} catch {continue;}
    return run(process.execPath, [path, ...args], {windowsHide: true, signal, maxBuffer: 16384});
  }
  throw new Error('npm CLI was not found');
}

export async function npmLatestVersion(name: string, signal: AbortSignal): Promise<string> {
  if (!validPackageName(name)) throw new Error('Invalid npm plugin package name');
  const {stdout} = await npmCommand(['view', `${name}@latest`, 'version', '--json', '--prefer-online',
    '--fetch-retries=0', '--fetch-timeout=3500'], signal);
  // npm 12 wraps even a single @latest result in an array.
  const result: unknown = JSON.parse(stdout);
  const version: unknown = Array.isArray(result) && result.length === 1 ? result[0] : result;
  if (typeof version !== 'string' || version.length > 256) throw new Error('npm did not return a version');
  return version;
}

async function packageAt(path: string, expectedName?: string): Promise<{name: string; version: string}> {
  if ((await stat(join(path, 'package.json'))).size > 131072) throw new Error('npm package metadata is too large');
  const raw = await readFile(join(path, 'package.json'));
  if (raw.length > 131072) throw new Error('npm package metadata is too large');
  const pkg = JSON.parse(raw.toString('utf8'));
  if (typeof pkg.name !== 'string' || !packageName.test(pkg.name) || (expectedName && pkg.name !== expectedName)) throw new Error('Invalid npm plugin package name');
  const manifest = readPlugin(path);
  if (manifest.version !== pkg.version) throw new Error('npm package and ADP manifest versions must match');
  return {name: pkg.name, version: manifest.version};
}

async function sourceAt(path: string): Promise<Extract<PluginSource, {type:'npm-global'}>> {
  const {name, version} = await packageAt(path);
  return {type:'npm-global',spec:`npm:${name}`,package:name,version,path};
}

export async function fetchRegistryPlugin({name, version: requested}: RegistryPackage, root: string, signal: AbortSignal,
  phase: (phase: 'downloading' | 'validating') => void, updateVersion?: string): Promise<RegistryPluginSource> {
  const target = updateVersion ?? requested;
  if (updateVersion !== undefined) npmVersionParts(updateVersion);
  phase('downloading');
  try {
    // Fetch just the published archive. npm handles registry settings, auth and integrity.
    await npmCommand(['pack', `${name}@${target ?? 'latest'}`, '--ignore-scripts', '--no-global', '--workspaces=false',
      '--pack-destination', root, '--prefer-online', '--fetch-retries=0'], signal);
  } catch (error) {
    signal.throwIfAborted();
    if ((error as Error).message === 'npm CLI was not found') throw error;
    if (/\b(?:E404|ETARGET)\b/.test(String((error as {stderr?: string}).stderr))) throw new Error('npm package or version not found.');
    throw new Error('Could not download the npm package. Check your registry settings and try again.');
  }
  phase('validating');
  const entries = await readdir(root, {withFileTypes: true});
  const entry = entries[0];
  if (entries.length !== 1 || !entry.isFile() || !entry.name.endsWith('.tgz')) throw new Error('npm did not return a package archive.');
  const path = join(root, entry.name);
  if ((await stat(path)).size > archiveLimit) throw new Error('npm package archive exceeds 10 MB.');
  const archive = await readFile(path, {signal});
  await unlink(path);
  await extractPluginArchive(archive, root, signal, 'package');
  const {version} = await packageAt(root, name);
  if (target !== undefined && version !== target) throw new Error('npm returned a different package version.');
  return {type: 'npm-registry', spec: `npm-registry:${name}`, package: name, version};
}

const refreshes = new Map<string, {at:number; pending?:Promise<void>}>();
export async function refreshGlobalNpmPlugins(force = false): Promise<void> {
  if (process.env.ADP_NPM_AUTOLOAD === '0') return;
  const key = [pluginStatePath(),process.env.ADP_NPM_ROOT,process.env.npm_config_prefix,process.env.NPM_CONFIG_PREFIX].join('\n');
  const cached = refreshes.get(key);
  if (cached?.pending) return cached.pending;
  if (!force && cached && Date.now() - cached.at < 10_000) return;
  const entry: {at:number; pending?:Promise<void>} = {at:Date.now()};
  refreshes.set(key, entry);
  entry.pending = (async () => {
    const root = await globalNpmRoot(); if (!root) return;
    const paths: string[] = [];
    for (const dir of await readdir(root, {withFileTypes:true}).catch(() => [])) {
      if (!dir.isDirectory() && !dir.isSymbolicLink()) continue;
      if (dir.name.startsWith('@')) {
        for (const child of await readdir(join(root,dir.name), {withFileTypes:true}).catch(() => [])) {
          if (child.isDirectory() || child.isSymbolicLink()) paths.push(join(root,dir.name,child.name));
        }
      } else paths.push(join(root,dir.name));
      if (paths.length > 1024) break;
    }
    for (const path of paths.slice(0,1024)) {
      try {
        await access(join(path,'adp-plugin.json'));
        const source = await sourceAt(path);
        await installPlugin(path, {source,automatic:true});
      } catch { /* Ordinary npm packages and invalid plugins do not affect core Agents. */ }
    }
    await pruneMissingNpmPlugins();
  })().catch(() => {}).finally(() => {entry.at=Date.now(); entry.pending=undefined;});
  return entry.pending;
}
