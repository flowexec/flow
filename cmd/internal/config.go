package internal

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	tuikitIO "github.com/flowexec/tuikit/io"
	"github.com/spf13/cobra"

	errhandler "github.com/flowexec/flow/v2/cmd/internal/errors"
	"github.com/flowexec/flow/v2/cmd/internal/flags"
	"github.com/flowexec/flow/v2/cmd/internal/response"
	configIO "github.com/flowexec/flow/v2/internal/io/config"
	"github.com/flowexec/flow/v2/pkg/context"
	"github.com/flowexec/flow/v2/pkg/filesystem"
	"github.com/flowexec/flow/v2/types/config"
	"github.com/flowexec/flow/v2/types/executable"
)

func RegisterConfigCmd(ctx *context.Context, rootCmd *cobra.Command) {
	setCmd := &cobra.Command{
		Use:     "config",
		Aliases: []string{"cfg"},
		Short:   "View and update global flow configuration.",
		Long:    configLong,
	}
	registerConfigResetCmd(ctx, setCmd)
	registerConfigGetCmd(ctx, setCmd)
	registerSetConfigCmd(ctx, setCmd)
	registerAddConfigCmd(ctx, setCmd)
	registerRemoveConfigCmd(ctx, setCmd)
	rootCmd.AddCommand(setCmd)
}

func registerConfigResetCmd(ctx *context.Context, configCmd *cobra.Command) {
	resetCmd := &cobra.Command{
		Use:   "reset",
		Short: "Restore the default flow configuration values. This will overwrite the current configuration.",
		Args:  cobra.NoArgs,
		Run:   func(cmd *cobra.Command, args []string) { resetConfigFunc(ctx, cmd, args) },
	}
	RegisterFlag(ctx, resetCmd, *flags.YesFlag)
	RegisterFlag(ctx, resetCmd, *flags.OutputFormatFlag)
	configCmd.AddCommand(resetCmd)
}

func resetConfigFunc(ctx *context.Context, cmd *cobra.Command, _ []string) {
	if !confirmed(ctx, cmd, "This will overwrite your current flow configurations. Are you sure you want to continue?") {
		return
	}

	resetCfg := &config.Config{
		Workspaces:       ctx.Config.Workspaces,
		CurrentWorkspace: ctx.Config.CurrentWorkspace,
		Templates:        ctx.Config.Templates,
		Vaults:           ctx.Config.Vaults,
		CurrentVault:     ctx.Config.CurrentVault,
		WorkspaceMode:    config.ConfigWorkspaceModeDynamic,
		Interactive: &config.Interactive{
			Enabled: true,
		},
		DefaultLogMode: "logfmt",
	}
	if err := filesystem.WriteConfig(resetCfg); err != nil {
		errhandler.HandleFatal(ctx, cmd, err)
		return
	}
	response.HandleSuccess(ctx, cmd, "Restored flow configurations (workspaces, vaults, and templates preserved)", nil)
}

func registerSetConfigCmd(ctx *context.Context, configCmd *cobra.Command) {
	setCmd := &cobra.Command{
		Use:     "set",
		Aliases: []string{"update"},
		Short:   "Set a global configuration value.",
	}
	registerSetNamespaceCmd(ctx, setCmd)
	registerSetWorkspaceModeCmd(ctx, setCmd)
	registerSetLogModeCmd(ctx, setCmd)
	registerSetTUICmd(ctx, setCmd)
	registerSetNotificationsCmd(ctx, setCmd)
	registerSetMouseCmd(ctx, setCmd)
	registerSetThemeCmd(ctx, setCmd)
	registerSetTimeoutCmd(ctx, setCmd)
	registerSetUpdateCheckCmd(ctx, setCmd)
	registerSetLogRetentionCmd(ctx, setCmd)
	registerSetContainerRuntimeCmd(ctx, setCmd)
	registerSetContainerCommandCmd(ctx, setCmd)
	configCmd.AddCommand(setCmd)
}

