---
title: flow config set namespace
description: "Change the current namespace."
---

# flow config set namespace

Change the current namespace.

```shell
flow config set namespace NAME [flags]
```

## Examples

```shell
flow config set namespace myproject
flow config set namespace default
```

## Options

| Flag | Type | Description |
|------|------|-------------|
| `-h, --help` |  | help for namespace |
| `-o, --output` | `string` | Output format. One of: yaml, json, or tui. |

## Options inherited from parent commands

| Flag | Type | Description |
|------|------|-------------|
| `-L, --log-level` | `string` | Log verbosity level (debug, info, fatal) (default "info") |
| `--sync` |  | Sync the executable cache first, pulling git-sourced workspaces from their remotes |

## See also

- [flow config set](flow_config_set.md) — Set a global configuration value.
