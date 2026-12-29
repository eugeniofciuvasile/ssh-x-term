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

	"github.com/zalando/go-keyring"
)

const keyringService = "ssh-x-term"

// SSHConfigManager merges SSH and legacy imports with SXT-owned state. Imported
// profiles never become independent copies of a potentially changing route.
type SSHConfigManager struct {
	// ConfigPath is the personal SSH configuration. SystemConfigPath, when
	// set, supplies shared defaults. Set both before calling Load or Resolve.
	ConfigPath       string
	SystemConfigPath string
	statePath        string
	state            localState
	snapshot         []byte
	connections      []SSHConnection
	loaded           bool
	rules            *sshRules
}

type localState struct {
	Logins    map[string][]Login  `json:"logins,omitempty"`
	Version   int                 `json:"version"`
	Profiles  []SSHConnection     `json:"profiles,omitempty"`
	Overrides map[string]override `json:"overrides,omitempty"`
}

type override struct {
	Favorite bool            `json:"favorite,omitempty"`
	Hidden   bool            `json:"hidden,omitempty"`
	Name     string          `json:"name,omitempty"`
	Pinned   *bool           `json:"pinned,omitempty"`
	Order    *int            `json:"order,omitempty"`
	Tunnels  *[]TunnelConfig `json:"tunnels,omitempty"`
}

// NewSSHConfigManager constructs paths without creating files or reading credentials.
func NewSSHConfigManager() (*SSHConfigManager, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	return &SSHConfigManager{
		ConfigPath: filepath.Join(home, ".ssh", "config"),
		statePath:  filepath.Join(home, ".config", "ssh-x-term", "profiles.json"),
	}, nil
}

// Load reads the current sources and publishes a complete profile snapshot on success.
func (m *SSHConfigManager) Load() error {
	m.loaded = false
	rules, err := m.parseRules()
	if err != nil {
		return err
	}
	hosts := make([]SSHConnection, 0, len(rules.aliases))
	for _, alias := range rules.aliases {
		hosts = append(hosts, rules.resolve(alias, "", 0, nil))
	}
	// v1 JSON remains a read-only source. Keep its IDs and keyring entries.
	legacy, err := readOptional(filepath.Join(filepath.Dir(m.statePath), "ssh-x-term.json"))
	if err != nil {
		return err
	}
	if legacy != nil {
		var old Config
		if err := json.Unmarshal(legacy, &old); err != nil {
			return fmt.Errorf("read legacy SSH-X-Term profiles: %w", err)
		}
		for _, c := range old.Connections {
			c.Imported = true
			hosts = append(hosts, c)
		}
	}
	snapshot, err := readOptional(m.statePath)
	if err != nil {
		return err
	}
	var state localState
	if snapshot != nil {
		if err := json.Unmarshal(snapshot, &state); err != nil {
			return fmt.Errorf("read %s: %w", m.statePath, err)
		}
		if state.Version != 1 {
			return fmt.Errorf("unsupported SXT profile version %d", state.Version)
		}
	}
	state.Version = 1
	if state.Overrides == nil {
		state.Overrides = make(map[string]override)
	}
	var connections []SSHConnection
	seen := make(map[string]bool)
	for _, c := range append(hosts, state.Profiles...) {
		if c.ID == "" || seen[c.ID] {
			return fmt.Errorf("missing or duplicate connection ID %q", c.ID)
		}
		seen[c.ID] = true
		if o, ok := state.Overrides[c.ID]; ok && c.Imported {
			if o.Hidden {
				continue
			}
			if o.Name != "" {
				c.Name = o.Name
			}
			c.Favorite = o.Favorite
			if o.Pinned != nil {
				c.Pinned = *o.Pinned
			}
			if o.Order != nil {
				c.Order = *o.Order
			}
			if o.Tunnels != nil {
				c.Tunnels = *o.Tunnels
			}
		}
		connections = append(connections, c)
	}
	m.rules = rules
	m.state, m.snapshot, m.connections, m.loaded = state, snapshot, connections, true
	return nil
}

func cloneConnection(c SSHConnection) SSHConnection {
	c.Tunnels = slices.Clone(c.Tunnels)
	c.CollectionIDs = slices.Clone(c.CollectionIDs)
	return c
}

// ListConnections returns profile copies without performing any keyring lookups.
func (m *SSHConfigManager) ListConnections() []SSHConnection {
	out := slices.Clone(m.connections)
	for i, c := range out {
		out[i] = cloneConnection(c)
	}
	return out
}

func secretID(c SSHConnection) string {
	if c.UsePassword {
		return c.CredentialKey("")
	}
	return c.CredentialKey("passphrase:")
}

// GetConnection returns a profile and any available saved credentials for an explicit lookup.
func (m *SSHConfigManager) GetConnection(id string) (SSHConnection, bool) {
	for _, c := range m.connections {
		if c.ID == id {
			if !c.OneTime {
				c.Password, _ = keyring.Get(keyringService, secretID(c))
				c.SudoPassword, _ = keyring.Get(keyringService, c.CredentialKey("sudo:"))
			}
			return cloneConnection(c), true
		}
	}
	return SSHConnection{}, false
}

func (m *SSHConfigManager) ensureLoaded() error {
	if !m.loaded {
		return m.Load()
	}
	return nil
}

