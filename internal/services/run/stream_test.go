package run_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	tuikitIO "github.com/flowexec/tuikit/io"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flowexec/flow/v2/internal/io/logs"
	"github.com/flowexec/flow/v2/internal/services/run"
)

var _ = Describe("RunCmd output streams", func() {
	// archivedRun runs a command that alternates stdout and stderr through a real archiving
	// logger and returns the archived lines the command wrote, without flow's own debug line.
	archivedRun := func(mode tuikitIO.LogMode, task *tuikitIO.TaskContext) []string {
		dir := GinkgoT().TempDir()
		out, err := os.CreateTemp(dir, "out")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(out.Close)

		archiveDir := filepath.Join(dir, "archive")
		logger := tuikitIO.NewLogger(
			tuikitIO.WithMode(mode),
			tuikitIO.WithOutput(out),
			tuikitIO.WithArchiveDirectory(archiveDir),
			tuikitIO.WithArchiveID("run"),
		)
		cmd := "echo out-1; echo err-1 >&2; echo out-2; echo err-2 >&2"
		Expect(run.RunCmd(context.Background(), cmd, dir, nil, mode, logger, os.Stdin, nil, task)).To(Succeed())
		Expect(logger.Flush()).To(Succeed())

		entries, err := os.ReadDir(archiveDir)
		Expect(err).NotTo(HaveOccurred())
		Expect(entries).To(HaveLen(1))
		data, err := os.ReadFile(filepath.Join(archiveDir, entries[0].Name()))
		Expect(err).NotTo(HaveOccurred())
		var lines []string
		for _, ln := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
			if !strings.Contains(ln, "level=debug") {
				lines = append(lines, ln)
			}
		}
		return lines
	}

	DescribeTable("tags each line with its stream and keeps write order",
		func(mode tuikitIO.LogMode, task *tuikitIO.TaskContext) {
			lines := archivedRun(mode, task)
			Expect(lines).To(HaveLen(4))
			for i, want := range []struct {
				msg    string
				stderr bool
			}{{"out-1", false}, {"err-1", true}, {"out-2", false}, {"err-2", true}} {
				Expect(lines[i]).To(ContainSubstring(want.msg))
				Expect(logs.IsStderrLine(lines[i])).To(Equal(want.stderr), lines[i])
			}

			res, err := logs.ExtractContent(strings.Join(lines, "\n"), logs.ContentOptions{Stream: logs.StreamStderr})
			Expect(err).NotTo(HaveOccurred())
			Expect(res.ReturnedLines).To(Equal(2))
			Expect(strings.Index(res.Content, "err-1")).To(BeNumerically("<", strings.Index(res.Content, "err-2")))
			Expect(res.Content).NotTo(ContainSubstring("out-"))
		},
		Entry("logfmt", tuikitIO.Logfmt, nil),
		Entry("json", tuikitIO.JSON, nil),
		Entry("logfmt with a task", tuikitIO.Logfmt, &tuikitIO.TaskContext{Name: "build"}),
	)
})
