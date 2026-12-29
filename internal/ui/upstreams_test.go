package ui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/zalando/go-keyring"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

func TestUpstreamPicker(t *testing.T) {
	m := inputFixture(t)
	defer m.Close()
	keyring.MockInit()
	c := config.SSHConnection{ID: "first", Host: "app.invalid", HostPattern: "app", Name: "App",
		Username: "user", Port: 22, Options: &config.SSHOptions{}}
	m.connectionList.SetConnections([]config.SSHConnection{c})
	press := func(key string) tea.Cmd { _, cmd := m.Update(actionKey(key)); return cmd }
	write := func(key string) {
		t.Helper()
		cmd := press(key)
		if cmd == nil {
			t.Fatal("expected write", m.View())
		}
		result := runCommand(t, cmd).(upstreamResult)
		if result.err != nil {
			t.Fatal(result.err)
		}
		m.Update(result)
	}
	press("ctrl+p")
	if m.upstreamMenu == nil || !strings.Contains(m.View(), "Direct") {
		t.Fatal(m.View())
	}
	press("a")
	for _, k := range []string{"Office", "tab", "127.0.0.1", "tab", "ctrl+u", "8080",
		"ctrl+t", "ctrl+d", "tab", "fixture-account", "tab", "synthetic-secret"} {
		press(k)
	}
	if strings.Contains(m.View(), "synthetic-secret") {
		t.Fatal("password visible")
	}
	write("ctrl+s")
	if r, err := config.UpstreamFor(c); err != nil || r != nil {
		t.Fatal("saving changed the route")
	}
	press("enter")
	p, err := config.UpstreamFor(c)
	if err != nil || p == nil || p.Kind != config.HTTPConnect || !p.LocalDNS || p.Port != 8080 {
		t.Fatal("proxy not applied", err)
	}
	if !strings.Contains(m.View(), "Office") {
		t.Fatal("missing route indicator", m.View())
	}
	press("I")
	if m.inspector == nil || !strings.Contains(m.View(), "HTTP CONNECT") ||
		strings.Contains(fmt.Sprint(m.inspector), "fixture-account") {
		t.Fatal("invalid inspection")
	}
	press("esc")
	press("ctrl+p")
	press("d")
	if m.upstreamMenu.confirm {
		t.Fatal("allowed assigned deletion")
	}
	press("e")
	press("ctrl+u")
	press("Renamed")
	press("ctrl+s")
	if !m.upstreamMenu.confirm {
		t.Fatal("missing shared change review")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("Y"), Paste: true})
	m.Update(tea.WindowSizeMsg{Width: 32, Height: 10})
	press("Y")
	if m.upstreamMenu.saving {
		t.Fatal("accepted hidden or pasted approval")
	}
	m.Update(tea.WindowSizeMsg{Width: 110, Height: 24})
	write("Y")
	if pw, err := m.upstreams.Profiles[0].Password(); err != nil || pw != "synthetic-secret" {
		t.Fatal("rename lost credential")
	}
	press("home")
	press("enter")
	if p, err := config.UpstreamFor(c); err != nil || p != nil {
		t.Fatal("direct did not detach")
	}
	press("ctrl+p")
	m.settings.Mouse = true
	for y, row := range strings.Split(ansi.Strip(m.View()), "\n") {
		if pos := strings.Index(row, "Renamed"); pos >= 0 {
			m.Update(click(lipgloss.Width(row[:pos])+1, y))
			break
		}
	}
	if m.upstreamMenu.index != 1 {
		t.Fatal("proxy selection by mouse failed")
	}
	press("d")
	write("Y")
	if len(m.upstreams.Profiles) != 0 {
		t.Fatal("proxy not removed")
	}
	press("esc")
	if m.upstreamMenu != nil || m.connectionList.HighlightedConnection().ID != c.ID {
		t.Fatal("lost host selection")
	}
}
