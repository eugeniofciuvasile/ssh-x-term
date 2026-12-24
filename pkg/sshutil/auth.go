package sshutil

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/crypto/ssh"
)

// GetKeyAuthMethod loads an unencrypted private key for public-key authentication.
// Paths starting with ~/ are relative to the user home directory. An empty path
// selects ~/.ssh/id_rsa. The caller still verifies the host key.
func GetKeyAuthMethod(keyPath string) (ssh.AuthMethod, error) {
	if keyPath == "" {
		keyPath = "~/.ssh/id_rsa"
	}
	if suffix, ok := strings.CutPrefix(keyPath, "~/"); ok {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("failed to get user home directory: %w", err)
		}
		keyPath = filepath.Join(homeDir, filepath.FromSlash(suffix))
	}

	keyBytes, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read private key: %w", err)
	}

	signer, err := ssh.ParsePrivateKey(keyBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key: %w", err)
	}

	return ssh.PublicKeys(signer), nil
}

// GetPasswordAuthMethod returns a password method for a single SSH client.
func GetPasswordAuthMethod(password string) ssh.AuthMethod {
	return ssh.Password(password)
}

// GetAuthMethod selects password or private-key authentication. Password mode
// requires a nonempty password. Key mode follows [GetKeyAuthMethod].
func GetAuthMethod(usePassword bool, password, keyFile string) (ssh.AuthMethod, error) {
	if usePassword {
		if password == "" {
			return nil, errors.New("password is required when usePassword is true")
		}
		return GetPasswordAuthMethod(password), nil
	}

	return GetKeyAuthMethod(keyFile)
}
