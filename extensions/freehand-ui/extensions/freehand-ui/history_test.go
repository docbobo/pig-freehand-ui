package freehandui

import (
	"testing"

	sdk "github.com/Pi-in-Go/PiG/extensions/sdk"
)

func TestMessageFromBranchKeepsThinkingProseAndCalls(t *testing.T) {
	m := messageFromBranch(sdk.BranchEntry{
		Type:     "message",
		Role:     "assistant",
		Thinking: "look first",
		Content:  "I will list the files.",
		ToolCalls: []sdk.ToolCallInfo{{
			ID: "c1", Name: "bash", Args: "{\"command\":\"fd -d 1\",\"timeout_s\":120}",
		}},
	})
	if len(m.Blocks) != 3 {
		t.Fatalf("blocks = %d, want thinking, prose and a call", len(m.Blocks))
	}
	if m.Blocks[0].Kind != "thinking" || m.Blocks[0].Text != "look first" {
		t.Errorf("first block = %+v, want thinking", m.Blocks[0])
	}
	if m.Blocks[1].Kind != "text" || m.Blocks[1].Text != "I will list the files." {
		t.Errorf("second block = %+v, want prose", m.Blocks[1])
	}
	call := m.Blocks[2]
	if call.Kind != "toolCall" || call.ID != "c1" || call.Name != "bash" {
		t.Fatalf("third block = %+v, want the bash call", call)
	}
	if got := stringValue(call.Args["command"]); got != "fd -d 1" {
		t.Errorf("command = %q, want the parsed argument", got)
	}
}

func TestMessageFromBranchToolResult(t *testing.T) {
	m := messageFromBranch(sdk.BranchEntry{
		Type:       "message",
		Role:       "toolResult",
		ToolCallID: "c1",
		Content:    "[exit 0, 0.0s]",
	})
	if m.Role != "toolResult" || m.ToolCall != "c1" || messageText(m) != "[exit 0, 0.0s]" {
		t.Errorf("result = %+v, want the call's text result", m)
	}
	failed := messageFromBranch(sdk.BranchEntry{
		Type: "message", Role: "toolResult", ToolCallID: "c2",
		Content: "[exit 2, 0.1s]",
	})
	if !failed.Failed {
		t.Error("a non-zero exit did not mark the result failed")
	}
}

func TestToolArgumentsAcceptsObjectAndJSONString(t *testing.T) {
	for _, raw := range []string{
		"{\"command\":\"ls\"}",
		"\"{\\\"command\\\":\\\"ls\\\"}\"",
	} {
		args := toolArguments(raw)
		if got := stringValue(args["command"]); got != "ls" {
			t.Errorf("toolArguments(%s) command = %q, want ls", raw, got)
		}
	}
	if args := toolArguments("not json"); args != nil {
		t.Errorf("toolArguments(garbage) = %v, want nil", args)
	}
}

func TestPriceUsageUsesModelRates(t *testing.T) {
	info := &sdk.ModelInfo{
		InputCostPer1M:      3,
		OutputCostPer1M:     15,
		CacheReadCostPer1M:  0.3,
		CacheWriteCostPer1M: 3.75,
	}
	usage := map[string]any{
		"input": 1_000_000.0, "output": 1_000_000.0,
		"cacheRead": 1_000_000.0, "cacheWrite": 1_000_000.0,
	}
	if got := priceUsage(info, usage); got != 22.05 {
		t.Errorf("price = %v, want 22.05", got)
	}
	if got := priceUsage(nil, usage); got != 0 {
		t.Errorf("price without a model = %v, want 0", got)
	}
}
