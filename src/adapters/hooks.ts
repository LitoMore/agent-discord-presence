import {emit} from '../client.js';
import type {Agent, PresenceEvent, State} from '../protocol.js';
import {boundedResponse} from '../completion.js';
import {hookEvents, validateEvents} from '../integration-events.js';
export {hookEvents} from '../integration-events.js';
export type HookAgent = keyof typeof hookEvents;
export function isHookAgent(agent: string): agent is HookAgent {
  return Object.hasOwn(hookEvents, agent);
}

function antigravityEvent(payload: Record<string, unknown>, updatedAt: number): PresenceEvent | undefined {
  const {conversationId: sessionId, rootConversationId, hookEventName, modelName} = payload;
  if (typeof sessionId !== 'string' || !sessionId || sessionId.length > 256) return;
  // A subagent's Stop must not mark the parent idle or leave a second card.
  if (rootConversationId && rootConversationId !== sessionId) return;
  let state: State;
  switch (hookEventName) {
    case 'SessionStart': state = 'idle'; break;
    case 'PreInvocation':
    case 'PreToolUse':
    case 'PostToolUse': state = 'working'; break;
    case 'Stop':
      state = payload.terminationReason === 'ERROR' ? 'error' : payload.fullyIdle === false ? 'working' : 'idle';
      break;
    default: return;
  }
  return {version: 1, agent: 'antigravity', sessionId, state, updatedAt,
    ...(typeof modelName === 'string' && modelName && modelName.length <= 256 ? {model: modelName} : {})};
}

export function hookEvent(agent: HookAgent, payload: Record<string, unknown>, now = Date.now()): PresenceEvent | undefined {
  if (agent === 'antigravity') return antigravityEvent(payload, now);
  if (typeof payload.session_id !== 'string' || !payload.session_id) return;
  const name = payload.hook_event_name;
  let state: State | undefined;
  if (name === 'SessionStart') {
    // Compaction is a continuation; it must not reset a busy session to idle.
    state = payload.source === 'compact' ? 'working' : 'idle';
  }
  if (['UserPromptSubmit', 'PreToolUse', 'PostToolUse', 'PostToolUseFailure'].includes(name as string)) state = 'working';
  if (name === 'PermissionRequest') state = 'waiting';
  if (name === 'Notification' && ['permission_prompt', 'idle_prompt', 'elicitation_dialog'].includes(payload.notification_type as string)) state = 'waiting';
  if (name === 'Stop' || name === 'Interrupt') state = 'idle';
  if (name === 'StopFailure') state = 'error';
  if (name === 'SessionEnd') state = 'closed';
  if (!state) return;
  return {version: 1, agent: agent as Agent, sessionId: payload.session_id, state, updatedAt: now,
    ...(['PreToolUse', 'PostToolUse', 'PostToolUseFailure', 'PermissionRequest', 'Notification'].includes(name as string) ? {continuation: true} : {}),
    ...(name === 'PreToolUse' && typeof payload.tool_name === 'string' && /^[a-zA-Z0-9_.:-]{1,128}$/.test(payload.tool_name) ? {tool: payload.tool_name} : {}),
    ...(typeof payload.model === 'string' ? {model: payload.model} : {}),
    ...(name === 'Stop' ? {response: boundedResponse(payload.last_assistant_message)} : {})};
}
export async function runHook(agent: HookAgent): Promise<void> {
  if (process.env.ADP_SUMMARY_WORKER === '1') return;
  // Stamp before reading stdin; transport arrival order need not match hook order.
  const now = Date.now();
  const timer = setTimeout(() => process.stdin.destroy(), 750); timer.unref();
  try {
    let data = '';
    for await (const chunk of process.stdin) {
      data += chunk.toString();
      if (Buffer.byteLength(data) > 1024 * 1024) return;
    }
    const event = hookEvent(agent, JSON.parse(data), now);
    if (event) await emit(event);
  } catch { /* Hooks are advisory and must emit no model context. */ }
  finally { clearTimeout(timer); process.stdin.destroy(); }
}
export function hookConfigKey(agent: Agent): string {
  return agent === 'antigravity' ? 'agent-discord-presence' : 'hooks';
}
export function groupedHook(agent: Agent, event: string): boolean {
  return agent !== 'antigravity' || event === 'PreToolUse' || event === 'PostToolUse';
}
export function hookConfig(agent: HookAgent, command = 'agent-discord-presence', events: readonly string[] = hookEvents[agent]) {
  const handlers = Object.fromEntries(validateEvents(agent, [...events]).map(name => {
    const hook = {type: 'command', command: `${command} hook ${agent}`, timeout: 2,
      ...(agent === 'codex' ? {statusMessage: 'Agent Discord Presence'} : {})};
    const group = {hooks: [hook], ...(agent === 'antigravity' ? {matcher: '*'} : {})};
    return [name, groupedHook(agent, name) ? [group] : [hook]];
  }));
  return {[hookConfigKey(agent)]: handlers};
}
