package freehandui

import (
	"strings"
	"testing"
	"time"
)

func TestBuiltinToolProfiles(t *testing.T) {
	tests := []struct {
		name    string
		args    map[string]any
		kind    string
		primary string
		glyph   string
	}{
		{"bash", map[string]any{"command": "rg foo"}, "search", "rg foo", glyphSearch},
		{"bash", map[string]any{"command": "ls -la"}, "list", "ls -la", glyphList},
		{"bash", map[string]any{"command": "go test ./..."}, "run", "go test ./...", glyphRun},
		{"powershell", map[string]any{"command": "Get-ChildItem"}, "run", "Get-ChildItem", glyphRun},
		{"codemode", map[string]any{"code": "return 1"}, "script", "return 1", glyphScript},
		{"read", map[string]any{"path": "main.go"}, "read", "main.go", glyphRead},
		{"edit", map[string]any{"path": "main.go"}, "edit", "main.go", glyphEdit},
		{"write", map[string]any{"path": "out.txt"}, "write", "out.txt", glyphWrite},
		{"grep", map[string]any{"pattern": "needle"}, "search", "needle", glyphSearch},
		{"find", map[string]any{"pattern": "*.go"}, "search", "*.go", glyphSearch},
		{"ls", map[string]any{}, "list", ".", glyphList},
	}
	for _, tc := range tests {
		p := toolProfileFor(tc.name, tc.args)
		if !toolIsRow(p) {
			t.Errorf("%s is not a row tool", tc.name)
		}
		primary := toolPrimary(p, tc.args)
		if got := profileKind(p, primary); got != tc.kind {
			t.Errorf("%s kind = %q, want %q", tc.name, got, tc.kind)
		}
		if primary != tc.primary {
			t.Errorf("%s primary = %q, want %q", tc.name, primary, tc.primary)
		}
		if got := toolGlyph(p, tc.args, primary); got != tc.glyph {
			t.Errorf("%s glyph = %q, want %q", tc.name, got, tc.glyph)
		}
	}
}

func TestUnknownToolsAreInferredFromArguments(t *testing.T) {
	tests := []struct {
		name    string
		args    map[string]any
		kind    string
		primary string
		row     bool
	}{
		{"apply_patch", map[string]any{"path": "a.go"}, "edit", "a.go", true},
		{"write_file", map[string]any{"path": "a.go"}, "write", "a.go", true},
		{"list_dir", map[string]any{"path": "."}, "list", ".", true},
		{"web_search", map[string]any{"query": "pigs"}, "search", "pigs", true},
		{"shell", map[string]any{"command": "echo hi"}, "run", "echo hi", true},
		{"script_runner", map[string]any{"code": "return 1"}, "script", "return 1", true},
		{"mystery", map[string]any{"x": 1}, "tool", "", false},
	}
	for _, tc := range tests {
		p := toolProfileFor(tc.name, tc.args)
		if toolIsRow(p) != tc.row {
			t.Errorf("%s row = %v, want %v", tc.name, toolIsRow(p), tc.row)
		}
		if !tc.row {
			continue
		}
		primary := toolPrimary(p, tc.args)
		if got := profileKind(p, primary); got != tc.kind {
			t.Errorf("%s kind = %q, want %q", tc.name, got, tc.kind)
		}
		if primary != tc.primary {
			t.Errorf("%s primary = %q, want %q", tc.name, primary, tc.primary)
		}
	}
}

func TestStructuredToolsFoldIntoTheRunSummary(t *testing.T) {
	u := newUIState()
	u.detail = detailFolded
	u.applyToolStartArgs("r1", "read", map[string]any{"path": "a.go"})
	u.applyToolEnd("r1", false, time.Second, "package main"+"\n", nil)
	u.applyToolStartArgs("r2", "read", map[string]any{"path": "b.go"})
	u.applyToolEnd("r2", false, time.Second, "package other"+"\n", nil)
	u.applyToolStartArgs("e1", "edit", map[string]any{"path": "a.go"})
	u.applyToolEnd("e1", false, time.Second, "edited", nil)
	u.applyToolStartArgs("w1", "write", map[string]any{"path": "out.txt"})
	u.applyToolEnd("w1", false, time.Second, "written", nil)
	u.applyToolStartArgs("g1", "grep", map[string]any{"pattern": "needle"})
	u.applyToolEnd("g1", false, time.Second, "a.go:1:needle", nil)

	calls := []uiBlock{
		{Kind: "toolCall", ID: "r1", Name: "read", Args: map[string]any{"path": "a.go"}},
		{Kind: "toolCall", ID: "r2", Name: "read", Args: map[string]any{"path": "b.go"}},
		{Kind: "toolCall", ID: "e1", Name: "edit", Args: map[string]any{"path": "a.go"}},
		{Kind: "toolCall", ID: "w1", Name: "write", Args: map[string]any{"path": "out.txt"}},
		{Kind: "toolCall", ID: "g1", Name: "grep", Args: map[string]any{"pattern": "needle"}},
	}
	got := stripANSI(strings.Join(u.summaryLine(calls, 120), "\n"))
	want := "Searched for 1 pattern, read 2 files, edited 1 file, wrote 1 file"
	if !strings.Contains(got, want) {
		t.Fatalf("summary = %q, want %q", got, want)
	}
	if strings.Contains(got, "a.go") {
		t.Errorf("folded summary drew a finished file row: %s", got)
	}

	u.detail = detailFirst
	got = stripANSI(strings.Join(u.summaryLine(calls, 120), "\n"))
	for _, wantRow := range []string{glyphSearch + "needle", glyphRead + "a.go", glyphEdit + "a.go", glyphWrite + "out.txt"} {
		if !strings.Contains(got, wantRow) {
			t.Errorf("expanded run lost row %q: %s", wantRow, got)
		}
	}
}

