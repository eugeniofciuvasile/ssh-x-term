package config

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"maps"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/crypto/ssh"
)

// HostPin binds a verified SHA256 fingerprint to one resolved destination.
type HostPin struct {
	Endpoint    string `json:"endpoint"`
	Alias       string `json:"host_key_alias,omitempty"`
	Algorithm   string `json:"algorithm"`
	Fingerprint string `json:"fingerprint"`
}

// HostPins is a local trust store. No trust setting comes from imported
// metadata, a shared vault item, or the user's presentation preferences.
type HostPins struct {
	Version  int                `json:"version"`
	Entries  map[string]HostPin `json:"entries"`
	path     string
	snapshot []byte
}

// HostPinAlgorithms lists ordinary host public key formats supported for pinning.
func HostPinAlgorithms() []string {
	return []string{
		ssh.KeyAlgoED25519,
		ssh.KeyAlgoECDSA256,
		ssh.KeyAlgoECDSA384,
		ssh.KeyAlgoECDSA521,
		ssh.KeyAlgoRSA,
	}
}

func (p HostPin) validate() error {
	if p.Endpoint == "" || !slices.Contains(HostPinAlgorithms(), p.Algorithm) {
		return errors.New("invalid fingerprint destination or key type")
	}
	return ValidateHostFingerprint(p.Fingerprint)
}

// ValidateHostFingerprint requires a complete, canonical OpenSSH SHA256 fingerprint.
func ValidateHostFingerprint(value string) error {
	encoded, ok := strings.CutPrefix(value, "SHA256:")
	digest, err := base64.RawStdEncoding.Strict().DecodeString(encoded)
	if !ok || err != nil || len(digest) != sha256.Size ||
		encoded != base64.RawStdEncoding.EncodeToString(digest) {
		return errors.New("enter the complete fingerprint with its SHA256: prefix")
	}
	return nil
}

// LoadHostPins reads a versioned snapshot without writing or creating any files.
func LoadHostPins() (*HostPins, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(home, ".config", "ssh-x-term", "host-keys-v1.json")
	data, err := readOptional(path)
	if err != nil {
		return nil, err
	}
	s := &HostPins{path: path, snapshot: data}
	if data == nil {
		s.Version = 1
		s.Entries = make(map[string]HostPin)
		return s, nil
	}
	if err := json.Unmarshal(data, s); err != nil {
		return nil, err
	}
	if s.Version != 1 || s.Entries == nil {
		return nil, errors.New("invalid host fingerprint store")
	}
	for _, p := range s.Entries {
		if err := p.validate(); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// HostPinTarget returns the endpoint and effective alias covered by a pin.
func (c SSHConnection) HostPinTarget() HostPin {
	p := HostPin{Endpoint: net.JoinHostPort(strings.Trim(c.Host, "[]"), strconv.Itoa(c.Port))}
	if c.Options != nil {
		p.Alias = c.Options.HostKeyAlias
	}
	return p
}

// Get returns the stored pin even when the profile was edited. Refuse to
// use it for the changed endpoint until the user reviews the setting.
func (s *HostPins) Get(c SSHConnection) (HostPin, error) {
	p, ok := s.Entries[c.profileKey()]
	if !ok {
		return HostPin{}, nil
	}
	target := c.HostPinTarget()
	if target.Endpoint != p.Endpoint || target.Alias != p.Alias {
		return p, errors.New(
			"destination changed since fingerprint approval. Review Host key " +
				"verification with H on Hosts",
		)
	}
	if c.Options != nil && len(c.Options.KnownHosts) > 0 {
		return p, errors.New(
			"custom UserKnownHostsFile requires standard verification. Clear " +
				"the profile fingerprint with H on Hosts",
		)
	}
	return p, nil
}

// Save sets one profile's verified identity. An empty algorithm and fingerprint
// restore standard known_hosts verification for the selected profile.
func (s *HostPins) Save(c SSHConnection, algorithm, fingerprint string) error {
	if c.ID == "" || c.OneTime {
		return errors.New("choose a saved profile")
	}
	next := HostPins{Version: 1, Entries: maps.Clone(s.Entries)}
	if algorithm == "" && fingerprint == "" {
		delete(next.Entries, c.profileKey())
	} else {
		p := c.HostPinTarget()
		p.Algorithm, p.Fingerprint = algorithm, fingerprint
		if err := p.validate(); err != nil {
			return err
		}
		next.Entries[c.profileKey()] = p
		if _, err := next.Get(c); err != nil {
			return err
		}
	}
	data, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return err
	}
	if err := writeState(s.path, s.snapshot, data, SSHConnection{}); err != nil {
		return err
	}
	s.Entries, s.snapshot = next.Entries, data
	return nil
}
