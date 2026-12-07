package filesystem_test

import (
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flowexec/flow/v2/pkg/filesystem"
)

var _ = Describe("Directory overrides", func() {
	var home string

	BeforeEach(func() {
		home = GinkgoT().TempDir()
		GinkgoT().Setenv("HOME", home)
	})

	DescribeTable("resolve the env var override",
		func(envVar string, pathFn func() string) {
			GinkgoT().Setenv(envVar, "/abs/flow-dir")
			Expect(pathFn()).To(Equal("/abs/flow-dir"))

			GinkgoT().Setenv(envVar, "~/flow-dir")
			Expect(pathFn()).To(Equal(filepath.Join(home, "flow-dir")))

			GinkgoT().Setenv(envVar, "~")
			Expect(pathFn()).To(Equal(home))

			GinkgoT().Setenv(envVar, "~other/flow-dir")
			Expect(pathFn()).To(Equal("~other/flow-dir"))
		},
		Entry("config", filesystem.FlowConfigDirEnvVar, filesystem.ConfigDirPath),
		Entry("cache", filesystem.FlowCacheDirEnvVar, filesystem.CachedDataDirPath),
		Entry("state", filesystem.FlowStateDirEnvVar, filesystem.StateDirPath),
	)

	It("falls back to the platform default when unset", func() {
		GinkgoT().Setenv(filesystem.FlowConfigDirEnvVar, "")
		Expect(filesystem.ConfigDirPath()).To(HaveSuffix(string(filepath.Separator) + "flow"))
	})
})
