package freehandui

import "strings"

// scriptTitlePrefix starts the line a codemode script may open with to name
// itself. The line is a comment, so PiG runs the script unchanged; a title is
// what the thread draws in place of the script's first line of code.
const scriptTitlePrefix = "@title:"

// scriptTitle finds a script's title line and returns its index and text.
// Only the leading comments are read: the first line, and the line after an
// options line (which has to come first for PiG to read it), so a title
// further down stays ordinary code.
func scriptTitle(lines []string) (index int, title string) {
	for i := 0; i < len(lines) && i < 2; i++ {
		line := strings.TrimSpace(lines[i])
		rest, ok := strings.CutPrefix(line, "//")
		if !ok {
			return -1, ""
		}
		rest = strings.TrimSpace(rest)
		if strings.HasPrefix(rest, "@options:") {
			continue
		}
		title, ok := strings.CutPrefix(rest, scriptTitlePrefix)
		if !ok {
			return -1, ""
		}
		return i, strings.TrimSpace(title)
	}
	return -1, ""
}
