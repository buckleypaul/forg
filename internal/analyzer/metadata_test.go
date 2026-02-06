package analyzer

import (
	"testing"
	"time"

	"github.com/paulbuckley/forg/internal/scanner"
)

func TestToMetadata(t *testing.T) {
	fi := scanner.FileInfo{
		Path:      "/home/user/Downloads/report.pdf",
		Name:      "report.pdf",
		Extension: "pdf",
		Size:      1536,
		ModTime:   time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC),
		ParentDir: "/home/user/Downloads",
		IsBinary:  true,
	}

	m := ToMetadata(fi)

	if m.Name != "report.pdf" {
		t.Errorf("expected name 'report.pdf', got %q", m.Name)
	}
	if m.SizeHuman != "1.5 KB" {
		t.Errorf("expected '1.5 KB', got %q", m.SizeHuman)
	}
	if m.ModDate != "2026-01-15" {
		t.Errorf("expected '2026-01-15', got %q", m.ModDate)
	}
	if !m.IsBinary {
		t.Error("expected IsBinary to be true")
	}
}

func TestHumanizeSize(t *testing.T) {
	tests := []struct {
		bytes    int64
		expected string
	}{
		{0, "0 B"},
		{100, "100 B"},
		{1024, "1.0 KB"},
		{1536, "1.5 KB"},
		{1048576, "1.0 MB"},
		{1073741824, "1.0 GB"},
	}

	for _, tt := range tests {
		result := humanizeSize(tt.bytes)
		if result != tt.expected {
			t.Errorf("humanizeSize(%d) = %q, want %q", tt.bytes, result, tt.expected)
		}
	}
}

func TestBatchToMetadata(t *testing.T) {
	files := []scanner.FileInfo{
		{Name: "a.txt", Extension: "txt"},
		{Name: "b.go", Extension: "go"},
	}

	metadata := BatchToMetadata(files)
	if len(metadata) != 2 {
		t.Errorf("expected 2, got %d", len(metadata))
	}
}

func TestFormatFilesForPrompt(t *testing.T) {
	files := []FileMetadata{
		{Path: "/a/b.txt", Extension: "txt", SizeHuman: "1.0 KB", ModDate: "2026-01-01"},
	}

	result := FormatFilesForPrompt(files)
	if result == "" {
		t.Error("expected non-empty result")
	}
}
