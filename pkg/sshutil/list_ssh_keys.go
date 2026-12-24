package sshutil

import (
	"os"
	"path/filepath"
	"strings"
)

// ScanSSHKeys lists regular files directly under ~/.ssh in lexical order.
// It skips public keys, known hosts and SSH configuration files. The returned
// paths are candidates only. Use [GetKeyAuthMethod] to load one explicitly.
// An absent or unreadable directory produces an empty result.
func ScanSSHKeys() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	entries, err := os.ReadDir(filepath.Join(home, ".ssh"))
	if err != nil {
		return nil
	}
	var keys []string
	for _, entry := range entries {
		name := entry.Name()
		switch name {
		case "authorized_keys", "config", "README":
			continue
		}
		if strings.HasSuffix(name, ".pub") ||
			strings.HasPrefix(name, "known_hosts") ||
			strings.HasPrefix(name, "config.backup.") {
			continue
		}
		if entry.Type().IsRegular() {
			keys = append(keys, "~/.ssh/"+name)
		}
	}
	return keys
}
