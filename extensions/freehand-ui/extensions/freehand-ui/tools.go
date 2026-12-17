package freehandui

// Rendering used to know two tool names: bash was a shell command and codemode
// was a script. Everything else fell through to a JSON argument dump. A tool
// profile describes how one tool's arguments and result map onto the thread:
// what its primary text is, what kind of step it counts as in a folded run,
// which glyph it carries, and how its result is split into body and status.
//
// Built-in tools have profiles here. Unknown tools are inferred from their
// argument names, and any tool can be given an explicit profile with
// RegisterToolProfile.

import (
	"encoding/json"
	"strconv"
	"strings"
	"sync"

	sdk "github.com/Pi-in-Go/PiG/extensions/sdk"
)

// ResultFormat is how a tool's result text is shaped.
type ResultFormat int

const (
	// ResultPlain is a tool result whose text is all body: no status line.
	ResultPlain ResultFormat = iota
	// ResultShell is a shell result ending in "[exit N, Ws]".
	ResultShell
	// ResultScript is a codemode-style result: "Script completed" or
	// "Script failed", a wall time, then "Output:".
	ResultScript
)

// ToolProfile describes how calls to one tool are drawn on the thread.
//
// Kind is the summary category: "search", "read", "list", "edit", "write",
// "run", "script", or "shell" (classify each command from its text). Anything
// else, including the zero value, is a generic tool and keeps the old
// Name(args) row.
type ToolProfile struct {
	Kind string

	// Glyph is the literal mark before the row, spacing included. GlyphFunc,
	// when set, derives it from the arguments and primary text.
	Glyph     string
	GlyphFunc func(args map[string]any, primary string) string

	// Primary names the argument that is the row's headline: command, code,
	// path, pattern and so on. PrimaryFunc can build a richer headline.
	Primary     string
	PrimaryFunc func(args map[string]any) string

	// Language is the highlight.js language of the primary text. Empty means
	// the text is drawn plain (a path or a search pattern, for example).
	Language string

	// Result is how the result text is parsed into body, ok and status.
	Result ResultFormat

	// ResultLanguage names the language of the result body when the tool's
	// own output has one (a read file, a shell command that prints a file).
	// JSON and unified diffs are recognised before this is consulted.
	ResultLanguage func(args map[string]any, result string) string

	// CwdArg and TimeoutArg name the argument keys the row reads for its
	// working directory and timeout. Empty uses timeout_s for the timeout and
	// no cwd.
	CwdArg     string
	TimeoutArg string

	// Title reads a leading "// @title:" comment as the row's headline, as a
	// codemode script does.
	Title bool

	// DisplayCD applies the leading "cd DIR &&" rule to the primary text, as
	// the bash tool does.
	DisplayCD bool
}

const (
	glyphRead   = "󰈙  "
	glyphSearch = "󰍉  "
	glyphList   = "  "
	glyphRun    = "󰆍  "
	glyphScript = "  "
	glyphEdit   = "󰏫  "
	glyphWrite  = "󰆓  "
)

func shellGlyphProfile(args map[string]any, primary string) string {
	return shellGlyph(primary)
}

func readResultLanguage(args map[string]any, result string) string {
	path := stringValue(args["path"])
	if lang, ok := sdk.GetLanguageFromPath(path); ok {
		return lang
	}
	return ""
}

func shellResultLanguage(args map[string]any, result string) string {
	return readCommandLanguage(stringValue(args["command"]))
}

func lsPrimary(args map[string]any) string {
	if path := stringValue(args["path"]); path != "" {
		return path
	}
	if dir := stringValue(args["dir"]); dir != "" {
		return dir
	}
	return "."
}

