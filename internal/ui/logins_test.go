package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/zalando/go-keyring"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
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
