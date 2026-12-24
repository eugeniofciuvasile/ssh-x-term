package ui

import (
	"net"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
)

func TestTunnelConsentAndCancel(t *testing.T) {
	m := inputFixture(t)
	defer m.Close()
	rule := config.TunnelConfig{
		ID: "one", Name: "Web", Type: config.TunnelTypeRemote,
		BindHost: "0.0.0.0", BindPort: 8080, TargetHost: "example.invalid", TargetPort: 80,
	}
	host := config.SSHConnection{ID: "a", Host: "gateway.invalid", Name: "Edge",
		Tunnels: []config.TunnelConfig{rule}}
	m.connectionList.SetConnections([]config.SSHConnection{host})
	m.openDashboard()
	m.Update(actionKey(" "))
	if m.listenerPrompt == nil || !strings.Contains(m.View(), "0.0.0.0:8080") {
		t.Fatal("overview skipped confirmation")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y"), Paste: true})
	m.Update(actionKey("enter"))
	if m.listenerPrompt == nil {
		t.Fatal("implicit approval")
	}
	m.Update(actionKey("esc"))
	if m.listenerPrompt != nil || m.state != StateTunnelOverview {
		t.Fatal("lost dashboard")
	}
	m.dashboardKey("enter")
	for _, view := range []AppState{StateTunnelManager, StateTunnelGraph} {
		if view == StateTunnelGraph {
			m.Update(components.TunnelOpenGraphMsg{Connection: host})
		}
		_, cmd := m.Update(actionKey(" "))
		m.Update(runCommand(t, cmd))
		if m.listenerPrompt == nil || m.state != view {
			t.Fatal("missing confirmation", view)
		}
		m.Update(tea.WindowSizeMsg{Width: 22, Height: 6})
		m.Update(runeKey("y"))
		if m.listenerPrompt == nil {
			t.Fatal("accepted a clipped prompt")
		}
		m.Update(tea.WindowSizeMsg{Width: 110, Height: 25})
		m.Update(runeKey("n"))
	}
	m.requestToggle(host, rule)
	host.Tunnels[0].BindPort++
	m.connectionList.SetConnections([]config.SSHConnection{host})
	m.Update(runeKey("y"))
	if m.listenerPrompt != nil || len(m.alerts.items) == 0 ||
		!strings.Contains(m.alerts.items[0].text, "route changed") {
		t.Fatal("accepted a stale approval")
	}
	if len(tunnel.GetEngine().ListAllRuntimes()) != 0 {
		t.Fatal("unexpected startup")
	}
}

func TestWorkspaceShutdownReleasesListener(t *testing.T) {
	host := workspaceEndpoint(t)
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	rule := config.TunnelConfig{ID: "fixture", Type: config.TunnelTypeDynamic, BindPort: port}
	m := NewModel()
	defer m.Close()
	result := runCommand(t, m.requestToggle(host, rule)).(components.TunnelChange)
	if result.Err != nil {
		t.Fatal(result.Err)
	}
	c, err := net.DialTimeout("tcp", l.Addr().String(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	late := m.startTunnel(host, rule, tunnel.LoopbackOnly)
	m.Close()
	c.SetDeadline(time.Now().Add(time.Second))
	if _, err := c.Read(make([]byte, 1)); err == nil || isTimeout(err) {
		t.Fatal("client still waiting", err)
	}
	if result := runCommand(t, late).(components.TunnelChange); result.Err == nil {
		t.Fatal("a delayed start survived shutdown")
	}
	if len(tunnel.GetEngine().ListAllRuntimes()) != 0 {
		t.Fatal("listener survived shutdown")
	}
}

func isTimeout(err error) bool {
	e, ok := err.(net.Error)
	return ok && e.Timeout()
}
