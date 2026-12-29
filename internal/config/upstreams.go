package config

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/zalando/go-keyring"
)

// Upstream protocols use the same TCP connection for the subsequent SSH handshake.
const (
	SOCKS5          = "socks5"
	HTTPConnect     = "http-connect"
	upstreamService = keyringService + "-upstream"
)

// Upstream describes a proxy used to reach the first SSH endpoint.
// Reference identifies a device-local keyring entry. No password is serialized.
type Upstream struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	Host      string `json:"host"`
	Port      int    `json:"port"`
	LocalDNS  bool   `json:"local_dns,omitempty"`
	TLS       bool   `json:"tls,omitempty"`
	User      string `json:"user,omitempty"`
	Reference string `json:"reference,omitempty"`
}

// Address returns the proxy endpoint with brackets for IPv6.
func (p Upstream) Address() string { return net.JoinHostPort(p.Host, strconv.Itoa(p.Port)) }

// Summary describes a route without credentials or keyring references.
func (p Upstream) Summary() string {
	method := "SOCKS5"
	if p.Kind == HTTPConnect {
		method = "HTTP CONNECT"
	}
	if p.TLS {
		method += " + TLS"
	}
	dns := "proxy DNS"
	if p.LocalDNS {
		dns = "local DNS"
	}
	return fmt.Sprintf("%s · %s · %s · %s", p.Name, method, p.Address(), dns)
}

// ValidProxyHost accepts an IP literal or an ASCII hostname with no scheme,
// port, path or user information. Use ASCII IDNA form for international names.
func ValidProxyHost(host string) bool {
	if ip, err := netip.ParseAddr(host); err == nil {
		return ip.Zone() == ""
	}
	host = strings.TrimSuffix(host, ".")
	if len(host) > 253 {
		return false
	}
	for label := range strings.SplitSeq(host, ".") {
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, c := range label {
			letter := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
			if !(letter || c >= '0' && c <= '9' || c == '-' || c == '_') {
				return false
			}
		}
	}
	return true
}

func (p Upstream) validate() error {
	if p.ID == "" || p.Name == "" || strings.TrimSpace(p.Name) != p.Name ||
		utf8.RuneCountInString(p.Name) > 48 || strings.IndexFunc(p.Name, unicode.IsControl) >= 0 {
		return errors.New("enter a proxy name of 1–48 characters")
	}
	if strings.EqualFold(p.Name, "Direct") {
		return errors.New("choose a name other than Direct")
	}
	if p.Kind != SOCKS5 && p.Kind != HTTPConnect {
		return errors.New("unknown proxy protocol")
	}
	if !ValidProxyHost(p.Host) || p.Port < 1 || p.Port > 65535 {
		return errors.New("enter a proxy hostname or IP and a port from 1 to 65535")
	}
	if p.User == "" && p.Reference == "" {
		return nil
	}
	if !ValidProxyUser(p.User) || (p.Kind == HTTPConnect && strings.Contains(p.User, ":")) {
		return errors.New("invalid proxy username")
	}
	if !p.TLS {
		ip, err := netip.ParseAddr(p.Host)
		if err != nil || !ip.IsLoopback() {
			return errors.New("enable TLS before using a login outside literal loopback")
		}
	}
	if p.Reference == "" {
		return errors.New("enter a proxy password")
	}
	return nil
}

func (p Upstream) key() string {
	scope := []string{p.ID, p.Kind, p.Address(), strconv.FormatBool(p.TLS), p.User, p.Reference}
	data, _ := json.Marshal(scope)
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

func (p Upstream) forget() error {
	err := keyring.Delete(upstreamService, p.key())
	if err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return errors.New("proxy keyring cleanup failed")
	}
	return nil
}

// Password retrieves the proxy login only for a valid, bound profile.
func (p Upstream) Password() (string, error) {
	if err := p.validate(); err != nil {
		return "", err
	}
	if p.User == "" {
		return "", nil
	}
	password, err := keyring.Get(upstreamService, p.key())
	if err != nil || len(password) == 0 || len(password) > 255 {
		return "", errors.New("upstream password unavailable. Unlock the keyring or edit the proxy")
	}
	return password, nil
}
