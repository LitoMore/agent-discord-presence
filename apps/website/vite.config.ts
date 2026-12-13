import {readFileSync} from 'node:fs';
import {fileURLToPath} from 'node:url';
import {defineConfig} from 'vite';
import react from '@vitejs/plugin-react';

const path = (location: string) => fileURLToPath(new URL(location, import.meta.url));

export default defineConfig({
  base: '/agent-discord-presence/',
  plugins: [react(), {
    name: 'asset-licenses',
    generateBundle() {
      const source = [
        '../desktop/assets/agents/LICENSE-lobehub',
        'node_modules/@fontsource-variable/dm-sans/LICENSE',
        'node_modules/@fontsource-variable/space-grotesk/LICENSE',
        'node_modules/lucide-react/LICENSE',
        'node_modules/react/LICENSE',
        'node_modules/react-dom/LICENSE',
      ].map(file => readFileSync(path(file), 'utf8')).join('\n\n');
      this.emitFile({type: 'asset', fileName: 'licenses.txt', source});
    },
  }],
  server: {fs: {allow: [
    path('.'), path('../../PRIVACY.md'), path('../../plugins/chatgpt/agent-discord-presence/skills/discord-presence/assets'),
    path('../desktop/assets/agents'),
  ]}},
  build: {
    rolldownOptions: {input: {home: path('index.html'), privacy: path('privacy/index.html')}},
  },
});
