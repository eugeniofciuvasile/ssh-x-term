package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/zalando/go-keyring"
)

func readOptional(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return data, err
}

// Publish only after the complete file has been flushed. Serialize writers
// across processes and reject a stale snapshot instead of losing another edit.
func (m *SSHConfigManager) commit(
	next []SSHConnection,
	overrides map[string]override,
	secrets SSHConnection,
) error {
	return m.commitLogins(next, overrides, secrets, m.state.Logins)
}

func (m *SSHConfigManager) commitLogins(
	next []SSHConnection,
	overrides map[string]override,
	secrets SSHConnection,
	logins map[string][]Login,
) error {
	state := localState{Version: 1, Overrides: overrides, Logins: logins}
	for _, c := range next {
		if !c.Imported {
			state.Profiles = append(state.Profiles, c)
		}
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	if err := writeState(m.statePath, m.snapshot, data, secrets); err != nil {
		return err
	}
	m.snapshot, m.state, m.connections = data, state, next
	return nil
}

// Restore previous keyring values if a later credential or the rename fails.
func withCredentials(c SSHConnection, publish func() error) (err error) {
	if !c.OneTime {
		for _, item := range []struct{ key, value string }{
			{secretID(c), c.Password}, {c.CredentialKey("sudo:"), c.SudoPassword},
		} {
			if item.value == "" {
				continue
			}
			old, readErr := keyring.Get(keyringService, item.key)
			if readErr != nil && !errors.Is(readErr, keyring.ErrNotFound) {
				return readErr
			}
			if err := keyring.Set(keyringService, item.key, item.value); err != nil {
				return err
			}
			defer func() {
				if err == nil {
					return
				}
				if readErr == nil {
					err = errors.Join(err, keyring.Set(keyringService, item.key, old))
				} else {
					err = errors.Join(err, keyring.Delete(keyringService, item.key))
				}
			}()
		}
	}
	return publish()
}

func writeState(path string, snapshot, data []byte, secrets SSHConnection) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	lock := path + ".lock"
	l, err := os.OpenFile(lock, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("acquire profile write lock: %w", err)
	}
	l.Close()
	defer os.Remove(lock)
	current, err := readOptional(path)
	if err != nil {
		return err
	}
	if !bytes.Equal(current, snapshot) || (current == nil) != (snapshot == nil) {
		return errors.New("SXT profiles changed on disk, reload before saving")
	}
	tmp, err := stagePrivateFile(dir, ".profiles-*", data)
	if err != nil {
		return err
	}
	defer os.Remove(tmp)
	return withCredentials(secrets, func() error { return os.Rename(tmp, path) })
}

func stagePrivateFile(dir, pattern string, data []byte) (string, error) {
	tmp, err := os.CreateTemp(dir, pattern)
	if err != nil {
		return "", err
	}
	_, err = tmp.Write(data)
	if err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(tmp.Name())
		return "", err
	}
	return tmp.Name(), nil
}
