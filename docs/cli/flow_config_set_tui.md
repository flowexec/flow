---
title: flow config set tui
description: "Enable or disable the interactive terminal UI experience."
---

# flow config set tui

Enable or disable the interactive terminal UI experience.

```shell
flow config set tui [true|false] [flags]
```

## Options

| Flag | Type | Description |
|------|------|-------------|
| `-h, --help` |  | help for tui |
| `-o, --output` | `string` | Output format. One of: yaml, json, or tui. |

## Options inherited from parent commands

| Flag | Type | Description |
|------|------|-------------|
| `-L, --log-level` | `string` | Log verbosity level (debug, info, fatal) (default "info") |
| `--sync` |  | Sync the executable cache first, pulling git-sourced workspaces from their remotes |

## See also

- [flow config set](flow_config_set.md) — Set a global configuration value.
