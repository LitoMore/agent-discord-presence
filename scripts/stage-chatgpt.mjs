import {build} from 'esbuild';
import {copyFile, mkdir, rm, writeFile} from 'node:fs/promises';
import {join} from 'node:path';

export const source = 'plugins/chatgpt/agent-discord-presence';

export async function stageChatGPT(plugin) {
  const skill = 'skills/discord-presence';
  const runtime = join(plugin, skill, 'scripts');
  await rm(plugin, {recursive: true, force: true});
  await mkdir(join(plugin, skill, 'assets'), {recursive: true});
  await mkdir(join(plugin, skill, 'agents'), {recursive: true});
  for (const file of ['plugin.json', skill + '/assets/logo.webp', skill + '/SKILL.md', skill + '/agents/openai.yaml']) {
    await copyFile(join(source, file), join(plugin, file));
  }
  await mkdir(join(runtime, 'prompts'), {recursive: true});
  for (const file of ['LICENSE', 'presets.json', 'prompts/default.json', 'prompts/presence.md']) {
    await copyFile(file, join(runtime, file));
  }
  await writeFile(join(runtime, 'package.json'), '{"type":"module"}\n');
  await build({
    entryPoints: ['src/chatgpt-cli.ts'],
    outfile: join(runtime, 'dist/cli.js'),
    bundle: true,
    platform: 'node',
    format: 'esm',
    target: 'node22',
  });
}
