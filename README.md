# FreeHand's thread, without FreeHand's harness

This is the UI half of the pig-freehand rig,
extracted as a standalone PiG extension. It draws FreeHand's full-screen
conversation tree, its Markdown and command rendering, its one-line footer and
its prompt gutter. It does not bring FreeHand's ~200-word prompt, its editable
JSONL transcript, its <code>bash</code> tool, its context block or its
<code>[harness]</code> meter.

The point is the seam: a Piglet can look like FreeHand while keeping its own
approach to the system prompt, context management, tools and model loop.

~~~
 › Run the tests
 │
 ├─ I'll run the suite and look at the failures.
 │
 ├─ Read 2 files, listed 1 directory, ran 3 shell commands · 1 failed
 │  │
 │  ├─ 󰈙  cat parser_test.go
 │  │
 │  ╰─ 󰆍  go test ./...
 │       󰔛 1.4s · 󰔞 2m 00s
 ├─ Two tests fail in the parser; the fixture still expects the old token.
 │
 ╰─ ✓ Worked for 58s
~~~

## What is in the box

| Piece | Where | What it does |
| --- | --- | --- |
| Thread | <code>thread.go</code> | Turns, replies, thinking, tool calls, folded command runs, receipts and notes. |
| Overlay | <code>ui.go</code>, <code>viewport.go</code>, <code>frame_cache.go</code> | A non-capturing <code>ui.custom</code> overlay above PiG's editor; scrolling, prompt jumps, clicks and the exit dump. |
| Markdown | <code>markdown.go</code> (tables included), <code>table_test.go</code> | The subset the thread uses: headings, fences, lists, quotes, rules, tables, inline styles, links and syntax highlighting. |
| Commands | <code>command_run.go</code> | Folds shell runs into <code>Read</code> / <code>Listed</code> / <code>Searched for</code> / <code>Ran</code>, with detail modes, nested codemode calls and per-command metadata. |
| Footer | <code>footer.go</code> | Model and effort on the left, a context bar and cost on the right. |
| Prompt | <code>prompt_arrow.go</code>, <code>input.go</code>, <code>dock.go</code> | The <code>›</code> gutter, placeholder and <code>@</code> file completion over PiG's own editor. |
| Theme | <code>.pig/themes/freehand.json</code> | Tokyo Night hues retuned for the thread: body ink, a dim that clears 4.5:1, an accent that reads as a different voice. |
| Demo Piglet | <code>freehand-ui.yaml</code> | The extension on top of PiG's normal harness. No prompt, tools or context are set. |
| Minimal example | <code>freehand-ui-minimal.yaml</code> | The same UI over a two-sentence prompt and a single tool, to show that the look does not depend on the harness. |

## Run it

From this folder, as a Piglet with PiG's ordinary system prompt, context and
tools:

~~~sh
pig --piglet ./freehand-ui.yaml --approve
~~~

Or the example that swaps the harness while keeping the look:

~~~sh
pig --piglet ./freehand-ui-minimal.yaml --approve
~~~

Or load only the extension into an existing run:

~~~sh
pig -ne --approve -e extensions/freehand-ui
~~~

To add it to a different project or Piglet, see
[docs/using-from-another-project.md](docs/using-from-another-project.md).

The overlay is skipped outside a terminal UI (<code>-p</code>, JSON and RPC
modes), where PiG has no full-screen surface to draw on.

## How it gets its data

There are three sources, in order of authority.

1. **PiG's own events.** <code>message_start/update/end</code>,
   <code>tool_execution_*</code>, <code>agent_*</code>, <code>turn_end</code>
   and <code>input</code> build the live turn exactly as the host emits it.
   The overlay never captures the keyboard, so typing, history, paste and
   slash commands stay PiG's.
