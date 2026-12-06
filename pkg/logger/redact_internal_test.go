package logger

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/flowexec/tuikit/io"

	"github.com/flowexec/flow/v2/internal/redact"
)

// In-package because Init builds the process logger once and Log never returns it under test.
func TestNewLoggerMasksResolvedSecrets(t *testing.T) {
	const secret = "logger-s3cret-value"
	redact.Reset()
	t.Cleanup(redact.Reset)
	redact.Add("vault/token", secret)

	for _, mode := range []io.LogMode{io.Text, io.Logfmt, io.JSON} {
		t.Run(string(mode), func(t *testing.T) {
			dir := t.TempDir()
			out, err := os.CreateTemp(dir, "out")
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = out.Close() })
			archiveDir := filepath.Join(dir, "archive")

			l := newLogger(InitOptions{StdOut: out, LogMode: mode, ArchiveDirectory: archiveDir, ArchiveID: "run"})
			l.Errorf("request failed: token %s rejected", secret)
			l.Info("response", "body", `{"token":"`+secret+`"}`)
			if err := l.Flush(); err != nil {
				t.Fatal(err)
			}

			outData, _ := os.ReadFile(out.Name())
			entries, _ := os.ReadDir(archiveDir)
			if len(entries) != 1 {
				t.Fatalf("expected one archive file, got %d", len(entries))
			}
			archiveData, _ := os.ReadFile(filepath.Join(archiveDir, entries[0].Name()))

			for sink, got := range map[string]string{"output": string(outData), "archive": string(archiveData)} {
				if strings.Contains(got, secret) {
					t.Errorf("%s leaked the secret: %q", sink, got)
				}
				if strings.Count(got, redact.Mask) < 2 {
					t.Errorf("%s should mask both lines: %q", sink, got)
				}
			}
		})
	}
}
