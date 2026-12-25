package internal

import (
	"testing"

	"github.com/spf13/cobra"

	"github.com/flowexec/flow/v2/cmd/internal/flags"
	flowIO "github.com/flowexec/flow/v2/internal/io"
)

func newLogsFlagCmd(t *testing.T) *cobra.Command {
	t.Helper()
	ctx := nonTTYContext(t)
	cmd := &cobra.Command{Use: "logs"}
	RegisterFlag(ctx, cmd, *flags.OutputFormatFlag)
	RegisterFlag(ctx, cmd, *flags.LastLogEntryFlag)
	RegisterFlag(ctx, cmd, *flags.LogFilterStatusFlag)
	RegisterFlag(ctx, cmd, *flags.LogContentFlag)
	RegisterFlag(ctx, cmd, *flags.LogTailFlag)
	RegisterFlag(ctx, cmd, *flags.LogGrepFlag)
	RegisterFlag(ctx, cmd, *flags.LogStreamFlag)
	RegisterFlag(ctx, cmd, *flags.LogMaxBytesFlag)
	return cmd
}

func TestHasContentFlags(t *testing.T) {
	cases := []struct {
		name string
		set  map[string]string
		want bool
	}{
		{name: "no flags", want: false},
		{name: "non-content flags only", set: map[string]string{
			flags.LastLogEntryFlag.Name: "true", flags.LogFilterStatusFlag.Name: "failed",
		}, want: false},
		{name: "content", set: map[string]string{flags.LogContentFlag.Name: "true"}, want: true},
		{name: "content explicitly false", set: map[string]string{flags.LogContentFlag.Name: "false"}, want: false},
		{name: "tail", set: map[string]string{flags.LogTailFlag.Name: "50"}, want: true},
		{name: "grep", set: map[string]string{flags.LogGrepFlag.Name: "ERROR"}, want: true},
		{name: "stream", set: map[string]string{flags.LogStreamFlag.Name: "stderr"}, want: true},
		{name: "max-bytes", set: map[string]string{flags.LogMaxBytesFlag.Name: "1024"}, want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cmd := newLogsFlagCmd(t)
			for name, val := range tc.set {
				if err := cmd.Flags().Set(name, val); err != nil {
					t.Fatalf("unable to set --%s: %v", name, err)
				}
			}
			if got := hasContentFlags(cmd); got != tc.want {
				t.Errorf("hasContentFlags() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestLogsTUIEnabled_NonTTY(t *testing.T) {
	t.Setenv(flowIO.DisableInteractiveEnvKey, "")
	ctx := nonTTYContext(t)
	cmd := newLogsFlagCmd(t)
	if logsTUIEnabled(ctx, cmd) {
		t.Error("logsTUIEnabled() = true without a terminal, want false")
	}
}
