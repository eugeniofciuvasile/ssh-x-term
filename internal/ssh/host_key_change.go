package ssh

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// HostKeyChange describes a failed verification that can be reviewed in the
// workspace. Only the exact public key from this failed handshake can be saved.
type HostKeyChange struct {
	endpoint, lookup string
	old              knownhosts.KnownKey
	presented        ssh.PublicKey
	snapshot         [sha256.Size]byte
	cause            error
	missing          bool
}

// Endpoint returns the actual SSH host and port, including for a failing jump.
func (c *HostKeyChange) Endpoint() string { return c.endpoint }

// Record returns the effective host identifier after applying HostKeyAlias.
func (c *HostKeyChange) Record() string { return knownhosts.Normalize(c.lookup) }

// Algorithm returns the presented key type.
func (c *HostKeyChange) Algorithm() string { return c.presented.Type() }

// Unknown reports whether the endpoint lacks any matching trust record.
func (c *HostKeyChange) Unknown() bool { return c.old.Key == nil }

// SavedAlgorithm returns the key type on the reviewed known_hosts line.
func (c *HostKeyChange) SavedAlgorithm() string {
	if c.Unknown() {
		return ""
	}
	return c.old.Key.Type()
}

// AddsAlgorithm reports whether the presented key belongs in a separate record.
func (c *HostKeyChange) AddsAlgorithm() bool {
	return !c.Unknown() && c.SavedAlgorithm() != c.Algorithm()
}

// Saved returns the SHA256 fingerprint in the existing record.
func (c *HostKeyChange) Saved() string {
	if c.Unknown() {
		return ""
	}
	return ssh.FingerprintSHA256(c.old.Key)
}

// Presented returns the SHA256 fingerprint from the failed handshake.
func (c *HostKeyChange) Presented() string { return ssh.FingerprintSHA256(c.presented) }

// Line returns the one-based line number in the user's known_hosts file.
func (c *HostKeyChange) Line() int { return c.old.Line }

// Error identifies the endpoint and both fingerprints for independent review.
func (c *HostKeyChange) Error() string {
	if c.Unknown() {
		return fmt.Sprintf("unknown SSH host %s (%s). Presented %s %s. "+
			"Verify independently before trusting this key in ~/.ssh/known_hosts.",
			c.endpoint, c.Record(), c.Algorithm(), c.Presented())
	}
	return fmt.Sprintf(
		"SSH host key changed for %s (%s). Saved %s %s on line %d. "+
			"Presented %s %s. Verify independently before updating ~/.ssh/known_hosts.",
		c.endpoint,
		c.Record(),
		c.SavedAlgorithm(),
		c.Saved(),
		c.Line(),
		c.Algorithm(),
		c.Presented(),
	)
}

// Unwrap preserves the verification failure for callers using errors.As.
func (c *HostKeyChange) Unwrap() error { return c.cause }

var errHostFileChanged = errors.New(
	"known_hosts changed or is no longer safe to edit. Reconnect to review the current record",
)

// Only offer an update for an unambiguous record in the personal file.
// A new algorithm requires exactly one existing record to identify the host.
func reviewableChange(
	endpoint, lookup string,
	paths []string,
	mismatch *knownhosts.KeyError,
	key ssh.PublicKey,
) *HostKeyChange {
	home, err := os.UserHomeDir()
	if err != nil || len(paths) != 1 ||
		expandHome(paths[0]) != filepath.Join(home, ".ssh", "known_hosts") {
		return nil
	}
	if _, cert := key.(*ssh.Certificate); cert {
		return nil
	}
	var old knownhosts.KnownKey
	for _, candidate := range mismatch.Want {
		if candidate.Key.Type() != key.Type() {
			continue
		}
		if old.Key != nil || candidate.Filename != expandHome(paths[0]) {
			return nil
		}
		old = candidate
	}
	if old.Key == nil && len(mismatch.Want) == 1 {
		old = mismatch.Want[0]
	}
	if old.Key == nil || old.Filename != expandHome(paths[0]) {
		return nil
	}
	if _, cert := old.Key.(*ssh.Certificate); cert {
		return nil
	}
	c := &HostKeyChange{
		endpoint:  endpoint,
		lookup:    lookup,
		old:       old,
		presented: key,
		cause:     mismatch,
	}
	data, err := readHostFile(old.Filename)
	if err != nil {
		return nil
	}
	if _, _, err := c.record(data); err != nil {
		return nil
	}
	c.snapshot = sha256.Sum256(data)
	return c
}