2. **PiG's session branch.** On <code>session_start</code>, a tree switch and a
   compaction, <code>history.go</code> replays <code>ctx.GetBranch()</code>
   into the same thread. That is how <code>pig -c</code>, <code>/resume</code>
   and <code>/tree</code> show their history without a sidecar file. Message
   timestamps in <code>ctx.GetEntries()</code> give historical receipts their
   wall time; a missing timestamp leaves the receipt as <code>✓ Done</code>.
3. **An optional harness publisher.** A Piglet that keeps its own context can
   publish the footer's figures and notes on PiG's event bus. If it does not,
   the footer falls back to <code>ctx.GetContextUsage()</code> for the bar and
   prices the branch's usage with the active model's rates for the cost.

### The event-bus contract

<code>contract.go</code> holds the whole contract. The channel names are the
stable part; a publisher does not have to import this package, so a separate
harness module can emit the same strings.

| Channel | Payload | When |
| --- | --- | --- |
| <code>freehand-ui/hud</code> | <code>{"cost": 0.0123, "last": 9018.0, "estimate": 2510.0}</code> | Whenever the harness's totals change. <code>last</code> is the request's prompt tokens; an optional <code>estimate</code> wins over it and is drawn with <code>≈</code>. |
| <code>freehand-ui/hud/request</code> | empty | Once when the overlay opens, so a harness can answer immediately. |
| <code>freehand-ui/note</code> | a string | Between turns, drawn as a dim <code>◆</code> note. |

The old <code>freehand/hud</code>, <code>freehand/hud/request</code> and
<code>freehand/note</code> names are also heard, so this extension can load
beside the original harness without changing its configuration. History still
comes from PiG's branch, not from that harness's transcript. New code should
use the names above.

A harness publisher is a few lines:

~~~go
func publish(ctx sdk.Context, cost float64, tokens int) {
    _ = ctx.Events().Emit("freehand-ui/hud", map[string]any{
        "cost": cost,
        "last": float64(tokens),
    })
}
~~~

and a note is one more:

~~~go
_ = ctx.Events().Emit("freehand-ui/note", "the model rewrote its context")
~~~

## How tools are drawn

Rendering no longer special-cases two tool names. <code>tools.go</code> holds a
profile for each tool: the argument that is the row's headline, the summary
kind it counts as, its glyph, the highlight language of the command text, and
how its result is split into body and status.

Profiles ship for PiG's built-ins:

| Tool | Row | Summary kind |
| --- | --- | --- |
| <code>bash</code>, <code>powershell</code> | the command, classified like FreeHand's shell commands | search / read / list / run |
| <code>codemode</code> | the script, with <code>// @title:</code> and nested calls | script |
| <code>read</code> | the path, output highlighted by file type | read |
| <code>edit</code>, <code>write</code> | the path | edit, write |
| <code>grep</code>, <code>find</code> | the pattern | search |
| <code>ls</code> | the directory, or <code>.</code> | list |

An unrecognised tool is inferred from its arguments: a <code>command</code>
argument draws as a shell row, a <code>code</code> argument as a script, a
<code>path</code> as a file read/edit/write according to the tool name, and a
<code>pattern</code>/<code>query</code> as a search. A tool with none of those
keeps the generic <code>Name(args)</code> row and counts as a tool.

A tool can name its own profile:

~~~go
freehandui.RegisterToolProfile("sql", freehandui.ToolProfile{
    Kind:    "search",
    Glyph:   "SQL  ",
    Primary: "query",
    Result:  freehandui.ResultPlain,
})
~~~

<code>ToolProfile</code> fields cover the primary argument or a
<code>PrimaryFunc</code>, a static or computed glyph, the command language, the
result format (<code>ResultPlain</code>, <code>ResultShell</code>,
<code>ResultScript</code>), a <code>ResultLanguage</code> hook, the cwd and
timeout argument names, script title parsing and the bash <code>cd</code>
prefix rule. A zero <code>Kind</code> makes a name generic again.

## Make it yours

- **Theme.** Edit <code>.pig/themes/freehand.json</code> or set another theme in
  settings. The default name is <code>freehand</code>; the extension reads
  named roles (<code>accent</code>, <code>dim</code>, <code>borderMuted</code>,
  <code>success</code>, …), not hard-coded colours.
