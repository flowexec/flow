package internal

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/pkg/errors"
	"github.com/spf13/cobra"
	"golang.org/x/exp/maps"

	errhandler "github.com/flowexec/flow/v2/cmd/internal/errors"
	"github.com/flowexec/flow/v2/cmd/internal/flags"
	"github.com/flowexec/flow/v2/cmd/internal/response"
	workspaceIO "github.com/flowexec/flow/v2/internal/io/workspace"
	"github.com/flowexec/flow/v2/internal/services/git"
	"github.com/flowexec/flow/v2/pkg/cache"
	"github.com/flowexec/flow/v2/pkg/context"
	flowerrors "github.com/flowexec/flow/v2/pkg/errors"
	"github.com/flowexec/flow/v2/pkg/filesystem"
	"github.com/flowexec/flow/v2/pkg/logger"
	"github.com/flowexec/flow/v2/types/common"
	"github.com/flowexec/flow/v2/types/config"
	"github.com/flowexec/flow/v2/types/workspace"
)

func RegisterWorkspaceCmd(ctx *context.Context, rootCmd *cobra.Command) {
	wsCmd := &cobra.Command{
		Use:     "workspace",
		Aliases: []string{"ws", "workspaces"},
		Short:   "Manage development workspaces.",
		Long:    workspaceLong,
	}
	registerAddWorkspaceCmd(ctx, wsCmd)
	registerUpdateWorkspaceCmd(ctx, wsCmd)
	registerSwitchWorkspaceCmd(ctx, wsCmd)
	registerRemoveWorkspaceCmd(ctx, wsCmd)
	registerListWorkspaceCmd(ctx, wsCmd)
	registerGetWorkspaceCmd(ctx, wsCmd)
	registerCheckoutWorkspaceCmd(ctx, wsCmd)
	rootCmd.AddCommand(wsCmd)
}

func registerAddWorkspaceCmd(ctx *context.Context, wsCmd *cobra.Command) {
	createCmd := &cobra.Command{
		Use:     "add NAME PATH_OR_GIT_URL",
		Aliases: []string{"init", "create", "new"},
		Short:   "Initialize a new workspace from a local path or Git URL.",
		Long: "Initialize a new workspace. PATH_OR_GIT_URL can be a local directory path " +
			"or a Git repository URL (HTTPS or SSH). When a Git URL is provided, " +
			"the repository is cloned to the flow cache directory and registered as a workspace.\n\n" +
			"Examples:\n" +
			"  flow workspace add my-ws ./path/to/dir\n" +
			"  flow workspace add shared https://github.com/org/flows.git\n" +
			"  flow workspace add tools git@github.com:org/tools.git --branch main\n" +
			"  flow workspace add stable https://github.com/org/flows.git --tag v1.0.0\n" +
			"  flow workspace add ops git@github.com:org/app.git --branch flows --checkout ~/dev/app",
		Args: cobra.ExactArgs(2),
		Run:  func(cmd *cobra.Command, args []string) { addWorkspaceFunc(ctx, cmd, args) },
	}
	RegisterFlag(ctx, createCmd, *flags.SetAfterCreateFlag)
	RegisterFlag(ctx, createCmd, *flags.GitBranchFlag)
	RegisterFlag(ctx, createCmd, *flags.GitTagFlag)
	RegisterFlag(ctx, createCmd, *flags.GitDepthFlag)
	RegisterFlag(ctx, createCmd, *flags.CheckoutFlag)
	RegisterFlag(ctx, createCmd, *flags.OutputFormatFlag)
	wsCmd.AddCommand(createCmd)
}

