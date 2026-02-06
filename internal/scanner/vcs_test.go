package scanner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsVCSDir(t *testing.T) {
	// Create a temp dir with .git
	tmpDir := t.TempDir()
	gitDir := filepath.Join(tmpDir, "project")
	if err := os.MkdirAll(filepath.Join(gitDir, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}

	if !IsVCSDir(gitDir) {
		t.Error("expected .git directory to be detected as VCS")
	}

	// Test with .hg
	hgDir := filepath.Join(tmpDir, "hg-project")
	if err := os.MkdirAll(filepath.Join(hgDir, ".hg"), 0o755); err != nil {
		t.Fatal(err)
	}
	if !IsVCSDir(hgDir) {
		t.Error("expected .hg directory to be detected as VCS")
	}

	// Test with .svn
	svnDir := filepath.Join(tmpDir, "svn-project")
	if err := os.MkdirAll(filepath.Join(svnDir, ".svn"), 0o755); err != nil {
		t.Fatal(err)
	}
	if !IsVCSDir(svnDir) {
		t.Error("expected .svn directory to be detected as VCS")
	}

	// Test non-VCS dir
	plainDir := filepath.Join(tmpDir, "plain")
	if err := os.MkdirAll(plainDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if IsVCSDir(plainDir) {
		t.Error("expected plain directory to NOT be detected as VCS")
	}
}

func TestIsVCSDirWithGitFile(t *testing.T) {
	// Git worktrees use a .git file instead of directory
	tmpDir := t.TempDir()
	worktreeDir := filepath.Join(tmpDir, "worktree")
	if err := os.MkdirAll(worktreeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	gitFile := filepath.Join(worktreeDir, ".git")
	if err := os.WriteFile(gitFile, []byte("gitdir: /some/path/.git/worktrees/foo"), 0o644); err != nil {
		t.Fatal(err)
	}

	if !IsVCSDir(worktreeDir) {
		t.Error("expected .git file (worktree) to be detected as VCS")
	}
}