func registerSetNamespaceCmd(ctx *context.Context, setCmd *cobra.Command) {
	namespaceCmd := &cobra.Command{
		Use:     "namespace NAME",
		Aliases: []string{"ns"},
		Short:   "Change the current namespace.",
		Example: configNamespaceExamples,
		Args:    cobra.ExactArgs(1),
		Run:     func(cmd *cobra.Command, args []string) { setNamespaceFunc(ctx, cmd, args) },
	}
	RegisterFlag(ctx, namespaceCmd, *flags.OutputFormatFlag)
	setCmd.AddCommand(namespaceCmd)
}

func setNamespaceFunc(ctx *context.Context, cmd *cobra.Command, args []string) {
	namespace := args[0]
	if err := executable.ValidateNamespace(namespace); err != nil {
		errhandler.HandleUsage(ctx, cmd, "%s", err.Error())
		return
	}
	userConfig := ctx.Config
	userConfig.CurrentNamespace = namespace
	if err := filesystem.WriteConfig(userConfig); err != nil {
		errhandler.HandleFatal(ctx, cmd, err)
		return
	}
	response.HandleSuccess(ctx, cmd, "Namespace set to "+namespace, map[string]any{"currentNamespace": namespace})
}

func registerSetWorkspaceModeCmd(ctx *context.Context, setCmd *cobra.Command) {
	workspaceModeCmd := &cobra.Command{
		Use:       "workspace-mode [fixed|dynamic]",
		Short:     "Switch between fixed and dynamic workspace modes.",
		Args:      cobra.ExactArgs(1),
		ValidArgs: []string{"fixed", "dynamic"},
		Run:       func(cmd *cobra.Command, args []string) { setWorkspaceModeFunc(ctx, cmd, args) },
	}
	RegisterFlag(ctx, workspaceModeCmd, *flags.OutputFormatFlag)
	setCmd.AddCommand(workspaceModeCmd)
}

func setWorkspaceModeFunc(ctx *context.Context, cmd *cobra.Command, args []string) {
	mode := config.ConfigWorkspaceMode(strings.ToLower(args[0]))

	userConfig := ctx.Config
	if userConfig.Interactive == nil {
		userConfig.Interactive = &config.Interactive{}
	}
	userConfig.WorkspaceMode = mode
	if err := filesystem.WriteConfig(userConfig); err != nil {
		errhandler.HandleFatal(ctx, cmd, err)
		return
	}
	response.HandleSuccess(ctx, cmd, fmt.Sprintf("Workspace mode set to '%s'", string(mode)),
		map[string]any{"workspaceMode": string(mode)})
}

func registerSetLogModeCmd(ctx *context.Context, setCmd *cobra.Command) {
	logModeCmd := &cobra.Command{
		Use:       "log-mode [logfmt|json|text|hidden]",
		Short:     "Set the default log mode.",
		Args:      cobra.ExactArgs(1),
		ValidArgs: []string{"logfmt", "json", "text", "hidden"},
		Run:       func(cmd *cobra.Command, args []string) { setLogModeFunc(ctx, cmd, args) },
	}
	RegisterFlag(ctx, logModeCmd, *flags.OutputFormatFlag)
	setCmd.AddCommand(logModeCmd)
}

func setLogModeFunc(ctx *context.Context, cmd *cobra.Command, args []string) {
	mode := tuikitIO.LogMode(strings.ToLower(args[0]))

	userConfig := ctx.Config
	userConfig.DefaultLogMode = mode
	if err := filesystem.WriteConfig(userConfig); err != nil {
		errhandler.HandleFatal(ctx, cmd, err)
		return
	}
	response.HandleSuccess(ctx, cmd, fmt.Sprintf("Default log mode set to '%s'", mode),
		map[string]any{"defaultLogMode": string(mode)})
}

