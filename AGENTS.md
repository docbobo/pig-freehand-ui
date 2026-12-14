# Working in this kit

This repository is the UI-only extraction of pig-freehand. The harness lives
elsewhere: do not add a prompt, a transcript file, a bash tool or context
management here. If a feature needs the model to see something, it belongs in
the Piglet that consumes this extension, not in the drawing code.

## Test before and after

~~~sh
make test
~~~

The script builds a throwaway <code>go.work</code> around the SDK of the
running <code>pig</code> by default. Set <code>PIG_SOURCE_ROOT</code> to test a
PiG source checkout, or <code>PIG_SDK_DIR</code> to name an SDK directory. A
local <code>go.work</code> is ignored and only for an editor. Run the whole
suite; the rendering tests are cheap.

## Find things

Use <code>rg</code> for text and <code>fd</code> for names. Never use
<code>grep</code>/<code>fgrep</code>. The module is one package, so go to the
file before searching a symbol.

| Question | Start at |
| --- | --- |
| What does a turn look like? | <code>thread.go</code>: <code>transcriptLines</code>, <code>summaryLine</code>, <code>commandDetail</code> |
| Where does a host event land? | <code>ui.go</code>: <code>registerUIEvents</code> and the <code>apply*</code> methods |
| How is the overlay mounted? | <code>ui.go</code>: <code>start</code>, <code>run</code>, <code>overlayComponent</code> |
| Where does history come from? | <code>history.go</code>: <code>loadBranch</code> |
| What is the harness contract? | <code>contract.go</code> and the README's event-bus table |
| Where do footer numbers come from? | <code>footer.go</code> and <code>usage.go</code> |
| How is a tool's call drawn? | <code>tools.go</code>: built-in profiles, inference and <code>RegisterToolProfile</code> |
| Where does Markdown go? | <code>markdown.go</code> |
| Where is the prompt gutter? | <code>prompt_arrow.go</code>, <code>input.go</code>, <code>dock.go</code> |

## Rules of the road

- The UI must not depend on a sibling Go module. Only the PiG SDK.
- Live state comes from host events; replayed state comes from
  <code>ctx.GetBranch()</code>. Do not introduce a sidecar file.
- Optional harness data crosses the event bus, never a direct import. Use the
  channel names in <code>contract.go</code>; keep the legacy aliases.
- Rendering methods run on a snapshot; mutation methods lock. Keep that split
  when adding state.
- The overlay is non-capturing on purpose. Do not take keys PiG's editor needs
  beyond the scrolling and detail shortcuts already listed.
- A visual change needs a test that asserts the row it draws, not a screenshot.
- Keep the theme's named roles; do not hard-code colours in drawing code.
