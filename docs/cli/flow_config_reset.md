---
title: flow config reset
description: "Restore the default flow configuration values. This will overwrite the current configuration."
---

# flow config reset

Restore the default flow configuration values. This will overwrite the current configuration.

```shell
flow config reset [flags]
```

## Options

| Flag | Type | Description |
|------|------|-------------|
| `-h, --help` |  | help for reset |
| `-o, --output` | `string` | Output format. One of: yaml, json, or tui. |
| `-y, --yes` |  | Skip confirmation prompts |

## Options inherited from parent commands

| Flag | Type | Description |
|------|------|-------------|
| `-L, --log-level` | `string` | Log verbosity level (debug, info, fatal) (default "info") |
| `--sync` |  | Sync the executable cache first, pulling git-sourced workspaces from their remotes |

## See also

- [flow config](flow_config.md) — View and update global flow configuration.
