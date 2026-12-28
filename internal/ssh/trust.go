package ssh

import (
	"crypto/fips140"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

// Each endpoint, including every jump, uses a single trust snapshot for
// negotiation preferences and for strict verification of the negotiated key.
type hostTrust struct {
	allowFirstUse bool
	check         ssh.HostKeyCallback
	paths         []string
	alias         string
	pin           config.HostPin
}

func hostVerifier(o *config.SSHOptions) (*hostTrust, error) {
	paths := o.KnownHosts
	if len(paths) == 0 {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		paths = []string{filepath.Join(home, ".ssh", "known_hosts")}
	}
	// Mixed trust sources must never enter the single-file rotation writer.
	if len(o.GlobalKnownHosts) > 0 && !strings.EqualFold(o.GlobalKnownHosts[0], "none") {
		paths = slices.Concat(paths, o.GlobalKnownHosts)
	}
	var files []string
	for _, p := range paths {
		if strings.EqualFold(p, "none") {
			continue
		}
		p = expandHome(p)
		info, err := os.Stat(p)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("invalid SSH host key file %s", p)
		}
		files = append(files, p)
	}
	check, err := knownhosts.New(files...)
	if err != nil {
		return nil, fmt.Errorf("read SSH host keys: %w", err)
	}
	return &hostTrust{
		check: check, paths: paths, alias: o.HostKeyAlias,
		allowFirstUse: len(o.KnownHosts) == 0 && len(paths) == 1 &&
			!o.StrictHostKeyChecking && !o.BatchMode,
	}, nil
}

func (v *hostTrust) lookup(endpoint string) string {
	if v.alias != "" {
		return net.JoinHostPort(v.alias, "22")
	}
	return endpoint
}

func (v *hostTrust) verify(endpoint string, remote net.Addr, key ssh.PublicKey) error {
	host := v.lookup(endpoint)
	err := v.check(host, remote, key)
	var unknown *knownhosts.KeyError
	if v.pin.Fingerprint != "" {
		// Revocations, certificate failures and malformed addresses take
		// precedence. A pin only supplies an independent public key identity.
		if err != nil && !errors.As(err, &unknown) {
			return err
		}
		if key.Type() != v.pin.Algorithm || ssh.FingerprintSHA256(key) != v.pin.Fingerprint {
			return fmt.Errorf(
				"profile host fingerprint mismatch for %s. Received %s %s. Verify "+
					"independently and review with H on Hosts",
				endpoint,
				key.Type(),
				ssh.FingerprintSHA256(key),
			)
		}
		return nil
	}
	if errors.As(err, &unknown) {
		if len(unknown.Want) == 0 {
			if v.allowFirstUse {
				if review := firstUse(endpoint, host, v.paths[0], key, unknown); review != nil {
					return review
				}
			}
			return fmt.Errorf(
				"unknown SSH host %s (%s %s). Verify independently and provision "+
					"the trusted key in %s: %w",
				host,
				key.Type(),
				ssh.FingerprintSHA256(key),
				strings.Join(v.paths, ", "),
				err,
			)
		}
		if change := reviewableChange(endpoint, host, v.paths, unknown, key); change != nil {
			return change
		}
		return fmt.Errorf(
			"SSH host key changed for %s (%s %s). Verify with the "+
				"administrator and update the trust source manually: %w",
			host,
			key.Type(),
			ssh.FingerprintSHA256(key),
			err,
		)
	}
	return err
}

// lookupKey cannot match any serialized public key. The local knownhosts
// callback returns the matching records in KeyError.Want, including hashes.
// This value is never used in a handshake.
type lookupKey struct{}

// Type identifies a local lookup when querying the host database.
func (lookupKey) Type() string { return "lookup" }

// Marshal returns no key bytes so a lookup cannot match a stored public key.
func (lookupKey) Marshal() []byte { return nil }

// Verify rejects every signature. The lookup value is only for record discovery.
func (lookupKey) Verify([]byte, *ssh.Signature) error { return errors.New("lookup only") }

// Prefer already trusted algorithms when a server offers several host keys.
// The knownhosts callback must still verify the actual key on every connection.
func (v *hostTrust) algorithms(endpoint string) []string {
	if fips140.Enabled() {
		return nil // Leave the library's FIPS policy in control.
	}
	if v.pin.Algorithm == ssh.KeyAlgoRSA {
		return []string{ssh.KeyAlgoRSASHA256, ssh.KeyAlgoRSASHA512}
	}
	if v.pin.Algorithm != "" {
		return []string{v.pin.Algorithm}
	}
	var records *knownhosts.KeyError
	err := v.check(v.lookup(endpoint), &net.TCPAddr{}, lookupKey{})
	if !errors.As(err, &records) || len(records.Want) == 0 {
		return nil
	}
	known := make(map[string]bool)
	for _, record := range records.Want {
		switch alg := record.Key.Type(); alg {
		case ssh.KeyAlgoRSA:
			known[ssh.KeyAlgoRSASHA256], known[ssh.KeyAlgoRSASHA512] = true, true
		default:
			known[alg] = true
		}
	}
	var preferred, other []string
	for _, alg := range ssh.SupportedAlgorithms().HostKeys {
		if known[alg] {
			preferred = append(preferred, alg)
		} else {
			other = append(other, alg)
		}
	}
	if len(preferred) == 0 {
		return nil
	}
	return append(preferred, other...)
}
