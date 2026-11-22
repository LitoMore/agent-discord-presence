import {pluginStatePath, type AgentDescriptor, type PluginSource} from './agent-plugins.js';
import {resolveGithubCommit} from './github-plugin.js';
import {npmLatestVersion, npmVersionParts} from './npm-plugins.js';
import type {ManagedPluginInstallation} from './agent-plugins.js';
import type {ManagedPluginUpdate} from './plugin-install.js';

export type PluginUpdate = {status: 'current' | 'failed'}
  | {status: 'available'; version: string}
  | {status: 'available'; commit: string};

function isNewerVersion(latest: string, installed: string): boolean {
  const a = npmVersionParts(latest), b = npmVersionParts(installed);
  for (const [index, part] of a.core.entries()) {
    if (part !== b.core[index]) return part > b.core[index];
  }
  if (!a.prerelease.length || !b.prerelease.length) return b.prerelease.length > a.prerelease.length;
  for (const [index, part] of a.prerelease.entries()) {
    const other = b.prerelease[index];
    if (other === undefined) return true;
    if (part === other) continue;
    const partNumeric = /^\d+$/.test(part), otherNumeric = /^\d+$/.test(other);
    if (partNumeric !== otherNumeric) return otherNumeric;
    return partNumeric ? BigInt(part) > BigInt(other) : part > other;
  }
  return false;
}

export async function checkPluginUpdate(source: PluginSource, cancel?: AbortSignal): Promise<PluginUpdate> {
  const signal = AbortSignal.any([AbortSignal.timeout(4500), ...cancel ? [cancel] : []]);
  try {
    if (source.type === 'github') {
      const {commit} = await resolveGithubCommit(source.spec, signal);
      if (commit !== source.commit) return {status: 'available', commit};
    } else {
      const version = await npmLatestVersion(source.package, signal);
      if (isNewerVersion(version, source.version)) return {status: 'available', version};
    }
    return {status: 'current'};
  } catch {
    return {status: 'failed'};
  }
}

export function managedPluginUpdate(replacing: ManagedPluginInstallation, available?: PluginUpdate): ManagedPluginUpdate | undefined {
  if (available?.status !== 'available') return;
  if (replacing.source.type === 'github' && 'commit' in available) return {commit: available.commit, replacing};
  if (replacing.source.type === 'npm-registry' && 'version' in available) return {version: available.version, replacing};
}

let previousChecks = new Map<string, PluginUpdate>();

export async function pluginUpdateSnapshot(plugins: AgentDescriptor[], refresh: boolean): Promise<Record<string, PluginUpdate>> {
  const catalog = pluginStatePath();
  const remote = plugins.flatMap(({id, installed, source}) => {
    if (!installed || !source) return [];
    const revision = source.type === 'github' ? source.commit : source.version;
    return [{id, source, key: JSON.stringify([catalog, id, source.spec, revision])}];
  });
  if (refresh) {
    previousChecks = new Map(await Promise.all(remote.map(async ({key, source}) => [key, await checkPluginUpdate(source)] as const)));
  }
  return Object.fromEntries(remote.flatMap(({id, key}) => {
    const check = previousChecks.get(key);
    return check ? [[id, check]] : [];
  }));
}
