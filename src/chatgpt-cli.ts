// Expose only the desktop skill, its detached service and the bundled Codex hooks.
import {parseArgs} from 'node:util';
import {runHook} from './adapters/hooks.js';
import {chatgpt} from './chatgpt.js';
import {startDaemon} from './daemon.js';

async function main() {
  const {positionals: [command, ...args]} = parseArgs({allowPositionals: true});
  if (command === 'hook' && args.length === 1 && args[0] === 'codex') return runHook('codex');
  if (command === 'start' && process.send && !args.length) {
    const daemon = await startDaemon({clientId: process.env.DISCORD_CLIENT_ID});
    const close = () => { void daemon.close(); };
    process.once('SIGINT', close);
    process.once('SIGTERM', close);
    process.send({type: 'ready'});
    return;
  }
  if (command !== 'chatgpt') throw new Error('Use chatgpt set, status or clear');
  console.log(JSON.stringify(await chatgpt(args)));
}

main().catch(error => {
  console.error(error.message);
  process.exitCode = 1;
  process.send?.({type: 'startup-error', error: error.message});
});
