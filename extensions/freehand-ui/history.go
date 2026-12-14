package freehandui

// The thread starts from PiG's own session branch. There is no harness file to
// replay and no second copy of the conversation: a resumed session, a tree
// switch and a compaction all read the same entries the host drew before the
// overlay existed. A harness that keeps its context somewhere else is free to
// do so; this UI only needs the messages the host has already recorded.

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	sdk "github.com/Pi-in-Go/PiG/extensions/sdk"
)

// loadBranch replaces the thread with the current session branch.
func (u *thread) loadBranch(ctx sdk.Context) {
	branch, err := ctx.GetBranch()
	if err != nil {
		return
	}
	stamps := entryTimestamps(ctx)
	u.mu.Lock()
	defer u.mu.Unlock()
	u.turns, u.tools, u.streaming = nil, map[string]commandRun{}, nil
	u.pending = 0

	var turnStart, turnEnd time.Time
	finish := func() {
		if t := u.currentTurn(); !turnStart.IsZero() && (t.HasUser || len(t.Messages) > 0) {
			t.Done = true
			if !turnEnd.IsZero() && turnEnd.After(turnStart) {
				t.Took = turnEnd.Sub(turnStart)
			}
		}
		turnStart, turnEnd = time.Time{}, time.Time{}
	}

	for _, entry := range branch {
		if entry.Type != "message" {
			continue
		}
		stamp := stamps[entry.ID]
		switch entry.Role {
		case "user":
			if !turnStart.IsZero() {
				finish()
			}
			if stamp.IsZero() {
				stamp = time.Now()
			}
			turnStart, turnEnd = stamp, stamp
			u.addUserLocked(entry.Content)
		case "assistant":
			if turnStart.IsZero() {
				turnStart = stamp
			}
			if !stamp.IsZero() {
				turnEnd = stamp
			}
			u.addMessageLocked(messageFromBranch(entry))
		case "toolResult":
			if !stamp.IsZero() {
				turnEnd = stamp
			}
			u.addMessageLocked(messageFromBranch(entry))
		}
	}
	finish()
	// A call whose result never reached the branch was interrupted; it should
	// not keep a clock running years after the session.
	for id, st := range u.tools {
		if !st.Done {
			st.Done = true
			u.tools[id] = st
		}
	}
}

// messageFromBranch turns one session entry into the shape the thread draws.
// The branch flattens thinking, prose and tool calls into separate fields, so
// the replay walks them in that order: thinking, prose, then the calls.
func messageFromBranch(entry sdk.BranchEntry) uiMessage {
	m := uiMessage{Role: entry.Role, ToolCall: entry.ToolCallID, Failed: entry.IsError}
	if entry.Role == "toolResult" {
		if entry.Content != "" {
			m.Blocks = []uiBlock{{Kind: "text", Text: entry.Content}}
			if match := bashExit.FindStringSubmatch(entry.Content); len(match) == 2 {
				if code, err := strconv.Atoi(match[1]); err == nil && code != 0 {
					m.Failed = true
				}
			}
		}
		return m
	}
	if strings.TrimSpace(entry.Thinking) != "" {
		m.Blocks = append(m.Blocks, uiBlock{Kind: "thinking", Text: entry.Thinking})
	}
	if entry.Content != "" {
		m.Blocks = append(m.Blocks, uiBlock{Kind: "text", Text: entry.Content})
	}
	for _, call := range entry.ToolCalls {
		m.Blocks = append(m.Blocks, uiBlock{
			Kind: "toolCall",
			ID:   call.ID,
			Name: call.Name,
			Args: toolArguments(call.Args),
		})
	}
	return m
}

// toolArguments is a branch's tool arguments as the map the thread expects.
// A provider may store them as an object or as the JSON text of one.
func toolArguments(raw string) map[string]any {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var args map[string]any
	if json.Unmarshal([]byte(raw), &args) == nil {
		return args
	}
	// A string that holds JSON is how some providers stream arguments.
	var text string
	if json.Unmarshal([]byte(raw), &text) == nil {
		if json.Unmarshal([]byte(text), &args) == nil {
			return args
		}
	}
	return nil
}

// entryTimestamps maps session entry ids to their timestamps. The branch type
// keeps the message, not the log envelope, so this is the one field the replay
// reads from the raw entries. Missing timestamps leave a turn "Done" instead of
// inventing a duration.
func entryTimestamps(ctx sdk.Context) map[string]time.Time {
	raw, err := ctx.GetEntries()
	if err != nil {
		return nil
	}
	stamps := make(map[string]time.Time, len(raw))
	for _, line := range raw {
		var entry map[string]any
		if json.Unmarshal(line, &entry) != nil {
			continue
		}
		id := stringValue(entry["id"])
		stampText := stringValue(entry["timestamp"])
		if id == "" || stampText == "" {
			continue
		}
		if stamp, err := time.Parse(time.RFC3339Nano, stampText); err == nil {
			stamps[id] = stamp
		}
	}
	return stamps
}

// loadBranchIfIdle reloads history unless a request is running: the live
// events own the newest turn then, and replaying it would draw it twice.
func (u *uiState) loadBranchIfIdle(ctx sdk.Context) bool {
	if u.thread.isRunning() {
		return false
	}
	u.thread.loadBranch(ctx)
	u.setSessionCost(ctx)
	u.touch()
	return true
}