func registerSetTUICmd(ctx *context.Context, setCmd *cobra.Command) {
	tuiCmd := &cobra.Command{
		Use:       "tui [true|false]",
		Short:     "Enable or disable the interactive terminal UI experience.",
		Args:      cobra.ExactArgs(1),
		ValidArgs: []string{"true", "false"},
		Run:       func(cmd *cobra.Command, args []string) { setInteractiveFunc(ctx, cmd, args) },
	}
	RegisterFlag(ctx, tuiCmd, *flags.OutputFormatFlag)
	setCmd.AddCommand(tuiCmd)
}

func setInteractiveFunc(ctx *context.Context, cmd *cobra.Command, args []string) {
	enabled, err := strconv.ParseBool(args[0])
	if err != nil {
		errhandler.HandleUsage(ctx, cmd, "invalid boolean value: %v", err)
		return
	}

	userConfig := ctx.Config
	if userConfig.Interactive == nil {
		userConfig.Interactive = &config.Interactive{}
	}
	userConfig.Interactive.Enabled = enabled
	if err := filesystem.WriteConfig(userConfig); err != nil {
		errhandler.HandleFatal(ctx, cmd, err)
		return
	}
	strVal := strDisabled
	if enabled {
		strVal = strEnabled
	}
	response.HandleSuccess(ctx, cmd, "Interactive UI "+strVal, map[string]any{"enabled": enabled})
}

func registerSetNotificationsCmd(ctx *context.Context, setCmd *cobra.Command) {
	notificationsCmd := &cobra.Command{
		Use:       "notifications [true|false]",
		Short:     "Enable or disable notifications.",
		Args:      cobra.ExactArgs(1),
		ValidArgs: []string{"true", "false"},
		Run:       func(cmd *cobra.Command, args []string) { setNotificationsFunc(ctx, cmd, args) },
	}
	RegisterFlag(ctx, notificationsCmd, *flags.SetSoundNotificationFlag)
	RegisterFlag(ctx, notificationsCmd, *flags.OutputFormatFlag)
	setCmd.AddCommand(notificationsCmd)
}

func setNotificationsFunc(ctx *context.Context, cmd *cobra.Command, args []string) {
	enabled, err := strconv.ParseBool(args[0])
	if err != nil {
		errhandler.HandleUsage(ctx, cmd, "invalid boolean value: %v", err)
		return
	}
	sound := flags.ValueFor[bool](cmd, *flags.SetSoundNotificationFlag, false)

	userConfig := ctx.Config
	if userConfig.Interactive == nil {
		userConfig.Interactive = &config.Interactive{}
	}
	userConfig.Interactive.NotifyOnCompletion = &enabled
	if sound {
		userConfig.Interactive.SoundOnCompletion = &enabled
	}
	if err := filesystem.WriteConfig(userConfig); err != nil {
		errhandler.HandleFatal(ctx, cmd, err)
		return
	}
	strVal := strDisabled
	if enabled {
		strVal = strEnabled
	}
	data := map[string]any{"notifyOnCompletion": enabled}
	if sound {
		data["soundOnCompletion"] = enabled
	}
	response.HandleSuccess(ctx, cmd, "Notifications "+strVal, data)
}

func registerSetMouseCmd(ctx *context.Context, setCmd *cobra.Command) {
	mouseCmd := &cobra.Command{
		Use:       "mouse [true|false]",
		Short:     "Enable or disable mouse support in the interactive UI.",
		Args:      cobra.ExactArgs(1),
		ValidArgs: []string{"true", "false"},
		Run:       func(cmd *cobra.Command, args []string) { setMouseFunc(ctx, cmd, args) },
	}
	RegisterFlag(ctx, mouseCmd, *flags.OutputFormatFlag)
	setCmd.AddCommand(mouseCmd)
}

