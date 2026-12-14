import {Reporter} from '../client.js';
import {boundedResponse} from '../completion.js';
import {adapterEvents} from '../integration-config.js';
import type {EventSelection} from '../integration-events.js';
// The subset of OpenCode's plugin contract used here; no host runtime dependency.
interface Event {type: string; properties: Record<string, unknown>}
interface Host {directory: string}
interface Reply {id: string; completed: boolean; parts: Map<string, string>}
interface Entry {reporter: Reporter; idle: boolean; permissions: Set<string>; reply?: Reply}
const createAgentPresence = (options?: EventSelection) => async (_host: Host) => {
  if (process.env.ADP_SUMMARY_WORKER === '1') return {};
  const entries = new Map<string, Entry>();
  const selected = adapterEvents('opencode', options);
  function get(id: string): Entry {
    let entry = entries.get(id);
    if (!entry) {
      entry = {reporter: new Reporter('opencode', id), idle: false, permissions: new Set()};
      entries.set(id, entry);
    }
    return entry;
  }
  return {
    event: async ({event}: {event: Event}) => {
      const p = event.properties;
      if (event.type === 'session.error') {
        if (typeof p.sessionID !== 'string' || !p.sessionID) return;
        // Discard failed replies even when the user opted out of displaying errors.
        const showError = selected.has(event.type);
        const entry = showError ? get(p.sessionID) : entries.get(p.sessionID);
        if (!entry) return;
        entry.reply = undefined;
        if (showError) {
          entry.permissions.clear();
          entry.idle = (p.error as {name?: string} | undefined)?.name === 'MessageAbortedError';
          entry.reporter.set(entry.idle ? 'idle' : 'error');
        }
        return;
      }
      if (!selected.has(event.type)) return;
      const info = p.info as {id?: string; sessionID?: string; role?: string; modelID?: string; providerID?: string;
        error?: unknown; time?: {completed?: number}; finish?: string} | undefined;
      if (event.type === 'server.instance.disposed') {
        await Promise.all([...entries.values()].map(e => e.reporter.close())); entries.clear(); return;
      }
      const part = p.part as {sessionID?: string; messageID?: string; id?: string; type?: string; text?: string} | undefined;
      const id = typeof p.sessionID === 'string' ? p.sessionID : part?.sessionID ?? info?.sessionID ?? info?.id;
      if (!id) return;
      if (event.type === 'message.updated' && info) {
        const entry = get(id);
        if (info.role === 'user' || info.error) entry.reply = undefined;
        else if (info.role === 'assistant' && info.id) {
          if (entry.reply?.id !== info.id) entry.reply = {id: info.id, completed: false, parts: new Map()};
          // On abort, idle can arrive before the final message update carries the error.
          entry.reply.completed = typeof info.time?.completed === 'number' && (!info.finish || info.finish === 'stop');
          entry.reporter.model = info.modelID; entry.reporter.provider = info.providerID;
        }
        return;
      }
      if (event.type === 'message.part.updated' && part?.type === 'text' && part.id) {
        const reply = entries.get(id)?.reply;
        if (reply && reply.id === part.messageID && (reply.parts.has(part.id) || reply.parts.size < 32)) reply.parts.set(part.id, boundedResponse(part.text));
        return;
      }
      if (event.type === 'session.deleted') {
        await entries.get(id)?.reporter.close(); entries.delete(id); return;
      }
      if (!['session.created', 'session.status', 'session.idle', 'permission.asked', 'permission.replied'].includes(event.type)) return;
      const entry = get(id);
      const status = event.type === 'session.status' ? (p.status as {type?: string} | undefined)?.type : undefined;
      if (event.type === 'session.idle' || status === 'idle') {
        const {reply} = entry;
        entry.reply = undefined; entry.permissions.clear();
        // Don't let a second idle notification replace a queued reply in Reporter.
        if (reply?.completed) entry.reporter.set('idle', [...reply.parts.values()].join('\n'));
        else if (!entry.idle) entry.reporter.set('idle');
        entry.idle = true;
        return;
      }
      if (event.type === 'session.status' && status !== 'busy' && status !== 'retry') return;
      entry.idle = event.type === 'session.created';
      if (event.type === 'session.created') entry.reporter.set('idle');
      if (event.type === 'session.status') entry.reporter.set(entry.permissions.size ? 'waiting' : 'working');
      if (event.type === 'permission.asked') {
        entry.permissions.add(String(p.id)); entry.reporter.set('waiting');
      }
      if (event.type === 'permission.replied') {
        entry.permissions.delete(String(p.requestID));
        entry.reporter.set(entry.permissions.size ? 'waiting' : 'working');
      }
    },
  };
};
export const AgentPresence = Object.assign(createAgentPresence(), {withEvents: createAgentPresence});