func addWorkspaceFunc(ctx *context.Context, cmd *cobra.Command, args []string) {
	name := args[0]
	pathOrURL := args[1]
	if err := common.ValidateIdentifier("workspace name", name); err != nil {
		errhandler.HandleUsage(ctx, cmd, "%s", err.Error())
	}

	userConfig := ctx.Config
	if _, found := userConfig.Workspaces[name]; found {
		errhandler.HandleUsage(ctx, cmd, "workspace %s already exists at %s", name, userConfig.Workspaces[name])
	}

	branch := flags.ValueFor[string](cmd, *flags.GitBranchFlag, false)
	tag := flags.ValueFor[string](cmd, *flags.GitTagFlag, false)
	depth := flags.ValueFor[int](cmd, *flags.GitDepthFlag, false)
	if branch != "" && tag != "" {
		errhandler.HandleUsage(ctx, cmd, "cannot specify both --branch and --tag")
	}
	checkout := ""
	if raw := flags.ValueFor[string](cmd, *flags.CheckoutFlag, false); raw != "" {
		if !git.IsGitURL(pathOrURL) {
			errhandler.HandleUsage(ctx, cmd, "--checkout is only supported with Git URLs")
		}
		var err error
		if checkout, err = checkoutPath(raw); err != nil {
			errhandler.HandleUsage(ctx, cmd, "%s", err.Error())
		}
	}

	var path string
	if git.IsGitURL(pathOrURL) {
		var (
			source config.GitSource
			err    error
		)
		path, source, err = cloneGitWorkspace(name, pathOrURL, branch, tag, depth)
		if err != nil {
			errhandler.HandleFatal(ctx, cmd, err)
			return
		}
		source.Checkout = checkout
		if userConfig.GitWorkspaces == nil {
			userConfig.GitWorkspaces = make(map[string]config.GitSource)
		}
		userConfig.GitWorkspaces[name] = source
	} else {
		var err error
		path, err = initLocalWorkspace(name, pathOrURL, branch, tag)
		if err != nil {
			errhandler.HandleFatal(ctx, cmd, err)
			return
		}
	}

	userConfig.Workspaces[name] = path

	set := flags.ValueFor[bool](cmd, *flags.SetAfterCreateFlag, false)
	if set {
		userConfig.CurrentWorkspace = name
		logger.Log().Infof("Workspace '%s' set as current workspace", name)
	}

	if err := filesystem.WriteConfig(userConfig); err != nil {
		errhandler.HandleFatal(ctx, cmd, err)
	}

	if err := cache.UpdateAll(ctx.DataStore); err != nil {
		errhandler.HandleFatal(ctx, cmd, errors.Wrap(err, "failure updating cache"))
	}

	response.HandleSuccess(ctx, cmd, fmt.Sprintf("Workspace '%s' created in %s", name, path), map[string]any{
		"name": name,
		"path": path,
	})
}

func initLocalWorkspace(name, pathOrURL, branch, tag string) (string, error) {
	if branch != "" || tag != "" {
		return "", flowerrors.NewUsageError("--branch and --tag flags are only supported with Git URLs")
	}
	path, err := resolveLocalPath(pathOrURL, name)
	if err != nil {
		return "", err
	}
	if !filesystem.WorkspaceConfigExists(path) {
		if err := filesystem.InitWorkspaceConfig(name, path); err != nil {
			return "", err
		}
	}
	return path, nil
}

func cloneGitWorkspace(name, gitURL, branch, tag string, depth int) (string, config.GitSource, error) {
	source := config.GitSource{Remote: gitURL}
	if branch != "" {
		source.Ref = branch
		source.RefType = config.GitSourceRefTypeBranch
	} else if tag != "" {
		source.Ref = tag
		source.RefType = config.GitSourceRefTypeTag
	}

	clonePath, err := git.ClonePath(gitURL)
	if err != nil {
		return "", source, errors.Wrap(err, "unable to determine clone path")
	}

	logger.Log().Infof("Cloning %s...", gitURL)
	if err := git.Clone(gitURL, clonePath, branch, tag, depth); err != nil {
		return "", source, errors.Wrap(err, "unable to clone git repository")
	}

	if filesystem.WorkspaceConfigExists(clonePath) {
		if _, err := filesystem.ReadWorkspaceConfig(name, clonePath); err != nil {
			return "", source, errors.Wrap(err, "unable to load cloned workspace config")
		}
		return clonePath, source, nil
	}

	if err := filesystem.InitWorkspaceConfig(name, clonePath); err != nil {
		return "", source, errors.Wrap(err, "unable to write default workspace config")
	}
	return clonePath, source, nil
}

