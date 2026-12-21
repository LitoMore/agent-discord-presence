import {readFileSync, existsSync, realpathSync, lstatSync, readdirSync} from 'node:fs';
import {mkdir, writeFile, rename, cp, rm} from 'node:fs/promises';
import {dirname, join, resolve, relative, isAbsolute} from 'node:path';
import {homedir} from 'node:os';
import {randomUUID} from 'node:crypto';
import {socketPath} from './client.js';
import type {IntegrationEvent} from './integration-events.js';

export interface AgentDescriptor {
  id: string; name: string; enabled: boolean; plugin: boolean; installed: boolean;
  version?: string; description?: string; icon?: string; error?: string; managedIntegration?: boolean;
  locales?: Record<string, Record<string, string>>;
  source?: PluginSource;
}
export type GithubPluginSource = {type: 'github'; spec: string; commit: string};
export type RegistryPluginSource = {type: 'npm-registry'; spec: string; package: string; version: string};
export type PluginSource = GithubPluginSource | RegistryPluginSource
  | {type: 'npm-global'; spec: string; package: string; version: string; path: string};
export interface ManagedPluginInstallation {id: string; root: string; source: GithubPluginSource | RegistryPluginSource}
interface Manifest {apiVersion: 1; id: string; name: string; version: string; description?: string;
  icon?: string; presenceImage?: string; extension?: string; summaryWorker?: string;
  integration?: {kind: 'policy'; events: IntegrationEvent[]; removalInstructions: string};
  locales?: Record<string, Record<string, string>>;
  setup?: {kind: 'manual'; instructions: string; command?: string[]}}
interface Installation {path: string; enabled: boolean; installed: boolean; source?: PluginSource; npmSuppressed?: boolean}
interface Catalog {version: 1; plugins: Record<string, Installation>}
export interface AgentPlugin extends AgentDescriptor {root: string; manifest: Manifest}
const manifestCache = new Map<string, {stamp: string; value: Manifest}>();
const builtinNames: Record<string, string> = {codex: 'Codex', 'claude-code': 'Claude Code', opencode: 'OpenCode',
  pi: 'Pi', 'deepseek-harness': 'DeepSeek Harness', antigravity: 'Antigravity', chatgpt: 'ChatGPT'};
