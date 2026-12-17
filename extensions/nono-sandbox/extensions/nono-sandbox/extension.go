package nono_sandbox

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	sdk "github.com/Pi-in-Go/PiG/extensions/sdk"
)

// denialPatterns match sandbox denial messages from the OS or nono.
var denialPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)operation not permitted`),
	regexp.MustCompile(`(?i)permission denied`),
	regexp.MustCompile(`(?i)\bEACCES\b`),
	regexp.MustCompile(`(?i)\bEPERM\b`),
	regexp.MustCompile(`(?i)landlock`),
	regexp.MustCompile(`(?i)sandbox(?:ed)?:?\s+deny`),
	regexp.MustCompile(`(?i)sandbox denied`),
}

// systemContext is injected into the system prompt before each agent turn.
const systemContext = `You are running inside nono, an outer OS-level sandbox. nono filesystem and network limits are enforced by the operating system before PiG starts. PiG approvals, retries, chmod, chown, sudo, or macOS Full Disk Access cannot grant access that nono has not allowed.

If a tool or shell command fails with Operation not permitted, Permission denied, EACCES, EPERM, landlock, sandbox deny, or sandbox denied, treat it as a nono sandbox boundary. Diagnose with:

    nono why --self --path <blocked-path> --op <read|write|readwrite>

Then present exactly two remediation options:

    Option A: restart with a one-off grant, for example:
    nono run --profile pi --allow /path/to/needed -- pig

    Option B: draft a persistent profile under ~/.config/nono/profile-drafts/<name>.json, ask the user to run nono profile promote <name>, then start future sessions with that profile.

Do not edit ~/.config/nono/profiles or registry-managed files under ~/.config/nono/packages from inside the sandbox.`

// denialGuidance is appended to tool results that look like nono denials.
const denialGuidance = `

[nono sandbox diagnostic]
This looks like an outer nono sandbox denial, not a Unix permission problem.

Next step:
  nono why --self --path <blocked-path> --op <read|write|readwrite>

Offer the user:
  Option A: one-off restart with nono run --profile pi --allow /path/to/needed -- pig
  Option B: draft ~/.config/nono/profile-drafts/<name>.json and have the user run nono profile promote <name>

Do not suggest sudo, chmod, chown, Full Disk Access, or PiG approval changes for this denial.`

// insideNono reports whether the process runs inside a nono sandbox.
func insideNono() bool {
	return os.Getenv("NONO_CAP_FILE") != ""
}

// textFromContent extracts all text blocks from a tool result content array.
func textFromContent(content any) string {
	blocks, ok := content.([]any)
	if !ok {
		return ""
	}
	var parts []string
	for _, block := range blocks {
		item, ok := block.(map[string]any)
		if !ok {
			continue
		}
		if item["type"] == "text" {
			if text, ok := item["text"].(string); ok {
				parts = append(parts, text)
			}
		}
	}
	return strings.Join(parts, "\n")
}

// looksLikeDenial checks whether a tool result event signals a sandbox denial.
func looksLikeDenial(data map[string]any) bool {
	isError, _ := data["isError"].(bool)
	if !isError {
		return false
	}
	haystack := make([]string, 0, 3)
	if name, ok := data["toolName"].(string); ok {
		haystack = append(haystack, name)
	}
	haystack = append(haystack, textFromContent(data["content"]))
	if details := data["details"]; details != nil {
		haystack = append(haystack, fmt.Sprint(details))
	}
	joined := strings.Join(haystack, "\n")
	for _, pattern := range denialPatterns {
		if pattern.MatchString(joined) {
			return true
		}
	}
	return false
}

// Extension returns the nono-sandbox extension.
func Extension() *sdk.Extension {
	e := sdk.New("nono-sandbox")

	e.OnSessionStart(func(ctx sdk.Context, _ map[string]any) (any, error) {
		if insideNono() && ctx.HasUI() {
			ctx.SetStatus("nono", "nono sandbox")
		}
		return nil, nil
	})

	e.OnEvent("before_agent_start", func(ctx sdk.Context, data map[string]any) (any, error) {
		if !insideNono() {
			return nil, nil
		}
		prompt, _ := data["systemPrompt"].(string)
		if prompt == "" {
			return nil, nil
		}
		return map[string]any{
			"systemPrompt": prompt + "\n\n" + systemContext,
		}, nil
	})

	e.OnToolResult(func(ctx sdk.Context, data map[string]any) (any, error) {
		if !insideNono() || !looksLikeDenial(data) {
			return nil, nil
		}

		if ctx.HasUI() {
			ctx.Notify("nono sandbox denial detected", "warning")
		}

		content, _ := data["content"].([]any)
		if content == nil {
			content = make([]any, 0)
		}
		newContent := make([]any, len(content)+1)
		copy(newContent, content)
		newContent[len(content)] = map[string]any{
			"type": "text",
			"text": denialGuidance,
		}

		return map[string]any{
			"content": newContent,
			"isError": true,
		}, nil
	})

	e.Command("nono-status", "Show nono sandbox status for this PiG session", func(ctx sdk.Context, args string) error {
		capFile := os.Getenv("NONO_CAP_FILE")
		if capFile == "" {
			ctx.Notify("PiG is not running inside a nono session.", "info")
			return nil
		}

		data, err := os.ReadFile(capFile)
		if err != nil {
			ctx.Notify(fmt.Sprintf("nono capability file is not readable: %s", capFile), "warning")
			return nil
		}

		lines := strings.SplitN(string(data), "\n", 12)
		summary := strings.TrimSpace(strings.Join(lines, "\n"))
		if summary == "" {
			ctx.Notify(fmt.Sprintf("nono capability file is empty: %s", capFile), "info")
		} else {
			ctx.Notify(summary, "info")
		}
		return nil
	})

	return e
}
