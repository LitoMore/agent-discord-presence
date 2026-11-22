import {pluginStatePath, type AgentDescriptor, type PluginSource} from './agent-plugins.js';
import {resolveGithubCommit} from './github-plugin.js';
import {npmLatestVersion} from './npm-plugins.js';

export type PluginUpdate = {status: 'current' | 'failed'}
  | {status: 'available'; version: string}
  | {status: 'available'; commit: string};

const semver = /^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-([\da-zA-Z-]+(?:\.[\da-zA-Z-]+)*))?(?:\+[\da-zA-Z-]+(?:\.[\da-zA-Z-]+)*)?$/;

function versionParts(version: string) {
  const match = semver.exec(version);
  const prerelease = match?.[4]?.split('.') ?? [];
  if (!match || prerelease.some(part => /^0\d+$/.test(part))) throw new Error('Invalid npm version');
  return {core: match.slice(1, 4).map(part => BigInt(part)), prerelease};
}

function isNewerVersion(latest: string, installed: string): boolean {
  const a = versionParts(latest), b = versionParts(installed);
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

async function checkUpdate(source: PluginSource): Promise<PluginUpdate> {
  const signal = AbortSignal.timeout(4500);
  try {
    if (source.type === 'npm-global') {
      const version = await npmLatestVersion(source.spec, signal);
      if (isNewerVersion(version, source.version)) return {status: 'available', version};
    } else {
      const {commit} = await resolveGithubCommit(source.spec, signal);
      if (commit !== source.commit) return {status: 'available', commit};
    }
    return {status: 'current'};
  } catch {
    return {status: 'failed'};
  }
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
    previousChecks = new Map(await Promise.all(remote.map(async ({key, source}) => [key, await checkUpdate(source)] as const)));
  }
  return Object.fromEntries(remote.flatMap(({id, key}) => {
    const check = previousChecks.get(key);
    return check ? [[id, check]] : [];
  }));
}
