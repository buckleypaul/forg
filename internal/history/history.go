package history

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/paulbuckley/forg/internal/config"
)

// Operation represents a single completed apply operation.
type Operation struct {
	ID          string    `yaml:"id"`
	Timestamp   time.Time `yaml:"timestamp"`
	Moves       []Move    `yaml:"moves"`
	DirsCreated []string  `yaml:"dirs_created"`
	PathChanges []string  `yaml:"path_changes"`
}

// Move represents a single file move within an operation.
type Move struct {
	From string `yaml:"from"`
	To   string `yaml:"to"`
}

// Save writes the operation log to disk.
func (op *Operation) Save() error {
	dir := config.HistoryDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("creating history dir: %w", err)
	}
	data, err := yaml.Marshal(op)
	if err != nil {
		return fmt.Errorf("marshaling operation: %w", err)
	}
	path := filepath.Join(dir, op.ID+".yaml")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("writing history: %w", err)
	}
	return nil
}

// LoadOperation reads an operation from disk.
func LoadOperation(id string) (*Operation, error) {
	path := filepath.Join(config.HistoryDir(), id+".yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("operation %s not found", id)
		}
		return nil, fmt.Errorf("reading operation: %w", err)
	}
	var op Operation
	if err := yaml.Unmarshal(data, &op); err != nil {
		return nil, fmt.Errorf("parsing operation: %w", err)
	}
	return &op, nil
}

// ListOperations returns all operations from history, sorted newest first.
func ListOperations() ([]Operation, error) {
	dir := config.HistoryDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("reading history dir: %w", err)
	}

	var ops []Operation
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".yaml") {
			continue
		}
		id := strings.TrimSuffix(entry.Name(), ".yaml")
		op, err := LoadOperation(id)
		if err != nil {
			continue
		}
		ops = append(ops, *op)
	}

	sort.Slice(ops, func(i, j int) bool {
		return ops[i].Timestamp.After(ops[j].Timestamp)
	})

	return ops, nil
}

// LatestOperation returns the most recent operation.
func LatestOperation() (*Operation, error) {
	ops, err := ListOperations()
	if err != nil {
		return nil, err
	}
	if len(ops) == 0 {
		return nil, fmt.Errorf("no operations in history")
	}
	return &ops[0], nil
}

// FormatOperation returns a human-readable summary of an operation.
func FormatOperation(op *Operation) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Operation: %s\n", op.ID))
	sb.WriteString(fmt.Sprintf("Timestamp: %s\n", op.Timestamp.Format(time.RFC3339)))
	sb.WriteString(fmt.Sprintf("Moves:     %d\n", len(op.Moves)))
	sb.WriteString(fmt.Sprintf("Dirs:      %d\n", len(op.DirsCreated)))
	return sb.String()
}