// prepareGitWorkspacePull returns a workspace's config, ready to pull if GitRemote is set. For a
// clone flow manages, it also applies the recorded git source, moving it out of flow.yaml or
// recovering it from the clone if an earlier version of flow left it there or lost it, and repairs
// flow.yaml. A checkout the user owns is left alone: its flow.yaml is the only source of truth.
func prepareGitWorkspacePull(ctx *context.Context, name, path string) (*workspace.Workspace, error) {
	source, recorded := ctx.Config.GitWorkspaces[name]
	managed := git.IsManagedClone(path) || (recorded && git.IsCloneOf(path, source.Remote))
	if managed && !git.IsRepoRoot(path) {
		return nil, fmt.Errorf(
			"clone at %s is missing or is not a git repository; delete it, switch away if it is the "+
				"current workspace, run 'flow workspace remove %s', and add the workspace again", path, name)
	}

	wsCfg, err := filesystem.LoadWorkspaceConfig(name, path)
	if err != nil || !managed {
		return wsCfg, err
	}

	filesystem.ApplyGitSource(wsCfg, ctx.Config, name)
	if wsCfg.GitRemote == "" {
		remote, ref, refType, err := git.DetectSource(path)
		if err != nil {
			return nil, errors.Wrap(err, "unable to detect git source of clone")
		}
		if ref == "" {
			return nil, fmt.Errorf(
				"clone at %s has a detached HEAD and no recorded branch or tag; remove the workspace "+
					"and add it again with --branch or --tag", path)
		}
		wsCfg.GitRemote, wsCfg.GitRef, wsCfg.GitRefType = remote, ref, workspace.WorkspaceGitRefType(refType)
	}

	if _, found := ctx.Config.GitWorkspaces[name]; !found {
		if ctx.Config.GitWorkspaces == nil {
			ctx.Config.GitWorkspaces = make(map[string]config.GitSource)
		}
		ctx.Config.GitWorkspaces[name] = config.GitSource{
			Remote:  wsCfg.GitRemote,
			Ref:     wsCfg.GitRef,
			RefType: config.GitSourceRefType(wsCfg.GitRefType),
		}
		if err := filesystem.WriteConfig(ctx.Config); err != nil {
			return nil, errors.Wrap(err, "unable to record git source in config")
		}
	}

	restored, err := git.RepairWorkspaceConfig(path, name)
	if err != nil {
		return nil, errors.Wrap(err, "unable to repair flow.yaml in clone")
	}
	if restored {
		logger.Log().Infof("Restored the upstream %s in workspace '%s'", filesystem.WorkspaceConfigFileName, name)
	}
	return wsCfg, nil
}

func resolveLocalPath(path, name string) (string, error) {
	switch {
	case path == "":
		return filepath.Join(filesystem.CachedDataDirPath(), name), nil
	case path == "." || strings.HasPrefix(path, "./"):
		wd, err := os.Getwd()
		if err != nil {
			return "", err
		}
		if path == "." {
			return wd, nil
		}
		return filepath.Join(wd, path[2:]), nil
	case path == "~" || strings.HasPrefix(path, "~/"):
		hd, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		if path == "~" {
			return hd, nil
		}
		return filepath.Join(hd, path[2:]), nil
	case !filepath.IsAbs(path):
		wd, err := os.Getwd()
		if err != nil {
			return "", err
		}
		return filepath.Join(wd, path), nil
	default:
		return filepath.Clean(path), nil
	}
}

func registerUpdateWorkspaceCmd(ctx *context.Context, wsCmd *cobra.Command) {
	updateCmd := &cobra.Command{
		Use:     "update [NAME]",
		Aliases: []string{"pull", "sync"},
		Short:   "Pull latest changes for a git-sourced workspace.",
		Long: "Pull the latest changes from the git remote for a workspace that was added from a Git URL. " +
			"If NAME is omitted, the current workspace is used.\n\n" +
			"This respects the branch or tag that was originally specified when the workspace was added. " +
			"A branch is fetched and fast-forwarded only, whatever your git pull settings; if it has " +
			"diverged from the remote, nothing is changed and both sides' commit counts are reported.\n" +
			"Use --force to discard local changes and hard reset to the remote.",
		Args: cobra.MaximumNArgs(1),
		ValidArgsFunction: func(_ *cobra.Command, _ []string, _ string) ([]cobra.Completion, cobra.ShellCompDirective) {
			return maps.Keys(ctx.Config.Workspaces), cobra.ShellCompDirectiveNoFileComp
		},
		Run: func(cmd *cobra.Command, args []string) { updateWorkspaceFunc(ctx, cmd, args) },
	}
	RegisterFlag(ctx, updateCmd, *flags.ForceFlag)
	RegisterFlag(ctx, updateCmd, *flags.OutputFormatFlag)
	wsCmd.AddCommand(updateCmd)
}

