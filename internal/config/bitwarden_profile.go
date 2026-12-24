package config

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/mail"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// BitwardenCloud is the default US server reported by the Bitwarden CLI.
const BitwardenCloud = "https://bitwarden.com"

// BitwardenProfile stores only the selected account. An empty account uses
// the caller's existing CLI configuration. Session material stays out of JSON.
type BitwardenProfile struct {
	Version  int             `json:"version"`
	Account  BitwardenConfig `json:"account"`
	path     string
	snapshot []byte
}

// External reports whether SXT should use the existing CLI context.
func (c BitwardenConfig) External() bool { return c == (BitwardenConfig{}) }

// BitwardenAccount validates an explicit login destination before any
// credentials are collected. A blank server selects Bitwarden Cloud US.
func BitwardenAccount(server, email string) (BitwardenConfig, error) {
	server = strings.TrimSpace(server)
	if server == "" {
		server = BitwardenCloud
	}
	u, err := url.Parse(server)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil ||
		u.RawQuery != "" ||
		u.ForceQuery ||
		u.Fragment != "" ||
		strings.ContainsAny(server, "?#\\") {
		return BitwardenConfig{}, errors.New(
			"enter an HTTPS server URL without credentials, query or fragment",
		)
	}
	if port := u.Port(); port != "" {
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 {
			return BitwardenConfig{}, errors.New("enter a server port between 1 and 65535")
		}
	} else if strings.HasSuffix(u.Host, ":") {
		return BitwardenConfig{}, errors.New("enter a server port after the colon")
	}
	u.Host = strings.ToLower(u.Host)
	email = strings.TrimSpace(email)
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || strings.HasPrefix(email, "-") {
		return BitwardenConfig{}, errors.New("enter a valid account email")
	}
	return BitwardenConfig{ServerURL: strings.TrimRight(u.String(), "/"), Email: email}, nil
}

// scope separates CLI state and local presentation data by account and server.
func (c BitwardenConfig) scope() string {
	if c.External() {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(c.ServerURL+"\x00"+strings.ToLower(c.Email))))
}

// LoadBitwardenProfile reads a selection without running bw or touching a vault.
func LoadBitwardenProfile() (*BitwardenProfile, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(home, ".config", "ssh-x-term", "bitwarden.json")
	data, err := readOptional(path)
	if err != nil {
		return nil, err
	}
	p := &BitwardenProfile{path: path, snapshot: data}
	if data == nil {
		p.Version = 1
		return p, nil
	}
	if err := json.Unmarshal(data, p); err != nil || p.Version != 1 {
		return nil, errors.New("invalid bitwarden.json. Check the file before reconnecting")
	}
	if !p.Account.External() {
		p.Account, err = BitwardenAccount(p.Account.ServerURL, p.Account.Email)
		if err != nil {
			return nil, err
		}
	}
	return p, nil
}

// Save commits the selected server and email without changing another CLI profile.
func (p *BitwardenProfile) Save(account BitwardenConfig) error {
	if !account.External() {
		normalized, err := BitwardenAccount(account.ServerURL, account.Email)
		if err != nil {
			return err
		}
		account = normalized
	}
	next := *p
	next.Account = account
	data, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return err
	}
	if err := writeState(p.path, p.snapshot, data, SSHConnection{}); err != nil {
		return err
	}
	next.snapshot = data
	*p = next
	return nil
}
