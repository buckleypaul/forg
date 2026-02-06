package scanner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanDir(t *testing.T) {
	home, _ := os.UserHomeDir()

	// Create a temp dir structure under home for testing
	tmpDir, err := os.MkdirTemp(home, "forg-test-*")
	if err != nil {
		t.Fatalf("creating temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create test file structure
	//   tmpDir/
	//     file1.txt
	//     file2.pdf
	//     subdir/
	//       file3.go
	//     git-project/
	//       .git/
	//       code.go
	if err := os.WriteFile(filepath.Join(tmpDir, "file1.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "file2.pdf"), []byte("pdf-content"), 0o644); err != nil {
		t.Fatal(err)
	}
	subdir := filepath.Join(tmpDir, "subdir")
	if err := os.MkdirAll(subdir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(subdir, "file3.go"), []byte("package main"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitProject := filepath.Join(tmpDir, "git-project")
	if err := os.MkdirAll(filepath.Join(gitProject, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(gitProject, "code.go"), []byte("package code"), 0o644); err != nil {
		t.Fatal(err)
	}

	result, err := ScanDir(tmpDir, ScanOptions{MaxDepth: 10})
	if err != nil {
		t.Fatalf("scanning: %v", err)
	}

	// Should find 3 files (file1.txt, file2.pdf, subdir/file3.go)
	if len(result.Files) != 3 {
		t.Errorf("expected 3 files, got %d", len(result.Files))
		for _, f := range result.Files {
			t.Logf("  file: %s", f.Path)
		}
	}

	// Should detect 1 VCS directory
	if len(result.VCSDirs) != 1 {
		t.Errorf("expected 1 VCS dir, got %d", len(result.VCSDirs))
	}

	// Check extensions
	foundTxt, foundPdf, foundGo := false, false, false
	for _, f := range result.Files {
		switch f.Extension {
		case "txt":
			foundTxt = true
		case "pdf":
			foundPdf = true
			if !f.IsBinary {
				t.Error("expected PDF to be detected as binary")
			}
		case "go":
			foundGo = true
		}
	}
	if !foundTxt || !foundPdf || !foundGo {
		t.Errorf("missing expected files: txt=%v pdf=%v go=%v", foundTxt, foundPdf, foundGo)
	}
}

func TestScanDirRejectsOutsideHome(t *testing.T) {
	_, err := ScanDir("/tmp/forg-test-outside-home", ScanOptions{})
	if err == nil {
		t.Error("expected error for path outside home")
	}
}

func TestScanDirMaxDepth(t *testing.T) {
	home, _ := os.UserHomeDir()
	tmpDir, err := os.MkdirTemp(home, "forg-depth-test-*")
	if err != nil {
		t.Fatalf("creating temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create nested directories: depth1/depth2/depth3/file.txt
	deep := filepath.Join(tmpDir, "d1", "d2", "d3")
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(deep, "file.txt"), []byte("deep"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "top.txt"), []byte("top"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Scan with max depth 1 — should only find top.txt
	result, err := ScanDir(tmpDir, ScanOptions{MaxDepth: 1})
	if err != nil {
		t.Fatalf("scanning: %v", err)
	}

	if len(result.Files) != 1 {
		t.Errorf("expected 1 file with maxDepth=1, got %d", len(result.Files))
		for _, f := range result.Files {
			t.Logf("  file: %s", f.Path)
		}
	}
}

func TestScanDirExclusions(t *testing.T) {
	home, _ := os.UserHomeDir()
	tmpDir, err := os.MkdirTemp(home, "forg-excl-test-*")
	if err != nil {
		t.Fatalf("creating temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create an excluded subdir
	excludedDir := filepath.Join(tmpDir, "excluded")
	if err := os.MkdirAll(excludedDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(excludedDir, "hidden.txt"), []byte("hidden"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "visible.txt"), []byte("visible"), 0o644); err != nil {
		t.Fatal(err)
	}

	result, err := ScanDir(tmpDir, ScanOptions{
		MaxDepth:     10,
		ExcludeGlobs: []string{excludedDir},
	})
	if err != nil {
		t.Fatalf("scanning: %v", err)
	}

	if len(result.Files) != 1 {
		t.Errorf("expected 1 file (excluding hidden), got %d", len(result.Files))
	}
	if len(result.Files) > 0 && result.Files[0].Name != "visible.txt" {
		t.Errorf("expected visible.txt, got %s", result.Files[0].Name)
	}
}
