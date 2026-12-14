package freehandui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	sdk "github.com/Pi-in-Go/PiG/extensions/sdk"
	sdktui "github.com/Pi-in-Go/PiG/extensions/sdk/tui"
)

func newTestThread() *thread { return &thread{tools: map[string]commandRun{}} }

// A prompt painted on Enter holds its turn until the host reports the message
// it actually sent; the report replaces the text instead of adding a turn.
func TestSubmittedPromptIsReplacedByTheHostMessage(t *testing.T) {
	u := newTestThread()
	u.submittedPrompt("Hi")
	if len(u.turns) != 1 {
		t.Fatalf("turns = %d, want 1", len(u.turns))
	}
	if got := u.turns[0].Prompt; got != "Hi" {
		t.Fatalf("prompt = %q, want %q", got, "Hi")
	}
	if !u.turns[0].Provisional {
		t.Fatal("the submitted prompt is not provisional")
	}

	u.addUser("<context>skills and instructions</context>\n\nHi, with the file expanded")
	if len(u.turns) != 1 {
		t.Fatalf("turns = %d after the host message, want 1", len(u.turns))
	}
	if got := u.turns[0].Prompt; got != "Hi, with the file expanded" {
		t.Fatalf("prompt = %q, want the text the host sent", got)
	}
	if u.turns[0].Provisional {
		t.Fatal("the turn is still provisional after the host message")
	}
}

// The run can start before the host reports the user message; the provisional
// prompt still takes the real text rather than adding a turn.
func TestSubmittedPromptWaitsOutTheRunStart(t *testing.T) {
	u := newTestThread()
	u.submittedPrompt("Hi")
	u.startRun()
	u.addUser("Hi")
	if len(u.turns) != 1 {
		t.Fatalf("turns = %d, want 1", len(u.turns))
	}
	if u.turns[0].Provisional {
		t.Fatal("the turn is still provisional after the host message")
	}
	u.endRun(time.Second)
	if !u.turns[0].Done || u.turns[0].Took != time.Second {
		t.Fatalf("turn = %+v, want a done turn", u.turns[0])
	}
}

func TestSubmittedPromptAfterADoneTurnStartsAnother(t *testing.T) {
	u := newTestThread()
	u.addUser("first")
	u.startRun()
	u.endRun(time.Second)
	u.submittedPrompt("second")
	if len(u.turns) != 2 {
		t.Fatalf("turns = %d, want 2", len(u.turns))
	}
	if !u.turns[1].Provisional || u.turns[1].Prompt != "second" {
		t.Fatalf("second turn = %+v, want a provisional second prompt", u.turns[1])
	}
}

// The expanded skill message and the command as typed name the same turn, so
// its prompt is replaced rather than duplicated.
func TestSubmittedSkillPromptIsReplacedByItsExpansion(t *testing.T) {
	u := newTestThread()
	u.submittedPrompt("/skill:tdd write the test first")
	expanded := `<skill name="tdd" location="/skills/tdd/SKILL.md">long guidance</skill> write the test first`
	u.addUser(expanded)
	if len(u.turns) != 1 {
		t.Fatalf("turns = %d, want 1", len(u.turns))
	}
	if got := u.turns[0].Prompt; !strings.HasSuffix(got, "tdd write the test first") {
		t.Fatalf("prompt = %q, want the skill line", got)
	} else if strings.Contains(got, "long guidance") {
		t.Fatalf("prompt = %q, want the skill's name, not its guidance", got)
	}
}

// A run ending while a later submit is still provisional must not finish that
// turn: its own run starts when the host reports its user message.
func TestProvisionalTurnSurvivesAnotherRunsEnd(t *testing.T) {
	u := newTestThread()
	u.addUser("first")
	u.startRun()
	u.submittedPrompt("second")
	u.endRun(time.Second)
	if len(u.turns) != 2 {
		t.Fatalf("turns = %d, want 2", len(u.turns))
	}
	if !u.turns[1].Provisional || u.turns[1].Done {
		t.Fatalf("second turn = %+v, want an unfinished provisional turn", u.turns[1])
	}
	u.addUser("second")
	if len(u.turns) != 2 || u.turns[1].Prompt != "second" || u.turns[1].Provisional {
		t.Fatalf("turns = %+v, want the host message to settle the second turn", u.turns)
	}
}

