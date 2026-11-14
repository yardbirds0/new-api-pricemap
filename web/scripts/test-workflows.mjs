import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import ts from 'typescript';

const source = await fs.readFile(new URL('../src/services/jobProgress.ts', import.meta.url), 'utf8');
const js = ts.transpileModule(source, { compilerOptions: { module: ts.ModuleKind.ESNext, target: ts.ScriptTarget.ES2022 } }).outputText;
const { trackJob, agentEvent, emptyTranscript } = await import('data:text/javascript;base64,' + Buffer.from(js).toString('base64'));
const job = (status, extra = {}) => ({ id: 'job', data: { status, ...extra } });
let reads = 0;
const states = ['queued', 'running', 'running', 'completed'];
const done = await trackJob(job('queued'), { getJob: async () => job(states[reads++], { result: { channels_synced: 4 } }) }, { intervalMs: 0 });
assert.equal(reads, 4);
assert.equal(done.data.result.channels_synced, 4);
await assert.rejects(trackJob(job('queued'), { getJob: async () => job('failed', { error: 'version conflict' }) }), /version conflict/);
await assert.rejects(trackJob(job('queued'), { getJob: async () => job('cancelled') }), /取消/);
let page = 0;
const events = [];
await trackJob(job('queued'), { getJob: async () => job('completed'), getJobEventsJson: async (_, after) => {
  page++; return { items: Array.from({ length: page === 1 ? 1000 : 2 }, (_, i) => ({ sequence: after + i + 1 })) };
}}, { onEvent: (event) => events.push(event) });
assert.equal(events.length, 1002);
let state = emptyTranscript();
for (const [type, data] of [
  ['pi.message_update', { assistantMessageEvent: { type: 'text_delta', delta: 'OK' } }],
  ['pi.message_end', { message: { role: 'assistant', content: [{ type: 'text', text: 'OK' }] } }],
  ['pi.tool_execution_start', { toolCallId: 't1', toolName: 'manager', args: { action: 'catalog.list', params: { kind: 'models' } } }],
  ['pi.tool_execution_end', { toolCallId: 't1', isError: true, result: { error: 'upstream failed' } }],
]) state = agentEvent(state, { type, data });
assert.equal(state.answer, 'OK');
assert.equal(state.calls.length, 1);
assert.equal(state.calls[0].status, 'failed');

// Verify transient error followed by auto-retry clears stale error
let retryState = emptyTranscript();
for (const [type, data] of [
  ['pi.message_end', { message: { role: 'assistant', stopReason: 'error', errorMessage: '500 upstream' } }],
  ['pi.auto_retry_start', { attempt: 1 }],
  ['pi.message_end', { message: { role: 'assistant', stopReason: 'stop', content: [{ type: 'text', text: 'Recovered' }] } }],
]) retryState = agentEvent(retryState, { type, data });
assert.equal(retryState.error, undefined);
assert.equal(retryState.answer, 'Recovered');
console.log('PASS: pending/completed, failed, cancelled, event pagination, real text and tool errors');
