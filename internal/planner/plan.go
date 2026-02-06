package planner

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// ActionType represents the kind of action in a plan.
type ActionType string

const (
	ActionMove          ActionType = "MOVE"
	ActionSuggestDelete ActionType = "SUGGEST_DELETE"
	ActionCreateDir     ActionType = "CREATE_DIR"
	ActionSkipVCS       ActionType = "SKIP"
)

// Action represents a single file operation in a plan.
type Action struct {
	Type       ActionType `json:"type"`
	SourcePath string     `json:"source_path"`
	DestPath   string     `json:"dest_path"`
	Reason     string     `json:"reason,omitempty"`
}

// Plan represents a complete reorganization plan.
type Plan struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	RootPath  string    `json:"root_path"`
	Actions   []Action  `json:"actions"`
}

// NewPlan creates a new plan with a generated ID.
func NewPlan(rootPath string, actions []Action) *Plan {
	return &Plan{
		ID:        fmt.Sprintf("forg-%s", time.Now().Format("20060102-150405")),
		Timestamp: time.Now(),
		RootPath:  rootPath,
		Actions:   actions,
	}
}

// Save writes the plan to disk as JSON.
func (p *Plan) Save(path string) error {
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling plan: %w", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("writing plan: %w", err)
	}
	return nil
}

// LoadPlan reads a plan from disk.
func LoadPlan(path string) (*Plan, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("no plan found — run 'forg scan <path>' first")
		}
		return nil, fmt.Errorf("reading plan: %w", err)
	}
	var plan Plan
	if err := json.Unmarshal(data, &plan); err != nil {
		return nil, fmt.Errorf("parsing plan: %w", err)
	}
	return &plan, nil
}

// Summary returns a summary of the plan's actions.
func (p *Plan) Summary() (moves, deletes, skips, dirs int) {
	for _, a := range p.Actions {
		switch a.Type {
		case ActionMove:
			moves++
		case ActionSuggestDelete:
			deletes++
		case ActionSkipVCS:
			skips++
		case ActionCreateDir:
			dirs++
		}
	}
	return
}

// DirsToCreate returns the set of directories that need to be created.
func (p *Plan) DirsToCreate() []string {
	seen := make(map[string]bool)
	var dirs []string
	for _, a := range p.Actions {
		if a.Type == ActionCreateDir {
			if !seen[a.DestPath] {
				seen[a.DestPath] = true
				dirs = append(dirs, a.DestPath)
			}
		}
	}
	return dirs
}
