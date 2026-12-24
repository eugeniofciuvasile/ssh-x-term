package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// ProfileRef deliberately has no fields for credentials, terminal contents,
// commands, paths or endpoint overrides.
type ProfileRef struct {
	Source string `json:"source"`
	ID     string `json:"id"`
}

// MaxWorkspacePanes bounds the number of shell sessions in a single tab.
const MaxWorkspacePanes = 9

// LayoutTab records the split direction, pane references and focused pane of one tab.
type LayoutTab struct {
	Panes   []ProfileRef `json:"panes"`
	Active  int          `json:"active"`
	Stacked bool         `json:"stacked,omitempty"`
	Grid    bool         `json:"grid,omitempty"`
}

// Workspace stores a named layout without commands, screen contents or credentials.
type Workspace struct {
	Name   string      `json:"name"`
	Tabs   []LayoutTab `json:"tabs"`
	Active int         `json:"active"`
}

// Workspaces tracks a versioned set of named layouts and the last on-disk snapshot.
type Workspaces struct {
	Version  int         `json:"version"`
	Layouts  []Workspace `json:"layouts"`
	path     string
	snapshot []byte
}

// Validate checks indices and rejects transient or unrecognized profile references.
func (l Workspace) Validate() error {
	if strings.TrimSpace(l.Name) == "" || l.Active < 0 || l.Active >= len(l.Tabs) {
		return errors.New("invalid workspace name or active tab")
	}
	for _, t := range l.Tabs {
		if len(t.Panes) > MaxWorkspacePanes || (t.Grid && t.Stacked) || t.Active < 0 ||
			t.Active >= len(t.Panes) {
			return errors.New("invalid workspace panes")
		}
		for _, p := range t.Panes {
			if p.ID == "" || p.Source != "local" && p.Source != "vault" {
				return errors.New("save requires named profiles; close one-time sessions first")
			}
		}
	}
	return nil
}

// LoadWorkspaces reads and validates saved layouts without dialing any hosts.
func LoadWorkspaces() (*Workspaces, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(home, ".config", "ssh-x-term", "workspaces.json")
	data, err := readOptional(path)
	if err != nil {
		return nil, err
	}
	var store Workspaces
	if data != nil {
		if err := json.Unmarshal(data, &store); err != nil {
			return nil, err
		}
		if store.Version != 1 {
			return nil, errors.New("unsupported workspace file version")
		}
		for _, l := range store.Layouts {
			if err := l.Validate(); err != nil {
				return nil, err
			}
		}
	}
	store.Version, store.path, store.snapshot = 1, path, data
	return &store, nil
}

// Add persists a layout under a unique name.
func (s *Workspaces) Add(l Workspace) error {
	if err := l.Validate(); err != nil {
		return err
	}
	for _, existing := range s.Layouts {
		if strings.EqualFold(l.Name, existing.Name) {
			return errors.New("workspace name already exists")
		}
	}
	return s.save(append(slices.Clone(s.Layouts), l))
}

// Delete removes one saved layout without affecting any running sessions.
func (s *Workspaces) Delete(index int) error {
	if index < 0 || index >= len(s.Layouts) {
		return errors.New("invalid workspace index")
	}
	return s.save(slices.Delete(slices.Clone(s.Layouts), index, index+1))
}

func (s *Workspaces) save(layouts []Workspace) error {
	next := *s
	next.Layouts = layouts
	data, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return err
	}
	if err := writeState(s.path, s.snapshot, data, SSHConnection{}); err != nil {
		return err
	}
	s.Layouts, s.snapshot = layouts, data
	return nil
}
