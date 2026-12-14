# Tool profiles instead of hardcoded tool names

Decision (2026-12-14): the thread draws a tool through a <code>ToolProfile</code>
rather than checking for <code>bash</code> or <code>codemode</code> by name.
<code>tools.go</code> owns a profile per tool: the primary argument, summary
kind, glyph, command highlight language, result format, result-language hook,
cwd and timeout arguments, title parsing and the bash <code>cd</code> rule.

The original UI had the two tools the FreeHand rig shipped: bash as a shell
command and codemode as a script. Every other tool fell through to
<code>Name(args)</code> with the first three lines of JSON or text. On PiG's
normal harness that left <code>read</code>, <code>edit</code> and
<code>write</code> as anonymous JSON dumps, and a Piglet with its own tools
could not get a titled, folded or highlighted row without editing the renderer.

## Consequences

- PiG's built-in tools have profiles: <code>bash</code>, <code>powershell</code>,
  <code>codemode</code>, <code>read</code>, <code>write</code>, <code>edit</code>,
  <code>grep</code>, <code>find</code> and <code>ls</code>.
- A tool the registry does not name is inferred from its argument names. A
  <code>command</code> argument is a shell call, <code>code</code> a script,
  <code>path</code> a file operation classified by the tool name, and
  <code>pattern</code>/<code>query</code> a search. Anything else stays generic.
- <code>RegisterToolProfile</code> lets an extension declare a profile without
  changing the renderer. The zero <code>Kind</code> restores the generic row.
- Structured tools fold into the same summary as shell commands, with new
  <code>edit</code> and <code>write</code> kinds beside search, read, list, run
  and script. Completed rows fold away; running and failed rows stay visible.
- A result's <code>[exit N, ...]</code> line only marks failure for shell-like
  and script-like profiles. A read file that happens to contain that text is
  not a failed tool.
- The bash and codemode drawing, including their tests, is unchanged.
