package scanner

import (
	"os"
	"path/filepath"
)

// vcsMarkers are directory/file names that indicate version control.
var vcsMarkers = []string{".git", ".hg", ".svn"}

// IsVCSDir returns true if the directory is under version control.
func IsVCSDir(dir string) bool {
	for _, marker := range vcsMarkers {
		markerPath := filepath.Join(dir, marker)
		if info, err := os.Lstat(markerPath); err == nil {
			// .git can be a directory or a file (worktrees/submodules)
			if marker == ".git" {
				return true
			}
			if info.IsDir() {
				return true
			}
		}
	}
	return false
}

// FindVCSRoot walks up from the given path to find a VCS root.
// Returns the VCS root path and true if found, or empty string and false.
func FindVCSRoot(path string) (string, bool) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", false
	}
	home, _ := os.UserHomeDir()

	current := absPath
	for {
		if IsVCSDir(current) {
			return current, true
		}
		parent := filepath.Dir(current)
		if parent == current || current == home {
			break
		}
		current = parent
	}
	return "", false
}
