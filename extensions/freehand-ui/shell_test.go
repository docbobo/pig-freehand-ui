package freehandui

import "testing"

func TestSplitCdPrefixNamesTheDirectory(t *testing.T) {
	dir, rest, ok := splitCdPrefix("cd build && make test")
	if !ok || dir != "build" || rest != "make test" {
		t.Fatalf("splitCdPrefix = %q, %q, %v", dir, rest, ok)
	}
}

func TestSplitCdPrefixLeavesOtherCommands(t *testing.T) {
	if _, _, ok := splitCdPrefix("ls && cd x"); ok {
		t.Fatal("a command without a leading cd was split")
	}
	if _, _, ok := splitCdPrefix("cd -P && ls"); ok {
		t.Fatal("a cd option was read as a directory")
	}
}

func TestVisibleUserTextStripsTheContextBlock(t *testing.T) {
	if got := visibleUserText("<context>env</context>\n\nHi"); got != "Hi" {
		t.Fatalf("visibleUserText = %q, want Hi", got)
	}
	if got := visibleUserText("plain"); got != "plain" {
		t.Fatalf("visibleUserText = %q, want plain", got)
	}
}
