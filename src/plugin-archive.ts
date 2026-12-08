import {mkdir, writeFile} from 'node:fs/promises';
import {join} from 'node:path';
import {gunzip} from 'node:zlib';
import {promisify} from 'node:util';

export const archiveLimit = 10 * 1024 * 1024;
const unzip = promisify(gunzip);

/** Package snapshots contain regular files/directories and optional POSIX pax headers. */
export async function extractPluginArchive(compressed: Buffer, root: string, signal: AbortSignal, expectedRoot?: string): Promise<void> {
  const tar = await unzip(compressed, {maxOutputLength: archiveLimit});
  signal.throwIfAborted();
  const decoder = new TextDecoder('utf-8', {fatal: true});
  const text = (b: Buffer) => decoder.decode(b.subarray(0, b.indexOf(0) < 0 ? b.length : b.indexOf(0)));
  const octal = (b: Buffer) => {
    const value = text(b).trim();
    if (!/^[0-7]+$/.test(value)) throw new Error('Invalid archive header');
    return parseInt(value, 8);
  };
  const entries: {path: string; directory: boolean; data: Buffer}[] = [];
  const names = new Set<string>(); let prefix = '', paxPath: string | undefined, bytes = 0, ended = false;
  for (let offset = 0; offset + 512 <= tar.length;) {
    signal.throwIfAborted();
    const h = tar.subarray(offset, offset + 512); offset += 512;
    if (h.every(b => b === 0)) {
      if (tar.length - offset < 512 || !tar.subarray(offset).every(b => b === 0)) throw new Error('Invalid archive ending');
      ended = true; break;
    }
    let sum = 0; for (let i = 0; i < 512; i++) sum += i >= 148 && i < 156 ? 32 : h[i];
    if (sum !== octal(h.subarray(148, 156))) throw new Error('Invalid archive checksum');
    const size = octal(h.subarray(124, 136)), end = offset + size;
    if (end > tar.length) throw new Error('Truncated archive');
    const data = tar.subarray(offset, end); offset += Math.ceil(size / 512) * 512;
    const type = String.fromCharCode(h[156]);
    if (type === 'x' || type === 'g') {
      for (let start = 0; start < data.length;) {
        const space = data.indexOf(32, start);
        const length = Number(data.subarray(start, space).toString('ascii'));
        if (space < start || !Number.isSafeInteger(length) || length <= space - start + 1 || start + length > data.length || data[start + length - 1] !== 10) throw new Error('Invalid pax header');
        const record = decoder.decode(data.subarray(space + 1, start + length - 1));
        const equal = record.indexOf('='), key = record.slice(0, equal), value = record.slice(equal + 1);
        if (equal < 1 || key === 'linkpath' || key === 'size' || (type === 'g' && key === 'path')) throw new Error('Unsupported pax header');
        if (key === 'path') paxPath = value;
        start += length;
      }
      continue;
    }
    if (!['0', '\0', '5'].includes(type)) throw new Error('Plugin archives cannot contain links or special files');
    let path = paxPath ?? [text(h.subarray(345, 500)), text(h.subarray(0, 100))].filter(Boolean).join('/');
    paxPath = undefined;
    path = path.replace(/\/$/, '');
    if (path.length > 4096) throw new Error('Archive path is too long');
    const parts = path.split('/');
    if (parts.some(p => !p || p === '.' || p === '..' || /[\\:\x00-\x1f\x7f]/.test(p) || /[. ]$/.test(p) || /^(con|prn|aux|nul|com[1-9]|lpt[1-9])(?:\.|$)/i.test(p))) throw new Error('Unsafe archive path');
    prefix ||= expectedRoot ?? parts[0];
    if (parts[0] !== prefix) throw new Error('Archive must have one package root');
    const directory = type === '5';
    if (directory && size !== 0) throw new Error('Invalid archive directory');
    if (parts.length === 1) {if (!directory) throw new Error('Missing package root'); continue;}
    path = parts.slice(1).join('/');
    if (names.has(path.toLowerCase())) throw new Error('Duplicate archive path');
    names.add(path.toLowerCase()); bytes += size;
    if (names.size > 256 || bytes > 8 * 1024 * 1024) throw new Error('Plugin package exceeds 256 entries or 8 MB');
    entries.push({path, directory, data});
  }
  if (!ended || paxPath !== undefined) throw new Error('Truncated archive');
  for (const entry of entries) {
    signal.throwIfAborted();
    const path = join(root, entry.path);
    if (entry.directory) await mkdir(path, {recursive: true});
    else {await mkdir(join(path, '..'), {recursive: true}); await writeFile(path, entry.data, {flag: 'wx', mode: 0o600});}
  }
}