// AddConnection creates a local profile and stores supplied secrets in the system keyring.
func (m *SSHConfigManager) AddConnection(c SSHConnection) error {
	if err := m.ensureLoaded(); err != nil {
		return err
	}
	if c.ID == "" {
		c.ID = "sxt-" + rand.Text()
	}
	if _, used := m.state.Overrides[c.ID]; used ||
		slices.ContainsFunc(m.connections, func(v SSHConnection) bool { return v.ID == c.ID }) {
		return fmt.Errorf("connection ID %q already exists", c.ID)
	}
	c.Imported, c.Options = false, nil
	next := append(slices.Clone(m.connections), withoutSecrets(c))
	return m.commit(next, m.state.Overrides, c)
}

func withoutSecrets(c SSHConnection) SSHConnection {
	c.Password, c.SudoPassword, c.PrivateKey = "", "", nil
	c.LoginPassword, c.Passphrase = "", ""
	return cloneConnection(c)
}

// EditConnection updates an SXT profile or metadata and keyring secrets of an import.
func (m *SSHConfigManager) EditConnection(c SSHConnection) error {
	if err := m.ensureLoaded(); err != nil {
		return err
	}
	next := slices.Clone(m.connections)
	overrides := maps.Clone(m.state.Overrides)
	for i, old := range next {
		if old.ID != c.ID {
			continue
		}
		if old.Imported {
			if needsSourceEdit(old, c) || old.HostPattern != c.HostPattern {
				return errors.New("review the SSH config changes before saving")
			}
			c.scopeLogin, c.scopeKey = old.scopeLogin, old.scopeKey
			o := overrides[c.ID]
			o.Favorite = c.Favorite
			if c.Name != old.Name {
				o.Name = c.Name
			}
			if c.Pinned != old.Pinned {
				pin := c.Pinned
				o.Pinned = &pin
			}
			if c.Order != old.Order {
				order := c.Order
				o.Order = &order
			}
			if !slices.Equal(c.Tunnels, old.Tunnels) {
				tunnels := slices.Clone(c.Tunnels)
				if tunnels == nil {
					tunnels = []TunnelConfig{}
				}
				o.Tunnels = &tunnels
			}
			overrides[c.ID] = o
		}
		c.Imported, c.Options = old.Imported, old.Options
		next[i] = withoutSecrets(c)
		return m.commit(next, overrides, c)
	}
	return fmt.Errorf("unknown connection %q", c.ID)
}

// SetPinned changes the local pin without modifying a source file or shared vault item.
func (m *SSHConfigManager) SetPinned(id string, pinned bool) error {
	if err := m.ensureLoaded(); err != nil {
		return err
	}
	for _, c := range m.connections {
		if c.ID == id {
			c.Pinned = pinned
			return m.EditConnection(c)
		}
	}
	return fmt.Errorf("unknown connection %q", id)
}

// SetFavorite changes membership in the local Favorites view.
func (m *SSHConfigManager) SetFavorite(id string, favorite bool) error {
	if err := m.ensureLoaded(); err != nil {
		return err
	}
	for _, c := range m.connections {
		if c.ID == id {
			c.Favorite = favorite
			return m.EditConnection(c)
		}
	}
	return fmt.Errorf("unknown connection %q", id)
}

// SaveOrder persists a complete ranking in one operation, including tied rows.
func (m *SSHConfigManager) SaveOrder(ranked []SSHConnection) error {
	if err := m.ensureLoaded(); err != nil {
		return err
	}
	ranks := make(map[string]int, len(ranked))
	for i, c := range ranked {
		ranks[c.ID] = i
	}
	next := slices.Clone(m.connections)
	overrides := maps.Clone(m.state.Overrides)
	for i, c := range next {
		rank, ok := ranks[c.ID]
		if !ok || len(ranks) != len(next) {
			return errors.New("host list changed, reload before reordering")
		}
		next[i].Order = rank
		if c.Imported {
			o := overrides[c.ID]
			o.Order = &rank
			overrides[c.ID] = o
		}
	}
	return m.commit(next, overrides, SSHConnection{})
}

// DeleteConnection hides an import or deletes a local profile and its keyring entries.
func (m *SSHConfigManager) DeleteConnection(id string) error {
	if err := m.ensureLoaded(); err != nil {
		return err
	}
	for i, c := range m.connections {
		if c.ID != id {
			continue
		}
		overrides := maps.Clone(m.state.Overrides)
		if c.Imported {
			o := overrides[id]
			o.Hidden = true
			overrides[id] = o
		}
		next := slices.Delete(slices.Clone(m.connections), i, i+1)
		oldLogins := m.Logins(id)
		logins := maps.Clone(m.state.Logins)
		delete(logins, id)
		if err := m.commitLogins(next, overrides, SSHConnection{}, logins); err != nil {
			return err
		}
		var cleanup error
		for _, l := range oldLogins {
			cleanup = errors.Join(cleanup, removeLoginSecret(id, l))
		}
		if !c.Imported {
			for _, rule := range c.Tunnels {
				cleanup = errors.Join(cleanup, c.removeProxyPassword(rule))
			}
			for _, k := range []string{id, "sudo:" + id, "passphrase:" + id} {
				if err := keyring.Delete(
					keyringService,
					k,
				); err != nil &&
					!errors.Is(err, keyring.ErrNotFound) {
					cleanup = errors.Join(
						cleanup,
						fmt.Errorf("profile removed but keyring cleanup failed: %w", err),
					)
				}
			}
		}
		return cleanup
	}
	return fmt.Errorf("unknown connection %q", id)
}

// Save commits the current snapshot only if the underlying file has not changed.
func (m *SSHConfigManager) Save() error {
	if err := m.ensureLoaded(); err != nil {
		return err
	}
	return m.commit(m.connections, m.state.Overrides, SSHConnection{})
}
