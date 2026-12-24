package config

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// TagOrder selects the presentation order without rewriting manual host ranks.
type TagOrder string

// Host ordering modes are persisted in the device-local tag catalog.
const (
	ManualOrder    TagOrder = "manual"
	TagNumberOrder TagOrder = "number"
	TagNameOrder   TagOrder = "name"
)

// HostTags stores device-local categories. A label's position defines its
// one-based number. The first assigned label is the primary sort category.
type HostTags struct {
	Version     int                 `json:"version"`
	Order       TagOrder            `json:"order"`
	Labels      []string            `json:"labels"`
	Assignments map[string][]string `json:"assignments"`
	path        string
	snapshot    []byte
}

// LoadHostTags reads the local tag catalog without touching connection sources.
func LoadHostTags() (*HostTags, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(home, ".config", "ssh-x-term", "tags-v1.json")
	data, err := readOptional(path)
	if err != nil {
		return nil, err
	}
	t := &HostTags{path: path, snapshot: data}
	if data == nil {
		t.Version, t.Order, t.Assignments = 1, ManualOrder, make(map[string][]string)
		return t, nil
	}
	if err := json.Unmarshal(data, t); err != nil {
		return nil, fmt.Errorf("read tags: %w", err)
	}
	if err := t.validate(); err != nil {
		return nil, err
	}
	return t, nil
}

func (t *HostTags) validate() error {
	if t.Version != 1 || t.Assignments == nil ||
		(t.Order != ManualOrder && t.Order != TagNameOrder && t.Order != TagNumberOrder) {
		return errors.New("invalid or unsupported tag catalog")
	}
	labels := make(map[string]string, len(t.Labels))
	for _, name := range t.Labels {
		if name == "" || name != strings.TrimSpace(name) || utf8.RuneCountInString(name) > 32 ||
			strings.IndexFunc(name, unicode.IsControl) >= 0 {
			return errors.New("use a tag name of 1–32 printable characters")
		}
		key := strings.ToLower(name)
		if labels[key] != "" {
			return errors.New("tag names must be unique")
		}
		labels[key] = name
	}
	for id, names := range t.Assignments {
		if id == "" {
			return errors.New("missing profile ID in tag catalog")
		}
		seen := map[string]bool{}
		for _, name := range names {
			if name == "" || labels[strings.ToLower(name)] != name || seen[name] {
				return errors.New("unknown or duplicate tag assignment")
			}
			seen[name] = true
		}
	}
	return nil
}

// Draft isolates edits until Save commits the entire catalog in one operation.
func (t *HostTags) Draft() *HostTags {
	d := *t
	d.Labels = slices.Clone(t.Labels)
	d.Assignments = maps.Clone(t.Assignments)
	for id, names := range d.Assignments {
		d.Assignments[id] = slices.Clone(names)
	}
	return &d
}

// Save rejects stale edits from another instance and updates the snapshot.
func (t *HostTags) Save() error {
	if err := t.validate(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return err
	}
	if err := writeState(t.path, t.snapshot, data, SSHConnection{}); err != nil {
		return err
	}
	t.snapshot = data
	return nil
}

// For returns labels in primary-first order. The returned slice is read-only.
func (t *HostTags) For(c SSHConnection) []string {
	if t == nil {
		return nil
	}
	return t.Assignments[c.profileKey()]
}

// Set assigns a primary tag followed by any secondary categories.
func (t *HostTags) Set(c SSHConnection, names []string) {
	if len(names) == 0 {
		delete(t.Assignments, c.profileKey())
		return
	}
	t.Assignments[c.profileKey()] = slices.Clone(names)
}

// Label creates a label at the end or renames an existing label everywhere.
func (t *HostTags) Label(previous, name string) error {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 32 ||
		strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return errors.New("use a tag name of 1–32 printable characters")
	}
	for _, existing := range t.Labels {
		if existing != previous && strings.EqualFold(name, existing) {
			return errors.New("that tag already exists")
		}
	}
	if previous == "" {
		t.Labels = append(t.Labels, name)
		return nil
	}
	i := slices.Index(t.Labels, previous)
	if i < 0 {
		return errors.New("tag not found")
	}
	t.Labels[i] = name
	for _, names := range t.Assignments {
		if j := slices.Index(names, previous); j >= 0 {
			names[j] = name
		}
	}
	return nil
}

// RemoveUnused drops an empty category without removing tags from profiles.
func (t *HostTags) RemoveUnused(index int) error {
	if index < 0 || index >= len(t.Labels) {
		return errors.New("select a tag")
	}
	for _, names := range t.Assignments {
		if slices.Contains(names, t.Labels[index]) {
			return errors.New("unassign this tag from all profiles first")
		}
	}
	t.Labels = slices.Delete(t.Labels, index, index+1)
	return nil
}

// Number returns the category's one-based number or zero for an unknown name.
func (t *HostTags) Number(name string) int { return slices.Index(t.Labels, name) + 1 }

// Group stably groups a manually ordered copy. Pinned profiles stay first
// within each category. Untagged profiles follow all named categories.
func (t *HostTags) Group(hosts []SSHConnection) {
	if t == nil || t.Order == ManualOrder {
		return
	}
	labels := slices.Clone(t.Labels)
	if t.Order == TagNameOrder {
		slices.SortFunc(
			labels,
			func(a, b string) int { return cmp.Compare(strings.ToLower(a), strings.ToLower(b)) },
		)
	}
	ranks := make(map[string]int, len(labels))
	for i, label := range labels {
		ranks[label] = i
	}
	rank := func(c SSHConnection) int {
		if tags := t.For(c); len(tags) > 0 {
			return ranks[tags[0]]
		}
		return len(labels)
	}
	slices.SortStableFunc(
		hosts,
		func(a, b SSHConnection) int { return cmp.Compare(rank(a), rank(b)) },
	)
}