func updateWorkspaceFunc(ctx *context.Context, cmd *cobra.Command, args []string) {
	var workspaceName, wsPath string
	if len(args) == 1 {
		workspaceName = args[0]
		wsPath = ctx.Config.Workspaces[workspaceName]
		if wsPath == "" {
			errhandler.HandleFatal(ctx, cmd, flowerrors.WorkspaceNotFoundError{Workspace: workspaceName})
		}
	} else {
		if ctx.CurrentWorkspace == nil {
			errhandler.HandleUsage(ctx, cmd, "no current workspace set")
		}
		workspaceName = ctx.CurrentWorkspace.AssignedName()
		wsPath = ctx.CurrentWorkspace.Location()
	}

	force := flags.ValueFor[bool](cmd, *flags.ForceFlag, false)

	wsCfg, err := prepareGitWorkspacePull(ctx, workspaceName, wsPath)
	if err != nil {
		errhandler.HandleFatal(ctx, cmd, errors.Wrap(err, "unable to load workspace config"))
	}

	if wsCfg.GitRemote == "" {
		errhandler.HandleUsage(ctx, cmd, "workspace '%s' is not a git-sourced workspace", workspaceName)
	}

	if force {
		logger.Log().Warnf(
			"Force updating workspace '%s' from %s (local changes will be discarded)...",
			workspaceName, wsCfg.GitRemote,
		)
	} else {
		logger.Log().Infof("Updating workspace '%s' from %s...", workspaceName, wsCfg.GitRemote)
	}

	if force {
		err = git.ResetPull(wsPath, wsCfg.GitRef, string(wsCfg.GitRefType))
	} else {
		err = git.Pull(wsPath, wsCfg.GitRef, string(wsCfg.GitRefType))
	}
	if err != nil {
		if !force {
			logger.Log().Warnf("%s", updateFailureHint(workspaceName, wsPath, err))
		}
		errhandler.HandleFatal(ctx, cmd, errors.Wrap(err, "unable to update workspace"))
	}

	if err := cache.UpdateAll(ctx.DataStore); err != nil {
		errhandler.HandleFatal(ctx, cmd, errors.Wrap(err, "failure updating cache"))
	}

	response.HandleSuccess(ctx, cmd, fmt.Sprintf("Workspace '%s' updated", workspaceName), map[string]any{
		"name": workspaceName,
		"path": wsPath,
	})
}

// updateFailureHint suggests how to recover from a failed update. Reconciling comes first: --force
// discards local work.
func updateFailureHint(name, path string, err error) string {
	var diverged *git.DivergedError
	if errors.As(err, &diverged) {
		return fmt.Sprintf(
			"Hint: reconcile '%s' in %s (for example 'git merge origin/%s' or 'git rebase origin/%s', "+
				"then push), and update again. --force would discard its %d local commit(s).",
			name, path, diverged.Branch, diverged.Branch, diverged.Ahead,
		)
	}
	return fmt.Sprintf(
		"Hint: if local changes in %s block the update, commit or stash them; "+
			"--force discards them and hard resets '%s' to the remote.",
		path, name,
	)
}

func registerSwitchWorkspaceCmd(ctx *context.Context, setCmd *cobra.Command) {
	workspaceCmd := &cobra.Command{
		Use:     "switch NAME",
		Aliases: []string{"set", "use"},
		Short:   "Switch the current workspace.",
		Example: workspaceSwitchExamples,
		Args:    cobra.ExactArgs(1),
		ValidArgsFunction: func(_ *cobra.Command, _ []string, _ string) ([]cobra.Completion, cobra.ShellCompDirective) {
			return maps.Keys(ctx.Config.Workspaces), cobra.ShellCompDirectiveNoFileComp
		},
		Run: func(cmd *cobra.Command, args []string) { switchWorkspaceFunc(ctx, cmd, args) },
	}
	RegisterFlag(ctx, workspaceCmd, *flags.FixedWsModeFlag)
	RegisterFlag(ctx, workspaceCmd, *flags.OutputFormatFlag)
	setCmd.AddCommand(workspaceCmd)
}

