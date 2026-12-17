// Package freehandui draws FreeHand's face on PiG: the full-screen thread,
// the one-line footer and the prompt chrome. It owns no prompt, context or
// tool. The host's own events build the thread, PiG's branch replays it, and
// an optional event-bus publisher may supply a harness's context and cost.
package freehandui

import (
	"os"
	"runtime"
	"sync"

	sdk "github.com/Pi-in-Go/PiG/extensions/sdk"
)

const extensionName = "freehand-ui"

// The event-bus contract is in contract.go. A harness that keeps its own
// context can publish its totals and notes there; without one the UI answers
// from PiG's branch and context usage.

// uiHost holds the UI for the current session. The overlay is rebuilt on every
// session_start, and the event handlers registered once in the factory read it
// through the host.
type uiHost struct {
	mu sync.Mutex
	u  *uiState
}

func (h *uiHost) get() *uiState {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.u
}

func (h *uiHost) set(u *uiState) {
	h.mu.Lock()
	h.u = u
	h.mu.Unlock()
}

// Extension is the conventional PiG Go factory.
func Extension() *sdk.Extension {
	e := sdk.New(extensionName)
	host := &uiHost{}

	// A harness that tracks its own context can publish the footer's figures
	// and notes here. A session without a host (the extension's own tests) has
	// no bus; there is then nothing to subscribe to.
	hud := func(ctx sdk.Context, data any) error {
		u := host.get()
		if u == nil {
			return nil
		}
		u.applyHUD(data)
		u.installFooter(ctx)
		u.touch()
		return nil
	}
	note := func(_ sdk.Context, data any) error {
		u := host.get()
		if u == nil {
			return nil
		}
		u.applyNote(stringValue(data))
		return nil
	}
	for _, channel := range []string{HUDChannel, legacyHUDChannel} {
		_, _ = e.Events().On(channel, hud)
	}
	for _, channel := range []string{NoteChannel, legacyNoteChannel} {
		_, _ = e.Events().On(channel, note)
	}

	e.OnSessionStart(func(ctx sdk.Context, _ map[string]any) (any, error) {
		if ctx.Mode() != "tui" || !ctx.HasUI() {
			return nil, nil
		}
		u := newUIState()
		host.set(u)
		u.start(ctx)
		u.installFooter(ctx)
		// Ask a publisher for its totals now rather than waiting for the
		// first turn.
		for _, channel := range []string{RequestChannel, legacyRequestChannel} {
			_ = ctx.Events().Emit(channel, nil)
		}
		return nil, nil
	})

	e.OnEvent(sdk.EventSessionTree, func(ctx sdk.Context, _ map[string]any) (any, error) {
		if u := host.get(); u != nil {
			// The tree moved the branch; replay what the host now holds. A
			// scroll left from the old view would otherwise point into it.
			u.loadBranchIfIdle(ctx)
			u.installFooter(ctx)
			u.scrollToTail()
		}
		return nil, nil
	})

	// A compaction rewrites the branch head. Replaying keeps the thread in
	// step with the context the next request will carry.
	e.OnEvent(sdk.EventSessionCompact, func(ctx sdk.Context, _ map[string]any) (any, error) {
		if u := host.get(); u != nil {
			u.loadBranchIfIdle(ctx)
			u.installFooter(ctx)
		}
		return nil, nil
	})

	// PiG's fullscreen exit prints its own transcript, which under the overlay
	// is the host UI rather than FreeHand's thread. This handler writes
	// FreeHand's thread to the restored terminal before PiG prints the resume
	// hint, replacing that transcript when the host printed one.
	e.OnSessionShutdown(func(ctx sdk.Context, data map[string]any) (any, error) {
		if ctx.Mode() != "tui" || !ctx.HasUI() || stringValue(data["reason"]) != "quit" {
			return nil, nil
		}
		u := host.get()
		if u == nil {
			return nil, nil
		}
		// PiG prints its transcript as it leaves fullscreen unless the user
		// chose the resume-hint exit; FreeHand's dump replaces that output.
		replace := true
		if settings, err := ctx.GetSettings(); err == nil {
			if output, _ := settings["fullscreenExitOutput"].(string); output == "resume-hint" {
				replace = false
			}
		}
		// The host copies an extension's stdout on its own goroutine, so a
		// frame written there could land after PiG's resume line. The terminal
		// itself is ordered; a fused extension must not touch the process's
		// stdout, and a run without a terminal has nowhere to print.
		if tty := openExitTerminal(); tty != nil {
			defer tty.Close()
			_ = u.writeExitDump(tty, replace)
		}
		return nil, nil
	})

	registerPromptArrow(e)
	registerUIEvents(e, host)
	registerInputEvent(e, host)
	registerUIPromptEvents(e, host)
	return e
}

