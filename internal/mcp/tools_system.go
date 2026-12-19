//nolint:nilerr
package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/flowexec/flow/v2/pkg/filesystem"
)

// Documentation URLs — kept as constants so a get_info call returns pointers rather
// than embedding the full content (which would balloon the response to ~20KB).
const (
	docsBaseURL    = "https://flowexec.io"
	docsLLMsTxtURL = docsBaseURL + "/llms.txt"

	flowInfoSummary = "Flow is a local automation platform. " +
		"Executables (tasks) are declared in *.flow YAML files; workspaces group them by project " +
		"and are rooted at a flow.yaml config. Templates (*.flow.tmpl) generate new workflows. " +
		"Secrets live in vaults. Use the `get_executable`, `list_executables`, and `execute` tools to " +
		"explore and run; use `write_flowfile` to author new files. Refer to llms.txt for full docs."
)

func addSystemTools(srv *server.MCPServer, executor CommandExecutor) {
	getFlowInfo := mcp.NewTool("get_info",
		mcp.WithDescription(
			"The flow environment: the current workspace, this connection's session ID, schema URLs for "+
				"authoring .flow files, and the docs index (llms.txt). Call it first in a session. The session "+
				"ID tags every run this connection launches (`flow logs --session`)."),
	)
	getFlowInfo.Annotations = mcp.ToolAnnotation{
		Title:           "Get flow information and current context",
		DestructiveHint: boolPtr(false), ReadOnlyHint: boolPtr(true),
		IdempotentHint: boolPtr(false), OpenWorldHint: boolPtr(false),
	}
	srv.AddTool(getFlowInfo, getInfoHandler)

	getExecutionLogs := mcp.NewTool("get_execution_logs",
		mcp.WithDescription("Recent runs' metadata and output, for debugging a failure or reporting on a past "+
			"task. Returns metadata only (ref, status, exitCode, error) unless `tail`, `grep` or `content` asks "+
			"for output. Works on running executions too, as a snapshot so far."),
		mcp.WithBoolean("last", mcp.Description("Only the latest run")),
		mcp.WithString("id", mcp.Description("Only this run, by an `id` from here or `flow logs`")),
		mcp.WithBoolean("mine", mcp.Description("Only runs this MCP session launched")),
		mcp.WithString("source", mcp.Description("Run origin: cli or mcp")),
		mcp.WithString("session", mcp.Description("Only runs from this provenance session ID")),
		mcp.WithString("status", mcp.Description("running, completed, failed or cancelled")),
		mcp.WithString("cursor", mcp.Description("Next-page cursor")),
		mcp.WithBoolean("content", mcp.Description("Include log output, capped by `max_bytes`. Implied by "+
			"`tail` and `grep`.")),
		mcp.WithNumber("tail", mcp.Description("Only the last N log lines; best for debugging, since errors "+
			"come last. Implies `content`.")),
		mcp.WithString("grep", mcp.Description("Only log lines matching this regex, applied before `tail`. "+
			"Implies `content`.")),
		mcp.WithString("stream", mcp.Description("Only log lines from one output stream: stderr, or stdout "+
			"for every other line. Applied before `grep`. Implies `content`."),
			mcp.Enum("stdout", "stderr")),
		mcp.WithNumber("max_bytes", mcp.Description(fmt.Sprintf(
			"Keep the last N bytes of output per run (default %d, max %d)",
			defaultLogContentMaxBytes, maxLogContentMaxBytes))),
	)
	getExecutionLogs.Annotations = mcp.ToolAnnotation{
		Title:           "Get execution logs",
		DestructiveHint: boolPtr(false), ReadOnlyHint: boolPtr(true),
		IdempotentHint: boolPtr(true), OpenWorldHint: boolPtr(true),
	}
	srv.AddTool(getExecutionLogs, getExecutionLogsHandler(executor))

	sync := mcp.NewTool("sync_executables",
		mcp.WithDescription("Refresh cached workspaces and executables, e.g. after .flow files change outside "+
			"write_flowfile. Also pulls git-sourced workspaces from their remotes; one with local changes "+
			"is skipped and named in the output."),
	)
	sync.Annotations = mcp.ToolAnnotation{
		Title:           "Sync executable and workspace state",
		DestructiveHint: boolPtr(false), ReadOnlyHint: boolPtr(false),
		IdempotentHint: boolPtr(false), OpenWorldHint: boolPtr(true),
	}
	srv.AddTool(sync, syncStateHandler(srv, executor))
}

