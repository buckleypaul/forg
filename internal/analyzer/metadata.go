package analyzer

import (
	"fmt"
	"strings"

	"github.com/paulbuckley/forg/internal/scanner"
)

// FileMetadata is a simplified representation of file info for the LLM.
type FileMetadata struct {
	Path      string `json:"path"`
	Name      string `json:"name"`
	Extension string `json:"extension"`
	SizeBytes int64  `json:"size_bytes"`
	SizeHuman string `json:"size_human"`
	ModDate   string `json:"mod_date"`
	ParentDir string `json:"parent_dir"`
	IsBinary  bool   `json:"is_binary"`
}

// ToMetadata converts a scanner.FileInfo to FileMetadata for LLM consumption.
func ToMetadata(fi scanner.FileInfo) FileMetadata {
	return FileMetadata{
		Path:      fi.Path,
		Name:      fi.Name,
		Extension: fi.Extension,
		SizeBytes: fi.Size,
		SizeHuman: humanizeSize(fi.Size),
		ModDate:   fi.ModTime.Format("2006-01-02"),
		ParentDir: fi.ParentDir,
		IsBinary:  fi.IsBinary,
	}
}

// BatchToMetadata converts a slice of FileInfo to metadata.
func BatchToMetadata(files []scanner.FileInfo) []FileMetadata {
	result := make([]FileMetadata, len(files))
	for i, f := range files {
		result[i] = ToMetadata(f)
	}
	return result
}

func humanizeSize(bytes int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
	)
	switch {
	case bytes >= GB:
		return fmt.Sprintf("%.1f GB", float64(bytes)/float64(GB))
	case bytes >= MB:
		return fmt.Sprintf("%.1f MB", float64(bytes)/float64(MB))
	case bytes >= KB:
		return fmt.Sprintf("%.1f KB", float64(bytes)/float64(KB))
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}

// FormatFilesForPrompt creates a text representation of files for the LLM.
func FormatFilesForPrompt(files []FileMetadata) string {
	var sb strings.Builder
	for i, f := range files {
		if i > 0 {
			sb.WriteString("\n")
		}
		sb.WriteString(fmt.Sprintf("- %s (%s, %s, modified %s)", f.Path, f.Extension, f.SizeHuman, f.ModDate))
	}
	return sb.String()
}
