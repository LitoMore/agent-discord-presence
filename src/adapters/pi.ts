import {fileURLToPath} from 'node:url';
import {startBackground} from '../background.js';
import {emit, Reporter, request} from '../client.js';
import type {PresenceEvent} from '../protocol.js';
import {assistantText} from '../completion.js';
import {adapterEvents} from '../integration-config.js';
import type {EventSelection} from '../integration-events.js';
interface Context {sessionManager: {getSessionId(): string}; isIdle(): boolean; model?: {id: string; provider: string}}
interface CommandContext extends Context {ui: {notify(message: string, type?: 'info' | 'warning' | 'error'): void}}
interface ExtensionAPI {
  on(event: string, handler: (event: unknown, context: Context) => void | Promise<void>): void;
  registerCommand?(name: string, options: {description: string; handler(args: string, ctx: CommandContext): Promise<void>}): void;
}
const unavailable = (error: unknown) => ['ENOENT', 'ECONNREFUSED'].includes((error as NodeJS.ErrnoException).code ?? '');

async function publishInitial(event: PresenceEvent): Promise<void> {
  const send = () => request({type: 'event', event});
  try { await send(); }
  catch (error) {
    if (!unavailable(error)) throw error;
    // A standalone Pi executable cannot run the Node CLI itself.
    const node = process.env.ADP_NODE || (process.versions.bun ? 'node' : process.execPath);
    try { await startBackground(fileURLToPath(new URL('../cli.js', import.meta.url)), [], node); }
    catch { /* Another session may have started the service concurrently. */ }
    await send();
  }
}

async function sessionStatus(id: string): Promise<string> {
  const status = await request({type: 'status'}) as {discord: string; selected: string | null; sessions: {key: string; state: string}[]};
  const key = `pi:${id}`;
  const session = status.sessions.find(s => s.key === key);
  return `Discord: ${status.discord}. This Pi session: ${session?.state ?? 'inactive'}${status.selected === key ? ' (selected)' : ''}.`;
}

export default function presence(pi: ExtensionAPI, options?: EventSelection): void {
  if (process.env.ADP_SUMMARY_WORKER === '1') return;
  let reporter: Reporter | undefined;
  let starting: Promise<void> | undefined;
  let allowStart = false;
  let waiting = false;
  let response = '';
  const selected = adapterEvents('pi', options);
  function start(ctx: Context): void {
    // Only session start and explicit resume may start ADP after a service stop.
    allowStart = true;
    reporter ??= new Reporter('pi', ctx.sessionManager.getSessionId(), event => {
      if (!allowStart || event.heartbeat || event.state === 'closed') return emit(event);
      allowStart = false;
      starting = publishInitial(event).finally(() => { starting = undefined; });
      return starting;
    });
    reporter.set(waiting ? 'waiting' : ctx.isIdle() ? 'idle' : 'working');
  }
  async function clear(): Promise<void> {
    const current = reporter;
    reporter = undefined; allowStart = false; response = '';
    await current?.close();
  }
  pi.registerCommand?.('adp', {
    description: 'Discord presence for this Pi session (status, clear, resume)',
    async handler(args, ctx) {
      const action = args.trim();
      if (action === 'clear') {
        await clear();
        ctx.ui.notify('Presence paused for this Pi session. Use /adp resume to share again.');
      } else if (!action || action === 'status' || action === 'resume') {
        const help = action ? '' : '\n/adp status · /adp clear · /adp resume';
        try {
          await starting;
          if (action === 'resume') {
            start(ctx);
            await starting;
          }
          ctx.ui.notify(await sessionStatus(ctx.sessionManager.getSessionId()) + help);
        } catch (error) {
          ctx.ui.notify((unavailable(error) ? 'ADP service is stopped.' : 'Could not read ADP status.') + help, 'warning');
        }
      } else ctx.ui.notify('Use /adp status, /adp clear or /adp resume.', 'warning');
    },
  });
  pi.on('session_start', async (_event, ctx) => {
    await clear();
    waiting = false; start(ctx);
  });
  pi.on('agent_start', () => { response = ''; reporter?.set(waiting ? 'waiting' : 'working'); });
  if (selected.has('message_end')) pi.on('message_end', event => {
    if (!reporter) return;
    const text = assistantText((event as {message?: unknown})?.message);
    if (text) response = text;
  });
  // agent_end may be followed by retry, compaction, or queued continuation.
  pi.on('agent_settled', (event, ctx) => {
    const aborted = (event as {aborted?: boolean})?.aborted;
    if (reporter) { reporter.model = ctx.model?.id; reporter.provider = ctx.model?.provider; }
    reporter?.set(waiting ? 'waiting' : 'idle', waiting || aborted ? undefined : response); response = '';
  });
  if (selected.has('ui_prompt_start')) pi.on('ui_prompt_start', () => { waiting = true; reporter?.set('waiting'); });
  if (selected.has('ui_prompt_end')) pi.on('ui_prompt_end', (_event, ctx) => { waiting = false; reporter?.set(ctx.isIdle() ? 'idle' : 'working'); });
  pi.on('session_shutdown', clear);
}