func TestInputSubmittedPaintsOnlyFreshUserInput(t *testing.T) {
	cases := []struct {
		name, text, source, behavior string
		want                         bool
	}{
		{"typed prompt", "Hi", "interactive", "", true},
		{"remote prompt", "Hi", "rpc", "", true},
		{"while running", "Hi", "interactive", "followUp", false},
		{"sent by an extension", "Hi", "extension", "", false},
		{"empty", "  ", "interactive", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			u := newUIState()
			if got := u.inputSubmitted(tc.text, tc.source, tc.behavior); got != tc.want {
				t.Fatalf("inputSubmitted() = %v, want %v", got, tc.want)
			}
			painted := len(u.turns) > 0 && u.turns[0].Provisional
			if painted != tc.want {
				t.Fatalf("painted = %v, want %v", painted, tc.want)
			}
		})
	}
}

func TestNativePromptSkipsCustomOverlays(t *testing.T) {
	for _, kind := range []string{"select", "confirm", "input", "editor"} {
		if !nativePrompt(map[string]any{"kind": kind}) {
			t.Errorf("nativePrompt(%q) = false, want true", kind)
		}
	}
	if nativePrompt(map[string]any{"kind": "custom"}) {
		t.Error("a custom prompt (this overlay) must not hide itself")
	}
}

func TestActivityLineDoesNotRepeatTheRunningCommand(t *testing.T) {
	u := newUIState()
	u.thread.running = true
	u.thread.runStart = time.Now()
	u.thread.phase = "tool"
	u.thread.activeTool = "t"
	u.thread.tools["t"] = commandRun{Name: "bash", Command: "python3 report.py", Started: time.Now()}

	lines := u.activityLines(100)
	if len(lines) != 2 {
		t.Fatalf("activityLines = %d rows, want the mark and the activity line:\n%s", len(lines), stripANSI(strings.Join(lines, "\n")))
	}
	got := stripANSI(strings.Join(lines, "\n"))
	if strings.Contains(got, "python3") {
		t.Fatalf("activity line repeats the command row:\n%s", got)
	}
	if !strings.Contains(got, "Running") {
		t.Fatalf("activity line lost what the model is doing:\n%s", got)
	}
}

// A prompt with nothing drawn below it hangs the activity connector straight
// off the prompt: before the request starts the connector is the only live
// row, and once it runs the ● line follows the connector without a bare trunk
// row between them.
func TestActivityConnectorHangsOffThePrompt(t *testing.T) {
	u := newUIState()
	u.submittedPrompt("Hi")

	rows := u.conversationLines(100)
	for i := range rows {
		rows[i] = strings.TrimRight(stripANSI(rows[i]), " ")
	}
	if len(rows) != 2 || rows[0] != " › Hi" || rows[1] != " ┆" {
		t.Fatalf("pending conversation = %q, want the prompt and the connector", rows)
	}

	u.startRun()
	rows = u.conversationLines(100)
	for i := range rows {
		rows[i] = strings.TrimRight(stripANSI(rows[i]), " ")
	}
	if len(rows) != 3 || rows[0] != " › Hi" || rows[1] != " ┆" || !strings.HasPrefix(rows[2], " ● Thinking…") {
		t.Fatalf("running conversation = %q, want the prompt, one connector and the activity line", rows)
	}
}