func setMouseFunc(ctx *context.Context, cmd *cobra.Command, args []string) {
	enabled, err := strconv.ParseBool(args[0])
	if err != nil {
		errhandler.HandleUsage(ctx, cmd, "invalid boolean value: %v", err)
		return
	}

	userConfig := ctx.Config
	if userConfig.Interactive == nil {
		userConfig.Interactive = &config.Interactive{}
	}
	userConfig.Interactive.Mouse = &enabled
	if err := filesystem.WriteConfig(userConfig); err != nil {
		errhandler.HandleFatal(ctx, cmd, err)
		return
	}
	strVal := strDisabled
	if enabled {
		strVal = strEnabled
	}
	response.HandleSuccess(ctx, cmd, "Mouse support "+strVal, map[string]any{"mouse": enabled})
}

func registerSetThemeCmd(ctx *context.Context, setCmd *cobra.Command) {
	themeCmd := &cobra.Command{
		Use:   "theme [default|dark|light|dracula|tokyo-night]",
		Short: "Set the theme for the TUI views",
		Args:  cobra.ExactArgs(1),
		ValidArgs: []string{
			string(config.ConfigThemeDefault),
			string(config.ConfigThemeDark),
			string(config.ConfigThemeLight),
			string(config.ConfigThemeDracula),
			string(config.ConfigThemeTokyoNight),
		},
		Run: func(cmd *cobra.Command, args []string) { setThemeFunc(ctx, cmd, args) },
	}
	RegisterFlag(ctx, themeCmd, *flags.OutputFormatFlag)
	setCmd.AddCommand(themeCmd)
}

func setThemeFunc(ctx *context.Context, cmd *cobra.Command, args []string) {
	themeName := args[0]

	userConfig := ctx.Config
	if userConfig.Interactive == nil {
		userConfig.Interactive = &config.Interactive{}
	}
	userConfig.Theme = config.ConfigTheme(themeName)
	if err := filesystem.WriteConfig(userConfig); err != nil {
		errhandler.HandleFatal(ctx, cmd, err)
		return
	}
	response.HandleSuccess(ctx, cmd, "Theme set to "+themeName, map[string]any{"theme": themeName})
}

func registerSetUpdateCheckCmd(ctx *context.Context, setCmd *cobra.Command) {
	updateCheckCmd := &cobra.Command{
		Use:       "update-check [true|false]",
		Short:     "Enable or disable background CLI update checks.",
		Args:      cobra.ExactArgs(1),
		ValidArgs: []string{"true", "false"},
		Run:       func(cmd *cobra.Command, args []string) { setUpdateCheckFunc(ctx, cmd, args) },
	}
	RegisterFlag(ctx, updateCheckCmd, *flags.OutputFormatFlag)
	setCmd.AddCommand(updateCheckCmd)
}

func setUpdateCheckFunc(ctx *context.Context, cmd *cobra.Command, args []string) {
	enabled, err := strconv.ParseBool(args[0])
	if err != nil {
		errhandler.HandleUsage(ctx, cmd, "invalid boolean value: %v", err)
		return
	}

	userConfig := ctx.Config
	userConfig.UpdateCheck = enabled
	if err := filesystem.WriteConfig(userConfig); err != nil {
		errhandler.HandleFatal(ctx, cmd, err)
		return
	}
	strVal := strDisabled
	if enabled {
		strVal = strEnabled
	}
	response.HandleSuccess(ctx, cmd, "CLI update checks "+strVal, map[string]any{"updateCheck": enabled})
}

func registerSetTimeoutCmd(ctx *context.Context, setCmd *cobra.Command) {
	timeoutCmd := &cobra.Command{
		Use:   "timeout DURATION",
		Short: "Set the default timeout for executables.",
		Args:  cobra.ExactArgs(1),
		Run:   func(cmd *cobra.Command, args []string) { setTimeoutFunc(ctx, cmd, args) },
	}
	RegisterFlag(ctx, timeoutCmd, *flags.OutputFormatFlag)
	setCmd.AddCommand(timeoutCmd)
}