func readHostFile(path string) ([]byte, error) {
	dir, err := os.Lstat(filepath.Dir(path))
	if err != nil || !dir.IsDir() || (runtime.GOOS != "windows" && dir.Mode().Perm()&0o022 != 0) {
		return nil, errHostFileChanged
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() ||
		(runtime.GOOS != "windows" && info.Mode().Perm()&0o222 != 0o200) {
		return nil, errHostFileChanged
	}
	return os.ReadFile(path)
}

func encodedKey(key ssh.PublicKey) []byte {
	return []byte(base64.StdEncoding.EncodeToString(key.Marshal()))
}

// Locate the key blob and the original host token, which may be hashed.
func (c *HostKeyChange) record(data []byte) (int, string, error) {
	offset := 0
	for i := 1; i < c.Line(); i++ {
		end := bytes.IndexByte(data[offset:], '\n')
		if end < 0 {
			return 0, "", errHostFileChanged
		}
		offset += end + 1
	}
	line, _, _ := bytes.Cut(data[offset:], []byte("\n"))
	fields := bytes.Fields(line)
	if len(fields) < 3 || string(fields[1]) != c.SavedAlgorithm() ||
		!bytes.Equal(fields[2], encodedKey(c.old.Key)) {
		return 0, "", errHostFileChanged
	}
	name := string(fields[0])
	if strings.ContainsAny(name, ",*?!@") ||
		(name != c.Record() && !strings.HasPrefix(name, "|1|")) {
		return 0, "", errHostFileChanged
	}
	for _, field := range fields[:2] {
		n := bytes.Index(line, field) + len(field)
		offset += n
		line = line[n:]
	}
	return offset + bytes.Index(line, fields[2]), name, nil
}

func (c *HostKeyChange) updatedFile(data []byte, pos int, name string) []byte {
	if !c.AddsAlgorithm() {
		next := append(bytes.Clone(data[:pos]), encodedKey(c.presented)...)
		return append(next, data[pos+len(encodedKey(c.old.Key)):]...)
	}
	// A server can offer both keys. Keep the existing algorithm and preserve
	// the original token so adding a new one never reveals a hashed hostname.
	eol := "\n"
	if bytes.Contains(data, []byte("\r\n")) {
		eol = "\r\n"
	}
	next := bytes.Clone(data)
	if !bytes.HasSuffix(data, []byte("\n")) {
		next = append(next, eol...)
	}
	return fmt.Appendf(next, "%s %s %s%s", name, c.Algorithm(), encodedKey(c.presented), eol)
}

// Save updates the reviewed record or adds a separately verified algorithm.
// It returns the private backup path. A stale review cannot approve a new file.
func (c *HostKeyChange) Save() (string, error) {
	path := c.old.Filename
	if c.Unknown() {
		return c.saveFirstUse()
	}
	lock, err := os.OpenFile(path+".sxt.lock", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return "", fmt.Errorf("lock known_hosts: %w", err)
	}
	lock.Close()
	defer os.Remove(lock.Name())
	data, err := readHostFile(path)
	if err != nil || sha256.Sum256(data) != c.snapshot {
		return "", errHostFileChanged
	}
	pos, name, err := c.record(data)
	if err != nil {
		return "", err
	}
	// Recheck the matched line, including hashed identifiers and revocations.
	verify, err := knownhosts.New(path)
	if err != nil {
		return "", err
	}
	var mismatch *knownhosts.KeyError
	addr := &net.TCPAddr{}
	if !errors.As(verify(c.lookup, addr, c.presented), &mismatch) {
		return "", errHostFileChanged
	}
	current := reviewableChange(c.endpoint, c.lookup, []string{path}, mismatch, c.presented)
	if current == nil || current.snapshot != c.snapshot || current.Line() != c.Line() ||
		current.Saved() != c.Saved() {
		return "", errHostFileChanged
	}
	next := c.updatedFile(data, pos, name)
	temp, err := stageHostFile(path+".sxt-new-*", next)
	if err != nil {
		return "", err
	}
	defer os.Remove(temp)
	verify, err = knownhosts.New(temp)
	if err != nil || verify(c.lookup, addr, c.presented) != nil ||
		(verify(c.lookup, addr, c.old.Key) == nil) != c.AddsAlgorithm() {
		return "", errors.New("cannot verify the updated host keys")
	}
	backup, err := stageHostFile(path+".sxt-backup-*", data)
	if err != nil {
		return "", err
	}
	latest, err := readHostFile(path)
	if err != nil || !bytes.Equal(data, latest) {
		os.Remove(backup)
		return "", errHostFileChanged
	}
	if err := os.Rename(temp, path); err != nil {
		os.Remove(backup)
		return "", err
	}
	return backup, nil
}

func stageHostFile(pattern string, data []byte) (string, error) {
	f, err := os.CreateTemp(filepath.Dir(pattern), filepath.Base(pattern))
	if err != nil {
		return "", err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}
