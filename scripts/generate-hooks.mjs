import {writeFile} from 'node:fs/promises';
import {hookConfig} from '../dist/adapters/hooks.js';
for (const plugin of ['codex', 'claude-code', 'chatgpt']) {
  const config = plugin === 'chatgpt' ? hookConfig('codex', 'adp') : hookConfig(plugin);
  await writeFile(new URL(`../plugins/${plugin}/agent-discord-presence/hooks/hooks.json`, import.meta.url), JSON.stringify(config, null, 2) + '\n');
}