func setTimeoutFunc(ctx *context.Context, cmd *cobra.Command, args []string) {
	timeoutStr := args[0]
	timeout, err := time.ParseDuration(timeoutStr)
	if err != nil {
		errhandler.HandleUsage(ctx, cmd, "invalid duration: %v", err)
		return
	}

	userConfig := ctx.Config
	userConfig.DefaultTimeout = timeout
	if err := filesystem.WriteConfig(userConfig); err != nil {
		errhandler.HandleFatal(ctx, cmd, err)
		return
	}
	response.HandleSuccess(ctx, cmd, "Default timeout set to "+timeoutStr,
		map[string]any{"defaultTimeout": timeout.String()})
}

func registerSetLogRetentionCmd(ctx *context.Context, setCmd *cobra.Command) {
	retentionCmd := &cobra.Command{
		Use:   "log-retention",
		Short: "Set how many run logs are kept, by age, total size, and count.",
		Long: "Set how many run logs flow keeps. Each time an executable runs, the oldest logs are removed " +
			"until every limit is met. Only the flags passed are changed; 0 removes that limit.\n\n" +
			fmt.Sprintf("Defaults: --max-age %s, --max-size-mb %d, --max-count %d.",
				config.DefaultLogRetentionMaxAge, config.DefaultLogRetentionMaxSizeMB, config.DefaultLogRetentionMaxCount),
		Example: "  flow config set log-retention --max-age 168h --max-count 200",
		Args:    cobra.NoArgs,
		Run:     func(cmd *cobra.Command, args []string) { setLogRetentionFunc(ctx, cmd, args) },
	}
	RegisterFlag(ctx, retentionCmd, *flags.LogRetentionMaxAgeFlag)
	RegisterFlag(ctx, retentionCmd, *flags.LogRetentionMaxSizeFlag)
	RegisterFlag(ctx, retentionCmd, *flags.LogRetentionMaxCountFlag)
	MarkOneFlagRequired(retentionCmd,
		flags.LogRetentionMaxAgeFlag.Name, flags.LogRetentionMaxSizeFlag.Name, flags.LogRetentionMaxCountFlag.Name)
	RegisterFlag(ctx, retentionCmd, *flags.OutputFormatFlag)
	setCmd.AddCommand(retentionCmd)
}

func setLogRetentionFunc(ctx *context.Context, cmd *cobra.Command, _ []string) {
	userConfig := ctx.Config
	retention := config.LogRetention{}
	if userConfig.LogRetention != nil {
		retention = *userConfig.LogRetention
	}

	changed := cmd.Flags().Changed
	if changed(flags.LogRetentionMaxAgeFlag.Name) {
		raw := flags.ValueFor[string](cmd, *flags.LogRetentionMaxAgeFlag, false)
		maxAge, err := time.ParseDuration(raw)
		if err != nil {
			errhandler.HandleUsage(ctx, cmd, "invalid --max-age %q: %v", raw, err)
			return
		}
		retention.MaxAge = &maxAge
	}
	if changed(flags.LogRetentionMaxSizeFlag.Name) {
		maxSize := flags.ValueFor[int](cmd, *flags.LogRetentionMaxSizeFlag, false)
		retention.MaxSizeMB = &maxSize
	}
	if changed(flags.LogRetentionMaxCountFlag.Name) {
		maxCount := flags.ValueFor[int](cmd, *flags.LogRetentionMaxCountFlag, false)
		retention.MaxCount = &maxCount
	}

	// Validated before it is applied, so a rejected value never reaches ctx.Config.
	candidate := *userConfig
	candidate.LogRetention = &retention
	if err := candidate.Validate(); err != nil {
		errhandler.HandleUsage(ctx, cmd, "%v", err)
		return
	}
	userConfig.LogRetention = &retention
	if err := filesystem.WriteConfig(userConfig); err != nil {
		errhandler.HandleFatal(ctx, cmd, err)
		return
	}
	// Effective limits, with defaults filled in; 0 means no limit.
	policy := userConfig.LogRetentionPolicy()
	response.HandleSuccess(ctx, cmd, "Log retention set: "+userConfig.LogRetentionSummary(), map[string]any{
		"maxAge":    policy.MaxAge.String(),
		"maxSizeMB": policy.MaxTotalSize / (1024 * 1024),
		"maxCount":  policy.MaxFiles,
	})
}