// A codemode script usually ends with the newline its author put before the
// closing quote. The highlighter keeps that newline as an extra line, so the
// command row trims it before both splitting and highlighting; otherwise the
// line counts differ and the whole script falls back to the plain color.
func TestCodemodeRowKeepsHighlightingWithATrailingNewline(t *testing.T) {
	clearHighlightCache()
	sdk.SetHostHelpers(&sdk.HostHelpers{HighlightCode: func(code, lang string, palette []byte) ([]string, error) {
		if strings.HasSuffix(code, "\n") {
			t.Errorf("highlighter saw a trailing newline: %q", code)
		}
		lines := strings.Split(code, "\n")
		for i := range lines {
			lines[i] = "\x1b[36m" + lines[i] + "\x1b[39m"
		}
		return lines, nil
	}})
	t.Cleanup(func() {
		sdk.SetHostHelpers(nil)
		clearHighlightCache()
	})

	u := newUIState()
	call := uiBlock{Kind: "toolCall", ID: "c1", Name: "codemode", Args: map[string]any{"code": "const x = 1\nreturn x\n"}}
	u.toolStart("c1", "codemode", "", "", 0, false)
	rows := u.commandDetailRows(call, false, detailCommands, 120, false, true)
	joined := strings.Join(rows, "\n")
	if !strings.Contains(joined, "\x1b[36mconst x = 1") || !strings.Contains(joined, "\x1b[36mreturn x") {
		t.Fatalf("codemode row lost its highlighting:\n%q", joined)
	}
}

// A codemode script's `// @title:` line is the row's headline, and the line is
// not drawn again as code: the count covers the lines the headline hides.
func TestCodemodeTitleIsTheRowHeadline(t *testing.T) {
	u := newUIState()
	code := "// @title: Diff the working tree against main\nconst qs = [\"git status\"]\nconst r = []"
	u.toolStart("c1", "codemode", code, "", 0, false)
	u.toolEnd("c1", false, time.Second, "done")
	call := uiBlock{Kind: "toolCall", ID: "c1", Name: "codemode", Args: map[string]any{"code": code}}

	folded := stripANSI(strings.Join(u.commandDetail(call, false, detailFolded, 120, true), "\n"))
	if !strings.Contains(folded, "Diff the working tree against main") {
		t.Errorf("folded row lost the title:\n%s", folded)
	}
	if strings.Contains(folded, "const qs") {
		t.Errorf("folded row drew the code under its title:\n%s", folded)
	}
	if !strings.Contains(folded, "+2 lines") {
		t.Errorf("the count does not cover the code under the title:\n%s", folded)
	}

	opened := stripANSI(strings.Join(u.commandDetail(call, false, detailCommands, 120, true), "\n"))
	if n := strings.Count(opened, "Diff the working tree against main"); n != 1 {
		t.Errorf("the title appears %d times, want once:\n%s", n, opened)
	}
	if !strings.Contains(opened, "const qs") {
		t.Errorf("the commands mode lost the code below the title:\n%s", opened)
	}
	if strings.Contains(opened, "// @title:") {
		t.Errorf("the title line is still drawn as code:\n%s", opened)
	}
}

// An options line has to stay first for PiG to read it, so the title follows it
// and the thread still takes the title as the headline.
func TestCodemodeTitleFollowsTheOptionsLine(t *testing.T) {
	u := newUIState()
	code := "// @options: {\"timeout_ms\": 1000}\n// @title: Read the tree\nawait tools.bash({command: \"fd -d 1 .\"})"
	u.toolStart("c1", "codemode", code, "", 0, false)
	u.toolEnd("c1", false, time.Second, "done")
	call := uiBlock{Kind: "toolCall", ID: "c1", Name: "codemode", Args: map[string]any{"code": code}}

	rows := stripANSI(strings.Join(u.commandDetail(call, false, detailFolded, 120, true), "\n"))
	if !strings.Contains(rows, "Read the tree") || strings.Contains(rows, "await tools") {
		t.Fatalf("folded row does not head with the title after the options line:\n%s", rows)
	}
}