export const validAgentID = (id: unknown): id is string => typeof id === 'string' && /^[a-z][a-z0-9-]{0,63}$/.test(id) && !['constructor', 'prototype', '__proto__', 'global'].includes(id);
function pluginConfigPath(): string {
  return resolve(process.env.ADP_CONFIG ?? join(process.env.XDG_CONFIG_HOME ?? join(homedir(), '.config'), 'agent-discord-presence', 'config.json'));
}
export function pluginStatePath(): string {
  return join(dirname(pluginConfigPath()), 'plugins.json');
}
function state(): Catalog {
  const path = pluginStatePath();
  if (!existsSync(path)) return {version: 1, plugins: {}};
  if (lstatSync(path).size > 131072) throw new Error('Plugin catalog is too large');
  const text = readFileSync(path, 'utf8');
  if (Buffer.byteLength(text) > 131072) throw new Error('Plugin catalog is too large');
  const data = JSON.parse(text) as Catalog;
  if (data.version !== 1 || !data.plugins || typeof data.plugins !== 'object' || Array.isArray(data.plugins)) throw new Error('Invalid plugin catalog');
  for (const [id, value] of Object.entries(data.plugins)) {
    // Built-in integrations take precedence over records left by earlier plugin previews.
    if (Object.hasOwn(builtinNames, id)) {delete data.plugins[id]; continue;}
    if (!validAgentID(id) || Object.hasOwn(builtinNames, id) || !value || typeof value.path !== 'string' || !isAbsolute(value.path) || typeof value.enabled !== 'boolean' || typeof value.installed !== 'boolean') throw new Error('Invalid plugin catalog entry');
  }
  return data;
}
async function save(data: Catalog): Promise<void> {
  const path = pluginStatePath(); await mkdir(dirname(path), {recursive: true});
  const temp = `${path}.${randomUUID()}.tmp`;
  try {await writeFile(temp, JSON.stringify(data, null, 2) + '\n'); await rename(temp, path);}
  catch (error) {await rm(temp, {force: true}).catch(() => {}); throw error;}
}
// CLI and Desktop can change the same catalog from different processes.
async function withPluginLock<T>(operation: () => Promise<T>): Promise<T> {
  const lock = pluginStatePath() + '.lock';
  await mkdir(dirname(lock), {recursive: true});
  try {await mkdir(lock);} catch (error) {
    if ((error as NodeJS.ErrnoException).code === 'EEXIST') throw new Error(`Another plugin change is in progress. If no installer is running, remove ${lock} and retry.`);
    throw error;
  }
  try {return await operation();} finally {await rm(lock, {recursive: true, force: true});}
}
function asset(root: string, path: string): string {
  if (!path || isAbsolute(path)) throw new Error('Plugin paths must be relative');
  let resolved: string;
  try {resolved = realpathSync(resolve(root, path));} catch (error) {
    if ((error as NodeJS.ErrnoException).code === 'ENOENT') throw new Error('The plugin package is incomplete. A file declared in adp-plugin.json is missing.');
    throw error;
  }
  const rel = relative(realpathSync(root), resolved);
  if (rel.startsWith('..') || isAbsolute(rel) || !lstatSync(resolved).isFile()) throw new Error('Plugin file must stay inside its package');
  return resolved;
}
export function readPlugin(root: string): Manifest {
  const path = resolve(root, 'adp-plugin.json');
  let info;
  try {info = lstatSync(path);} catch (error) {
    if ((error as NodeJS.ErrnoException).code === 'ENOENT') throw new Error('No ADP plugin found. The source must contain adp-plugin.json at its root. Check the repository address or plugin folder.');
    throw error;
  }
  if (info.size > 16384) throw new Error('Plugin manifest is too large');
  const stamp = `${info.mtimeMs}:${info.ctimeMs}:${info.size}`;
  const cached = manifestCache.get(path);
  if (cached?.stamp === stamp) return cached.value;
  asset(root, 'adp-plugin.json');
  const text = readFileSync(path, 'utf8');
  if (Buffer.byteLength(text) > 16384) throw new Error('Plugin manifest is too large');
  let m: Manifest;
  try {m = JSON.parse(text) as Manifest;} catch {throw new Error('The plugin manifest (adp-plugin.json) is invalid. Check the plugin source.');}
  if (!m || typeof m !== 'object' || Array.isArray(m) || m.apiVersion !== 1 || !validAgentID(m.id) || Object.hasOwn(builtinNames, m.id) || typeof m.name !== 'string' || !m.name.trim() || m.name.length > 80 || typeof m.version !== 'string' || !/^\d+\.\d+\.\d+(?:-[\w.-]+)?$/.test(m.version)) throw new Error('Invalid plugin manifest or unsupported API version');
  if (m.description !== undefined && (typeof m.description !== 'string' || m.description.length > 500)) throw new Error('Invalid plugin description');
  for (const key of ['icon', 'extension', 'summaryWorker'] as const) if (m[key] !== undefined) {if (typeof m[key] !== 'string') throw new Error('Invalid plugin file'); asset(root, m[key]!);}
  if (m.icon && (!/\.(png|svg)$/.test(m.icon) || lstatSync(asset(root, m.icon)).size > 131072)) throw new Error('Use a PNG or SVG icon up to 128 KB');
  if (m.presenceImage !== undefined && (typeof m.presenceImage !== 'string' || !m.presenceImage.startsWith('https://') || m.presenceImage.length > 2048)) throw new Error('Invalid presence image');
  if (m.setup !== undefined && (!m.setup || m.setup.kind !== 'manual' || typeof m.setup.instructions !== 'string' || m.setup.instructions.length > 4000)) throw new Error('Invalid setup instructions');
  if (m.setup?.command !== undefined && (!Array.isArray(m.setup.command) || !m.setup.command.length || m.setup.command.length > 32 ||
      m.setup.command.some(arg => typeof arg !== 'string' || !arg || arg.length > 4096 || /[\r\n\0]/.test(arg) || (/[{}]/.test(arg) && arg !== '{pluginRoot}')))) throw new Error('Invalid setup command');
  if (m.locales !== undefined) {
    if (!m.locales || typeof m.locales !== 'object' || Array.isArray(m.locales) || Object.keys(m.locales).length > 8) throw new Error('Invalid plugin locales');
    for (const [language, messages] of Object.entries(m.locales)) {
      if (!/^[a-z]{2,3}(?:-[A-Za-z0-9]{2,8})*$/.test(language) || !messages || typeof messages !== 'object' || Array.isArray(messages) || Object.keys(messages).length > 128 ||
          Object.entries(messages).some(([key, value]) => !key || key.length > 4000 || typeof value !== 'string' || !value || value.length > 4000)) throw new Error('Invalid plugin locale messages');
    }
  }
  if (m.integration !== undefined) {
    const policy = m.integration;
    if (!policy || policy.kind !== 'policy' || !Array.isArray(policy.events) || !policy.events.length || policy.events.length > 64 ||
        typeof policy.removalInstructions !== 'string' || !policy.removalInstructions.trim() || policy.removalInstructions.length > 4000) throw new Error('Invalid plugin integration policy');
    const ids = new Set<string>();
    for (const event of policy.events) {
      if (!event || typeof event.id !== 'string' || !/^[A-Za-z0-9_.:/-]{1,128}$/.test(event.id) || ids.has(event.id) ||
          !['presence','waiting','tools','errors','summary','cleanup'].includes(event.capability) || typeof event.description !== 'string' || event.description.length > 500 ||
          typeof event.required !== 'boolean' || !Array.isArray(event.requires) || event.requires.length > 64 || event.requires.some(id => typeof id !== 'string') ||
          (event.source !== undefined && (typeof event.source !== 'string' || event.source.length > 128))) throw new Error('Invalid plugin integration event');
      ids.add(event.id);
    }
    if (policy.events.some(event => event.requires.some(id => !ids.has(id)))) throw new Error('Unknown plugin event dependency');
  }
  if (manifestCache.size >= 256) manifestCache.delete(manifestCache.keys().next().value!);
  manifestCache.set(path, {stamp, value: m});
  return m;
}
function entries(): Record<string, Installation> {
  return state().plugins;
}
export function listPlugins(): AgentDescriptor[] {
  return Object.entries(entries()).map(([id, record]) => {
    try {
      const m = readPlugin(record.path);
      if (m.id !== id) throw new Error('Plugin ID does not match catalog');
      let icon: string | undefined;
      if (m.icon) {
        const file = asset(record.path, m.icon);
        if (lstatSync(file).size > 131072) throw new Error('Plugin icon is too large');
        const bytes = readFileSync(file);
        if (bytes.length > 131072) throw new Error('Plugin icon is too large');
        const mime = m.icon.endsWith('.svg') ? 'image/svg+xml' : m.icon.endsWith('.png') ? 'image/png' : '';
        if (!mime) throw new Error('Use a PNG or SVG plugin icon');
        icon = `data:${mime};base64,${bytes.toString('base64')}`;
      }
      return {id, name: m.name, version: m.version, description: m.description, locales: m.locales, icon, enabled: record.enabled && record.installed,
        installed: record.installed, plugin: true, managedIntegration: !!m.integration, source: record.source};
    } catch (error) { return {id, name: id, plugin: true, installed: record.installed, enabled: false, source: record.source, error: (error as Error).message}; }
  });
}
export function listAgents(): AgentDescriptor[] {
  let plugins: AgentDescriptor[] = [];
  try {plugins = listPlugins().filter(p => p.installed);} catch { /* Core agents stay available if the plugin catalog is damaged. */ }
  return [...Object.entries(builtinNames).map(([id, name]) => ({id, name, enabled: true, installed: true, plugin: false})), ...plugins];
}
export function getPlugin(id: string): AgentPlugin | undefined {
  if (!validAgentID(id) || Object.hasOwn(builtinNames, id)) return;
  try {
    const record = entries()[id]; if (!record?.installed) return;
    const manifest = readPlugin(record.path); if (manifest.id !== id) return;
    return {id, name: manifest.name, enabled: record.enabled, installed: true, plugin: true, version: manifest.version, source: record.source, root: record.path, manifest};
  } catch { return; }
}
export function pluginPolicy(id: string): Manifest['integration'] { return getPlugin(id)?.manifest.integration; }
export function agentEnabled(id: string): boolean {
  if (Object.hasOwn(builtinNames, id)) return true;
  try { return getPlugin(id)?.enabled ?? false; } catch { return false; }
}
export function agentKnown(id: string): boolean {
  if (!validAgentID(id)) return false;
  // Preserve existing configuration scopes without implicitly enabling adapters.
  if (Object.hasOwn(builtinNames, id)) return true;
  try {return Object.hasOwn(entries(), id);} catch {return false;}
}
export function agentName(id: string): string {return getPlugin(id)?.name ?? builtinNames[id] ?? id;}
export function pluginFile(plugin: AgentPlugin, field: 'extension' | 'summaryWorker'): string | undefined {
  const file = plugin.manifest[field]; return file ? asset(plugin.root, file) : undefined;
}
function checkPackage(root: string): void {
  let count = 0, bytes = 0;
  function scan(dir: string) {
    for (const item of readdirSync(dir, {withFileTypes: true})) {
      if (item.isSymbolicLink()) throw new Error('Plugin packages cannot contain symbolic links');
      if (++count > 256) throw new Error('Plugin package has too many files');
      const path = join(dir, item.name);
      if (item.isDirectory()) scan(path);
      else if (item.isFile()) {bytes += lstatSync(path).size; if (bytes > 8 * 1024 * 1024) throw new Error('Plugin package exceeds 8 MB');}
      else throw new Error('Unsupported plugin file');
    }
  }
  scan(root);
}
export async function installPlugin(source: string, options: {signal?: AbortSignal; source?: PluginSource; automatic?: boolean;
  replacing?: ManagedPluginInstallation; registering?: () => void} = {}): Promise<string> {
  if (typeof source !== 'string' || !source || source.length > 4096) throw new Error('Select a local plugin folder');
  const root = realpathSync(source); const m = readPlugin(root); checkPackage(root);
  const replacing = options.replacing;
  if (replacing && m.id !== replacing.id) throw new Error('The update has a different Agent ID.');
  options.signal?.throwIfAborted();
  return withPluginLock(async () => {
    if (listAgents().some(a => a.id !== m.id && a.name.trim().toLocaleLowerCase() === m.name.trim().toLocaleLowerCase())) throw new Error('Another Agent already uses this display name');
    const data = state();
    const previous = data.plugins[m.id];
    if (replacing) {
      const expected = replacing.source, current = previous?.source;
      const matches = current?.spec === expected.spec && (expected.type === 'github'
        ? current.type === 'github' && current.commit === expected.commit
        : current.type === 'npm-registry' && current.version === expected.version);
      if (!previous?.installed || previous.path !== replacing.root || !matches) throw new Error('The installed plugin has changed. Refresh the list and try again.');
    }
    const npm = options.source?.type === 'npm-global' ? options.source : undefined;
    const previousNpm = previous?.source?.type === 'npm-global' ? previous.source : undefined;
    const restoringGlobal = options.automatic && previous?.source?.type === 'npm-registry' && npm?.package === previous.source.package;
    if (options.automatic && previous) {
      if (previousNpm) {
        if (!npm || previousNpm.package !== npm.package) return m.id;
        if (previous.installed && !previous.npmSuppressed && previousNpm.version === npm.version && previousNpm.path === npm.path) return m.id;
      } else if (previous.installed) return m.id;
    }
    if (Object.values(data.plugins).filter(p => p.installed).length >= 16 && !data.plugins[m.id]?.installed) throw new Error('At most 16 local Agent plugins can be installed');
    // An explicit registry install may take over the same globally installed npm package.
    const switchingNpm = options.source?.type === 'npm-registry' && options.source.package === previousNpm?.package;
    if (previous?.installed && !options.automatic && !replacing && !switchingNpm) {
      if (previous.source?.type === 'npm-global') throw new Error('Plugin is already installed through npm. Use Agents to enable it.');
      throw new Error('Plugin is already installed; remove it before installing another copy');
    }
    // A unique managed copy survives changes to the selected source directory.
    const dest = join(dirname(pluginStatePath()), 'plugins', `${m.id}-${randomUUID()}`);
    await mkdir(dirname(dest), {recursive: true});
    try {await cp(root, dest, {recursive: true, dereference: false});
      const copied = readPlugin(dest); checkPackage(dest);
      if (copied.id !== m.id || copied.version !== m.version || copied.name !== m.name) throw new Error('Plugin changed during installation; retry');
      await writeFile(join(dest, '.adp-runtime.json'), JSON.stringify({sdk: new URL('./plugin-sdk.js', import.meta.url).href, config: pluginConfigPath(), socket: socketPath()}));
      options.signal?.throwIfAborted(); options.registering?.();
      // Older releases hid removed npm plugins. Restore visibility without enabling them.
      const keepEnabledState = replacing || switchingNpm || restoringGlobal || (options.automatic && previousNpm);
      const enabled = keepEnabledState && previous ? previous.enabled && !previous.npmSuppressed : true;
      data.plugins[m.id] = {path: dest, installed: true, enabled, ...options.source ? {source: options.source} : {}}; await save(data);
      return m.id;
    } catch (error) {await rm(dest, {recursive: true, force: true}); throw error;}
  });
}
export async function changePlugin(id: string, action: 'enable' | 'disable' | 'remove'): Promise<void> {
  if (!['enable', 'disable', 'remove'].includes(action)) throw new Error('Unknown plugin action');
  if (!validAgentID(id) || Object.hasOwn(builtinNames, id)) throw new Error('Unknown plugin');
  await withPluginLock(async () => {
    const data = state(); const entry = data.plugins[id]; if (!entry) throw new Error('Unknown plugin');
    if (!entry.installed) throw new Error('Plugin is not installed');
    if (action === 'remove' && entry.source?.type === 'npm-global') throw new Error('Disable this plugin in ADP or uninstall it with npm.');
    // Keep the preference if a matching global package is rediscovered after removal.
    const enabled = action === 'remove' && entry.source?.type === 'npm-registry' ? entry.enabled : action === 'enable';
    data.plugins[id] = {...entry, installed: action !== 'remove', enabled};
    if (action === 'enable') {const manifest = readPlugin(entry.path); if (manifest.id !== id) throw new Error('Plugin ID mismatch');}
    await save(data);
  });
}
export function pluginSetup(id: string, language = 'en'): {path: string; content: string; instructions: string} | undefined {
  const plugin = getPlugin(id); if (!plugin) return;
  const setup = plugin.manifest.setup;
  const source = setup?.instructions ?? 'Configure your agent to send ADP lifecycle events.';
  const messages = plugin.manifest.locales?.[language];
  const instructions = messages && Object.hasOwn(messages, source) ? messages[source] : source;
  const quote = (value: string) => "'" + (process.platform === 'win32' ? value.replaceAll("'", "''") : value.replaceAll("'", "'\\''")) + "'";
  const args = setup?.command?.map(arg => arg === '{pluginRoot}' ? quote(plugin.root) : /^[A-Za-z0-9_./:-]+$/.test(arg) ? arg : quote(arg));
  const content = args ? (process.platform === 'win32' && args[0].startsWith("'") ? '& ' : '') + args.join(' ') : instructions;
  return {path: '', content, instructions};
}

export async function pruneMissingNpmPlugins(): Promise<void> {
  await withPluginLock(async () => {
    const data = state(); let changed = false;
    for (const record of Object.values(data.plugins)) {
      if (record.source?.type === 'npm-global' && record.installed && !existsSync(join(record.source.path, 'package.json'))) {
        // Preserve the user's enabled preference across npm uninstall and reinstall.
        record.installed = false; changed = true;
      }
    }
    if (changed) await save(data);
  });
}