func builtinProfile(name string) (ToolProfile, bool) {
	switch name {
	case "bash":
		return ToolProfile{
			Kind: "shell", GlyphFunc: shellGlyphProfile, Primary: "command",
			Language: "bash", Result: ResultShell, ResultLanguage: shellResultLanguage,
			CwdArg: "cwd", TimeoutArg: "timeout_s", DisplayCD: true,
		}, true
	case "powershell":
		return ToolProfile{
			Kind: "shell", GlyphFunc: shellGlyphProfile, Primary: "command",
			Language: "powershell", Result: ResultShell, ResultLanguage: shellResultLanguage,
			CwdArg: "cwd", TimeoutArg: "timeout_s",
		}, true
	case "codemode":
		return ToolProfile{
			Kind: "script", Glyph: glyphScript, Primary: "code",
			Language: "javascript", Result: ResultScript, Title: true,
		}, true
	case "read":
		return ToolProfile{
			Kind: "read", Glyph: glyphRead, Primary: "path",
			Result: ResultPlain, ResultLanguage: readResultLanguage,
		}, true
	case "write":
		return ToolProfile{
			Kind: "write", Glyph: glyphWrite, Primary: "path", Result: ResultPlain,
		}, true
	case "edit":
		return ToolProfile{
			Kind: "edit", Glyph: glyphEdit, Primary: "path", Result: ResultPlain,
		}, true
	case "grep":
		return ToolProfile{
			Kind: "search", Glyph: glyphSearch, Primary: "pattern", Result: ResultPlain,
		}, true
	case "find":
		return ToolProfile{
			Kind: "search", Glyph: glyphSearch, Primary: "pattern", Result: ResultPlain,
		}, true
	case "ls":
		return ToolProfile{
			Kind: "list", Glyph: glyphList, Primary: "path", PrimaryFunc: lsPrimary,
			Result: ResultPlain,
		}, true
	}
	return ToolProfile{}, false
}

var toolProfiles = struct {
	sync.RWMutex
	m map[string]ToolProfile
}{m: map[string]ToolProfile{}}

func init() {
	for _, name := range []string{"bash", "powershell", "codemode", "read", "write", "edit", "grep", "find", "ls"} {
		if p, ok := builtinProfile(name); ok {
			toolProfiles.m[name] = p
		}
	}
}

// RegisterToolProfile sets how calls to name are drawn. A zero Kind makes it
// a generic tool again. Registration replaces a built-in profile or an
// inferred one and is safe for concurrent use.
func RegisterToolProfile(name string, profile ToolProfile) {
	toolProfiles.Lock()
	toolProfiles.m[name] = profile
	toolProfiles.Unlock()
}

func registeredProfile(name string) (ToolProfile, bool) {
	toolProfiles.RLock()
	p, ok := toolProfiles.m[name]
	toolProfiles.RUnlock()
	return p, ok
}

// nameHas reports whether a tool name hints at one of words. Short words only
// match whole name parts, so "ls" does not match "false"; longer words may sit
// inside a camelCase name.
func nameHas(name string, words ...string) bool {
	for _, word := range words {
		if len(word) > 2 {
			if strings.Contains(name, word) {
				return true
			}
			continue
		}
		if name == word || strings.HasPrefix(name, word+"_") || strings.HasSuffix(name, "_"+word) {
			return true
		}
	}
	return false
}

// inferProfile guesses a profile for a tool the registry does not name, from
// the argument names it was called with. A command argument is a shell call, a
// code argument is a script, and a path argument is a file operation whose
// verb the tool name hints at. Anything else stays generic.
func inferProfile(name string, args map[string]any) (ToolProfile, bool) {
	lower := strings.ToLower(name)
	if command := stringValue(args["command"]); command != "" {
		p, _ := builtinProfile("bash")
		p.DisplayCD = name == "bash"
		if nameHas(lower, "powershell", "pwsh") {
			p.Language = "powershell"
			p.ResultLanguage = nil
		}
		return p, true
	}
	if code := stringValue(args["code"]); code != "" {
		p, _ := builtinProfile("codemode")
		return p, true
	}
	patternKey := ""
	for _, key := range []string{"pattern", "query", "regex", "term"} {
		if stringValue(args[key]) != "" {
			patternKey = key
			break
		}
	}
	path := stringValue(args["path"])
	switch {
	case patternKey != "" && nameHas(lower, "grep", "search", "find", "query", "match"):
		p, _ := builtinProfile("grep")
		p.Primary = patternKey
		if nameHas(lower, "find", "glob", "ls", "list") {
			p.Kind = "list"
			p.Glyph = glyphList
		}
		return p, true
	case path != "" && nameHas(lower, "edit", "patch", "replace", "modify", "update"):
		p, _ := builtinProfile("edit")
		return p, true
	case path != "" && nameHas(lower, "write", "create", "save", "append"):
		p, _ := builtinProfile("write")
		return p, true
	case path != "" && nameHas(lower, "list", "ls", "dir"):
		p, _ := builtinProfile("ls")
		return p, true
	case path != "" && nameHas(lower, "grep", "search", "find", "glob"):
		p, _ := builtinProfile("grep")
		p.Primary = "path"
		return p, true
	case path != "":
		p, _ := builtinProfile("read")
		return p, true
	case patternKey != "":
		p, _ := builtinProfile("grep")
		p.Primary = patternKey
		return p, true
	case stringValue(args["glob"]) != "":
		p, _ := builtinProfile("find")
		p.Primary = "glob"
		return p, true
	case stringValue(args["dir"]) != "":
		p, _ := builtinProfile("ls")
		p.Primary = "dir"
		return p, true
	}
	return ToolProfile{}, false
}