// A codemode script is one command on the thread; the tools it ran are the
// steps under it. The result details name each call, so the script row can show
// what actually did the work instead of only the JavaScript it ran.
func TestCodemodeDrawsItsNestedToolCalls(t *testing.T) {
	u := newUIState()
	u.toolStart("c1", "codemode", "const r = await tools.bash({command: \"fd -d 1 .\"})\nreturn r", "", 0, false)
	u.setNestedCalls("c1", []nestedCall{
		{ID: "c1/1", Name: "bash", Args: "{\"command\":\"fd -d 1 .\"}", Status: "ok", Duration: 1500 * time.Millisecond, HasTime: true},
		{ID: "c1/2", Name: "bash", Args: "{\"command\":\"rg nope\"}", Status: "error", Duration: 200 * time.Millisecond, HasTime: true, Error: "Tool \"bash\" failed"},
	})
	u.toolEnd("c1", false, 2*time.Second, "done")
	call := uiBlock{Kind: "toolCall", ID: "c1", Name: "codemode", Args: map[string]any{"code": "const r = await tools.bash({command: \"fd -d 1 .\"})\nreturn r"}}

	lines := u.commandDetail(call, false, detailCommands, 120, true)
	plain := make([]string, len(lines))
	for i, line := range lines {
		plain[i] = strings.TrimRight(stripANSI(line), " ")
	}
	got := strings.Join(plain, "\n")
	for _, want := range []string{"✓ bash", "fd -d 1 .", "1s", "✗ bash", "rg nope", "failed", "Tool \"bash\" failed"} {
		if !strings.Contains(got, want) {
			t.Errorf("nested tool rows lost %q:\n%s", want, got)
		}
	}
	if len(plain) < 4 || !strings.Contains(plain[0], "const r") {
		t.Fatalf("script row is not above its nested calls:\n%s", got)
	}
	if n := strings.Count(got, "fd -d 1 ."); n != 2 {
		t.Errorf("the bash command appears %d times, want once in the script and once in its row:\n%s", n, got)
	}
}

// Codemode publishes its call list while the script runs, often with no text
// content. The empty update must still replace the nested rows.
func TestNestedCallsArriveBeforeTheScriptEnds(t *testing.T) {
	u := newUIState()
	u.toolStart("c1", "codemode", "await tools.read({path: \"a\"})", "", 0, false)
	u.applyToolUpdate("c1", "", nestedCallsFromDetails(map[string]any{"calls": []any{
		map[string]any{"id": "c1/1", "name": "read", "args": "{\"path\":\"a\"}", "status": "running"},
	}}))
	if got := u.tools["c1"].Nested; len(got) != 1 || got[0].Status != "running" {
		t.Fatalf("nested calls after the empty update = %+v, want the running read", got)
	}
	call := uiBlock{Kind: "toolCall", ID: "c1", Name: "codemode", Args: map[string]any{"code": "await tools.read({path: \"a\"})"}}
	got := stripANSI(strings.Join(u.commandDetail(call, false, detailFirst, 100, true), "\n"))
	if !strings.Contains(got, "● read") || !strings.Contains(got, "running") {
		t.Errorf("running nested call is not drawn:\n%s", got)
	}
}

// In the compact modes the live call is the newest one, so eight rows follow
// the tail of a long script rather than showing only calls that already ended.
func TestCompactNestedRowsFollowTheRunningTail(t *testing.T) {
	u := newUIState()
	calls := make([]nestedCall, 10)
	for i := range calls {
		calls[i] = nestedCall{ID: fmt.Sprintf("c1/%d", i+1), Name: "bash", Status: "ok"}
	}
	calls[9].Status = "running"
	calls[9].Args = "{\"command\":\"still-going\"}"
	u.toolStart("c1", "codemode", "await tools.bash({command: \"still-going\"})", "", 0, false)
	u.setNestedCalls("c1", calls)
	call := uiBlock{Kind: "toolCall", ID: "c1", Name: "codemode", Args: map[string]any{"code": "await tools.bash({command: \"still-going\"})"}}

	got := stripANSI(strings.Join(u.commandDetail(call, false, detailFirst, 120, true), "\n"))
	if !strings.Contains(got, "still-going") || !strings.Contains(got, "running") {
		t.Errorf("compact rows lost the live call:\n%s", got)
	}
	if !strings.Contains(got, "… +2 earlier tools") {
		t.Errorf("compact rows did not name the hidden calls:\n%s", got)
	}
}

// A loaded transcript reports the same calls through the tool result's details,
// so reopening a session does not lose the rows the live run drew.
func TestToolResultDetailsLoadNestedCalls(t *testing.T) {
	m := uiMessageFromMap(map[string]any{
		"role":       "toolResult",
		"toolCallId": "c1",
		"content":    []any{},
		"details": map[string]any{"calls": []any{
			map[string]any{"id": "c1/1", "name": "bash", "args": "{\"command\":\"fd -d 1 .\"}", "status": "ok", "durationMs": 1000.0},
		}},
	})
	if len(m.Nested) != 1 || m.Nested[0].Name != "bash" {
		t.Fatalf("loaded nested calls = %+v, want the bash call", m.Nested)
	}
	u := newUIState()
	u.addUser("Hi")
	u.addMessage(m)
	if got := u.tools["c1"].Nested; len(got) != 1 || got[0].Name != "bash" {
		t.Fatalf("tool state after the loaded result = %+v, want the bash call", got)
	}
}