func switchWorkspaceFunc(ctx *context.Context, cmd *cobra.Command, args []string) {
	ws := args[0]
	userConfig := ctx.Config
	if _, found := userConfig.Workspaces[ws]; !found {
		// Switching persists a name into the config, so a workspace that exists only because
		// flow found its flow.yaml from here cannot be switched to — say so rather than
		// reporting it as missing when the user is standing in it.
		if ctx.CurrentWorkspaceName() == ws && !ctx.WorkspaceIsRegistered() {
			errhandler.HandleUsage(ctx, cmd,
				"workspace '%s' was discovered at %s but is not registered - run 'flow workspace add %s %s' first",
				ws, ctx.CurrentWorkspace.Location(), ws, ctx.CurrentWorkspace.Location())
			return
		}
		errhandler.HandleFatal(ctx, cmd, flowerrors.WorkspaceNotFoundError{Workspace: ws})
	}
	userConfig.CurrentWorkspace = ws
	fixedMode := flags.ValueFor[bool](cmd, *flags.FixedWsModeFlag, false)
	if fixedMode {
		userConfig.WorkspaceMode = config.ConfigWorkspaceModeFixed
	}

	if err := filesystem.WriteConfig(userConfig); err != nil {
		errhandler.HandleFatal(ctx, cmd, err)
	}
	response.HandleSuccess(ctx, cmd, "Workspace set to "+ws, map[string]any{
		"name": ws,
	})
}

func registerRemoveWorkspaceCmd(ctx *context.Context, wsCmd *cobra.Command) {
	deleteCmd := &cobra.Command{
		Use:     "remove NAME",
		Aliases: []string{"delete", "rm"},
		Short:   "Remove an existing workspace.",
		Long: "Remove an existing workspace. File contents will remain in the corresponding directory but the " +
			"workspace will be unlinked from the flow global configurations.\nNote: You cannot remove the current workspace.",
		Args: cobra.ExactArgs(1),
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			return maps.Keys(ctx.Config.Workspaces), cobra.ShellCompDirectiveNoFileComp
		},
		Run: func(cmd *cobra.Command, args []string) { removeWorkspaceFunc(ctx, cmd, args) },
	}
	RegisterFlag(ctx, deleteCmd, *flags.OutputFormatFlag)
	RegisterFlag(ctx, deleteCmd, *flags.YesFlag)
	wsCmd.AddCommand(deleteCmd)
}

func removeWorkspaceFunc(ctx *context.Context, cmd *cobra.Command, args []string) {
	name := args[0]

	userConfig := ctx.Config
	if name == userConfig.CurrentWorkspace {
		errhandler.HandleUsage(ctx, cmd, "cannot remove the current workspace")
	}
	if _, found := userConfig.Workspaces[name]; !found {
		errhandler.HandleFatal(ctx, cmd, flowerrors.WorkspaceNotFoundError{Workspace: name})
	}

	if !confirmed(ctx, cmd, fmt.Sprintf("Are you sure you want to remove the workspace '%s'?", name)) {
		return
	}

	wsPath := userConfig.Workspaces[name]
	delete(userConfig.Workspaces, name)
	delete(userConfig.GitWorkspaces, name)
	if err := filesystem.WriteConfig(userConfig); err != nil {
		errhandler.HandleFatal(ctx, cmd, err)
	}
	if filesystem.WorkspaceConfigExists(wsPath) {
		// The directory keeps its flow.yaml, so flow will still find it by walking up — just
		// under its directory name rather than the name being removed here.
		logger.Log().Infof(
			"%s still has a %s, so running from %s resolves to the workspace '%s'",
			wsPath, filesystem.WorkspaceConfigFileName, wsPath, filepath.Base(wsPath),
		)
	}

	if err := cache.UpdateAll(ctx.DataStore); err != nil {
		errhandler.HandleFatal(ctx, cmd, errors.Wrap(err, "unable to update cache"))
	}

	response.HandleSuccess(ctx, cmd, fmt.Sprintf("Workspace '%s' deleted", name), map[string]any{
		"name": name,
	})
}

func registerListWorkspaceCmd(ctx *context.Context, wsCmd *cobra.Command) {
	listCmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List all registered workspaces.",
		Args:    cobra.NoArgs,
		PreRun:  func(cmd *cobra.Command, args []string) { StartTUI(ctx, cmd) },
		PostRun: func(cmd *cobra.Command, args []string) { WaitForTUI(ctx, cmd) },
		Run:     func(cmd *cobra.Command, args []string) { listWorkspaceFunc(ctx, cmd, args) },
	}
	RegisterFlag(ctx, listCmd, *flags.OutputFormatFlag)
	RegisterFlag(ctx, listCmd, *flags.FilterTagFlag)
	RegisterFlag(ctx, listCmd, *flags.FilterAnnotationFlag)
	wsCmd.AddCommand(listCmd)
}

