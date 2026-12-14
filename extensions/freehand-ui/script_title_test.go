package freehandui

import (
	"strings"
	"testing"
)

// A script names itself on a leading title comment. Only the leading comments
// are read, so a title further down stays ordinary code.
func TestScriptTitle(t *testing.T) {
	tests := []struct {
		name  string
		code  string
		index int
		title string
	}{
		{"first line", "// @title: Diff the tree\nconst a = 1", 0, "Diff the tree"},
		{"no space", "//@title:Diff the tree\nconst a = 1", 0, "Diff the tree"},
		{"after the options line", "// @options: {\"timeout_ms\": 1000}\n// @title: Diff\nconst a = 1", 1, "Diff"},
		{"no title", "const a = 1\n// @title: later", -1, ""},
		{"another comment first", "// build it\n// @title: Diff\nconst a = 1", -1, ""},
		{"empty title", "// @title:   \nconst a = 1", 0, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			index, title := scriptTitle(strings.Split(tt.code, "\n"))
			if index != tt.index || title != tt.title {
				t.Fatalf("scriptTitle = (%d, %q), want (%d, %q)", index, title, tt.index, tt.title)
			}
		})
	}
}
