package ui

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/zalando/go-keyring"
	"golang.org/x/crypto/ssh"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	transport "github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ssh"
)

func TestAlternateLoginPicker(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	keyring.MockInit()
	store, err := config.NewSSHConfigManager()
	if err != nil {
		t.Fatal(err)
	}
	c := config.SSHConnection{
		ID:          "test",
		Name:        "app",
		Host:        "app.test",
		Username:    "standard",
		Port:        22,
		UsePassword: true,
	}
	if err := store.AddConnection(c); err != nil {
		t.Fatal(err)
	}
	m := NewModel()
	defer m.Close()
	m.sshConfigManager, m.storageBackend = store, store
	m.Update(tea.WindowSizeMsg{Width: 90, Height: 23})
	m.Update(LoadConnectionsFinishedMsg{Connections: store.ListConnections()})
	key := func(k tea.KeyType) { m.Update(tea.KeyMsg{Type: k}) }
	m.Update(runeKey("u"))
	m.Update(runeKey("reader"))
	key(tea.KeyTab)
	m.Update(runeKey("test-password"))
	if strings.Contains(m.View(), "test-password") {
		t.Fatal("unmasked password")
	}
	key(tea.KeyCtrlS)
	m.Update(tea.WindowSizeMsg{Width: 68, Height: 19})
	if m.popupRect().w != 0 || !strings.Contains(m.View(), "Saved reader") {
		t.Fatal("save feedback obscured login card")
	}
	if len(store.Logins(c.ID)) != 1 || m.loginPicker == nil {
		t.Fatal("save should leave picker open")
	}
	key(tea.KeyEsc)
	m.Update(runeKey("u"))
	key(tea.KeyDown)
	if m.loginPicker.user.Value() != "reader" || m.loginPicker.password.Value() != "" {
		t.Fatal("unexpected saved selection")
	}
	key(tea.KeyCtrlD)
	key(tea.KeyEsc)
	if len(store.Logins(c.ID)) != 1 {
		t.Fatal("canceled deletion")
	}
	key(tea.KeyCtrlD)
	m.Update(runeKey("y"))
	if len(store.Logins(c.ID)) != 0 {
		t.Fatal("confirmed removal failed")
	}
	m.Update(runeKey("other"))
	key(tea.KeyCtrlF)
	if m.state != StateSCPFileManager || m.scpManager == nil ||
		store.ListConnections()[0].Username != "standard" {
		t.Fatal("expected one-time SFTP")
	}
}

func TestSavedLoginAuthenticatesSFTP(t *testing.T) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &ssh.ServerConfig{
		PasswordCallback: func(
			meta ssh.ConnMetadata, password []byte,
		) (*ssh.Permissions, error) {
			if meta.User() != "reader" || string(password) != "reader-test" {
				return nil, errors.New("wrong login")
			}
			return nil, nil
		},
	}
	c := authenticationServer(t, cfg, nil, signer)
	keyring.MockInit()
	c.Password = "default-test"
	m, err := config.NewSSHConfigManager()
	if err != nil {
		t.Fatal(err)
	}
	if err := m.AddConnection(c); err != nil {
		t.Fatal(err)
	}
	if err := m.SaveLogin(c.ID, "reader", "reader-test"); err != nil {
		t.Fatal(err)
	}
	selected, err := m.ConnectAs(c.ID, "reader", true)
	if err != nil {
		t.Fatal(err)
	}
	client, err := transport.NewSFTPClient(selected)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if _, err := client.GetWorkingDir(); err != nil {
		t.Fatal(err)
	}
}
