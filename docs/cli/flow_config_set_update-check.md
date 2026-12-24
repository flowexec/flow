---
title: flow config set update-check
description: "Enable or disable background CLI update checks."
---

# flow config set update-check

Enable or disable background CLI update checks.

```shell
flow config set update-check [true|false] [flags]
```

## Options

| Flag | Type | Description |
|------|------|-------------|
| `-h, --help` |  | help for update-check |
| `-o, --output` | `string` | Output format. One of: yaml, json, or tui. |

## Options inherited from parent commands

| Flag | Type | Description |
|------|------|-------------|
| `-L, --log-level` | `string` | Log verbosity level (debug, info, fatal) (default "info") |
| `--sync` |  | Sync the executable cache first, pulling git-sourced workspaces from their remotes |

## See also

- [flow config set](flow_config_set.md) — Set a global configuration value.
