package freehandui

// This file is the whole contract between the thread UI and whatever harness
// supplies its numbers. Nothing here reads a FreeHand transcript or calls a
// harness type: a piglet may keep its context, prompt and tools wherever it
// likes, and only has to say what the footer should show.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// The event-bus channels a harness can publish on. They are optional: without
// a publisher the footer reads PiG's own context usage and adds up the cost of
// the session's usage, and the thread is replayed from PiG's branch.
//
// HUDChannel carries a snapshot of the running totals:
//
//	{"cost": 0.0123, "last": 9018.0, "estimate": 2510.0}
//
// "last" is the prompt tokens of the request that just ran. "estimate" is an
// approximate count right after a harness rewrote the context; when present it
// wins over "last" and the footer marks it with ≈. Both may be omitted.
// A harness that keeps its own cost should publish it on every change.
//
// RequestChannel is emitted once when the UI opens, so a harness that started
// before it can answer immediately instead of waiting for the next turn.
//
// NoteChannel carries a string shown between turns as a dim ◆ note. It is for
// things the person should see but the model did not say, such as a context
// rewrite that succeeded or a transcript that could not be parsed.
const (
	HUDChannel     = "freehand-ui/hud"
	RequestChannel = "freehand-ui/hud/request"
	NoteChannel    = "freehand-ui/note"
)

// The original FreeHand rig's channel names. Listening on them lets this UI
// drop into that rig unchanged; new harnesses should publish on the names
// above.
const (
	legacyHUDChannel     = "freehand/hud"
	legacyRequestChannel = "freehand/hud/request"
	legacyNoteChannel    = "freehand/note"
)

func stringValue(value any) string {
	text, _ := value.(string)
	return text
}

func mapValue(value any) map[string]any {
	m, _ := value.(map[string]any)
	return m
}

func numberValue(value any) (float64, bool) {
	switch number := value.(type) {
	case float64:
		return number, true
	case float32:
		return float64(number), true
	case int:
		return float64(number), true
	case int64:
		return float64(number), true
	case json.Number:
		parsed, err := number.Float64()
		return parsed, err == nil
	}
	return 0, false
}

func numberOrZero(value any) float64 {
	number, _ := numberValue(value)
	return number
}

// cwdPath joins a requested directory onto the session's and expands a leading
// ~, without looking at the filesystem. A command's cwd is shown relative to
// the session; this is the same rule the tool used to resolve it.
func cwdPath(session, requested string) (string, error) {
	requested = strings.TrimSpace(requested)
	if requested == "" {
		return session, nil
	}
	if requested == "~" || strings.HasPrefix(requested, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("cwd %q: %v", requested, err)
		}
		requested = filepath.Join(home, strings.TrimPrefix(requested, "~"))
	}
	directory := requested
	if !filepath.IsAbs(directory) {
		directory = filepath.Join(session, directory)
	}
	return filepath.Clean(directory), nil
}
