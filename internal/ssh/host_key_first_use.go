package ssh

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// firstUse is reached only after strict verification failed with no matching
// record. It does not resume the handshake or write anything.
func firstUse(endpoint, lookup, path string, key ssh.PublicKey, cause error) *HostKeyChange {
	if _, cert := key.(*ssh.Certificate); cert {
		return nil
	}
	data, missing, err := firstUseSnapshot(path)
	if err != nil {
		return nil
	}
	return &HostKeyChange{
		endpoint: endpoint, lookup: lookup, presented: key, cause: cause,
		old: knownhosts.KnownKey{Filename: path}, snapshot: sha256.Sum256(data), missing: missing,
	}
}

func firstUseSnapshot(path string) ([]byte, bool, error) {
	dir, err := os.Lstat(filepath.Dir(path))
	if errors.Is(err, os.ErrNotExist) {
		return nil, true, nil
	}
	if err != nil || !dir.IsDir() || (runtime.GOOS != "windows" && dir.Mode().Perm()&0022 != 0) {
		return nil, false, errHostFileChanged
	}
	if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
		return nil, true, nil
	}
	data, err := readHostFile(path)
	return data, false, err
}

func (c *HostKeyChange) firstUseData() ([]byte, error) {
	data, missing, err := firstUseSnapshot(c.old.Filename)
	if err != nil || missing != c.missing || sha256.Sum256(data) != c.snapshot {
		return nil, errHostFileChanged
	}
	return data, nil
}

func (c *HostKeyChange) saveFirstUse() (string, error) {
	path := c.old.Filename
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return "", err
	}
	if _, err := c.firstUseData(); err != nil {
		return "", err
	}
	lock, err := os.OpenFile(path+".sxt.lock", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return "", fmt.Errorf("lock known_hosts: %w", err)
	}
	lock.Close()
	defer os.Remove(lock.Name())
	data, err := c.firstUseData()
	if err != nil {
		return "", err
	}
	addr := &net.TCPAddr{}
	if !c.missing {
		check, err := knownhosts.New(path)
		if err != nil {
			return "", err
		}
		var unknown *knownhosts.KeyError
		if !errors.As(check(c.lookup, addr, c.presented), &unknown) || len(unknown.Want) != 0 {
			return "", errHostFileChanged
		}
	}
	eol := "\n"
	if bytes.Contains(data, []byte("\r\n")) {
		eol = "\r\n"
	}
	next := bytes.Clone(data)
	if len(data) > 0 && data[len(data)-1] != '\n' {
		next = append(next, eol...)
	}
	// A hashed token cannot introduce wildcards or additional host patterns.
	token := knownhosts.HashHostname(c.Record())
	next = append(next, knownhosts.Line([]string{token}, c.presented)+eol...)
	temp, err := stageHostFile(path+".sxt-new-*", next)
	if err != nil {
		return "", err
	}
	defer os.Remove(temp)
	check, err := knownhosts.New(temp)
	if err != nil || check(c.lookup, addr, c.presented) != nil {
		return "", errors.New("cannot verify the new host key")
	}
	if c.missing {
		// Publish only if the destination still does not exist.
		return "", os.Link(temp, path)
	}
	backup, err := stageHostFile(path+".sxt-backup-*", data)
	if err != nil {
		return "", err
	}
	if _, err = c.firstUseData(); err == nil {
		err = os.Rename(temp, path)
	}
	if err != nil {
		os.Remove(backup)
		return "", err
	}
	return backup, nil
}