func listWorkspaceFunc(ctx *context.Context, cmd *cobra.Command, _ []string) {
	outputFormat := flags.ValueFor[string](cmd, *flags.OutputFormatFlag, false)
	tagsFilter := flags.ValueFor[[]string](cmd, *flags.FilterTagFlag, false)
	annotationFilter := flags.ValueFor[[]string](cmd, *flags.FilterAnnotationFlag, false)

	workspaceCache, err := ctx.WorkspacesCache.GetLatestData()
	if err != nil {
		errhandler.HandleFatal(ctx, cmd, errors.Wrap(err, "failure loading workspace configs from cache"))
	}

	filteredWorkspaces := make([]*workspace.Workspace, 0)
	for name, ws := range workspaceCache.Workspaces {
		location := workspaceCache.WorkspaceLocations[name]
		ws.SetContext(name, location)
		if !common.Tags(ws.Tags).HasAnyTag(tagsFilter) {
			continue
		}
		if !common.Annotations(ws.Annotations).MatchesAnnotationSelectors(annotationFilter) {
			continue
		}
		filteredWorkspaces = append(filteredWorkspaces, ws)
	}

	if len(filteredWorkspaces) == 0 {
		errhandler.HandleFatal(ctx, cmd, fmt.Errorf("no workspaces found"))
	}

	if TUIEnabled(ctx, cmd) {
		view := workspaceIO.NewWorkspaceListView(ctx, filteredWorkspaces)
		SetView(ctx, cmd, view)
	} else {
		workspaceIO.PrintWorkspaceList(outputFormat, filteredWorkspaces)
	}
}

func registerGetWorkspaceCmd(ctx *context.Context, wsCmd *cobra.Command) {
	viewCmd := &cobra.Command{
		Use:     "get NAME",
		Aliases: []string{"show", "view", "info"},
		Short:   "Get workspace details. If the name is omitted, the current workspace is used.",
		Args:    cobra.MaximumNArgs(1),
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			return maps.Keys(ctx.Config.Workspaces), cobra.ShellCompDirectiveNoFileComp
		},
		PreRun:  func(cmd *cobra.Command, args []string) { StartTUI(ctx, cmd) },
		PostRun: func(cmd *cobra.Command, args []string) { WaitForTUI(ctx, cmd) },
		Run:     func(cmd *cobra.Command, args []string) { getWorkspaceFunc(ctx, cmd, args) },
	}
	RegisterFlag(ctx, viewCmd, *flags.OutputFormatFlag)
	wsCmd.AddCommand(viewCmd)
}

const (
	workspaceLong = `Manage flow workspaces. A workspace is a directory (local or git-sourced) that contains
flow files defining your executables. One workspace is active at a time.

Workspaces are registered globally so flow can find executables across projects.
Use 'workspace add' to register a new workspace, 'workspace switch' to change the
active workspace, and 'workspace update' to pull the latest changes from a remote source.`

	workspaceSwitchExamples = `
  flow workspace switch myproject
  flow workspace switch myproject --fixed
`
)

func getWorkspaceFunc(ctx *context.Context, cmd *cobra.Command, args []string) {
	var workspaceName, wsPath string
	if len(args) == 1 {
		workspaceName = args[0]
		wsPath = ctx.Config.Workspaces[workspaceName]
		if wsPath == "" && ctx.CurrentWorkspaceName() == workspaceName {
			wsPath = ctx.CurrentWorkspace.Location()
		}
	} else {
		if ctx.CurrentWorkspace == nil {
			errhandler.HandleUsage(ctx, cmd, "no current workspace set — run 'flow workspace add' to get started")
			return
		}
		workspaceName = ctx.CurrentWorkspace.AssignedName()
		wsPath = ctx.CurrentWorkspace.Location()
		if !ctx.WorkspaceIsRegistered() {
			logger.Log().Infof(
				"workspace '%s' was discovered at %s and is not registered", workspaceName, wsPath)
		}
	}

	if wsPath == "" {
		errhandler.HandleFatal(ctx, cmd, flowerrors.WorkspaceNotFoundError{Workspace: workspaceName})
		return
	}

	wsCfg, err := filesystem.LoadWorkspaceConfig(workspaceName, wsPath)
	if err != nil {
		errhandler.HandleFatal(ctx, cmd, errors.Wrap(err, "failure loading workspace config"))
	} else if wsCfg == nil {
		errhandler.HandleFatal(ctx, cmd, flowerrors.WorkspaceNotFoundError{Workspace: workspaceName})
	}
	filesystem.ApplyGitSource(wsCfg, ctx.Config, workspaceName)

	outputFormat := flags.ValueFor[string](cmd, *flags.OutputFormatFlag, false)
	if TUIEnabled(ctx, cmd) {
		view := workspaceIO.NewWorkspaceView(ctx, wsCfg)
		SetView(ctx, cmd, view)
	} else {
		workspaceIO.PrintWorkspaceConfig(outputFormat, wsCfg)
	}
}

