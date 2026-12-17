<p align="center">
  <img src="./assets/logo.png" alt="nono codex" width="500" />
</p>

`nono-pig` is a package for [PiG Coding Agent](https://pi-in-go.dev). It provides sandbox-aware diagnostics when PiG runs inside [nono](https://nono.sh). When a sandbox denial occurs, the extension detects it and appends nono-specific guidance to help you diagnose and fix the issue.

## Install

```bash
pig install ./nono-pig
```

Or install from a Git source:

```bash
pig install git:https://github.com/always-further/nono-packs.git#subdirectory=pi
```

The package provides:

- An **extension** (`nono-sandbox`) that detects sandbox denials and adds diagnostic guidance.
- A **skill** (`nono-sandbox`) that teaches the model how to handle nono denials.
- A **`/nono-status`** command that shows the current sandbox state.

The nono sandbox profile (`policy.json`) is also included in the package for use with `nono profile`.

## How it works

When PiG runs inside a nono sandbox (`NONO_CAP_FILE` is set), the extension:

1. Shows a "nono sandbox" status in the PiG footer.
2. Injects sandbox-awareness into the system prompt before each agent turn.
3. Intercepts tool results that match sandbox denial patterns and appends diagnostic guidance.

## Requirements

- PiG 1.9.0 or later
- nono 0.55.0 or later (for the sandbox profile)

## nono profile

The included `policy.json` is the same nono profile used by the upstream `always-further/pi` package. To use it with nono:

```bash
nono profile init pi --extends ./nono-pig/policy.json --full
nono run --profile pi -- pig
```

See the [nonо documentation](https://nono.sh/docs) for details on profiles, credential protection, audit logging, and rollbacks.
