package ui

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

func TestLayoutAndFilteredPin(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	storage, err := config.NewSSHConfigManager()
	if err != nil {
		t.Fatal(err)
	}
	for i, name := range []string{"a", "b", "c", "d", "東京東京東京東京東京東京"} {
		if err := storage.AddConnection(
			config.SSHConnection{ID: name, Name: name, Host: fmt.Sprintf("srv-%d", i)},
		); err != nil {
			t.Fatal(err)
		}
	}
	m := NewModel()
	m.storageBackend = storage
	m.Update(LoadConnectionsFinishedMsg{Connections: storage.ListConnections()})
	for _, w := range []int{48, 80, 100, 120, 160} {
		m.Update(tea.WindowSizeMsg{Width: w, Height: 24})
		v := m.View()
		if !utf8.ValidString(v) || lipgloss.Height(v) != 24 || lipgloss.Width(v) != w {
			t.Fatalf("invalid frame at %d: %dx%d", w, lipgloss.Width(v), lipgloss.Height(v))
		}
	}
	for range 2 {
		m.Update(tea.KeyMsg{Type: tea.KeyDown})
	}
	cl := m.connectionList
	m.Update(cl.MoveUp()())
	if err := storage.Load(); err != nil {
		t.Fatal(err)
	}
	if got := config.SortedConnections(
		storage.ListConnections(),
	); got[1].ID != "c" ||
		got[2].ID != "b" {
		t.Fatal("order did not survive reload")
	}
	cl.List().SetFilterText("srv-2")
	cl.Reset()
	m.Update(cl.TogglePinned()())
	if c := cl.HighlightedConnection(); c == nil || !c.Pinned || c.ID != "c" ||
		len(cl.List().VisibleItems()) != 1 {
		t.Fatal("lost filtered selection")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.state != StateConnectionList || len(cl.List().VisibleItems()) != 5 {
		t.Fatal("Escape should only clear filter")
	}
}

func TestNativeUserOverride(t *testing.T) {
	m := NewModel()
	defer m.Close()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	manager, err := config.NewSSHConfigManager()
	if err != nil {
		t.Fatal(err)
	}
	m.sshConfigManager = manager
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m.Update(LoadConnectionsFinishedMsg{Connections: []config.SSHConnection{
		{
			ID:          "test",
			Name:        "My server",
			HostPattern: "app",
			Username:    "ops",
			Imported:    true,
			Options:     &config.SSHOptions{},
		},
	}})
	typeText := func(text string) {
		for _, r := range text {
			m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		}
	}
	typeText("ureader")
	if m.loginPicker == nil || m.loginPicker.user.Value() != "reader" ||
		!strings.Contains(m.View(), "Connect once to app") {
		t.Fatal("user input was consumed by shortcuts")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.loginPicker != nil || m.connectionList.HighlightedConnection().Username != "ops" {
		t.Fatal("user override changed profile")
	}
	typeText("u-invalid")
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	before := m.View()
	if len(m.alerts.items) != 1 || m.alerts.items[0].text != "invalid SSH user" ||
		!strings.Contains(before, "invalid SSH user") || before != m.View() {
		t.Fatal("expected stable error for invalid username")
	}
}

func TestLaunchAndVaultCancel(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	m := NewModel()
	cmd := m.Init()
	m.Update(tea.WindowSizeMsg{Width: 92, Height: 24})
	if cmd == nil || m.state != StateConnectionList || m.sshConfigManager == nil ||
		m.bitwardenManager != nil {
		t.Fatal("expected local-only startup")
	}
	m.Update(
		LoadConnectionsFinishedMsg{
			Connections: []config.SSHConnection{{Name: "Example", ID: "local"}},
		},
	)
	original := m.connectionList
	_, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("b")})
	if cmd == nil || m.bitwardenManager == nil {
		t.Fatal("no Bitwarden action")
	}
	m.Update(BitwardenStatusMsg{LoggedIn: true})
	if m.state != StateBitwardenUnlock {
		t.Fatal("expected unlock form")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.state != StateConnectionList || m.connectionList != original ||
		m.storageBackend != m.sshConfigManager ||
		m.bitwardenManager != nil {
		t.Fatal("cancel lost local list")
	}
}

func TestActionMenuSearch(t *testing.T) {
	m := NewModel()
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m.Update(
		LoadConnectionsFinishedMsg{
			Connections: []config.SSHConnection{{Name: "Example", ID: "local"}},
		},
	)
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlK})
	for _, r := range "tunnel" {
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	if !strings.Contains(m.View(), "Manage tunnels") {
		t.Fatal(m.View())
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.palette != nil || m.state != StateTunnelManager {
		t.Fatal("action did not run")
	}
}
