package ui

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/zalando/go-keyring"
	"golang.org/x/crypto/ssh"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	transport "github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ssh"
)

func TestEditedLoginAuthenticates(t *testing.T) {
	keyring.MockInit()
	server, _ := testServerKeys(t)
	pub, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	clientKey, err := ssh.NewPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &ssh.ServerConfig{
		PasswordCallback: func(meta ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
			if meta.User() != "tester" || string(password) != "test-login" {
				return nil, errors.New("wrong login")
			}
			return nil, nil
		},
		PublicKeyCallback: func(
			meta ssh.ConnMetadata, key ssh.PublicKey,
		) (*ssh.Permissions, error) {
			if meta.User() != "tester" || !bytes.Equal(key.Marshal(), clientKey.Marshal()) {
				return nil, errors.New("wrong identity")
			}
			return nil, nil
		},
	}
	c := authenticationServer(t, cfg, nil, server)
	store, err := config.NewSSHConfigManager()
	if err != nil {
		t.Fatal(err)
	}
	source := fmt.Sprintf("Host app\n  HostName %s\n  Port %d\n  User old\n", c.Host, c.Port)
	if err := os.WriteFile(store.ConfigPath, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	if err := store.Load(); err != nil {
		t.Fatal(err)
	}
	block, err := ssh.MarshalPrivateKeyWithPassphrase(private, "fixture", []byte("test-key"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(filepath.Dir(store.ConfigPath), "fixture")
	if err := os.WriteFile(path, pem.EncodeToMemory(block), 0600); err != nil {
		t.Fatal(err)
	}

	for _, mode := range []string{"password", "key", "password again"} {
		t.Run(mode, func(t *testing.T) {
			draft := store.ListConnections()[0]
			switch mode {
			case "password":
				draft.Username, draft.Password = "tester", "test-login"
			case "key":
				draft.UsePassword = false
				draft.KeyFile, draft.Password = "~/.ssh/fixture", "test-key"
			default:
				draft.UsePassword = true
			}
			change, err := store.ReviewSSHConfig(draft)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := change.Apply(); err != nil {
				t.Fatal(err)
			}
			// A fresh direct resolver must find the same keyring item as the workspace.
			direct, err := config.NewSSHConfigManager()
			if err != nil {
				t.Fatal(err)
			}
			login, err := direct.Resolve("app", "")
			if err != nil {
				t.Fatal(err)
			}
			if login.Password != "" || login.UsePassword != draft.UsePassword {
				t.Fatal("unexpected credential or method")
			}
			client, err := transport.NewClient(login)
			if err != nil {
				t.Fatal(err)
			}
			client.Close()
		})
	}
}
