package config

import (
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/zalando/go-keyring"
)

// Login identifies an alternate local login. The reference selects a separate
// keyring item and never contains a password, passphrase or challenge answer.
type Login struct {
	Username  string `json:"username"`
	Endpoint  string `json:"endpoint"`
	Alias     string `json:"host_key_alias,omitempty"`
	Reference string `json:"reference,omitempty"`
}

func (l Login) key(id string) string {
	if l.Reference == "" {
		return ""
	}
	scope := strings.Join([]string{id, l.Username, l.Endpoint, l.Alias, l.Reference}, "\x00")
	return fmt.Sprintf("login:%x", sha256.Sum256([]byte(scope)))
}

// LoginKey returns a password lookup key only for an explicitly selected
// alternate login whose resolved destination is still the saved one.
func (c SSHConnection) LoginKey() string {
	l := c.login
	target := c.HostPinTarget()
	if !c.OneTime || c.Username != l.Username || l.Endpoint != target.Endpoint ||
		l.Alias != target.Alias {
		return ""
	}
	return l.key(c.ID)
}

// Logins lists saved usernames without opening the system keyring.
func (m *SSHConfigManager) Logins(id string) []Login {
	return slices.Clone(m.state.Logins[id])
}

// ConnectAs resolves an alternate user from current local rules. A typed
// username never opts into a stored credential, even when the names match.
func (m *SSHConfigManager) ConnectAs(id, user string, saved bool) (SSHConnection, error) {
	if !ValidAlias(user) || strings.ContainsAny(user, ":%") {
		return SSHConnection{}, errors.New("invalid SSH user")
	}
	i := slices.IndexFunc(m.connections, func(c SSHConnection) bool { return c.ID == id })
	if i < 0 {
		return SSHConnection{}, errors.New("host no longer available")
	}
	c := withoutSecrets(m.connections[i])
	if c.Options != nil {
		resolved, err := m.Resolve(c.HostPattern, user)
		if err != nil {
			return SSHConnection{}, err
		}
		if resolved.ID != id {
			return SSHConnection{}, errors.New("host changed, reload the list")
		}
		c = resolved
	}
	c.OneTime, c.Username, c.Tunnels = true, user, nil
	c.Name += " · " + user
	if saved {
		entries := m.state.Logins[id]
		pos := slices.IndexFunc(entries, func(l Login) bool { return l.Username == user })
		if pos < 0 {
			return SSHConnection{}, errors.New("login no longer available")
		}
		l := entries[pos]
		target := c.HostPinTarget()
		if target.Endpoint != l.Endpoint || target.Alias != l.Alias {
			return SSHConnection{}, errors.New(
				"destination changed, remove and recreate the saved login",
			)
		}
		c.login = l
	}
	return c, nil
}

// SaveLogin adds a username or updates its optional password. A blank field
// preserves an existing password. ForgetLogin removes it explicitly.
func (m *SSHConfigManager) SaveLogin(id, user, password string) error {
	c, err := m.ConnectAs(id, user, false)
	if err != nil {
		return err
	}
	if o := c.Options; o != nil {
		if len(o.Blocked) > 0 {
			return errors.New(strings.Join(o.Blocked, ", "))
		}
		if password != "" &&
			(!o.PasswordAuth || len(o.Preferred) > 0 && !slices.Contains(o.Preferred, "password")) {
			return errors.New("password authentication is disabled for this login")
		}
	} else if password != "" && !c.UsePassword {
		return errors.New("this profile uses a key")
	}
	entries := m.Logins(id)
	target := c.HostPinTarget()
	login := Login{Username: user, Endpoint: target.Endpoint, Alias: target.Alias}
	i := slices.IndexFunc(entries, func(l Login) bool { return l.Username == user })
	if i >= 0 {
		old := entries[i]
		if old.Endpoint != login.Endpoint || old.Alias != login.Alias {
			return errors.New("remove the old login before changing its destination")
		}
		login = old
	}
	var secret SSHConnection
	if password != "" {
		if login.Reference == "" {
			login.Reference = rand.Text()
		}
		secret = SSHConnection{ID: login.key(id), UsePassword: true, Password: password}
	}
	if i < 0 {
		entries = append(entries, login)
	} else {
		entries[i] = login
	}
	logins := maps.Clone(m.state.Logins)
	if logins == nil {
		logins = make(map[string][]Login)
	}
	logins[id] = entries
	return m.commitLogins(m.connections, m.state.Overrides, secret, logins)
}

// ForgetLogin removes a local login without touching its host or default credentials.
func (m *SSHConfigManager) ForgetLogin(id, user string) error {
	entries := m.Logins(id)
	i := slices.IndexFunc(entries, func(l Login) bool { return l.Username == user })
	if i < 0 {
		return errors.New("login no longer available")
	}
	old := entries[i]
	logins := maps.Clone(m.state.Logins)
	logins[id] = slices.Delete(entries, i, i+1)
	if len(logins[id]) == 0 {
		delete(logins, id)
	}
	if err := m.commitLogins(
		m.connections,
		m.state.Overrides,
		SSHConnection{},
		logins,
	); err != nil {
		return err
	}
	return removeLoginSecret(id, old)
}

func removeLoginSecret(id string, login Login) error {
	if k := login.key(id); k != "" {
		if err := keyring.Delete(
			keyringService,
			k,
		); err != nil &&
			!errors.Is(err, keyring.ErrNotFound) {
			return errors.New("login removed but keyring cleanup failed")
		}
	}
	return nil
}