func TestReadOutputHighlightsByPath(t *testing.T) {
	u := newUIState()
	u.applyToolStartArgs("r", "read", map[string]any{"path": "main.go"})
	u.applyToolEnd("r", false, time.Second, "package main"+"\nfunc main() {}", nil)
	call := uiBlock{Kind: "toolCall", ID: "r", Name: "read", Args: map[string]any{"path": "main.go"}}

	got := stripANSI(strings.Join(u.commandDetail(call, false, detailOutput, 100, true), "\n"))
	if !strings.Contains(got, "func main()") {
		t.Errorf("output mode lost the read file: %s", got)
	}
	if lang := responseLanguage("package main", call); lang != "go" {
		t.Errorf("read response language = %q, want go", lang)
	}
	if lang := responseLanguage("package main", uiBlock{Name: "bash", Args: map[string]any{"command": "cat main.go"}}); lang != "go" {
		t.Errorf("cat response language = %q, want go", lang)
	}
}

func TestExitLineOnlyFailsShellLikeResults(t *testing.T) {
	if exitLineFailed("read", "note"+"\n[exit 1, 2s]") {
		t.Error("a read result with an exit-looking line was marked failed")
	}
	if !exitLineFailed("bash", "out"+"\n[exit 1, 2s]") {
		t.Error("a bash result with exit 1 was not marked failed")
	}
	m := uiMessageFromMap(map[string]any{
		"role":       "toolResult",
		"toolCallId": "r1",
		"toolName":   "read",
		"content":    []any{map[string]any{"type": "text", "text": "[exit 1, 2s]"}},
	})
	if m.Failed {
		t.Error("a tool result for read was marked failed by its text")
	}
}

func TestRegisteredToolProfileDrawsTheTool(t *testing.T) {
	RegisterToolProfile("sql", ToolProfile{
		Kind: "search", Glyph: "SQL  ", Primary: "query", Result: ResultPlain,
	})
	t.Cleanup(func() { RegisterToolProfile("sql", ToolProfile{}) })

	u := newUIState()
	u.detail = detailFirst
	u.applyToolStartArgs("q", "sql", map[string]any{"query": "select 1"})
	u.applyToolEnd("q", false, time.Second, "1", nil)
	call := uiBlock{Kind: "toolCall", ID: "q", Name: "sql", Args: map[string]any{"query": "select 1"}}

	summary := stripANSI(strings.Join(u.summaryLine([]uiBlock{call}, 100), "\n"))
	if !strings.Contains(summary, "Searched for 1 pattern") || !strings.Contains(summary, "SQL  select 1") {
		t.Errorf("registered tool was not drawn as a search row: %s", summary)
	}
}

func TestNestedCallDetailUsesTheToolProfile(t *testing.T) {
	cases := map[string]string{
		"bash":     "{\"command\":\"fd -d 1 .\"}",
		"read":     "{\"path\":\"a.go\"}",
		"grep":     "{\"pattern\":\"needle\"}",
		"codemode": "{\"code\":\"return 1\"}",
	}
	want := map[string]string{
		"bash":     "fd -d 1 .",
		"read":     "a.go",
		"grep":     "needle",
		"codemode": "return 1",
	}
	for name, args := range cases {
		if got := (nestedCall{Name: name, Args: args}).detail(); got != want[name] {
			t.Errorf("nested %s detail = %q, want %q", name, got, want[name])
		}
	}
	if got := (nestedCall{Name: "mystery", Args: "{\"x\":1}"}).detail(); got != "{\"x\":1}" {
		t.Errorf("generic nested detail = %q, want its arguments", got)
	}
}
