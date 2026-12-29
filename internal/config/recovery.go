package config

import (
	"errors"
	"reflect"
	"slices"
)

// TunnelSource reloads the approved profile after a transport loss.
type TunnelSource func() (SSHConnection, error)

// RecoverySource retains the routing policy, never a copy of a login secret.
// Local sources are reloaded separately from the UI's mutable inventory. A
// vault lookup uses only the original adapter's current, unlocked collection.
func RecoverySource(store Storage, c SSHConnection, rule TunnelConfig) TunnelSource {
	if c.OneTime || c.ID == "" || rule.ID == "" {
		return nil
	}
	expected := recoveryIdentity(c)
	var lookup func() (SSHConnection, bool)
	id := c.ID
	switch source := store.(type) {
	case *SSHConfigManager:
		paths := SSHConfigManager{
			ConfigPath:       source.ConfigPath,
			SystemConfigPath: source.SystemConfigPath,
			statePath:        source.statePath,
		}
		lookup = func() (SSHConnection, bool) {
			m := paths
			if m.Load() == nil {
				for _, candidate := range m.connections {
					if candidate.ID == id {
						return candidate, true
					}
				}
			}
			return SSHConnection{}, false
		}
	case *BitwardenManager:
		lookup = func() (SSHConnection, bool) { return source.GetConnection(id) }
	case nil:
		// In-memory callers can reuse a credential-free definition. Never
		// substitute a default identity for a one-time or in-memory secret.
		if c.fromVault || c.Password != "" || c.LoginPassword != "" || c.Passphrase != "" ||
			len(c.PrivateKey) > 0 {
			return nil
		}
		return func() (SSHConnection, error) { return expected, nil }
	default:
		return nil
	}
	return func() (SSHConnection, error) {
		current, ok := lookup()
		if !ok || !slices.Contains(current.Tunnels, rule) ||
			!reflect.DeepEqual(expected, recoveryIdentity(current)) {
			return SSHConnection{}, errors.New("profile or route unavailable")
		}
		return current, nil
	}
}

func recoveryIdentity(c SSHConnection) SSHConnection {
	c = withoutSecrets(c)
	c.Name, c.Notes, c.Tunnels, c.CollectionIDs = "", "", nil, nil
	c.Favorite, c.Pinned, c.Order = false, false, 0
	if c.Options != nil {
		o := *c.Options
		o.Jumps = slices.Clone(o.Jumps)
		for i, hop := range o.Jumps {
			o.Jumps[i] = recoveryIdentity(hop)
		}
		c.Options = &o
	}
	return c
}
