package analyzer

import (
	"os"

	"github.com/paulbuckley/forg/internal/scanner"
)

const (
	peekSize    = 1024       // 1KB for peek tier
	maxFullSize = 100 * 1024 // 100KB max for full content read
)

// PeekFile reads the first ~1KB of a file for tier 2 analysis.
func PeekFile(fi *scanner.FileInfo) error {
	if fi.IsBinary {
		return nil
	}
	data, err := readFileHead(fi.Path, peekSize)
	if err != nil {
		return err
	}
	fi.PeekContent = string(data)
	return nil
}

// ReadFullFile reads the full content of a file for tier 3 analysis.
func ReadFullFile(fi *scanner.FileInfo) error {
	if fi.IsBinary {
		return nil
	}
	if fi.Size > maxFullSize {
		return nil
	}
	data, err := os.ReadFile(fi.Path)
	if err != nil {
		return err
	}
	fi.FullContent = string(data)
	return nil
}

func readFileHead(path string, maxBytes int) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	buf := make([]byte, maxBytes)
	n, err := f.Read(buf)
	if err != nil && n == 0 {
		return nil, err
	}
	return buf[:n], nil
}
