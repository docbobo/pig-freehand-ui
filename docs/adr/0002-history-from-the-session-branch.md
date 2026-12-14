# History comes from PiG's session branch

Decision (2026-12-14): the thread is replayed from <code>ctx.GetBranch()</code>,
not from a harness-owned transcript file. Live turns are built from PiG's host
events, as before.

The original UI had two sources of truth: host events for the current turn and
<code>freehand-transcript.jsonl</code> for everything before it. That file only
exists because the FreeHand harness lets the model edit its own context. A
Piglet that manages context another way has nothing to write there, so keeping
the replay would make the UI useful only to the harness it was extracted from.

PiG already keeps the conversation, including the branch the user selected in
<code>/tree</code>, and the SDK exposes it to extensions as far more than a
transcript of text: roles, thinking, tool calls, tool results, usage and entry
ids. The same branch also survives <code>-c</code>, <code>/resume</code> and
compaction, which is exactly the history the thread should show.

## Consequences

- No sidecar file, no transcript wire module and no encoder in the UI.
- A harness note written into the old transcript is not replayed. Live notes
  still arrive on <code>freehand-ui/note</code>; historical ones are gone.
- Historical turn durations come from the log's timestamps. If an entry has
  none, the receipt reads <code>✓ Done</code> rather than inventing a time.
- The replay flattens a message into thinking, prose and tool calls in that
  order. A live stream keeps the provider's interleaving; a replayed message
  may put a thinking block before prose that came after it. The branch type
  does not expose the original block order.
- A tool call whose result is absent from the branch is treated as finished.
  The branch records the call but not whether the process is still running.
- Cost is priced from each assistant message's usage at the active model's
  rates. A harness with exact accounting publishes it on
  <code>freehand-ui/hud</code> instead.
