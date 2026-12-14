package freehandui

import (
	"strings"
	"testing"
)

func TestEditorRowsFollowsWrappingAndTheVisibleWindow(t *testing.T) {
	if got := editorRows("", 60, 5); got != 1 {
		t.Fatalf("empty editor rows = %d, want 1", got)
	}
	if got := editorRows("a\nb\nc", 60, 5); got != 3 {
		t.Fatalf("three lines = %d, want 3", got)
	}
	if got := editorRows(strings.Repeat("x", 120), 60, 5); got != 2 {
		t.Fatalf("120 cells at width 60 = %d rows, want 2", got)
	}
	if got := editorRows(strings.Repeat("x", 60*20), 60, 9); got != 9 {
		t.Fatalf("long prompt = %d rows, want the 9-row window", got)
	}
}

func TestCompletionRowsAreReserved(t *testing.T) {
	cases := map[string]int{
		"":                0,
		"hello @mai":      9,
		"/":               6,
		"/help":           6,
		"/help topic":     0,
		"mail me @ lunch": 0,
	}
	for text, want := range cases {
		if got := completionRows(text); got != want {
			t.Errorf("completionRows(%q) = %d, want %d", text, got, want)
		}
	}
}

func TestBracketedPasteBody(t *testing.T) {
	cases := []struct {
		data string
		body string
		ok   bool
	}{
		{"\x1b[200~line one\rline two\x1b[201~", "line one\rline two", true},
		{"\x1b[200~\x1b[201~", "", true},
		{"a", "", false},
		{"\x1b[200~unterminated", "", false},
	}
	for _, tc := range cases {
		body, ok := bracketedPasteBody(tc.data)
		if body != tc.body || ok != tc.ok {
			t.Errorf("bracketedPasteBody(%q) = %q, %v; want %q, %v", tc.data, body, ok, tc.body, tc.ok)
		}
	}
}

func TestPasteReservesTheEditorsRows(t *testing.T) {
	// Three pasted lines into an empty editor: three content rows and the
	// dock's borders and footer.
	if got := pasteDockRows("", "line one\rline two\rline three", 100, 30); got != 6 {
		t.Errorf("three-line paste rows = %d, want 6", got)
	}
	// Appending keeps the line count of a paste inserted at the cursor.
	if got := pasteDockRows("hello", "one\ntwo", 100, 30); got != 5 {
		t.Errorf("paste after text rows = %d, want 5", got)
	}
	// A block taller than the editor's window is capped like the editor.
	if got := pasteDockRows("", strings.Repeat("x", 100*20), 100, 30); got != 12 {
		t.Errorf("long paste rows = %d, want the 9-row window plus the dock", got)
	}
}

// Render runs while the host is blocked waiting for the frame, so a host call
// from it would wait for a loop that waits for Render. The dock must come from
// the poller, never from inside Render.

func TestDockEstimateFollowsTheEditorText(t *testing.T) {
	d := dock{rows: 4}
	if _, changed := d.estimate(7); !changed || d.rows != 7 {
		t.Fatalf("estimate(7) = %d, want a change to 7", d.rows)
	}
	if _, changed := d.estimate(3); !changed || d.rows != 3 {
		t.Fatalf("estimate(3) = %d, want a change to 3", d.rows)
	}
	if _, changed := d.estimate(3); changed {
		t.Error("an unchanged estimate counted as a change")
	}
	if _, changed := d.grow(2); changed || d.rows != 3 {
		t.Fatalf("grow(2) changed the dock to %d", d.rows)
	}
	if _, changed := d.grow(5); !changed || d.rows != 5 {
		t.Fatalf("grow(5) = %d, want 5", d.rows)
	}
}
