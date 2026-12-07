---
title: Interactive UI
description: "Browse, search, filter, and run every workflow across every workspace from flow's terminal interface."
---

# Interactive UI

flow provides both a powerful terminal user interface (TUI) and flexible command-line options to fit your workflow.
This guide covers using the interactive browser, customizing the experience, and working with different output formats.

<MochiRef placement="interactive" title="Prefer a window to a terminal?">

Mochi is a desktop app built on flow: a command palette over every workspace, tabs with live output, and runs that keep going in the background.

</MochiRef>

## Using the TUI Browser

The `flow browse` command launches an interactive browser for discovering and running executables.

### Basic Navigation

```shell
flow browse  # Launch the interactive browser
```

**Keyboard shortcuts:**
- <kbd>↑</kbd> / <kbd>↓</kbd> - Move up/down through the list
- <kbd>←</kbd> / <kbd>→</kbd> - Navigate between panels (workspaces, executables)
- <kbd>Enter</kbd> - Select the highlighted workspace or executable
- <kbd>Space</kbd> - Toggle the namespace list for the selected workspace
- <kbd>Tab</kbd> - Toggle the executable detail viewer
- <kbd>R</kbd> - Run the selected executable (when applicable)
- <kbd>H</kbd> - Show help menu with all shortcuts
- <kbd>C</kbd> - Copy the selected item (see [Copying](#copying))
- <kbd>Q</kbd> - Quit the browser

**Mouse:**
- Scroll wheel - Move the selection in lists and tables, or scroll detail views
- Click - Select a row; click it again to open it
- Click a breadcrumb - Go back to that page

While mouse support is on, hold <kbd>Shift</kbd> (<kbd>Option</kbd> on iTerm2) to select text with the mouse.
To turn it off, see [Mouse Support](#mouse-support).

### Copying

Press <kbd>C</kbd> in any view to copy to the clipboard:

| View | Copies |
|------|--------|
| Executable list or detail | The command that runs it, e.g. `flow build api:binary` |
| Workspace list or detail | The workspace name (`workspace/namespace` for a namespace row) |
| Template detail | The template file's location |
| Secret list or detail | The secret name, never its value |
| YAML or JSON views | The raw YAML or JSON |
| Other lists and tables | The first column of the selected row |

In a secret's detail view, <kbd>V</kbd> copies the secret value.

Copying writes both the system clipboard and the OSC 52 terminal escape, so it works locally and over
SSH. Over SSH your terminal has to support OSC 52; in tmux, add `set -g set-clipboard on` to your
`tmux.conf`.

### Filtering and Search

Filter executables by various criteria:

```shell
# Filter by workspace
flow browse --workspace api-service

# Filter by namespace
flow browse --namespace deployment

# Filter by a namespace and everything nested under it
flow browse --namespace 'deployment/*'

# Filter by verb
flow browse --verb deploy

# Filter by tags
flow browse --tag production --tag critical

# Search by name or description
flow browse --filter "database backup"

# Show executables from all namespaces (not just current)
flow browse --all
```

**Combine filters for precise results:**
```shell
flow browse --workspace api --verb deploy --tag production
```

### Running Executables

**From the browser:**
- Select an executable and press <kbd>R</kbd> to run it
- Arguments and prompts will be handled interactively

**Direct execution:**
```shell
# View specific executable details
flow browse deploy api:production

# Run without browsing
flow deploy api:production
```

## Output Formats

Control how flow displays information with output format options.

### TUI vs Non-Interactive

```shell
# Interactive TUI (default)
flow browse
flow browse --output tui
flow workspace list
flow workspace list --output tui
flow secret list
flow secret list --output tui

# Simple list output
flow browse --output json
flow workspace list --output json
flow secret list --output yaml
```

### Disabling the TUI

flow drops to plain output on its own when stdin or stdout isn't a terminal: in CI, in a
script, or when piped into another command. To disable the TUI while attached to a terminal:

```shell
# Permanently disable TUI
flow config set tui false

# Temporarily disable with environment variable
DISABLE_FLOW_INTERACTIVE=true flow browse
```

## Customization

### Themes

Choose from several built-in themes:

```shell
# Available themes
flow config set theme default      # Everforest (default)
flow config set theme light        # Light theme
flow config set theme dark         # Dark theme
flow config set theme dracula      # Dracula
flow config set theme tokyo-night  # Tokyo Night
```

### Custom Colors

Override theme colors by editing your config file:

```yaml
# In your flow config file
colorOverride:
  primary: "#83C092"
  secondary: "#D699B6"
  background: "#2D353B"
  border: "#7FBBB3"
  # See config reference for all options
```

> **Complete reference**: See the [config file reference](../types/config.md#ColorPalette) for all color options.

### Notifications

Get notified when long-running executables complete:

```shell
# Enable desktop notifications
flow config set notifications true

# Enable notification sound
flow config set notifications true --sound

# Disable notifications
flow config set notifications false
```

### Mouse Support

Mouse support is on by default. Turn it off to select text without holding <kbd>Shift</kbd>:

```shell
flow config set mouse false
```

### Log Display

Control how command output is displayed:

```shell
# Set global log mode
flow config set log-mode logfmt    # Structured logs (default)
flow config set log-mode text      # Plain text output
flow config set log-mode json      # JSON format
flow config set log-mode hidden    # Hide output
```

**Per-executable log modes:**
```yaml
executables:
  - name: debug-task
    exec:
      logMode: text  # Override global setting
      cmd: echo "Debug output"
```

### Workspace Modes

Control how flow determines your current workspace:

```shell
# Dynamic mode - auto-switch based on directory
flow config set workspace-mode dynamic

# Fixed mode - always use set workspace
flow config set workspace-mode fixed
```

> **Learn more**: See the [Workspaces guide](workspaces.md) for detailed workspace mode explanations.

### Timeouts

Set default timeout for all executables:

```shell
# Set global timeout
flow config set timeout 45m

# Examples: 30s, 5m, 2h
flow config set timeout 10m
```

## Configuration Management

### View Current Settings

```shell
# View all settings
flow config get

# View specific setting
flow config get --output json | jq '.theme'
```

### Reset to Defaults

```shell
# Reset all configuration
flow config reset

# Warning: This overwrites all customizations
```

### Configuration File Location

Your config is stored in:
- **Linux**: `~/.config/flow/config.yaml`
- **macOS**: `~/Library/Application Support/flow/config.yaml`

Set `FLOW_CONFIG_DIR` to use a different directory.
