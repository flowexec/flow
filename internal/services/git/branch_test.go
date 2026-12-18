package git_test

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flowexec/flow/v2/internal/services/git"
)

var _ = Describe("CurrentBranch", func() {
	var root string

	BeforeEach(func() {
		root = GinkgoT().TempDir()
	})

	writeFile := func(path, content string) {
		Expect(os.MkdirAll(filepath.Dir(path), 0o750)).To(Succeed())
		Expect(os.WriteFile(path, []byte(content), 0o600)).To(Succeed())
	}

	It("reads the branch from a subdirectory of a checkout", func() {
		writeFile(filepath.Join(root, ".git", "HEAD"), "ref: refs/heads/feat/inbox\n")
		sub := filepath.Join(root, "pkg", "store")
		Expect(os.MkdirAll(sub, 0o750)).To(Succeed())
		Expect(git.CurrentBranch(sub)).To(Equal("feat/inbox"))
	})

	It("follows a worktree's gitdir file", func() {
		gitDir := filepath.Join(root, "main", ".git", "worktrees", "wt")
		writeFile(filepath.Join(gitDir, "HEAD"), "ref: refs/heads/fix/flaky\n")
		writeFile(filepath.Join(root, "wt", ".git"), "gitdir: ../main/.git/worktrees/wt\n")
		Expect(git.CurrentBranch(filepath.Join(root, "wt"))).To(Equal("fix/flaky"))
	})

	It("is empty for a detached HEAD or a folder outside a repository", func() {
		writeFile(filepath.Join(root, "repo", ".git", "HEAD"), "5a51a15c0ffee\n")
		Expect(git.CurrentBranch(filepath.Join(root, "repo"))).To(BeEmpty())
		Expect(git.CurrentBranch(filepath.Join(root, "elsewhere"))).To(BeEmpty())
		Expect(git.CurrentBranch("")).To(BeEmpty())
	})
})
