package scanner

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// FileInfo holds metadata about a discovered file.
type FileInfo struct {
	Path         string    `json:"path"`
	Name         string    `json:"name"`
	Extension    string    `json:"extension"`
	Size         int64     `json:"size"`
	ModTime      time.Time `json:"mod_time"`
	CreateTime   time.Time `json:"create_time"`
	IsDir        bool      `json:"is_dir"`
	ParentDir    string    `json:"parent_dir"`
	IsVCS        bool      `json:"is_vcs"`
	IsBinary     bool      `json:"is_binary"`
	PeekContent  string    `json:"peek_content,omitempty"`
	FullContent  string    `json:"full_content,omitempty"`
}

// ScanResult holds the results of a directory scan.
type ScanResult struct {
	RootPath   string
	Files      []FileInfo
	VCSDirs    []string
	SkippedDirs []string
	TotalFound int
}

// ScanOptions configures the scanning behavior.
type ScanOptions struct {
	MaxDepth     int
	ExcludeGlobs []string
}

// ScanDir walks a directory tree and collects file metadata.
func ScanDir(rootPath string, opts ScanOptions) (*ScanResult, error) {
	absRoot, err := filepath.Abs(rootPath)
	if err != nil {
		return nil, fmt.Errorf("resolving path: %w", err)
	}

	info, err := os.Stat(absRoot)
	if err != nil {
		return nil, fmt.Errorf("stat %s: %w", absRoot, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", absRoot)
	}

	home, _ := os.UserHomeDir()
	if !strings.HasPrefix(absRoot, home) {
		return nil, fmt.Errorf("forg only operates within your home directory (%s)", home)
	}

	result := &ScanResult{
		RootPath: absRoot,
	}

	err = walkDir(absRoot, absRoot, 0, opts, home, result)
	if err != nil {
		return nil, err
	}

	result.TotalFound = len(result.Files) + len(result.VCSDirs)
	return result, nil
}

func walkDir(current, root string, depth int, opts ScanOptions, home string, result *ScanResult) error {
	if opts.MaxDepth > 0 && depth > opts.MaxDepth {
		return nil
	}

	entries, err := os.ReadDir(current)
	if err != nil {
		// Skip directories we can't read
		result.SkippedDirs = append(result.SkippedDirs, current)
		return nil
	}

	for _, entry := range entries {
		fullPath := filepath.Join(current, entry.Name())

		// Check exclusions
		if isExcluded(fullPath, home, opts.ExcludeGlobs) {
			if entry.IsDir() {
				result.SkippedDirs = append(result.SkippedDirs, fullPath)
			}
			continue
		}

		if entry.IsDir() {
			// Check for VCS
			if IsVCSDir(fullPath) {
				result.VCSDirs = append(result.VCSDirs, fullPath)
				continue
			}
			// Recurse into subdirectory
			if err := walkDir(fullPath, root, depth+1, opts, home, result); err != nil {
				return err
			}
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		fi := FileInfo{
			Path:      fullPath,
			Name:      entry.Name(),
			Extension: strings.TrimPrefix(filepath.Ext(entry.Name()), "."),
			Size:      info.Size(),
			ModTime:   info.ModTime(),
			IsDir:     false,
			ParentDir: filepath.Dir(fullPath),
			IsBinary:  isBinaryExtension(filepath.Ext(entry.Name())),
		}

		result.Files = append(result.Files, fi)
	}

	return nil
}

func isExcluded(path, home string, globs []string) bool {
	for _, glob := range globs {
		// Expand ~ in glob
		expanded := glob
		if strings.HasPrefix(expanded, "~/") || expanded == "~" {
			expanded = filepath.Join(home, expanded[1:])
		}

		matched, err := filepath.Match(expanded, path)
		if err == nil && matched {
			return true
		}

		// Also check if the path is a child of the excluded path
		if strings.HasPrefix(path, expanded+"/") || path == expanded {
			return true
		}
	}
	return false
}

// binaryExtensions are file extensions that indicate binary content.
var binaryExtensions = map[string]bool{
	".exe": true, ".bin": true, ".dmg": true, ".pkg": true, ".app": true,
	".zip": true, ".tar": true, ".gz": true, ".bz2": true, ".xz": true,
	".7z": true, ".rar": true,
	".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".bmp": true,
	".ico": true, ".svg": true, ".webp": true, ".heic": true, ".heif": true,
	".tiff": true, ".tif": true,
	".mp3": true, ".wav": true, ".flac": true, ".aac": true, ".ogg": true,
	".m4a": true, ".wma": true,
	".mp4": true, ".avi": true, ".mov": true, ".mkv": true, ".wmv": true,
	".flv": true, ".webm": true, ".m4v": true,
	".pdf": true, ".doc": true, ".docx": true, ".xls": true, ".xlsx": true,
	".ppt": true, ".pptx": true,
	".o": true, ".a": true, ".so": true, ".dylib": true, ".dll": true,
	".class": true, ".jar": true, ".war": true,
	".iso": true, ".img": true,
	".ttf": true, ".otf": true, ".woff": true, ".woff2": true, ".eot": true,
	".sqlite": true, ".db": true,
}

func isBinaryExtension(ext string) bool {
	return binaryExtensions[strings.ToLower(ext)]
}
