package config

import (
	"cmp"
	"slices"
	"strconv"
)

// SSHConnection describes an imported alias, a local profile or a vault entry.
// Secrets and resolved SSH options are runtime-only fields. Use
// [SSHConfigManager.ListConnections] for local inventory without keyring reads.
type SSHConnection struct {
	scopeLogin, scopeKey bool
	login                Login
	vaultRevision        string
	vaultScope           string
	fromVault            bool
	Passphrase           string `json:"-"`
	LoginPassword        string `json:"-"`
	PrivateKey           []byte `json:"-"`
	// Runtime provenance comes from discovery, never from persisted metadata.
	Imported       bool           `json:"-"`
	Options        *SSHOptions    `json:"-"`
	OneTime        bool           `json:"-"`
	ID             string         `json:"id"`
	Name           string         `json:"name"`
	HostPattern    string         `json:"host_pattern,omitempty"` // SSH config Host pattern
	Host           string         `json:"host"`                   // Actual hostname
	Port           int            `json:"port"`
	Username       string         `json:"username"`
	Password       string         `json:"-"`
	SudoPassword   string         `json:"-"`
	PublicKey      string         `json:"public_key,omitempty"`
	UsePassword    bool           `json:"use_password"`
	KeyFile        string         `json:"key_file,omitempty"`
	Notes          string         `json:"notes,omitempty"`
	OrganizationID string         `json:"organizationId"`
	CollectionIDs  []string       `json:"collectionIds,omitempty"`
	Favorite       bool           `json:"favorite,omitempty"`
	Pinned         bool           `json:"pinned"`
	Order          int            `json:"order"`
	Tunnels        []TunnelConfig `json:"tunnels,omitempty"`
}

// TunnelType represents the forwarding mode.
type TunnelType string

// Forwarding modes select which end listens and how the target is chosen.
const (
	TunnelTypeLocal   TunnelType = "local"   // Local forwarding (-L)
	TunnelTypeRemote  TunnelType = "remote"  // Remote forwarding (-R)
	TunnelTypeDynamic TunnelType = "dynamic" // Dynamic SOCKS5 forwarding (-D)
)

// TunnelConfig represents a port forwarding tunnel configuration.
type TunnelConfig struct {
	Reconnect  bool       `json:"reconnect,omitempty"`
	MaxClients int        `json:"max_clients,omitempty"`
	ProxyUser  string     `json:"proxy_user,omitempty"`
	ProxyRef   string     `json:"proxy_ref,omitempty"`
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Type       TunnelType `json:"type"`        // local, remote, dynamic
	BindHost   string     `json:"bind_host"`   // e.g. "127.0.0.1" or "0.0.0.0"
	BindPort   int        `json:"bind_port"`   // Local listening port (or remote port for -R)
	TargetHost string     `json:"target_host"` // Destination host (e.g. "10.0.0.12" or "localhost")
	TargetPort int        `json:"target_port"` // Destination port (e.g. 5432)
	AutoStart  bool       `json:"auto_start"`  // Auto start when connecting
	Enabled    bool       `json:"enabled"`     // Enabled toggle state
	Notes      string     `json:"notes,omitempty"`
}

// Organization represents the user's organization.
type Organization struct {
	Object  string `json:"object"`
	ID      string `json:"id"`
	Name    string `json:"name"`
	Status  int    `json:"status"`
	Type    int    `json:"type"`
	Enabled bool   `json:"enabled"`
}

// Collection represents the organization's collection of SSH connections.
type Collection struct {
	Object         string  `json:"object"`
	ID             string  `json:"id"`
	OrganizationID string  `json:"organizationId"`
	Name           string  `json:"name"`
	ExternalID     *string `json:"externalId"`
}

// Config is the legacy JSON envelope retained for read-only imports.
type Config struct {
	Connections []SSHConnection `json:"connections"`
	LastUsed    string          `json:"last_used,omitempty"`
}

// NewConfig creates a new default configuration.
func NewConfig() *Config {
	return &Config{
		Connections: []SSHConnection{},
	}
}

// SortedConnections provides one display order for the launcher and TUI.
func SortedConnections(connections []SSHConnection) []SSHConnection {
	sorted := make([]SSHConnection, len(connections))
	copy(sorted, connections)
	slices.SortStableFunc(sorted, func(a, b SSHConnection) int {
		if a.Pinned && !b.Pinned {
			return -1
		}
		if !a.Pinned && b.Pinned {
			return 1
		}
		return cmp.Or(
			cmp.Compare(a.Order, b.Order),
			cmp.Compare(a.Name, b.Name),
			cmp.Compare(a.ID, b.ID),
		)
	})
	return sorted
}

// profileKey keeps local and vault IDs in separate namespaces.
func (c SSHConnection) profileKey() string {
	if c.fromVault {
		return "vault:" + c.WorkspaceID()
	}
	return "local:" + c.ID
}

// WorkspaceID namespaces profiles configured inside SXT by their vault account.
// External CLI and local profiles keep their original IDs for existing layouts.
func (c SSHConnection) WorkspaceID() string {
	if c.vaultScope != "" {
		return c.vaultScope + ":" + c.ID
	}
	return c.ID
}

// TunnelKey scopes a runtime handle to the provider, account and profile.
// Length-prefixing the profile keeps arbitrary imported IDs unambiguous.
func (c SSHConnection) TunnelKey(id string) string {
	profile := c.profileKey()
	return strconv.Itoa(len(profile)) + ":" + profile + id
}
