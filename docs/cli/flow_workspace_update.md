---
title: flow workspace update
description: "Pull latest changes for a git-sourced workspace."
---

# flow workspace update

Pull latest changes for a git-sourced workspace.

## Synopsis

Pull the latest changes from the git remote for a workspace that was added from a Git URL. If NAME is omitted, the current workspace is used.

This respects the branch or tag that was originally specified when the workspace was added. A branch is fetched and fast-forwarded only, whatever your git pull settings; if it has diverged from the remote, nothing is changed and both sides' commit counts are reported.
Use --force to discard local changes and hard reset to the remote.

```shell
flow workspace update [NAME] [flags]
```

## Options

| Flag | Type | Description |
|------|------|-------------|
| `--force` |  | Force update by discarding local changes (hard reset to remote) |
| `-h, --help` |  | help for update |
| `-o, --output` | `string` | Output format. One of: yaml, json, or tui. |

## Options inherited from parent commands

| Flag | Type | Description |
|------|------|-------------|
| `-L, --log-level` | `string` | Log verbosity level (debug, info, fatal) (default "info") |
| `--sync` |  | Sync the executable cache first, pulling git-sourced workspaces from their remotes |

## See also

- [flow workspace](flow_workspace.md) — Manage development workspaces.