func getInfoHandler(ctx context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	cfg, err := filesystem.LoadConfig()
	if err != nil {
		return toolError(ErrCodeInternal, fmt.Sprintf("failed to load user config: %s", err)), nil
	}
	cfg.SetDefaults()

	// Resolution walks up from this process's directory, so a workspace found there but absent
	// from the config still reports correctly. Callers need to know which case they are in:
	// an unregistered workspace cannot be switched to, and its executables live only here.
	var wsName, wsPath, wsSource string
	var wsRegistered bool
	var agentInstructions string
	res, err := filesystem.ResolveWorkspace(cfg, filesystem.ResolveOptions{})
	if err != nil {
		return toolError(ErrCodeInternal, fmt.Sprintf("failed to resolve current workspace: %s", err)), nil
	}
	if res != nil {
		wsName, wsPath = res.Name, res.Path
		wsSource, wsRegistered = string(res.Source), res.Registered
		if ws, wsErr := filesystem.LoadWorkspaceConfig(wsName, wsPath); wsErr == nil {
			agentInstructions = resolveAgentInstructions(ws, cfg)
		}
	}

	output := FlowInfoOutput{
		CurrentContext: CurrentContext{
			Workspace:           wsName,
			Namespace:           cfg.CurrentNamespace,
			Vault:               cfg.CurrentVaultName(),
			WorkspaceMode:       string(cfg.WorkspaceMode),
			WorkspacePath:       wsPath,
			WorkspaceRegistered: wsRegistered,
			WorkspaceSource:     wsSource,
			SessionID:           mcpProvenance(ctx).Session,
			AgentInstructions:   agentInstructions,
		},
		Summary:    flowInfoSummary,
		DocsURL:    docsBaseURL,
		LLMsTxtURL: docsLLMsTxtURL,
		SchemaURLs: SchemaURLs{
			FlowFile:  docsBaseURL + "/schemas/flowfile_schema.json",
			Workspace: docsBaseURL + "/schemas/workspace_schema.json",
			Template:  docsBaseURL + "/schemas/template_schema.json",
			Config:    docsBaseURL + "/schemas/config_schema.json",
		},
		GuideURLs: map[string]string{
			"concepts":      docsBaseURL + "/guides/concepts",
			"fileTypes":     docsBaseURL + "/guides/executables",
			"firstWorkflow": docsBaseURL + "/guides/first-workflow",
			"workspaces":    docsBaseURL + "/guides/workspaces",
			"templates":     docsBaseURL + "/guides/templating",
			"secrets":       docsBaseURL + "/guides/secrets",
		},
	}

	jsonData, err := json.Marshal(output)
	if err != nil {
		return toolError(ErrCodeInternal, fmt.Sprintf("failed to marshal response: %s", err)), nil
	}

	return mcp.NewToolResultStructured(output, string(jsonData)), nil
}

// Log-content byte caps enforced server-side so an under-specified request can't flood the
// context window with an unbounded log dump.
const (
	defaultLogContentMaxBytes = 50_000
	maxLogContentMaxBytes     = 200_000
)

