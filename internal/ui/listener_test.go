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

func TestLostTransportClosesLocalListener(t *testing.T) {
	accepted := make(chan net.Conn, 1)
	signer, _ := testServerKeys(t)
	host := workspaceServer(t, accepted, signer)
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	rule := config.TunnelConfig{
		ID: "disconnect", Type: config.TunnelTypeLocal, BindPort: port,
		TargetHost: "127.0.0.1", TargetPort: 12345,
	}
	m := NewModel()
	defer m.Close()
	result := runCommand(t, m.requestToggle(host, rule)).(components.TunnelChange)
	if result.Err != nil {
		t.Fatal(result.Err)
	}
	(<-accepted).Close()
	engine := tunnel.GetEngine()
	until := time.Now().Add(3 * time.Second)
	for engine.GetRuntimeInfo(result.ID).Status != tunnel.StatusError {
		if time.Now().After(until) {
			t.Fatal("dashboard kept a dead transport active")
		}
		time.Sleep(time.Millisecond)
	}
	rebound, err := net.Listen("tcp4", addr)
	if err != nil {
		t.Fatal("listener was not released", err)
	}
	rebound.Close()
}

func TestExposedAutoStartSkipped(t *testing.T) {
	m := inputFixture(t)
	defer m.Close()
	host := *m.connectionList.HighlightedConnection()
	host.Tunnels = []config.TunnelConfig{{
		ID: "auto", Type: config.TunnelTypeRemote, Name: "demo", BindHost: "::",
		BindPort: 12345, Enabled: true, AutoStart: true,
	}}
	m.handleSelectedConnection(&host)
	if len(m.alerts.items) != 1 || !strings.Contains(m.alerts.items[0].text, "approval") {
		t.Fatal("auto-start skip was not reported")
	}
	if m.state != StateSSHTerminal || m.listenerPrompt != nil {
		t.Fatal("skipping a listener should not block the shell")
	}
}

func TestSOCKS5ExposureReview(t *testing.T) {
	m := inputFixture(t)
	defer m.Close()
	rule := config.TunnelConfig{
		ID: "proxy", Name: "Test proxy", Type: config.TunnelTypeDynamic,
		BindHost: "0.0.0.0", BindPort: 1080,
	}
	host := config.SSHConnection{
		ID: "example", Name: "Gateway", Host: "edge.invalid", Tunnels: []config.TunnelConfig{rule},
	}
	m.connectionList.SetConnections([]config.SSHConnection{host})
	m.requestToggle(host, rule)
	view := m.View()
	for _, text := range []string{"No client authentication", "0.0.0.0:1080", "SOCKS5"} {
		if !strings.Contains(view, text) {
			t.Fatalf("missing %q in %s", text, view)
		}
	}
	m.Update(tea.WindowSizeMsg{Width: 42, Height: 10})
	m.Update(runeKey("y"))
	if m.listenerPrompt == nil {
		t.Fatal("approved listener with clipped warning")
	}
	m.Update(actionKey("esc"))
	if m.listenerPrompt != nil {
		t.Fatal("cancel left the prompt open")
	}
}

func TestProtectedProxyExposureReview(t *testing.T) {
	p := listenerPrompt{
		rule: config.TunnelConfig{
			Type: config.TunnelTypeDynamic, BindHost: "0.0.0.0", BindPort: 1080,
			ProxyUser: "private-user", ProxyRef: "private-ref", MaxClients: 5,
		},
	}
	view := p.view(96, 24)
	if !strings.Contains(view, "cleartext") || !strings.Contains(view, "Limit 5") ||
		strings.Contains(view, "private-") || strings.Contains(view, "No client authentication") {
		t.Fatal("misleading exposure review")
	}
}

func TestListenerRecoveryControls(t *testing.T) {
	accepted := make(chan net.Conn, 1)
	signer, _ := testServerKeys(t)
	host := workspaceServer(t, accepted, signer)
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	rule := config.TunnelConfig{
		ID: "proxy", Name: "Lab", Type: config.TunnelTypeDynamic,
		BindPort: l.Addr().(*net.TCPAddr).Port, Reconnect: true,
	}
	l.Close()
	host.Tunnels = []config.TunnelConfig{rule}
	m := NewModel()
	defer m.Close()
	m.Init()
	if err := m.sshConfigManager.AddConnection(host); err != nil {
		t.Fatal(err)
	}
	m.Update(tea.WindowSizeMsg{Width: 112, Height: 25})
	m.Update(LoadConnectionsFinishedMsg{Connections: m.sshConfigManager.ListConnections()})
	m.Update(actionKey("t"))
	result := runCommand(t, m.requestToggle(host, rule)).(components.TunnelChange)
	if result.Err != nil {
		t.Fatal(result.Err)
	}
	receive := func(status tunnel.Status) {
		t.Helper()
		event := runCommand(t, m.waitForRecovery).(tunnel.RecoveryEvent)
		m.Update(event)
		if event.Status != status || event.Key != result.ID {
			t.Fatal("wrong recovery event", event, m.View())
		}
	}
	(<-accepted).Close()
	receive(tunnel.StatusRetrying)
	for _, key := range []string{"", "g", "esc", "T"} {
		if key != "" {
			_, cmd := m.Update(actionKey(key))
			if key == "g" {
				m.Update(firstCommand(t, cmd))
			}
		}
		if m.selectedRecoveryKey() != result.ID || !strings.Contains(m.View(), "Retry now") {
			t.Fatal("missing countdown controls", key, m.View())
		}
	}
	m.Update(actionKey("ctrl+r"))
	receive(tunnel.StatusActive)
	if !strings.Contains(m.alerts.items[0].text, "restored") {
		t.Fatal("missing restoration notice")
	}
	(<-accepted).Close()
	receive(tunnel.StatusRetrying)
	_, cmd := m.Update(actionKey(" "))
	m.Update(firstCommand(t, cmd))
	if rt := tunnel.GetEngine().GetRuntimeInfo(result.ID); rt.Status != tunnel.StatusStopped {
		t.Fatal("cancel left a retry running", rt.Status)
	}
}
