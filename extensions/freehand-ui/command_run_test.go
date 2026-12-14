package freehandui

import (
	"strings"
	"testing"
	"time"
)

func TestCommandRunBashMeta(t *testing.T) {
	run := commandRun{
		Name:    "bash",
		Command: "go test ./...",
		Done:    true,
		Result:  "FAIL\n[exit 1, 2.0s]",
	}
	command, cwd := run.display("/repo")
	if command != "go test ./..." || cwd != "" {
		t.Fatalf("display = %q, %q; want the command and the session directory", command, cwd)
	}
	meta := run.meta("/repo")
	if meta.Took != "2.0s" || meta.Ending != "1" {
		t.Errorf("meta = %+v; want a 2.0s run ending 1", meta)
	}
	if meta.StatusRole != "error" || meta.Failed {
		t.Errorf("meta = %+v; a non-zero exit colours the status but is not a tool failure", meta)
	}
}

func TestNestedCallsFromCodemodeDetails(t *testing.T) {
	calls := nestedCallsFromDetails(map[string]any{"calls": []any{
		map[string]any{
			"id": "c/1", "name": "bash", "args": `{"command":"fd -d 1 ."}`,
			"status": "ok", "durationMs": 1500.0,
		},
		map[string]any{
			"id": "c/2", "name": "bash", "args": `{"command":"rg nope"}`,
			"status": "error", "durationMs": 200.0, "error": "Tool failed",
		},
		map[string]any{"id": "c/3", "status": "ok"},
	}})
	if len(calls) != 2 {
		t.Fatalf("calls = %d, want the two named tools", len(calls))
	}
	if calls[0].Name != "bash" || calls[0].Status != "ok" || calls[0].Duration != 1500*time.Millisecond || !calls[0].HasTime {
		t.Errorf("first call = %+v, want a successful 1.5s bash", calls[0])
	}
	if got := calls[0].detail(); got != "fd -d 1 ." {
		t.Errorf("bash detail = %q, want the command", got)
	}
	if calls[1].Status != "error" || calls[1].Error != "Tool failed" {
		t.Errorf("second call = %+v, want the failed call's error", calls[1])
	}
	if glyph, role, word := calls[1].statusParts(); glyph != "✗" || role != "error" || word != "failed" {
		t.Errorf("error status = %q, %q, %q; want the failed mark", glyph, role, word)
	}
}

func TestCommandRunCodemodeFailure(t *testing.T) {
	run := commandRun{
		Name: "codemode",
		Result: "Script failed\nWall time 0.1 seconds\nOutput:\n\n" +
			"Script error:\nTypeError: nope",
		Done: true,
	}
	body, ok, status := run.parts()
	if ok || status != "failed · 0.1s" {
		t.Errorf("parts = %q, %v, %q; want a failed 0.1s script", body, ok, status)
	}
	meta := run.meta("/repo")
	if !meta.Failed || meta.StatusRole != "error" {
		t.Errorf("meta = %+v; want a failed script", meta)
	}
	if !strings.Contains(body, "Script error:") {
		t.Errorf("body lost the error tail: %q", body)
	}
}

func TestCommandRunMetaNamesALeadingCd(t *testing.T) {
	run := commandRun{
		Name:    "bash",
		Command: "cd extensions/freehand && go test ./...",
		Done:    true,
		Result:  "[exit 0, 1.0s]",
	}
	meta := run.meta("/repo")
	if meta.Cwd != "extensions/freehand" {
		t.Errorf("cwd = %q, want extensions/freehand", meta.Cwd)
	}
	if command, _ := run.display("/repo"); command != "go test ./..." {
		t.Errorf("display = %q, want the command after the cd", command)
	}
	if meta.Took != "1.0s" || meta.StatusRole != "dim" {
		t.Errorf("meta = %+v; want a successful 1.0s run", meta)
	}
}

func TestCommandRunMetaCarriesTheTimeout(t *testing.T) {
	run := commandRun{
		Name:       "bash",
		Done:       true,
		HasTimeout: true,
		Timeout:    120,
		Duration:   58 * time.Second,
		Result:     "timed out\n[exit 124, 120.0s]",
	}
	meta := run.meta("/repo")
	if meta.Timeout != "2m 00s" {
		t.Errorf("timeout = %q, want 2m 00s", meta.Timeout)
	}
	if meta.Took != "120.0s" {
		t.Errorf("took = %q, want the result's wall time", meta.Took)
	}
}

func TestCommandRunMetaCountsTheRunningClock(t *testing.T) {
	run := commandRun{
		Name:    "bash",
		Command: "sleep 150",
		Started: time.Now().Add(-5 * time.Second),
		Result:  "",
	}
	meta := run.meta("/repo")
	took, err := time.ParseDuration(meta.Took)
	if err != nil {
		t.Fatalf("took = %q, want a duration: %v", meta.Took, err)
	}
	if took < 5*time.Second || took >= 7*time.Second {
		t.Errorf("took = %q, want about five seconds", meta.Took)
	}
	if meta.StatusRole != "accent" {
		t.Errorf("status role = %q, want accent for a running command", meta.StatusRole)
	}
}