func registerCheckoutWorkspaceCmd(ctx *context.Context, wsCmd *cobra.Command) {
	checkoutCmd := &cobra.Command{
		Use:   "checkout NAME [PATH]",
		Short: "Bind a git workspace to the local clone its executables operate on.",
		Long: "A git workspace can hold only flow files for another repository. Bind it to your local clone of " +
			"that repository, and an executable's dir starting with '@/' resolves there, with the clone's path " +
			"in FLOW_CHECKOUT_DIR. When a run starts inside that repository or one of its worktrees, the " +
			"caller's own working tree is used instead. The binding is stored in your user config.\n\n" +
			"With only NAME, prints the current binding.\n\n" +
			"Examples:\n" +
			"  flow workspace checkout ops ~/dev/app\n" +
			"  flow workspace checkout ops\n" +
			"  flow workspace checkout ops --clear",
		Args: cobra.RangeArgs(1, 2),
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			if len(args) == 0 {
				return maps.Keys(ctx.Config.GitWorkspaces), cobra.ShellCompDirectiveNoFileComp
			}
			return nil, cobra.ShellCompDirectiveFilterDirs
		},
		Run: func(cmd *cobra.Command, args []string) { checkoutWorkspaceFunc(ctx, cmd, args) },
	}
	RegisterFlag(ctx, checkoutCmd, *flags.ClearCheckoutFlag)
	RegisterFlag(ctx, checkoutCmd, *flags.OutputFormatFlag)
	wsCmd.AddCommand(checkoutCmd)
}

func checkoutWorkspaceFunc(ctx *context.Context, cmd *cobra.Command, args []string) {
	name := args[0]
	userConfig := ctx.Config
	if _, found := userConfig.Workspaces[name]; !found {
		errhandler.HandleFatal(ctx, cmd, flowerrors.WorkspaceNotFoundError{Workspace: name})
	}
	source, gitSourced := userConfig.GitWorkspaces[name]
	if !gitSourced {
		errhandler.HandleUsage(ctx, cmd,
			"workspace '%s' is not git-sourced; its executables already use its own directory for '@/'", name)
	}

	clearBinding := flags.ValueFor[bool](cmd, *flags.ClearCheckoutFlag, false)
	switch {
	case clearBinding && len(args) > 1:
		errhandler.HandleUsage(ctx, cmd, "cannot pass a PATH with --clear")
	case !clearBinding && len(args) == 1:
		msg := fmt.Sprintf("Workspace '%s' has no checkout bound", name)
		if source.Checkout != "" {
			msg = fmt.Sprintf("Workspace '%s' is bound to %s", name, source.Checkout)
		}
		response.HandleSuccess(ctx, cmd, msg, map[string]any{"name": name, "checkout": source.Checkout})
		return
	case clearBinding:
		source.Checkout = ""
	default:
		path, err := checkoutPath(args[1])
		if err != nil {
			errhandler.HandleUsage(ctx, cmd, "%s", err.Error())
		}
		source.Checkout = path
	}

	userConfig.GitWorkspaces[name] = source
	if err := filesystem.WriteConfig(userConfig); err != nil {
		errhandler.HandleFatal(ctx, cmd, err)
	}
	msg := fmt.Sprintf("Workspace '%s' checkout cleared", name)
	if source.Checkout != "" {
		msg = fmt.Sprintf("Workspace '%s' bound to %s", name, source.Checkout)
	}
	response.HandleSuccess(ctx, cmd, msg, map[string]any{"name": name, "checkout": source.Checkout})
}

// checkoutPath resolves a checkout argument to an absolute path to an existing directory.
func checkoutPath(raw string) (string, error) {
	path := raw
	if path == "~" || strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		path = filepath.Join(home, path[1:])
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(abs)
	if err != nil || !info.IsDir() {
		return "", fmt.Errorf("checkout %s is not a directory", raw)
	}
	return abs, nil
}