func registerSetContainerRuntimeCmd(ctx *context.Context, setCmd *cobra.Command) {
	runtimeCmd := &cobra.Command{
		Use:   "container-runtime [auto|docker|podman]",
		Short: "Set the container runtime that executables set to auto use on this machine.",
		Long: "Set the runtime a container executable with `runtime: auto` (the default) runs with on " +
			"this machine. `auto` detects one: docker, else podman, preferring an engine that is running " +
			"when both are installed. An executable that names docker or podman keeps that runtime.",
		Example:   "  flow config set container-runtime podman",
		Args:      cobra.ExactArgs(1),
		ValidArgs: []string{"auto", "docker", "podman"},
		Run:       func(cmd *cobra.Command, args []string) { setContainerRuntimeFunc(ctx, cmd, args) },
	}
	RegisterFlag(ctx, runtimeCmd, *flags.OutputFormatFlag)
	setCmd.AddCommand(runtimeCmd)
}

func setContainerRuntimeFunc(ctx *context.Context, cmd *cobra.Command, args []string) {
	setContainerConfig(ctx, cmd, func(c *config.Config) error {
		if c.Container == nil {
			c.Container = &config.Container{}
		}
		c.Container.Runtime = config.ContainerRuntime(strings.ToLower(args[0]))
		return nil
	})
}

func registerSetContainerCommandCmd(ctx *context.Context, setCmd *cobra.Command) {
	commandCmd := &cobra.Command{
		Use:   "container-command [docker|podman] COMMAND [-- FLAG...]",
		Short: "Set the command and global flags a container runtime runs with on this machine.",
		Long: "Run COMMAND in place of docker or podman for container executables, with any flags after " +
			"`--` placed before every subcommand. COMMAND must accept that runtime's `run` and `rm` flags, " +
			"such as a Docker-compatible CLI for docker. Set a runtime's own name with no flags to go back " +
			"to the default.",
		Example: "  flow config set container-command docker docker -- --context colima\n" +
			"  flow config set container-command podman podman -- --connection build-vm\n" +
			"  flow config set container-command docker /opt/homebrew/bin/docker\n" +
			"  flow config set container-command docker docker   # back to the default",
		Args: cobra.MinimumNArgs(2),
		ValidArgsFunction: func(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
			if len(args) == 0 {
				return []string{"docker", "podman"}, cobra.ShellCompDirectiveNoFileComp
			}
			return nil, cobra.ShellCompDirectiveDefault
		},
		Run: func(cmd *cobra.Command, args []string) { setContainerCommandFunc(ctx, cmd, args) },
	}
	// A runtime flag given without `--` fails as one of flow's own flags before Run, so the hint
	// has to ride on the parse error.
	commandCmd.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return fmt.Errorf("%w: put the runtime's flags after `--`, e.g. "+
			"`flow config set container-command docker docker -- --context colima`", err)
	})
	RegisterFlag(ctx, commandCmd, *flags.OutputFormatFlag)
	setCmd.AddCommand(commandCmd)
}

func setContainerCommandFunc(ctx *context.Context, cmd *cobra.Command, args []string) {
	// Anything past the command must follow `--`, so a flag meant for the runtime is never read
	// as one of flow's own.
	if dash := cmd.ArgsLenAtDash(); (dash == -1 && len(args) != 2) || (dash != -1 && dash != 2) {
		errhandler.HandleUsage(ctx, cmd, "expected a runtime and a command, then `--` before any flags")
		return
	}
	family := config.ContainerRuntime(strings.ToLower(args[0]))
	setContainerConfig(ctx, cmd, func(c *config.Config) error {
		return c.SetContainerCommand(family, args[1], args[2:])
	})
}

