package config

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/zalando/go-keyring"
)

const (
	proxyService              = keyringService + "-socks5"
	protectedProxy TunnelType = "socks5-auth"
	limitedProxy   TunnelType = "socks5-limited"
)

// DefaultProxyLimit is suggested for new drafts. Zero preserves legacy unlimited access.
const DefaultProxyLimit = 32

// ErrProxyKeyring identifies a local credential failure without exposing provider output.
var ErrProxyKeyring = errors.New(
	"proxy password unavailable. Unlock the system keyring or set a new password",
)

// ErrProxyCleanup means the new settings were saved but an obsolete secret remains.
var ErrProxyCleanup = errors.New("route saved but the old proxy credential could not be removed")

// ClientLimitLabel describes the configured SOCKS5 admission policy.
func (t TunnelConfig) ClientLimitLabel() string {
	if t.MaxClients == 0 {
		return "Unlimited clients"
	}
	return fmt.Sprintf("Limit %d", t.MaxClients)
}

// ValidateAccess checks the saved policy, including partially populated metadata.
func (t TunnelConfig) ValidateAccess() error {
	if t.MaxClients == 0 && t.ProxyUser == "" && t.ProxyRef == "" {
		return nil
	}
	if t.Type != TunnelTypeDynamic || t.MaxClients < 0 || t.MaxClients > 65535 {
		return errors.New("invalid SOCKS5 client limit or route type")
	}
	if t.ProxyUser == "" && t.ProxyRef == "" {
		return nil
	}
	if t.ProxyRef == "" || t.ID == "" || !ValidProxyUser(t.ProxyUser) {
		return errors.New("incomplete proxy login. Edit this route to set a new password")
	}
	return nil
}

// ValidProxyUser requires a displayable username fitting the SOCKS5 one-byte length.
func ValidProxyUser(user string) bool {
	return strings.TrimSpace(user) != "" && len(user) <= 255 && utf8.ValidString(user) &&
		strings.IndexFunc(user, unicode.IsControl) < 0
}

type wireTunnel TunnelConfig

// MarshalJSON uses a distinct type for restricted routes. Older engines reject
// unknown tunnel types instead of silently opening an unrestricted listener.
func (t TunnelConfig) MarshalJSON() ([]byte, error) {
	if err := t.ValidateAccess(); err != nil {
		return nil, err
	}
	switch {
	case t.ProxyRef != "":
		t.Type = protectedProxy
	case t.MaxClients > 0:
		t.Type = limitedProxy
	}
	return json.Marshal(wireTunnel(t))
}

// UnmarshalJSON restores the native dynamic type only for a complete policy.
func (t *TunnelConfig) UnmarshalJSON(data []byte) error {
	var wire wireTunnel
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	switch wire.Type {
	case protectedProxy:
		if wire.ProxyRef == "" {
			return errors.New("protected SOCKS5 route has no credential reference")
		}
		wire.Type = TunnelTypeDynamic
	case limitedProxy:
		if wire.MaxClients <= 0 {
			return errors.New("limited SOCKS5 route has no client limit")
		}
		wire.Type = TunnelTypeDynamic
	}
	candidate := TunnelConfig(wire)
	if err := candidate.ValidateAccess(); err != nil {
		return err
	}
	*t = candidate
	return nil
}

func (c SSHConnection) proxyKey(t TunnelConfig) string {
	scope := strings.Join([]string{c.TunnelKey(t.ID), t.ProxyUser, t.ProxyRef}, "\x00")
	return fmt.Sprintf("%x", sha256.Sum256([]byte(scope)))
}

// ProxyPassword reads a listener credential only when explicitly starting a proxy.
func (c SSHConnection) ProxyPassword(t TunnelConfig) (string, error) {
	if err := t.ValidateAccess(); err != nil {
		return "", err
	}
	if t.ProxyRef == "" {
		return "", nil
	}
	value, err := keyring.Get(proxyService, c.proxyKey(t))
	if err != nil || len(value) == 0 || len(value) > 255 {
		return "", ErrProxyKeyring
	}
	return value, nil
}

func (c SSHConnection) removeProxyPassword(t TunnelConfig) error {
	if t.ProxyRef == "" {
		return nil
	}
	err := keyring.Delete(proxyService, c.proxyKey(t))
	if err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return ErrProxyCleanup
	}
	return nil
}

// SaveTunnel updates one saved route or removes removeID. A fresh keyring entry
// prevents a failed save from replacing an existing working password.
func SaveTunnel(
	store Storage, c SSHConnection, next TunnelConfig, removeID, password string,
) (SSHConnection, error) {
	id := next.ID
	if removeID != "" {
		id = removeID
	}
	if id == "" || c.ID == "" || c.OneTime {
		return c, errors.New("choose a saved route and profile")
	}
	c.Tunnels = slices.Clone(c.Tunnels)
	i := slices.IndexFunc(c.Tunnels, func(t TunnelConfig) bool { return t.ID == id })
	var old TunnelConfig
	if i >= 0 {
		old = c.Tunnels[i]
	}
	if removeID != "" {
		if i < 0 || password != "" || next.ID != "" {
			return c, errors.New("invalid tunnel removal")
		}
		c.Tunnels = slices.Delete(c.Tunnels, i, i+1)
	} else {
		if password != "" {
			if len(password) > 255 {
				return c, errors.New("proxy password exceeds 255 bytes")
			}
			// A password-only change belongs to this device. In particular,
			// provisioning another device must not invalidate a shared vault route.
			if next == old && old.ProxyRef != "" {
				if err := old.ValidateAccess(); err != nil {
					return c, err
				}
				if err := keyring.Set(proxyService, c.proxyKey(old), password); err != nil {
					return c, ErrProxyKeyring
				}
				return c, nil
			}
			next.ProxyRef = rand.Text()
		} else if next.ProxyUser != "" {
			if next.ProxyUser != old.ProxyUser || old.ProxyRef == "" {
				return c, ErrProxyKeyring
			}
			next.ProxyRef = old.ProxyRef
		}
		if err := next.ValidateAccess(); err != nil {
			return c, err
		}
		if password != "" {
			if err := keyring.Set(proxyService, c.proxyKey(next), password); err != nil {
				return c, ErrProxyKeyring
			}
		}
		if i < 0 {
			c.Tunnels = append(c.Tunnels, next)
		} else {
			c.Tunnels[i] = next
		}
	}
	if err := store.EditConnection(c); err != nil {
		if password != "" && c.removeProxyPassword(next) != nil {
			return c, errors.Join(err, errors.New("new proxy credential cleanup failed"))
		}
		return c, err
	}
	if old.ProxyRef != next.ProxyRef {
		return c, c.removeProxyPassword(old)
	}
	return c, nil
}