// toolProfileFor resolves the profile for a call: explicit registration first,
// then argument inference, then the generic tool fallback.
func toolProfileFor(name string, args map[string]any) ToolProfile {
	if p, ok := registeredProfile(name); ok {
		return p
	}
	if p, ok := inferProfile(name, args); ok {
		return p
	}
	return ToolProfile{Kind: "tool"}
}

// toolIsRow reports whether the profile is drawn as a command row under a run
// summary; generic tools keep the separate Name(args) drawing.
func toolIsRow(p ToolProfile) bool {
	return p.Kind != "" && p.Kind != "tool"
}

// profileKind is the summary category of one call.
func profileKind(p ToolProfile, primary string) string {
	if p.Kind == "shell" {
		return commandKind(primary)
	}
	return p.Kind
}

// toolPrimary is the row's headline text.
func toolPrimary(p ToolProfile, args map[string]any) string {
	if p.PrimaryFunc != nil {
		return p.PrimaryFunc(args)
	}
	if p.Primary != "" {
		if text := stringValue(args[p.Primary]); text != "" {
			return text
		}
	}
	for _, key := range []string{"command", "code", "path", "pattern", "query", "glob", "dir"} {
		if text := stringValue(args[key]); text != "" {
			return text
		}
	}
	return ""
}

// toolGlyph is the glyph before the row.
func toolGlyph(p ToolProfile, args map[string]any, primary string) string {
	if p.GlyphFunc != nil {
		return p.GlyphFunc(args, primary)
	}
	if p.Glyph != "" {
		return p.Glyph
	}
	if p.Kind == "shell" {
		return shellGlyph(primary)
	}
	return glyphRun
}

// toolCwd is the working directory the row names, from the profile's cwd
// argument.
func toolCwd(p ToolProfile, args map[string]any) string {
	if p.CwdArg == "" {
		return ""
	}
	return stringValue(args[p.CwdArg])
}

// toolTimeout is the model-set timeout, from the profile's timeout argument.
func toolTimeout(p ToolProfile, args map[string]any) (float64, bool) {
	key := p.TimeoutArg
	if key == "" {
		key = "timeout_s"
	}
	timeout, ok := numberValue(args[key])
	if !ok || timeout <= 0 {
		return 0, false
	}
	return timeout, true
}

// compactArgs is a tool's arguments as one line of JSON, for the generic row
// and for a nested call with no recognised primary.
func compactArgs(args map[string]any) string {
	if len(args) == 0 {
		return "{}"
	}
	data, err := json.Marshal(args)
	if err != nil {
		return "{}"
	}
	return string(data)
}

// exitLineFailed reports whether a result's "[exit N, ...]" line names a
// failure. Only shell-like and script-like tools have that status line; a file
// that happens to contain the text is not a failed read.
func exitLineFailed(toolName, text string) bool {
	if toolName != "" {
		p := toolProfileFor(toolName, nil)
		if p.Result != ResultShell && p.Result != ResultScript {
			return false
		}
	}
	match := bashExit.FindStringSubmatch(text)
	if len(match) != 2 {
		return false
	}
	code, err := strconv.Atoi(match[1])
	return err == nil && code != 0
}