// setContainerConfig applies change to a copy of the config's container settings, and keeps it
// only when the result is valid and written. A rejected value never reaches ctx.Config, which a
// long-lived process (flow mcp, an embedder) goes on using.
func setContainerConfig(ctx *context.Context, cmd *cobra.Command, change func(*config.Config) error) {
	userConfig := ctx.Config
	prev := userConfig.Container
	userConfig.Container = prev.Clone()
	restore := func() { userConfig.Container = prev }

	if err := change(userConfig); err != nil {
		restore()
		errhandler.HandleUsage(ctx, cmd, "%v", err)
		return
	}
	if err := userConfig.Validate(); err != nil {
		restore()
		errhandler.HandleUsage(ctx, cmd, "%v", err)
		return
	}
	if err := filesystem.WriteConfig(userConfig); err != nil {
		restore()
		errhandler.HandleFatal(ctx, cmd, err)
		return
	}
	response.HandleSuccess(ctx, cmd, "Containers set: "+userConfig.ContainerSummary(),
		map[string]any{"container": userConfig.Container})
}

func registerAddConfigCmd(ctx *context.Context, configCmd *cobra.Command) {
	addCmd := &cobra.Command{
		Use:   "add",
		Short: "Add an entry to a global configuration list.",
	}
	verbCmd := &cobra.Command{
		Use:     "verb NAME [NAME...]",
		Short:   "Register custom executable verbs.",
		Long:    configAddVerbLong,
		Example: configAddVerbExamples,
		Args:    cobra.MinimumNArgs(1),
		Run:     func(cmd *cobra.Command, args []string) { addVerbFunc(ctx, cmd, args) },
	}
	RegisterFlag(ctx, verbCmd, *flags.OutputFormatFlag)
	addCmd.AddCommand(verbCmd)
	configCmd.AddCommand(addCmd)
}

func addVerbFunc(ctx *context.Context, cmd *cobra.Command, args []string) {
	userConfig := ctx.Config
	added := make([]string, 0, len(args))
	for _, name := range args {
		if err := executable.ValidateCustomVerbName(name); err != nil {
			errhandler.HandleUsage(ctx, cmd, "%s", err.Error())
			return
		}
		// Cobra matches a subcommand name before an alias, so a verb sharing a command's name would
		// never reach the exec command.
		if isRootCommandName(cmd.Root(), name) {
			errhandler.HandleUsage(ctx, cmd, "verb %q conflicts with the flow %s command", name, name)
			return
		}
		if slices.Contains(userConfig.CustomVerbs, name) || slices.Contains(added, name) {
			continue
		}
		added = append(added, name)
	}
	if len(added) == 0 {
		response.HandleSuccess(ctx, cmd, "Verbs already registered: "+strings.Join(args, ", "), map[string]any{
			"added":       added,
			"customVerbs": userConfig.CustomVerbs,
		})
		return
	}

	userConfig.CustomVerbs = append(userConfig.CustomVerbs, added...)
	if err := filesystem.WriteConfig(userConfig); err != nil {
		errhandler.HandleFatal(ctx, cmd, err)
		return
	}
	executable.RegisterCustomVerbs(userConfig.CustomVerbs...)
	// Executables are validated against the verb set when cached, so resync to pick up the change.
	if err := ctx.ExecutableCache.Update(); err != nil {
		errhandler.HandleFatal(ctx, cmd, err)
		return
	}
	response.HandleSuccess(ctx, cmd, "Registered verbs: "+strings.Join(added, ", "), map[string]any{
		"added":       added,
		"customVerbs": userConfig.CustomVerbs,
	})
}

func isRootCommandName(root *cobra.Command, name string) bool {
	for _, c := range root.Commands() {
		// The exec command's aliases are the verbs themselves.
		if c.Name() == "exec" {
			continue
		}
		if c.Name() == name || slices.Contains(c.Aliases, name) {
			return true
		}
	}
	return name == "help" || name == "completion"
}

