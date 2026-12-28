package ssh

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/zalando/go-keyring"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

const keyringService = "ssh-x-term"

// PassphraseRequiredError requests a passphrase for an encrypted private key.
type PassphraseRequiredError struct{ KeyFile string }

// Error describes the required input without returning credential material.
func (e *PassphraseRequiredError) Error() string { return "passphrase required for " + e.KeyFile }

// PasswordRequiredError requests a login password for an interactive connection.
type PasswordRequiredError struct{ User, Host string }

// Error describes the required input without returning credential material.
func (e *PasswordRequiredError) Error() string {
	return fmt.Sprintf("password required for %s@%s", e.User, e.Host)
}

func expandHome(path string) string {
	if strings.HasPrefix(path, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, path[2:])
		}
	}
	return path
}

func cached(c config.SSHConnection, prefix string) string {
	key := c.CredentialKey(prefix)
	if c.OneTime {
		key = c.LoginKey()
		if prefix != "" || key == "" {
			return ""
		}
	}
	if c.ID == "" {
		return ""
	}
	value, _ := keyring.Get(keyringService, key)
	return value
}

// SSH invokes these callbacks after host verification. Keep the agent socket
// open until the handshake completes, then release it even on failure.
func authMethods(
	ctx context.Context,
	c config.SSHConnection,
	o *config.SSHOptions,
	ask Prompt,
) ([]ssh.AuthMethod, func()) {
	var socket net.Conn
	var needsKey *PassphraseRequiredError
	var encryptedKey []byte
	secret := func(label string) (string, error) {
		answers, err := ask(ctx, Challenge{Questions: []string{label}})
		if err != nil {
			return "", err
		}
		return answers[0], nil
	}
	pub := ssh.PublicKeysCallback(func() ([]ssh.Signer, error) {
		var available []ssh.Signer
		agentPath := o.IdentityAgent
		if agentPath == "" || agentPath == "SSH_AUTH_SOCK" {
			agentPath = os.Getenv("SSH_AUTH_SOCK")
		}
		if agentPath != "" && agentPath != "none" && len(c.PrivateKey) == 0 {
			var err error
			socket, err = net.DialTimeout("unix", expandHome(agentPath), 2*time.Second)
			if err == nil {
				socket.SetDeadline(time.Now().Add(10 * time.Second))
				available, _ = agent.NewClient(socket).Signers()
			}
		}
		var signers []ssh.Signer
		files := o.IdentityFiles
		if len(files) == 0 {
			files = []string{"~/.ssh/id_ed25519", "~/.ssh/id_ecdsa", "~/.ssh/id_rsa"}
		}
		if len(c.PrivateKey) > 0 {
			files = []string{"vault key"}
		}
		for _, name := range files {
			if name == "none" {
				continue
			}
			data := c.PrivateKey
			if len(data) == 0 {
				var err error
				data, err = os.ReadFile(expandHome(name))
				if err != nil {
					continue
				}
			}
			signer, err := ssh.ParsePrivateKey(data)
			var encrypted *ssh.PassphraseMissingError
			if errors.As(err, &encrypted) {
				pass := c.Passphrase
				if pass == "" && !c.UsePassword {
					pass = c.Password
				}
				if pass == "" {
					pass = cached(c, "passphrase:")
				}
				if pass != "" {
					signer, err = ssh.ParsePrivateKeyWithPassphrase(data, []byte(pass))
				}
				if err != nil && !o.BatchMode && needsKey == nil {
					needsKey = &PassphraseRequiredError{KeyFile: name}
					encryptedKey = data
				}
			}
			if err == nil {
				signers = append(signers, signer)
				continue
			}
			// An IdentityFile may be a public key selecting an agent identity.
			key, _, _, _, _ := ssh.ParseAuthorizedKey(data)
			if encrypted != nil && encrypted.PublicKey != nil {
				key = encrypted.PublicKey
			}
			if key != nil {
				for _, candidate := range available {
					if bytes.Equal(candidate.PublicKey().Marshal(), key.Marshal()) {
						signers = append(signers, candidate)
						break
					}
				}
			}
		}
		// Explicit certificates can select their own matching agent key even
		// with IdentitiesOnly. Do not offer unrelated agent keys in that mode.
		if needsKey != nil && ask != nil && len(signers) == 0 &&
			(o.IdentitiesOnly || len(available) == 0) {
			for range 3 {
				pass, err := secret("Key passphrase · " + needsKey.KeyFile)
				if err != nil {
					return nil, err
				}
				signer, err := ssh.ParsePrivateKeyWithPassphrase(encryptedKey, []byte(pass))
				if err == nil {
					signers = append(signers, signer)
					needsKey = nil
					break
				}
			}
			if needsKey != nil {
				return nil, errors.New("could not unlock SSH key")
			}
		}
		var certificates []ssh.Signer
		if len(c.PrivateKey) == 0 {
			var certErr error
			certificates, certErr = certificateSigners(
				o.CertificateFiles,
				files,
				signers,
				available,
			)
			if certErr != nil {
				if needsKey != nil && ask == nil {
					return nil, needsKey
				}
				return nil, certErr
			}
		}
		if !o.IdentitiesOnly {
			signers = append(signers, available...)
		}
		if len(certificates) == 0 && len(signers) == 0 && needsKey != nil {
			return nil, needsKey
		}
		return append(certificates, signers...), nil
	})
	password := ssh.PasswordCallback(func() (string, error) {
		if needsKey != nil && ask == nil {
			return "", needsKey
		}
		pass := c.LoginPassword
		if pass == "" && c.UsePassword {
			pass = c.Password
		}
		if pass == "" {
			pass = cached(c, "")
		}
		if pass == "" {
			if o.BatchMode {
				return "", errors.New("BatchMode requires a non-interactive credential")
			}
			if ask != nil {
				return secret("Login password")
			}
			return "", &PasswordRequiredError{User: c.Username, Host: c.Host}
		}
		return pass, nil
	})
	interactive := ssh.KeyboardInteractive(
		func(name, instruction string, questions []string, _ []bool) ([]string, error) {
			return ask(ctx, Challenge{
				ServerPrompt: true,
				Instruction:  name + " " + instruction,
				Questions:    questions,
			})
		},
	)
	order := o.Preferred
	if len(order) == 0 {
		order = []string{"publickey", "password", "keyboard-interactive"}
	}
	var methods []ssh.AuthMethod
	for _, kind := range order {
		switch kind {
		case "publickey":
			if o.PublicKeyAuth {
				methods = append(methods, pub)
			}
		case "keyboard-interactive":
			if o.InteractiveAuth && !o.BatchMode && ask != nil {
				methods = append(methods, interactive)
			}
		case "password":
			if o.PasswordAuth {
				methods = append(methods, password)
			}
		}
	}
	return methods, func() {
		if socket != nil {
			socket.Close()
		}
	}
}