- **Glyphs and wording.** The thread marks are constants at the top of
  <code>ui.go</code> (<code>uiUserMark</code>, <code>uiBranch</code>,
  <code>uiPipe</code>, <code>uiClose</code>, …). The run summary words and
  command kinds live in <code>command_run.go</code>.
- **Prompt chrome.** The prompt arrow, placeholder and completion list are in
  <code>prompt_arrow.go</code>; drop <code>registerPromptArrow</code> from
  <code>extension.go</code> to keep PiG's editor untouched.
- **Footer.** <code>footer.go</code> is a self-contained renderer; return
  <code>nil</code> from the install path or supply your own snapshot.
- **Everything.** Copy the module into your Piglet and change it. Nothing here
  depends on a package outside the PiG SDK.

## What changed from pig-freehand

| pig-freehand | Here |
| --- | --- |
| The model edits <code>freehand-transcript.jsonl</code>; the thread replays it. | The thread replays PiG's branch. No transcript module, no sidecar file, no harness notes replayed from disk. |
| The harness owns the prompt, the <code>bash</code> tool, the context block and the meter. | None of that is shipped. The demo Piglet uses PiG's prompt, context and tools as configured. |
| The footer's figures come from the harness on the bus. | The same bus contract is optional; the fallback is PiG's context usage plus usage priced at the model's rates. |
| The harness forces a prompt and reduces the tool set. | A Piglet can set any prompt, context strategy and tool set; this extension only draws. |
| The package imports a shared transcript wire module. | The two useful parsers (<code>shell.go</code>, <code>script_title.go</code>) are local, and the rest is gone. |

The live visual behaviour is the same: folded runs, four Ctrl+O detail modes,
Markdown prompts and replies, syntax-highlighted commands, a breathing activity
line, a scrollbar and clickable summaries, prompt jumps, the exit dump and the
<code>✓ Worked for …</code> receipt.

## Limits

- **No transcript-edit notes on resume.** They were written into the harness
  file. A live note still arrives through <code>freehand-ui/note</code>; an old
  one is not reconstructed.
- **Cost is an estimate unless a harness publishes one.** It is the branch's
  usage multiplied by the active model's list rates, so cache accounting and
  mid-session model changes follow the price list, not a provider invoice.
- **A tool call without a result is drawn as finished.** PiG's branch does not
  distinguish "still running" from "interrupted long ago" when the session is
  replayed.
- **Nested codemode calls are live-only.** Their rows come from the tool
  result's <code>details</code>, which the branch type does not expose. A
  replayed script still draws as a script, without its child rows.
- **The editor dock is estimated, not measured by the host.** The overlay
  reserves rows from the editor text, an open completion list and a paste.
  Native selectors hide the overlay, so their own height is not needed. The
  kit uses no unreleased SDK call to ask the host for an exact dock height.
- **The overlay is a drawing surface, not a harness.** It does not add tools,
  alter the prompt, manage context or run a loop. That is the point.

## Develop

~~~sh
make test        # go test with the SDK of the PiG checkout in use
make validate    # validate both demo Piglets
~~~

The tests use the SDK of the running <code>pig</code> by default. Set
<code>PIG_SOURCE_ROOT</code> to test against a PiG source checkout instead, or
<code>PIG_SDK_DIR</code> to name an SDK directory. A local <code>go.work</code>
is convenient for an editor but is ignored, because the test script makes its
own.

The module is <code>example.com/freehand-ui</code> and requires only the PiG
extension SDK. It has no other module dependency.

## Credits and license

The thread, the glyphs and the interaction follow
[microsoft/FreeHand](https://github.com/microsoft/FreeHand) (MIT); this is an
unofficial port, not affiliated with or endorsed by Microsoft. The Go code,
theme and Piglet manifest are this kit's. PiG is
[Pi-in-Go/PiG](https://github.com/Pi-in-Go/PiG).