// The folded run keeps its summary, but names what is actually running under
// it: one row per live command, with its clock, timeout and status, and no
// streamed output tail that would make the fold noisy.
func TestFoldedSummaryShowsRunningCommands(t *testing.T) {
	u := newUIState()
	u.detail = detailFolded
	u.toolStart("watch", "bash", "gh run watch 49026338677 --exit-status --interval 15 2>&1 | tail -25", "", 15*60, true)
	u.toolStart("report", "bash", "python3 report.py", "", 0, false)
	st := u.tools["watch"]
	st.Started = time.Now().Add(-2*time.Minute - 18*time.Second)
	u.tools["watch"] = st
	u.toolUpdate("watch", "streamed output that the fold should not show")

	calls := []uiBlock{
		{Kind: "toolCall", ID: "watch", Name: "bash", Args: map[string]any{"command": "gh run watch 49026338677 --exit-status --interval 15 2>&1 | tail -25"}},
		{Kind: "toolCall", ID: "report", Name: "bash", Args: map[string]any{"command": "python3 report.py"}},
	}
	lines := u.summaryLine(calls, 120)
	plain := make([]string, len(lines))
	for i, line := range lines {
		plain[i] = stripANSI(line)
	}
	if len(plain) != 5 {
		t.Fatalf("folded summary = %d rows, want the summary, its child connector, two running tasks and the trunk between them:\n%s", len(plain), strings.Join(plain, "\n"))
	}
	if !strings.Contains(plain[0], "Running 2 shell commands…") {
		t.Errorf("summary = %q, want the live run count", plain[0])
	}
	if plain[1] != " │  │" {
		t.Errorf("child connector = %q, want the run tree's vertical", plain[1])
	}
	for _, want := range []string{"gh run watch 49026338677", "2m 18s", "15m 00s", "running"} {
		if !strings.Contains(plain[2], want) {
			t.Errorf("running task lost %q:\n%s", want, strings.Join(plain, "\n"))
		}
	}
	if strings.Contains(strings.Join(plain, "\n"), "streamed output") {
		t.Errorf("folded summary showed the running output tail:\n%s", strings.Join(plain, "\n"))
	}
	if plain[3] != " │  │" {
		t.Errorf("task connector = %q, want the trunk between the two children", plain[3])
	}
	if !strings.Contains(plain[4], "python3 report.py") {
		t.Errorf("second running task lost its command:\n%s", strings.Join(plain, "\n"))
	}
}

// A command that has ended is named only by the folded summary's count, not
// by a task row under it.
func TestFoldedSummaryDoesNotShowFinishedCommands(t *testing.T) {
	u := newUIState()
	u.detail = detailFolded
	u.toolStart("report", "bash", "python3 report.py", "", 0, false)
	u.toolEnd("report", false, time.Second, "[exit 0, 1.0s]")

	call := uiBlock{Kind: "toolCall", ID: "report", Name: "bash", Args: map[string]any{"command": "python3 report.py"}}
	lines := u.summaryLine([]uiBlock{call}, 100)
	got := stripANSI(strings.Join(lines, "\n"))
	if strings.Contains(got, "python3 report.py") {
		t.Errorf("folded summary showed a finished command as a task:\n%s", got)
	}
}

// The expanded modes already draw every command row; the running task must not
// be repeated above them.
func TestExpandedSummaryDoesNotRepeatRunningCommand(t *testing.T) {
	u := newUIState()
	u.detail = detailFirst
	u.toolStart("report", "bash", "python3 report.py", "", 0, false)

	call := uiBlock{Kind: "toolCall", ID: "report", Name: "bash", Args: map[string]any{"command": "python3 report.py"}}
	got := stripANSI(strings.Join(u.summaryLine([]uiBlock{call}, 100), "\n"))
	if n := strings.Count(got, "python3 report.py"); n != 1 {
		t.Errorf("expanded summary names the command %d times, want once:\n%s", n, got)
	}
}

