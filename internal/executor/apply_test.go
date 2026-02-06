package executor

import (
	"testing"
)

func TestGenerateUniqueName(t *testing.T) {
	// Since we're using a fresh temp dir, the first rename should just add _1
	tmpDir := t.TempDir()
	original := tmpDir + "/test.txt"

	result := generateUniqueName(original)
	expected := tmpDir + "/test_1.txt"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestGenerateUniqueNameNoExtension(t *testing.T) {
	tmpDir := t.TempDir()
	original := tmpDir + "/Makefile"

	result := generateUniqueName(original)
	expected := tmpDir + "/Makefile_1"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}