func getExecutionLogsHandler(executor CommandExecutor) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		last := request.GetBool("last", false)
		cursor := request.GetString("cursor", "")
		source := request.GetString("source", "")
		session := request.GetString("session", "")
		status := request.GetString("status", "")
		id := request.GetString("id", "")

		// `mine` scopes results to the calling MCP session's own runs so an agent can review
		// exactly what it launched — resolved from the live session, not client-supplied.
		if request.GetBool("mine", false) {
			prov := mcpProvenance(ctx)
			source = prov.Source
			if prov.Session != "" {
				session = prov.Session
			}
		}

		cmdArgs := []string{"logs", outputFlag, outputJSON}
		if last {
			cmdArgs = append(cmdArgs, "--last")
		}
		if id != "" {
			cmdArgs = append(cmdArgs, "--id", id)
		}
		if source != "" {
			cmdArgs = append(cmdArgs, "--source", source)
		}
		if session != "" {
			cmdArgs = append(cmdArgs, "--session", session)
		}
		if status != "" {
			cmdArgs = append(cmdArgs, "--status", status)
		}
		cmdArgs = append(cmdArgs, logContentArgs(request)...)

		output, err := executor.Execute(cmdArgs...)
		if err != nil {
			return toolError(ErrCodeExecutionFailed, fmt.Sprintf("Failed to get flow execution logs: %s", output)), nil
		}

		// If requesting last log only, no pagination needed — wrap in list output.
		if last {
			var entry LogEntry
			if err := json.Unmarshal([]byte(output), &entry); err != nil {
				// Return raw output if we can't parse it.
				return mcp.NewToolResultText(output), nil
			}
			result := LogListOutput{
				History:    []LogEntry{entry},
				TotalCount: 1,
			}
			jsonData, _ := json.Marshal(result)
			return mcp.NewToolResultStructured(result, string(jsonData)), nil
		}

		// Parse the CLI list output and apply pagination.
		var cliOutput struct {
			History []LogEntry `json:"history"`
		}
		if err := json.Unmarshal([]byte(output), &cliOutput); err != nil {
			return mcp.NewToolResultText(output), nil
		}

		page, nextCursor, totalCount, err := paginate(cliOutput.History, cursor, defaultPageSize)
		if err != nil {
			return toolError(ErrCodeInvalidInput, err.Error()), nil
		}

		result := LogListOutput{
			History:    page,
			NextCursor: nextCursor,
			TotalCount: totalCount,
		}
		jsonData, _ := json.Marshal(result)
		return mcp.NewToolResultStructured(result, string(jsonData)), nil
	}
}

// logContentArgs translates the content-related request parameters into `flow logs` flags.
// It returns no flags unless content was requested (via content/tail/grep/stream), and always
// enforces a byte cap — clamped into [1, maxLogContentMaxBytes] — so an under-specified
// request can't flood the context window with an unbounded log dump.
func logContentArgs(request mcp.CallToolRequest) []string {
	tail := request.GetInt("tail", 0)
	grep := request.GetString("grep", "")
	stream := request.GetString("stream", "")
	if !request.GetBool("content", false) && tail <= 0 && grep == "" && stream == "" {
		return nil
	}

	maxBytes := request.GetInt("max_bytes", 0)
	if maxBytes <= 0 {
		maxBytes = defaultLogContentMaxBytes
	}
	if maxBytes > maxLogContentMaxBytes {
		maxBytes = maxLogContentMaxBytes
	}

	args := []string{"--content", "--max-bytes", strconv.Itoa(maxBytes)}
	if tail > 0 {
		args = append(args, "--tail", strconv.Itoa(tail))
	}
	if grep != "" {
		args = append(args, "--grep", grep)
	}
	if stream != "" {
		args = append(args, "--stream", stream)
	}
	return args
}

func syncStateHandler(srv *server.MCPServer, executor CommandExecutor) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var progressToken any
		if request.Params.Meta != nil {
			progressToken = request.Params.Meta.ProgressToken
		}

		sendProgress(srv, ctx, progressToken, 0, 1, "Syncing state")
		output, err := executor.ExecuteContext(ctx, "sync")

		if ctx.Err() != nil {
			return toolError(ErrCodeCancelled, "sync was cancelled"), nil
		}

		if err != nil {
			return toolError(ErrCodeExecutionFailed, fmt.Sprintf("Failed to sync flow's state: %s", output)), nil
		}

		sendProgress(srv, ctx, progressToken, 1, 1, "Complete")
		srv.SendNotificationToAllClients("notifications/resources/list_changed", nil)

		result := SyncOutput{Output: output}
		jsonData, _ := json.Marshal(result)
		return mcp.NewToolResultStructured(result, string(jsonData)), nil
	}
}
