package internal

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"

	"github.com/flowexec/flow/v2/pkg/context"
	flowerrors "github.com/flowexec/flow/v2/pkg/errors"
	"github.com/flowexec/flow/v2/pkg/filesystem"
	"github.com/flowexec/flow/v2/types/config"
)

// runConfigCmd runs a `flow config` subcommand with an exit hook that returns, as an embedder's
// would, so a handler that keeps going after a usage error shows up as a write or success output.
func runConfigCmd(t *testing.T, args ...string) (ctx *context.Context, stdout string, exitCodes []int) {
	t.Helper()
	t.Setenv(filesystem.FlowConfigDirEnvVar, t.TempDir())

	origExit := flowerrors.ExitFunc
	t.Cleanup(func() { flowerrors.ExitFunc = origExit })
	flowerrors.ExitFunc = func(code int) { exitCodes = append(exitCodes, code) }

	dir := t.TempDir()
	out, err := os.Create(filepath.Join(dir, "stdout"))
	if err != nil {
		t.Fatalf("unable to create stdout file: %v", err)
	}
	in, err := os.Create(filepath.Join(dir, "stdin"))
	if err != nil {
		t.Fatalf("unable to create stdin file: %v", err)
	}
	errOut, err := os.Create(filepath.Join(dir, "stderr"))
	if err != nil {
		t.Fatalf("unable to create stderr file: %v", err)
	}
	t.Cleanup(func() { _ = out.Close(); _ = in.Close(); _ = errOut.Close() })

	ctx = &context.Context{Config: &config.Config{CurrentNamespace: "original"}}
	ctx.SetIO(in, out)
	ctx.SetStdErr(errOut)

	root := &cobra.Command{Use: "flow"}
	RegisterConfigCmd(ctx, root)
	root.SetArgs(append(args, "--output", "json"))
	if err := root.Execute(); err != nil {
		t.Fatalf("command returned an error: %v", err)
	}

	data, err := os.ReadFile(out.Name())
	if err != nil {
		t.Fatalf("unable to read stdout: %v", err)
	}
	return ctx, string(data), exitCodes
}

func assertNoConfigWritten(t *testing.T) {
	t.Helper()
	if _, err := os.Stat(filesystem.UserConfigFilePath()); !os.IsNotExist(err) {
		t.Errorf("config file was written after a usage error (stat err: %v)", err)
	}
}

func TestConfigSet_StopsAfterUsageError(t *testing.T) {
	cases := []struct {
		name  string
		args  []string
		check func(t *testing.T, cfg *config.Config)
	}{
		{
			name: "invalid namespace",
			args: []string{"config", "set", "namespace", "parent//child"},
			check: func(t *testing.T, cfg *config.Config) {
				if cfg.CurrentNamespace != "original" {
					t.Errorf("CurrentNamespace = %q, want it unchanged", cfg.CurrentNamespace)
				}
			},
		},
		{
			name: "invalid log retention max age",
			args: []string{"config", "set", "log-retention", "--max-age", "bogus"},
			check: func(t *testing.T, cfg *config.Config) {
				if cfg.LogRetention != nil {
					t.Errorf("LogRetention = %+v, want it unset", cfg.LogRetention)
				}
			},
		},
		{
			name: "container command flags without a dash",
			args: []string{"config", "set", "container-command", "docker", "docker", "extra"},
			check: func(t *testing.T, cfg *config.Config) {
				if cfg.Container != nil {
					t.Errorf("Container = %+v, want it unset", cfg.Container)
				}
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, stdout, exitCodes := runConfigCmd(t, tc.args...)
			if len(exitCodes) != 1 {
				t.Fatalf("exit called %d times (%v), want once", len(exitCodes), exitCodes)
			}
			if stdout != "" {
				t.Errorf("success output printed after a usage error: %q", stdout)
			}
			assertNoConfigWritten(t)
			tc.check(t, ctx.Config)
		})
	}
}
