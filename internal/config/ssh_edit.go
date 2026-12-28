package config

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// CredentialKey preserves existing keyring IDs until an edit changes the
// login or key path. Bind future lookups to the newly selected destination.
func (c SSHConnection) CredentialKey(prefix string) string {
	scopeKey := prefix == "passphrase:" && c.scopeKey
	if !c.scopeLogin && !scopeKey {
		return prefix + c.ID
	}
	target := c.HostPinTarget()
	fields := []string{c.ID, c.Username, target.Endpoint, target.Alias}
	if scopeKey {
		fields = append(fields, c.KeyFile)
	}
	return fmt.Sprintf("%sscoped:%x", prefix, sha256.Sum256([]byte(strings.Join(fields, "\x00"))))
}

// SSHConfigEdit binds a review to an exact source snapshot and form draft.
// Only Apply writes to disk. The preview never includes credentials.
type SSHConfigEdit struct {
	manager       *SSHConfigManager
	path          string
	before, after []byte
	old, next     SSHConnection
	sources       map[string][sha256.Size]byte
	preview       []string
}

// Preview describes the selected block and the changes requiring consent.
func (e *SSHConfigEdit) Preview() []string {
	return slices.Clone(e.preview)
}

var errStaleSSH = errors.New("SSH config changed on disk, reload before saving")

func personalConfig(path string) ([]byte, error) {
	home, err := os.UserHomeDir()
	if err != nil || path != filepath.Join(home, ".ssh", "config") {
		return nil, errors.New("only the personal ~/.ssh/config can be edited")
	}
	dir, err := os.Lstat(filepath.Dir(path))
	if err != nil || !dir.IsDir() || unsafePermissions(dir) {
		return nil, errors.New("SSH directory must be private and not a symlink")
	}
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || unsafePermissions(info) {
		return nil, errors.New("SSH config must be a writable regular file, not a symlink")
	}
	return os.ReadFile(path)
}

func unsafePermissions(info os.FileInfo) bool {
	return runtime.GOOS != "windows" && info.Mode().Perm()&0222 != 0200
}

// ReviewSSHConfig prepares an imported alias edit. A nil edit and nil error
// means only local metadata or keyring values changed.
func (m *SSHConfigManager) ReviewSSHConfig(c SSHConnection) (*SSHConfigEdit, error) {
	if !m.loaded || c.OneTime {
		return nil, errors.New("reload the host list before editing")
	}
	i := slices.IndexFunc(m.connections, func(v SSHConnection) bool { return v.ID == c.ID })
	if i < 0 || !m.connections[i].Imported || m.connections[i].HostPattern != c.HostPattern {
		return nil, errors.New("imported profile changed, reload before editing")
	}
	old := m.connections[i]
	if !needsSourceEdit(old, c) {
		if old.Options != nil && (c.Password != "" || c.SudoPassword != "") {
			rules, err := m.parseRules()
			if err != nil || !maps.Equal(rules.sources, m.rules.sources) {
				return nil, errStaleSSH
			}
		}
		return nil, nil
	}
	if old.Options == nil {
		return nil, errors.New("legacy JSON destinations must be edited in the original file")
	}
	if m.rules.repeated[strings.ToLower(old.HostPattern)] {
		return nil, errors.New("repeated Host rule, edit it in the source files")
	}
	data, err := personalConfig(m.ConfigPath)
	if err != nil {
		return nil, err
	}
	if sha256.Sum256(data) != m.rules.sources[m.ConfigPath] {
		return nil, errStaleSSH
	}
	block, err := findHostBlock(data, old.HostPattern)
	if err != nil {
		return nil, err
	}
	if err := block.patch(old, c); err != nil {
		return nil, err
	}
	after := block.bytes()
	rules, err := m.parseCandidate(after)
	if err != nil {
		return nil, err
	}
	sources := maps.Clone(m.rules.sources)
	sources[m.ConfigPath] = sha256.Sum256(after)
	if !maps.Equal(sources, rules.sources) {
		return nil, errStaleSSH
	}
	next := rules.resolve(old.HostPattern, "", 0, nil)
	if err := validateEdit(old, c, next); err != nil {
		return nil, err
	}
	next.Password, next.SudoPassword = c.Password, c.SudoPassword
	next.Name = c.Name
	preview := []string{"~/.ssh/config   ·   Host " + old.HostPattern}
	preview = append(preview, block.preview...)
	if changedLogin(old, c) {
		preview = append(preview, "Existing credentials stay with the previous login.")
	} else if old.KeyFile != c.KeyFile {
		preview = append(preview, "The previous key passphrase stays with its key.")
	}
	if c.Name != old.Name {
		preview = append(preview, "SXT label   "+c.Name)
	}
	if c.Password != "" || c.SudoPassword != "" {
		preview = append(preview, "Save entered secrets in the system keyring.")
	}
	return &SSHConfigEdit{
		manager: m, path: m.ConfigPath, before: data, after: after,
		old: old, next: next, sources: m.rules.sources, preview: preview,
	}, nil
}