// registerUIPromptEvents steps aside for a native selector. Pi's selectors —
// the session tree, model picker, session picker — take the editor slot, so a
// full-screen overlay would cover them. They are reported as ui_prompt scopes:
// hide the overlay while one is open, and put it back on the prompt's end.
func registerUIPromptEvents(e *sdk.Extension, host *uiHost) {
	e.OnEvent(sdk.EventUIPromptStart, func(_ sdk.Context, data map[string]any) (any, error) {
		if u := host.get(); u != nil && nativePrompt(data) {
			u.setNativePromptOpen(true)
		}
		return nil, nil
	})
	e.OnEvent(sdk.EventUIPromptEnd, func(ctx sdk.Context, data map[string]any) (any, error) {
		if u := host.get(); u != nil && nativePrompt(data) {
			u.setNativePromptOpen(false)
			u.refreshEmptyPrompt(ctx)
		}
		return nil, nil
	})
}

// nativePrompt reports a dialog that takes the editor slot. A custom prompt is
// an overlay like this one (this one, when it mounts), which must not hide
// itself.
func nativePrompt(data map[string]any) bool {
	return stringValue(data["kind"]) != "custom"
}

// registerInputEvent paints the user's prompt when the host takes a
// submission. The user message itself is reported only after
// before_agent_start has run — model setup, extension hooks and context
// capture — which can take seconds on a slow provider, and the editor's Enter
// cannot see the command an autocomplete selection resolves to. The input
// event carries the resolved text at submit time.
func registerInputEvent(e *sdk.Extension, host *uiHost) {
	e.OnEvent(sdk.EventInput, func(_ sdk.Context, data map[string]any) (any, error) {
		if u := host.get(); u != nil {
			u.inputSubmitted(stringValue(data["text"]), stringValue(data["source"]), stringValue(data["streamingBehavior"]))
		}
		return nil, nil // let the agent take the input
	})
}

// applyHUD records a harness's running totals for the footer. A payload
// without "cost" leaves the session's calculated cost alone, and a payload
// with one makes that figure authoritative for the rest of the session.
func (u *uiState) applyHUD(data any) {
	m := mapValue(data)
	if m == nil {
		return
	}
	cost, hasCost := numberValue(m["cost"])
	u.mu.Lock()
	if hasCost {
		u.cost, u.hudCost = cost, true
	}
	u.lastContextTokens = floatPointer(m["last"])
	u.contextEst = floatPointer(m["estimate"])
	u.mu.Unlock()
}

func floatPointer(value any) *float64 {
	if value == nil {
		return nil
	}
	number, ok := numberValue(value)
	if !ok {
		return nil
	}
	return &number
}

// openExitTerminal opens the controlling terminal for the final dump. It is
// nil in a run that has none, such as a remote view with no local tty.
func openExitTerminal() *os.File {
	if tty, err := os.OpenFile("/dev/tty", os.O_WRONLY, 0); err == nil {
		return tty
	}
	if runtime.GOOS == "windows" {
		if tty, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0); err == nil {
			return tty
		}
	}
	return nil
}
