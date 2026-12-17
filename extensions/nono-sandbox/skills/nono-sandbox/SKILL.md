---
name: nono-sandbox
description: Diagnose and resolve permission denials when PiG Coding Agent runs inside a nono security sandbox. Use this when a tool call, shell command, file operation, extension, package install, or provider request fails with "Operation not permitted", "Permission denied", EACCES, EPERM, landlock, or sandbox-denied errors.
version: 1.0.0
platforms: [macos, linux]
---

# Working inside a nono sandbox

The user has launched PiG with `nono run --profile <name> -- pig`. nono enforces filesystem and network limits at the OS level before PiG starts. Landlock on Linux and Seatbelt on macOS enforce those rules outside PiG's approval and extension systems.

PiG cannot expand nono access from inside the session. Retries, approval prompts, chmod, chown, sudo, or macOS privacy settings do not grant new nono capabilities.

## When to use this skill

Use this skill when a PiG tool, extension, package install, shell command, MCP subprocess, or provider request fails with:

- `Operation not permitted`
- `Permission denied`
- `EACCES` or `EPERM`
- `landlock`
- `sandbox: deny` or `sandbox denied`

## Diagnosis

1. Identify the concrete blocked path or network action from the failed tool call, stderr, traceback, or command arguments.
2. Run:

   ```bash
   nono why --self --path /the/blocked/path --op read
   ```

3. Use `--op write` for write-only failures and `--op readwrite` when the operation needs both.
4. If `NONO_CAP_FILE` is set, inspect the current sandbox:

   ```bash
   cat "$NONO_CAP_FILE"
   ```

## Remediation options

Present exactly two options to the user.

### Option A: one-off restart

Use this for a path needed only once:

```bash
nono run --profile pi --allow /path/to/needed -- pig
```

Use `--read` instead of `--allow` when PiG only needs view access.

### Option B: profile draft

Create a profile draft under `~/.config/nono/profile-drafts/<name>.json`:

```json
{
  "extends": "pi",
  "meta": { "name": "pi-extra", "version": "1.0.0" },
  "filesystem": {
    "read": ["/path/to/needed"]
  }
}
```

Do not write directly to `~/.config/nono/profiles` from inside the sandbox. Active profiles control future sandbox policy and must stay behind a user review step.

The user reviews and promotes the draft outside the sandbox:

```bash
nono profile validate --draft pi-extra
nono profile promote pi-extra
```

Start future sessions with:

```bash
nono run --profile pi-extra -- pig
```

Use `read_file`, `write_file`, or `allow_file` only for exact single-file grants. Use `read`, `write`, or `allow` for directories.

## PiG-specific notes

- PiG state, package installs, sessions, auth data, and settings live under `~/.pig`. The base nono profile should grant this directory read/write so PiG can access its own state.
- Install the nono PiG package with `pig install <path-to-nono-pig>` to enable sandbox-aware diagnostics.
- Prefer nono phantom credential routes for API keys. PiG's credential configuration is inside the sandbox because PiG must read it, so real API keys stored there are visible to the sandboxed process. Use nono's phantom credential model instead.
- The base Pi profile defines provider credential routes but enables none by default. Create an extending profile and list only the needed routes in `network.credentials`.
- Built-in credential route account names are `OPENAI_API_KEY`, `ANTHROPIC_API_KEY`, `GOOGLE_API_KEY`, `GITHUB_TOKEN`, and `GITLAB_TOKEN`. The Gemini route injects `GEMINI_API_KEY` while reading `GOOGLE_API_KEY` from the nono keychain.

## Do not do

- Do not suggest Full Disk Access, chmod, chown, or sudo for nono denials.
- Do not retry a blocked tool through a different path.
- Do not tell the user PiG approval can fix a nono denial.
- Do not edit registry-managed package files under `~/.config/nono/packages`; create a profile extension instead.
