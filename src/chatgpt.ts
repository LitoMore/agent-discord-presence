import {fileURLToPath} from 'node:url';
import {startBackground} from './background.js';
import {request} from './client.js';
import {parseSummary} from './summary.js';

/** Only publishing can start the shared daemon. Never stop or replace another client's service. */
export async function chatgpt(args: string[]) {
  const [action, topic, subtitle = ''] = args;
  if (action === 'set' ? args.length < 2 || args.length > 3 : !['status', 'clear'].includes(action) || args.length !== 1) {
    throw new Error('Use chatgpt set -- TOPIC [SUBTITLE], chatgpt status or chatgpt clear');
  }
  const summary = action === 'set' ? parseSummary({topic, subtitle}) : undefined;
  const send = () => request({type: 'chatgpt', action, summary});
  try {
    return await send();
  } catch (error) {
    if ((error as Error).message === 'Unknown request type') {
      throw new Error('The running ADP service predates ChatGPT support. Restart it with the updated version.');
    }
    if (!['ENOENT', 'ECONNREFUSED'].includes((error as NodeJS.ErrnoException).code ?? '')) throw error;
    if (action !== 'set') return {ok: true, discord: 'service-stopped', active: false, selected: false};
    await startBackground(fileURLToPath(new URL('./cli.js', import.meta.url)), []);
    return send();
  }
}