func TestCommandDetailPreviewsOnlyTheRunningOutput(t *testing.T) {
	u := newUIState()
	u.toolStart("t", "bash", "python3 report.py", "", 0, false)
	u.toolUpdate("t", "one\ntwo\nthree\nfour")
	call := uiBlock{Kind: "toolCall", ID: "t", Name: "bash", Args: map[string]any{"command": "python3 report.py"}}

	lines := u.commandDetail(call, false, detailFirst, 100, true)
	got := stripANSI(strings.Join(lines, "\n"))
	for _, want := range []string{"two", "three", "four"} {
		if !strings.Contains(got, want) {
			t.Errorf("running command lost output line %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "one") {
		t.Errorf("running command shows more than its last three lines:\n%s", got)
	}

	u.toolEnd("t", false, 2*time.Second, "one\ntwo\nthree\nfour\n[exit 0, 2.0s]")
	lines = u.commandDetail(call, false, detailFirst, 100, true)
	got = stripANSI(strings.Join(lines, "\n"))
	for _, gone := range []string{"one", "two", "three", "four"} {
		if strings.Contains(got, gone) {
			t.Errorf("finished command still shows output line %q:\n%s", gone, got)
		}
	}
	if !strings.Contains(got, "python3 report.py") {
		t.Errorf("finished command lost its row:\n%s", got)
	}
}

func TestCommandDetailDoesNotDuplicateOutputInOutputMode(t *testing.T) {
	u := newUIState()
	u.toolStart("t", "bash", "report.sh", "", 0, false)
	u.toolEnd("t", false, time.Second, "one\ntwo\nthree\nfour\n[exit 0, 1.0s]")
	call := uiBlock{Kind: "toolCall", ID: "t", Name: "bash", Args: map[string]any{"command": "report.sh"}}

	lines := u.commandDetail(call, false, detailOutput, 100, true)
	got := stripANSI(strings.Join(lines, "\n"))
	if strings.Count(got, "four") != 1 {
		t.Fatalf("output mode repeated the tail:\n%s", got)
	}
}

// A command's response hangs from the command's text, past its glyph, so the
// two read as one block whether the command is running, finished or failed.
func TestCommandOutputAlignsWithTheCommandText(t *testing.T) {
	call := uiBlock{Kind: "toolCall", ID: "t", Name: "bash", Args: map[string]any{"command": "python3 report.py"}}
	tests := []struct {
		name   string
		done   bool
		failed bool
		mode   uiDetail
	}{
		{name: "running", mode: detailFirst},
		{name: "finished", done: true, mode: detailOutput},
		{name: "failed", done: true, failed: true, mode: detailFolded},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			u := newUIState()
			u.toolStart("t", "bash", "python3 report.py", "", 0, false)
			if tc.done {
				u.toolEnd("t", tc.failed, time.Second, "one\ntwo\nthree\n[exit 0, 1.0s]")
			} else {
				u.toolUpdate("t", "one\ntwo\nthree")
			}
			lines := u.commandDetail(call, tc.failed, tc.mode, 100, true)
			plain := make([]string, len(lines))
			for i, line := range lines {
				plain[i] = stripANSI(line)
			}
			at := strings.Index(plain[0], "python3 report.py")
			if at < 0 {
				t.Fatalf("command row lost the command: %q", plain[0])
			}
			want := sdktui.VisibleWidth(plain[0][:at])
			if len(plain) < 2 {
				t.Fatalf("command drew no output rows:\n%s", strings.Join(plain, "\n"))
			}
			for _, row := range plain[1:] {
				indent := row[:len(row)-len(strings.TrimLeft(row, " │"))]
				if got := sdktui.VisibleWidth(indent); got != want {
					t.Errorf("output starts at column %d, command text at %d:\n%s", got, want, strings.Join(plain, "\n"))
				}
			}
		})
	}
}

