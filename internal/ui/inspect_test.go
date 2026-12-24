package ui

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

func TestInspectSSHSettings(t *testing.T) {
	m := NewModel()
	defer m.Close()
	m.SystemConfigPath = "/shared/policy"
	m.settings.Mouse = true
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 26})
	hop := config.SSHConnection{HostPattern: "edge", Host: "gateway.invalid", Port: 2222,
		Username: "edgeuser", Options: &config.SSHOptions{BatchMode: true}}
	c := config.SSHConnection{
		ID:            "test",
		Name:          "app",
		HostPattern:   "app",
		Host:          "app.invalid",
		Username:      "deploy",
		Port:          22,
		Imported:      true,
		Password:      "SECRET",
		LoginPassword: "SECRET",
		Passphrase:    "SECRET",
		PrivateKey:    []byte("SECRET"),
		Options: &config.SSHOptions{
			Tag:     "blue",
			Blocked: []string{"unsupported ProxyCommand"},
			Ignored: []string{"compression"},
			IdentityFiles: []string{
				"~/.ssh/" + strings.Repeat("日本語", 24),
			},
			Jumps: []config.SSHConnection{hop},
		},
	}
	m.Update(LoadConnectionsFinishedMsg{Connections: []config.SSHConnection{c}})
	m.Update(runeKey("I"))
	if m.inspector == nil || !strings.Contains(m.View(), "unsupported ProxyCommand") ||
		!strings.Contains(m.View(), "compression") {
		t.Fatal(m.View())
	}
	if strings.Contains(fmt.Sprint(m.inspector), "SECRET") {
		t.Fatal("inspector retained credentials")
	}
	m.Update(actionKey("enter"))
	if len(m.desk.tabs) != 0 {
		t.Fatal("inspect opened a session")
	}
	m.Update(
		tea.MouseMsg{Button: tea.MouseButtonWheelDown, Action: tea.MouseActionPress, X: 5, Y: 5},
	)
	if m.inspector.offset == 0 {
		t.Fatal("wheel did not scroll")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnd})
	if !strings.Contains(m.View(), m.SystemConfigPath) {
		t.Fatal("cannot read last row")
	}
	m.Update(actionKey("tab"))
	if !strings.Contains(m.View(), "Jump 1") || !strings.Contains(m.View(), "gateway.invalid") {
		t.Fatal(m.View())
	}
	m.Update(actionKey("shift+tab"))
	for _, width := range []int{120, 68, 46, 34, 18} {
		m.Update(tea.WindowSizeMsg{Width: width, Height: 15})
		if view := m.View(); lipgloss.Width(view) != width || lipgloss.Height(view) != 15 {
			t.Fatal(view)
		}
	}
	m.Update(actionKey("esc"))
	if m.inspector != nil || m.connectionList.HighlightedConnection().ID != c.ID {
		t.Fatal("lost selection")
	}
	m.Update(actionKey("?"))
	m.Update(runeKey("Inspect SSH"))
	m.Update(actionKey("enter"))
	if m.inspector == nil {
		t.Fatal("action menu did not open report")
	}
}

func TestWindowRetainsSystemConfig(t *testing.T) {
	path := "/shared/config with spaces"
	if !slices.Equal(windowArgs("app", path), []string{"-c", "app", "-system-config", path}) ||
		!slices.Equal(windowArgs("app", ""), []string{"-c", "app"}) {
		t.Fatal("child window changed resolution")
	}
}
