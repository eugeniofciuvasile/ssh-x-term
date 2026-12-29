package ui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ssh"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
)

func TestInteractiveConnectionTest(t *testing.T) {
	c := challengeServer(t)
	c.Tunnels = []config.TunnelConfig{{
		ID: "never-start", Type: config.TunnelTypeDynamic,
		Enabled: true, AutoStart: true, BindPort: 1080,
	}}
	m := NewModel()
	defer m.Close()
	m.Init()
	size := func(w, h int) { m.Update(tea.WindowSizeMsg{Width: w, Height: h}) }
	size(94, 24)
	m.Update(LoadConnectionsFinishedMsg{Connections: []config.SSHConnection{c}})
	press := func(key string) tea.Cmd { _, cmd := m.Update(actionKey(key)); return cmd }
	press("?")
	press("Test SSH connection")
	press("enter")
	if m.connectionTest == nil || !strings.Contains(m.View(), "real login attempt") {
		t.Fatal(m.View())
	}
	size(30, 8)
	press("enter")
	if m.connectionTest.run != nil {
		t.Fatal("confirmed clipped test")
	}
	size(94, 24)
	start := func() <-chan tea.Msg {
		t.Helper()
		cmd := press("enter")
		if m.connectionTest.run == nil || cmd == nil {
			t.Fatal("no diagnostic started")
		}
		batch := cmd().(tea.BatchMsg)
		result := make(chan tea.Msg, 1)
		go func() { result <- batch[0]() }()
		m.Update(runCommand(t, m.waitForChallenge))
		if m.challenge == nil || m.challenge.owner != m.connectionTest.run {
			t.Fatal("prompt owner")
		}
		return result
	}
	wait := func(ch <-chan tea.Msg) {
		t.Helper()
		select {
		case result := <-ch:
			m.Update(result)
		case <-time.After(3 * time.Second):
			t.Fatal("test stuck")
		}
	}
	finished := start()
	old := m.connectionTest.run
	press("esc")
	if m.challenge != nil || m.connectionTest.report.Status != ssh.TestCanceled {
		t.Fatal("challenge cancellation failed")
	}
	press("r")
	retry := start()
	wait(finished)
	m.Update(testUpdate{owner: old})
	if m.challenge == nil || m.connectionTest.run == old {
		t.Fatal("stale diagnostic took focus")
	}
	for _, answer := range []string{"first-test", "second-test"} {
		press(answer)
		if strings.Contains(m.View(), answer) {
			t.Fatal("unmasked response")
		}
		press("enter")
	}
	wait(retry)
	r := m.connectionTest.report
	if r.Status != ssh.TestPassed || strings.Contains(r.String(), "first-test") {
		t.Fatal("unexpected report", r.Status)
	}
	for _, s := range [][2]int{{28, 10}, {80, 24}, {128, 42}} {
		size(s[0], s[1])
		press("end")
		view := m.View()
		if lipgloss.Width(view) != s[0] || lipgloss.Height(view) != s[1] {
			t.Fatal("overflow", s)
		}
	}
	if len(m.desk.tabs) != 0 || len(tunnel.GetEngine().ListAllRuntimes()) != 0 {
		t.Fatal("test opened a shell or started a tunnel")
	}
	press("esc")
	if m.connectionTest != nil || m.connectionList.HighlightedConnection().ID != c.ID {
		t.Fatal("lost selection after review")
	}
}

func TestDiagnosticReviewRequiresExplicitStart(t *testing.T) {
	m := inputFixture(t)
	defer m.Close()
	c := config.SSHConnection{
		ID: "sample", Name: "Private label", Host: "test.invalid", Port: 22,
		Options: &config.SSHOptions{Blocked: []string{"private rule"}},
	}
	m.connectionList.SetConnections([]config.SSHConnection{c})
	m.settings.Shortcuts = map[string]string{"hosts.test": "z"}
	m.Update(actionKey("z"))
	if m.connectionTest == nil || m.connectionTest.run != nil {
		t.Fatal("missing offline preview")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter, Paste: true})
	if m.connectionTest.run != nil {
		t.Fatal("paste started an authentication attempt")
	}
	c.Port = 2200
	m.connectionList.SetConnections([]config.SSHConnection{c})
	m.Update(actionKey("enter"))
	if m.connectionTest.run != nil || !strings.Contains(m.View(), "Route changed") {
		t.Fatal("stale approval reached a different host")
	}
	m.settings.Mouse = true
	var cmd tea.Cmd
	for y, row := range strings.Split(m.View(), "\n") {
		if pos := strings.Index(row, "Enter  Test"); pos >= 0 {
			_, cmd = m.Update(click(lipgloss.Width(row[:pos])+1, y))
			break
		}
	}
	m.Update(firstCommand(t, cmd))
	if !strings.Contains(m.View(), "Failed") || strings.Contains(m.View(), "private rule") {
		t.Fatal("unsafe or missing report")
	}
	m.Update(actionKey("esc"))
	if m.connectionTest != nil {
		t.Fatal("test remained open")
	}
}
