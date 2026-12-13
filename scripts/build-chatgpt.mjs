import {source, stageChatGPT} from './stage-chatgpt.mjs';
import {execFileSync} from 'node:child_process';
import {copyFile, mkdir, readFile, rm} from 'node:fs/promises';
import {join, resolve} from 'node:path';

// Stage the same local marketplace layout with a standalone copy of the Node CLI.
const output = resolve('build/chatgpt');
const catalog = '.agents/plugins/marketplace.json';
const plugin = join(output, source);
const {name, version} = JSON.parse(await readFile(join(source, 'plugin.json'), 'utf8'));
const archive = join(output, name + '-' + version + '.zip');
await mkdir(join(output, '.agents/plugins'), {recursive: true});
await copyFile(catalog, join(output, catalog));
await stageChatGPT(plugin);

await rm(archive, {force: true});
const files = ['plugin.json', 'skills', 'hooks'];
if (process.platform === 'win32') {
  execFileSync('tar.exe', ['-a', '-cf', archive, ...files], {cwd: plugin});
} else {
  execFileSync('zip', ['-qXr', archive, ...files], {cwd: plugin});
}
console.log(archive);