func TestCommandRunningOnlyWhileACommandRowIsLive(t *testing.T) {
	u := newUIState()
	u.toolStart("t", "bash", "sleep 150", "", 0, false)
	if !u.commandRunning() {
		t.Fatal("a running command row was not reported")
	}
	u.toolEnd("t", false, time.Second, "[exit 0, 1.0s]")
	if u.commandRunning() {
		t.Fatal("a finished command row was still reported as running")
	}
}

// A run's commands are children of its summary: a second branch and vertical,
// and every hanging row starts at the command text, past the child branch and
// the glyph. The last child closes the group.
func TestCommandsHangUnderTheRunSummary(t *testing.T) {
	u := newUIState()
	u.detail = detailFirst
	commands := []string{
		"sed -n '510,550p' README.md; echo ====; ls ~/.pig/piglets 2>/dev/null; pig piglet --help 2>&1",
		"gh release view freehand-opencode/v0.1.13 --json assets,tagName,url -q '.tagName, .url, (.assets)'",
		"pig piglet pull --help 2>&1 | head -60",
	}
	calls := make([]uiBlock, 0, len(commands))
	for i, command := range commands {
		id := itoa(i)
		u.toolStart(id, "bash", command, "", 60, true)
		u.toolEnd(id, false, time.Duration(i)*time.Second, "[exit 0, 0.0s]")
		calls = append(calls, uiBlock{Kind: "toolCall", ID: id, Name: "bash", Args: map[string]any{"command": command}})
	}
	lines := u.summaryLine(calls, 120)
	plain := make([]string, len(lines))
	for i, line := range lines {
		plain[i] = stripANSI(line)
	}
	if len(plain) < 4 {
		t.Fatalf("summary = %d rows, want the tree and its hanging metadata:\n%s", len(plain), strings.Join(plain, "\n"))
	}
	if !strings.Contains(plain[0], "Ran 3 shell commands") {
		t.Errorf("summary = %q, want the run count", plain[0])
	}
	if plain[1] != " │  │" {
		t.Errorf("child connector = %q, want the run tree's vertical", plain[1])
	}
	if !strings.HasPrefix(plain[2], " │  ├─ ") {
		t.Errorf("first command = %q, want a child branch", plain[2])
	}
	hanging, trunks := false, 0
	for _, row := range plain {
		if strings.HasPrefix(row, " │  │     ") {
			hanging = true
		}
		if row == " │  │" {
			trunks++
		}
	}
	if !hanging {
		t.Errorf("no command metadata hangs at the command text:\n%s", strings.Join(plain, "\n"))
	}
	if trunks != 3 {
		t.Errorf("trunk rows = %d, want one under the summary and one between each pair of children:\n%s", trunks, strings.Join(plain, "\n"))
	}
	last := plain[len(plain)-1]
	if !strings.HasPrefix(last, " │  ╰─ ") {
		t.Errorf("last row = %q, want the closing child branch", last)
	}
}

// A blank hanging row separates a command (and its metadata) from the output
// it prints, so the command and its response do not read as one block.
func TestCommandOutputHasABlankRowBeforeIt(t *testing.T) {
	for _, last := range []bool{false, true} {
		u := newUIState()
		command := "rg -n 'needle' ."
		u.toolStart("1", "bash", command, "", 0, false)
		u.toolEnd("1", false, time.Second, "out line")
		call := uiBlock{Kind: "toolCall", ID: "1", Name: "bash", Args: map[string]any{"command": command}}
		rows := u.commandDetailRows(call, false, detailOutput, 80, true, last)
		want := "│  │"
		if last {
			want = "│"
		}
		found := false
		for i, row := range rows {
			if !strings.Contains(stripANSI(row), "out line") {
				continue
			}
			found = true
			if i == 0 {
				t.Fatalf("last=%v: output has no command row above it", last)
			}
			if got := strings.TrimSpace(stripANSI(rows[i-1])); got != want {
				t.Fatalf("last=%v: row before the output is %q, want the blank hanging row %q", last, got, want)
			}
		}
		if !found {
			t.Fatalf("last=%v: no output row drawn", last)
		}
	}

	// A running command's streamed tail gets the same separation.
	u := newUIState()
	command := "tail -f log"
	u.toolStart("1", "bash", command, "", 0, false)
	u.toolUpdate("1", "streamed line")
	call := uiBlock{Kind: "toolCall", ID: "1", Name: "bash", Args: map[string]any{"command": command}}
	rows := u.commandDetail(call, false, detailFolded, 80, true)
	for i, row := range rows {
		if strings.Contains(stripANSI(row), "streamed line") {
			if i == 0 || strings.TrimSpace(stripANSI(rows[i-1])) != "│" {
				t.Fatalf("running tail is not separated from its command:\n%s", stripANSI(strings.Join(rows, "\n")))
			}
			return
		}
	}
	t.Fatalf("running command drew no tail:\n%s", stripANSI(strings.Join(rows, "\n")))
}

