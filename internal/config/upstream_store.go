package config

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/zalando/go-keyring"
)

// Upstreams is a private catalog shared by the workspace and direct CLI.
type Upstreams struct {
	Version     int               `json:"version"`
	Profiles    []Upstream        `json:"profiles"`
	Assignments map[string]string `json:"assignments"`
	path        string
	snapshot    []byte
}

// LoadUpstreams reads only the local routing preferences. Treat invalid
// assignments as errors so a configured proxy cannot silently become direct.
func LoadUpstreams() (*Upstreams, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(home, ".config", "ssh-x-term", "upstreams-v1.json")
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return &Upstreams{path: path, Version: 1, Assignments: make(map[string]string)}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read upstreams: %w", err)
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("upstreams-v1.json must be a regular file")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read upstreams: %w", err)
	}
	s := &Upstreams{path: path, snapshot: data}
	if err := json.Unmarshal(data, s); err != nil {
		return nil, errors.New("invalid upstreams-v1.json. Check the proxy catalog")
	}
	if err := s.validate(); err != nil {
		return nil, fmt.Errorf("upstreams-v1.json: %w", err)
	}
	return s, nil
}

func (s *Upstreams) validate() error {
	if s.Version != 1 || s.Assignments == nil {
		return errors.New("invalid upstream catalog")
	}
	ids, names := map[string]bool{}, map[string]bool{}
	for _, p := range s.Profiles {
		if err := p.validate(); err != nil {
			return err
		}
		name := strings.ToLower(p.Name)
		if ids[p.ID] || names[name] {
			return errors.New("proxy names and IDs must be unique")
		}
		ids[p.ID], names[name] = true, true
	}
	for key, id := range s.Assignments {
		if key == "" || !ids[id] {
			return errors.New("missing assigned proxy")
		}
	}
	return nil
}

// Assigned returns the explicit selection, before considering jump hosts.
func (s *Upstreams) Assigned(c SSHConnection) string { return s.Assignments[c.profileKey()] }

// Uses counts direct assignments, including hosts outside the current view.
func (s *Upstreams) Uses(id string) int {
	n := 0
	for _, assigned := range s.Assignments {
		if assigned == id {
			n++
		}
	}
	return n
}

func (s *Upstreams) index(id string) int {
	return slices.IndexFunc(s.Profiles, func(p Upstream) bool { return p.ID == id })
}

// Route resolves one external proxy for the whole SSH chain. A gateway's
// assignment also applies when that gateway is used by another profile.
func (s *Upstreams) Route(c SSHConnection) (*Upstream, error) {
	id := s.Assigned(c)
	if c.Options != nil {
		for _, hop := range c.Options.Jumps {
			next := s.Assigned(hop)
			if next == "" {
				continue
			}
			if id != "" && next != id {
				return nil, errors.New("conflicting upstream proxies on the SSH route")
			}
			id = next
		}
	}
	if id == "" {
		return nil, nil
	}
	i := s.index(id)
	if i < 0 {
		return nil, errors.New("assigned upstream proxy is missing")
	}
	p := s.Profiles[i]
	return &p, nil
}

// UpstreamFor resolves local proxy settings without network or keyring access.
func UpstreamFor(c SSHConnection) (*Upstream, error) {
	s, err := LoadUpstreams()
	if err != nil {
		return nil, err
	}
	return s.Route(c)
}

func (s *Upstreams) draft() *Upstreams {
	d := *s
	d.Profiles = slices.Clone(s.Profiles)
	d.Assignments = maps.Clone(s.Assignments)
	return &d
}

// Assign saves a proxy for this profile only. Empty clears the explicit choice.
func (s *Upstreams) Assign(c SSHConnection, id string) error {
	if c.ID == "" || c.OneTime {
		return errors.New("choose a saved host")
	}
	d := s.draft()
	if id == "" {
		delete(d.Assignments, c.profileKey())
	} else {
		d.Assignments[c.profileKey()] = id
		if _, err := d.Route(c); err != nil {
			return err
		}
	}
	return s.publish(d, Upstream{}, Upstream{}, "")
}

// SaveProfile creates or edits a reusable proxy. Clearing the username opts
// out of authentication. Credential reuse requires the identical proxy endpoint.
func (s *Upstreams) SaveProfile(p Upstream, password string) (string, error) {
	d := s.draft()
	var old Upstream
	if p.ID == "" {
		p.ID = rand.Text()
	} else {
		i := s.index(p.ID)
		if i < 0 {
			return "", errors.New("proxy no longer exists")
		}
		old = d.Profiles[i]
	}
	p.Reference = ""
	if password != "" {
		if p.User == "" || len(password) > 255 {
			return "", errors.New("enter a user and a password of 1–255 bytes")
		}
		p.Reference = rand.Text()
	} else if p.User != "" && p.Host == old.Host && p.Port == old.Port && p.Kind == old.Kind &&
		p.User == old.User && p.TLS == old.TLS {
		p.Reference = old.Reference
	}
	if old.ID == "" {
		d.Profiles = append(d.Profiles, p)
	} else {
		d.Profiles[s.index(old.ID)] = p
	}
	return p.ID, s.publish(d, old, p, password)
}

// Remove deletes an unassigned profile and its keyring item.
func (s *Upstreams) Remove(id string) error {
	i := s.index(id)
	if i < 0 {
		return errors.New("choose a saved proxy")
	}
	if s.Uses(id) > 0 {
		return errors.New("detach this proxy from all hosts first")
	}
	d := s.draft()
	d.Profiles = slices.Delete(d.Profiles, i, i+1)
	return s.publish(d, s.Profiles[i], Upstream{}, "")
}

// ErrUpstreamCleanup reports a successful save with a stale keyring item.
var ErrUpstreamCleanup = errors.New("proxy saved but an old keyring entry could not be removed")

func (s *Upstreams) publish(d *Upstreams, old, next Upstream, password string) error {
	if err := d.validate(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	if password != "" {
		if err := keyring.Set(upstreamService, next.key(), password); err != nil {
			return errors.New("cannot save proxy password. Unlock the system keyring")
		}
	}
	if err := writeState(s.path, s.snapshot, data, SSHConnection{}); err != nil {
		if password != "" {
			err = errors.Join(err, next.forget())
		}
		return err
	}
	d.snapshot = data
	*s = *d
	if old.Reference != "" && old.Reference != next.Reference {
		if old.forget() != nil {
			return ErrUpstreamCleanup
		}
	}
	return nil
}