func validateEdit(old, c, next SSHConnection) error {
	if next.ID != old.ID || needsSourceEdit(c, next) || len(next.Options.Blocked) > 0 ||
		(changedLogin(old, c) && !next.scopeLogin) {
		return errors.New("SSH rules conflict with this edit, inspect the alias with I")
	}
	if old.KeyFile != c.KeyFile && (!next.scopeKey || len(next.Options.IdentityFiles) != 1) {
		return errors.New("multiple or inherited identity files, edit the SSH config directly")
	}
	method, enabled := "publickey", next.Options.PublicKeyAuth
	if c.UsePassword {
		method, enabled = "password", next.Options.PasswordAuth
	}
	order := next.Options.Preferred
	if !enabled || (len(order) > 0 && !slices.Contains(order, method)) {
		return fmt.Errorf("SSH rules disable %s authentication", method)
	}
	return nil
}

// Apply backs up the reviewed file and replaces it atomically. The returned
// path identifies the private backup, including when a later step fails.
func (e *SSHConfigEdit) Apply() (string, error) {
	m := e.manager
	if m.ConfigPath != e.path || !m.loaded || !maps.Equal(e.sources, m.rules.sources) {
		return "", errStaleSSH
	}
	dir := filepath.Join(filepath.Dir(m.statePath), "backups")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", fmt.Errorf("create SSH backup directory: %w", err)
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || unsafePermissions(info) {
		return "", errors.New("SSH backup directory must be private and not a symlink")
	}
	lock := filepath.Join(dir, "ssh-config.lock")
	file, err := os.OpenFile(lock, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return "", fmt.Errorf("acquire SSH config lock: %w", err)
	}
	file.Close()
	defer os.Remove(lock)
	rules, err := m.parseRules()
	if err != nil || !maps.Equal(rules.sources, e.sources) {
		return "", errStaleSSH
	}
	backup, err := stagePrivateFile(dir, "ssh-config-*", e.before)
	if err != nil {
		return "", fmt.Errorf("back up SSH config: %w", err)
	}
	err = withCredentials(e.next, func() error {
		// Unlocking the keyring may have kept the prompt open for some time.
		rules, err := m.parseRules()
		if err != nil || !maps.Equal(rules.sources, e.sources) {
			return errStaleSSH
		}
		if err := e.replace(e.before, e.after); err != nil {
			return err
		}
		if e.old.Name != e.next.Name {
			label := e.old
			label.Name = e.next.Name
			if err := m.EditConnection(label); err != nil {
				return errors.Join(err, e.replace(e.after, e.before))
			}
		}
		return nil
	})
	if err != nil {
		return backup, err
	}
	if err := m.Load(); err != nil {
		return backup, fmt.Errorf("SSH config saved, reload failed: %w", err)
	}
	return backup, nil
}

func (e *SSHConfigEdit) replace(before, after []byte) error {
	tmp, err := stagePrivateFile(filepath.Dir(e.path), ".sxt-config-*", after)
	if err != nil {
		return err
	}
	defer os.Remove(tmp)
	data, err := personalConfig(e.path)
	if err != nil {
		return err
	}
	if !bytes.Equal(data, before) {
		return errStaleSSH
	}
	return os.Rename(tmp, e.path)
}
