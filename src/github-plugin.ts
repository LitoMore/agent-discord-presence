import {archiveLimit, extractPluginArchive} from './plugin-archive.js';
import type {GithubPluginSource} from './agent-plugins.js';

export function parseGithubSource(spec: string): {owner: string; repo: string; ref?: string} {
  const match = /^github:([A-Za-z0-9](?:[A-Za-z0-9-]{0,38}))\/([A-Za-z0-9_.-]{1,100})(?:#([^\s#?\\\x00-\x1f]{1,255}))?$/.exec(spec);
  if (!match || ['.', '..'].includes(match[2]) || match[2].endsWith('.git')) throw new Error('Use github:OWNER/REPO or github:OWNER/REPO#REF');
  return {owner: match[1], repo: match[2], ref: match[3]};
}
async function download(url: string, signal: AbortSignal, progress?: (bytes: number, total?: number) => void): Promise<Buffer> {
  const response = await fetch(url, {signal, redirect: 'error', headers: {'User-Agent': 'agent-discord-presence', Accept: 'application/vnd.github+json'}}).catch(error => {
    if (signal.aborted) throw error;
    throw new Error('Unable to connect to GitHub. Check your network connection and try again.');
  });
  if (!response.ok) {
    await response.body?.cancel();
    throw new Error(response.status === 404 || response.status === 422 ? 'GitHub repository or ref not found. Check the address and ref, and make sure the repository is public.'
      : response.status === 409 ? 'This GitHub repository has no commits. Choose a repository containing an ADP plugin.'
      : response.status === 403 || response.status === 429 ? 'GitHub rate limit or access restriction. Try again later.'
      : response.status >= 500 ? 'GitHub is temporarily unavailable. Try again later.' : `GitHub request failed (HTTP ${response.status})`);
  }
  const total = Number(response.headers.get('content-length')) || undefined;
  const chunks: Uint8Array[] = []; let bytes = 0;
  if (!response.body) throw new Error('GitHub returned an empty response');
  const reader = response.body.getReader();
  try {
    if (total && total > archiveLimit) throw new Error('GitHub response exceeds 10 MB');
    for (;;) {
      signal.throwIfAborted();
      const {done, value} = await reader.read(); if (done) break;
      bytes += value.byteLength;
      if (bytes > archiveLimit) throw new Error('GitHub response exceeds 10 MB');
      chunks.push(value); progress?.(bytes, total);
    }
    return Buffer.concat(chunks);
  } finally {await reader.cancel().catch(() => {}); reader.releaseLock();}
}

export async function resolveGithubCommit(spec: string, signal: AbortSignal): Promise<{owner: string; repo: string; commit: string}> {
  const {owner, repo, ref} = parseGithubSource(spec);
  const query = new URLSearchParams({per_page: '1', ...ref ? {sha: ref} : {}});
  const commits = JSON.parse((await download(`https://api.github.com/repos/${owner}/${repo}/commits?${query}`, signal)).toString('utf8')) as {sha?: string}[];
  const commit = Array.isArray(commits) ? commits[0]?.sha : undefined;
  if (!commit || !/^[a-f0-9]{40}$/.test(commit)) throw new Error('GitHub did not return a commit');
  return {owner, repo, commit};
}

export async function fetchGithubPlugin(spec: string, root: string, signal: AbortSignal,
  phase: (phase: 'resolving' | 'downloading' | 'validating', bytes?: number, total?: number) => void,
  updateCommit?: string): Promise<GithubPluginSource> {
  phase('resolving');
  const {owner, repo, commit} = updateCommit === undefined ? await resolveGithubCommit(spec, signal)
    : {...parseGithubSource(spec), commit: updateCommit};
  if (!/^[a-f0-9]{40}$/.test(commit)) throw new Error('Invalid GitHub commit');
  phase('downloading', 0);
  const archive = await download(`https://codeload.github.com/${owner}/${repo}/tar.gz/${commit}`, signal, (bytes, total) => phase('downloading', bytes, total));
  phase('validating');
  await extractPluginArchive(archive, root, signal);
  return {type: 'github', spec, commit};
}