func registerRemoveConfigCmd(ctx *context.Context, configCmd *cobra.Command) {
	removeCmd := &cobra.Command{
		Use:     "remove",
		Aliases: []string{"rm"},
		Short:   "Remove an entry from a global configuration list.",
	}
	verbCmd := &cobra.Command{
		Use:     "verb NAME [NAME...]",
		Short:   "Unregister custom executable verbs.",
		Example: configRemoveVerbExamples,
		Args:    cobra.MinimumNArgs(1),
		ValidArgsFunction: func(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
			remaining := slices.DeleteFunc(slices.Clone(ctx.Config.CustomVerbs), func(v string) bool {
				return slices.Contains(args, v)
			})
			return remaining, cobra.ShellCompDirectiveNoFileComp
		},
		Run: func(cmd *cobra.Command, args []string) { removeVerbFunc(ctx, cmd, args) },
	}
	RegisterFlag(ctx, verbCmd, *flags.OutputFormatFlag)
	removeCmd.AddCommand(verbCmd)
	configCmd.AddCommand(removeCmd)
}

func removeVerbFunc(ctx *context.Context, cmd *cobra.Command, args []string) {
	userConfig := ctx.Config
	for _, name := range args {
		if !slices.Contains(userConfig.CustomVerbs, name) {
			errhandler.HandleUsage(ctx, cmd, "verb %q is not a registered custom verb", name)
			return
		}
	}
	userConfig.CustomVerbs = slices.DeleteFunc(userConfig.CustomVerbs, func(v string) bool {
		return slices.Contains(args, v)
	})
	if err := filesystem.WriteConfig(userConfig); err != nil {
		errhandler.HandleFatal(ctx, cmd, err)
		return
	}
	executable.RegisterCustomVerbs(userConfig.CustomVerbs...)
	// Executables are validated against the verb set when cached, so resync to pick up the change.
	if err := ctx.ExecutableCache.Update(); err != nil {
		errhandler.HandleFatal(ctx, cmd, err)
		return
	}
	response.HandleSuccess(ctx, cmd, "Removed verbs: "+strings.Join(args, ", "), map[string]any{
		"removed":     args,
		"customVerbs": userConfig.CustomVerbs,
	})
}

func registerConfigGetCmd(ctx *context.Context, configCmd *cobra.Command) {
	getCmd := &cobra.Command{
		Use:     "get",
		Aliases: []string{"view", "show", "current"},
		Short:   "Get the current global configuration values.",
		Args:    cobra.NoArgs,
		PreRun:  func(cmd *cobra.Command, args []string) { StartTUI(ctx, cmd) },
		PostRun: func(cmd *cobra.Command, args []string) { WaitForTUI(ctx, cmd) },
		Run:     func(cmd *cobra.Command, args []string) { getConfigFunc(ctx, cmd, args) },
	}
	RegisterFlag(ctx, getCmd, *flags.OutputFormatFlag)
	configCmd.AddCommand(getCmd)
}

func getConfigFunc(ctx *context.Context, cmd *cobra.Command, _ []string) {
	userConfig := ctx.Config
	outputFormat := flags.ValueFor[string](cmd, *flags.OutputFormatFlag, false)
	if TUIEnabled(ctx, cmd) {
		view := configIO.NewUserConfigView(ctx.TUIContainer(), *userConfig)
		SetView(ctx, cmd, view)
	} else {
		configIO.PrintUserConfig(outputFormat, userConfig)
	}
}

const (
	configLong = `Manage global flow configuration. Settings are stored in the flow config file and apply
across all workspaces unless overridden.

Use 'config get' to view current values and 'config set &lt;setting&gt;' subcommands to change them.`

	configNamespaceExamples = `
  flow config set namespace myproject
  flow config set namespace default
`

	configAddVerbLong = `Register one or more custom executable verbs. Custom verbs are standalone (they do not join a
built-in alias group) and can be used in flow files and on the command line like any built-in verb.

Custom verbs are stored in your user config, so anyone running a flow file that uses one needs to
register it too.`

	configAddVerbExamples = `
  flow config add verb status
  flow config add verb status health
`

	configRemoveVerbExamples = `
  flow config remove verb status
`

	strEnabled  = "enabled"
	strDisabled = "disabled"
)