// A command's first line wraps under the command text instead of losing its
// tail at the right edge.
func TestCommandRowWrapsItsText(t *testing.T) {
	u := newUIState()
	u.detail = detailFolded
	command := "python3 - <<'PY' import json; print('last-token-0123456789') PY"
	u.toolStart("1", "bash", command, "", 0, true)
	u.toolEnd("1", false, time.Second, "[exit 0, 1.0s]")
	call := uiBlock{Kind: "toolCall", ID: "1", Name: "bash", Args: map[string]any{"command": command}}
	rows := u.commandDetail(call, false, detailFolded, 60, true)
	joined := stripANSI(strings.Join(rows, "\n"))
	for _, row := range rows {
		if got := sdktui.VisibleWidth(stripANSI(row)); got > 60 {
			t.Fatalf("row is %d cells, want at most 60: %q", got, stripANSI(row))
		}
	}
	if !strings.Contains(compact(joined), compact(command)) {
		t.Fatalf("command was cut:\n%s", joined)
	}
}

// The commands mode draws the rest of a script, and those lines wrap too: a
// long pattern or path must stay readable.
func TestCommandScriptLinesWrap(t *testing.T) {
	u := newUIState()
	u.detail = detailCommands
	command := "echo first\nrg -n 'a-very-long-pattern' README.md docs extensions | head -40 ending-token-9876543210"
	u.toolStart("1", "bash", command, "", 0, true)
	u.toolEnd("1", false, time.Second, "[exit 0, 1.0s]")
	call := uiBlock{Kind: "toolCall", ID: "1", Name: "bash", Args: map[string]any{"command": command}}
	rows := u.commandDetail(call, false, detailCommands, 60, true)
	joined := stripANSI(strings.Join(rows, "\n"))
	for _, row := range rows {
		if got := sdktui.VisibleWidth(stripANSI(row)); got > 60 {
			t.Fatalf("row is %d cells, want at most 60: %q", got, stripANSI(row))
		}
	}
	if !strings.Contains(compact(joined), compact(strings.Split(command, "\n")[1])) {
		t.Fatalf("script line was cut:\n%s", joined)
	}
}

// Two command rows that both keep their metadata inline leave no hanging row
// to carry the trunk, so a bare trunk row separates the siblings.
func TestAdjacentOneRowCommandsGetATrunkRow(t *testing.T) {
	u := newUIState()
	u.detail = detailFirst
	calls := make([]uiBlock, 0, 2)
	for i, command := range []string{"git status --short", "rg -n 'tree' ."} {
		id := itoa(i)
		u.toolStart(id, "bash", command, "", 0, false)
		u.toolEnd(id, false, time.Second, "[exit 0, 1.0s]")
		calls = append(calls, uiBlock{Kind: "toolCall", ID: id, Name: "bash", Args: map[string]any{"command": command}})
	}
	lines := u.summaryLine(calls, 120)
	plain := make([]string, len(lines))
	for i, line := range lines {
		plain[i] = stripANSI(line)
	}
	if len(plain) != 5 {
		t.Fatalf("summary = %d rows, want the tree and the trunk between the commands:\n%s", len(plain), strings.Join(plain, "\n"))
	}
	if plain[1] != " │  │" || plain[3] != " │  │" {
		t.Errorf("trunks = %q, %q; want one under the summary and one between the commands:\n%s", plain[1], plain[3], strings.Join(plain, "\n"))
	}
}
