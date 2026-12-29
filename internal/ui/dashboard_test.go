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

func TestPlannerSavesOnChosenGateway(t *testing.T) {
	m := inputFixture(t)
	defer m.Close()
	for _, name := range []string{"Alpha", "Bravo", "Charlie"} {
		c := config.SSHConnection{ID: name, Name: name, Host: name + ".example.invalid", Port: 2222}
		if err := m.sshConfigManager.AddConnection(c); err != nil {
			t.Fatal(err)
		}
	}
	m.connectionList.SetConnections(m.storageBackend.ListConnections())
	press := func(key string) { m.Update(actionKey(key)) }
	press("T")
	if m.dashboard == nil || m.state != StateTunnelOverview {
		t.Fatal("missing overview")
	}
	old := m.dashboard
	press("r")
	press("enter")
	press("down")
	press("enter")
	press("down")
	press("down")
	press("down")
	press("down")
	press("enter")
	if m.tunnelForm.GatewayID() != "Bravo" ||
		m.tunnelForm.Tunnel().TargetHost != "Charlie.example.invalid" {
		t.Fatal("wrong gateway or address")
	}
	press("Metrics")
	_, save := m.Update(actionKey("ctrl+s"))
	if !m.loading || save == nil {
		t.Fatal("save not scheduled")
	}
	batch := save().(tea.BatchMsg)
	m.Update(batch[len(batch)-1]())
	if m.state != StateTunnelManager || m.currentTunnelConn.ID != "Bravo" {
		t.Fatal("did not return to selected gateway")
	}
	if err := m.sshConfigManager.Load(); err != nil {
		t.Fatal(err)
	}
	for _, c := range m.storageBackend.ListConnections() {
		if c.ID != "Bravo" {
			if len(c.Tunnels) != 0 {
				t.Fatal("modified unrelated profile")
			}
			continue
		}
		if len(c.Tunnels) != 1 {
			t.Fatal("route not saved")
		}
		tun := c.Tunnels[0]
		if tun.Name != "Metrics" || tun.TargetPort != 8080 || tun.BindHost != "127.0.0.1" {
			t.Fatal("wrong service or bind")
		}
		if tunnel.GetEngine().GetRuntimeInfo(c.TunnelKey(tun.ID)).Status != tunnel.StatusStopped {
			t.Fatal("preview opened a listener")
		}
	}
	press("T")
	if id, _ := m.dashboard.Selected(); id != "Bravo" {
		t.Fatal("dashboard stale after save")
	}
	if _, cmd := m.Update(dashboardTick{old, time.Now()}); cmd != nil {
		t.Fatal("revived stale timer")
	}
	press("enter")
	if m.state != StateTunnelManager || m.tunnelManager.Connection.ID != "Bravo" {
		t.Fatal("lost route")
	}
	press("esc")
	if m.state != StateConnectionList {
		t.Fatal("missing Hosts")
	}
}

func TestTunnelManagerBackKeys(t *testing.T) {
	m := inputFixture(t)
	defer m.Close()
	c := config.SSHConnection{ID: "test", Name: "Example", Host: "app.example.invalid", Port: 22}
	if err := m.sshConfigManager.AddConnection(c); err != nil {
		t.Fatal(err)
	}
	m.connectionList.SetConnections(m.storageBackend.ListConnections())
	for _, key := range []string{"q", "esc"} {
		m.Update(actionKey("t"))
		if m.state != StateTunnelManager {
			t.Fatal("t did not open Tunnels")
		}
		m.Update(actionKey(key))
		if m.state != StateConnectionList || m.tunnelManager != nil || m.currentTunnelConn != nil {
			t.Fatalf("%s did not close the tunnel manager", key)
		}
	}
}

func TestQuickProxyDraft(t *testing.T) {
	m := inputFixture(t)
	defer m.Close()
	c := config.SSHConnection{ID: "edge", Name: "Gateway", Host: "example.invalid", Port: 22}
	if err := m.sshConfigManager.AddConnection(c); err != nil {
		t.Fatal(err)
	}
	m.connectionList.SetConnections(m.storageBackend.ListConnections())
	press := func(key string) tea.Cmd { _, cmd := m.Update(actionKey(key)); return cmd }
	press("t")
	press("ctrl+p")
	if m.state != StateAddTunnel || !strings.Contains(m.View(), "Loopback only") {
		t.Fatal(m.View())
	}
	press("esc")
	if m.state != StateTunnelManager || len(m.tunnelManager.Tunnels) != 0 {
		t.Fatal("cancel saved a draft")
	}
	m.settings.Shortcuts = map[string]string{"tunnels.proxy": "p"}
	press("p")
	// Other applications may occupy the entire suggested range on this host.
	if m.tunnelForm.Tunnel().BindPort == 0 {
		press("1095")
	}
	save := press("ctrl+s")
	if save == nil || !m.loading {
		t.Fatal("proxy save was not scheduled")
	}
	batch := save().(tea.BatchMsg)
	m.Update(batch[len(batch)-1]())
	if m.state != StateTunnelManager || len(m.tunnelManager.Tunnels) != 1 {
		t.Fatal(m.View())
	}
	proxy := m.tunnelManager.SelectedTunnel()
	if proxy.Type != config.TunnelTypeDynamic || proxy.BindHost != "127.0.0.1" || proxy.AutoStart ||
		proxy.Name == "" || proxy.BindPort < 1080 || proxy.BindPort > 1095 {
		t.Fatal("unsafe or incomplete quick proxy")
	}
	rt := tunnel.GetEngine().GetRuntimeInfo(c.TunnelKey(proxy.ID))
	if rt.Status != tunnel.StatusStopped {
		t.Fatal("saving started a listener")
	}
	if _, ok := m.tunnelManager.ProxyAddress(); ok {
		t.Fatal("offered stopped proxy for copying")
	}
}

func TestNetworkActionScope(t *testing.T) {
	m := inputFixture(t)
	defer m.Close()
	web := config.TunnelConfig{
		Type: config.TunnelTypeLocal, ID: "common", Name: "Web", BindPort: 9001,
	}
	proxy := config.TunnelConfig{
		Type: config.TunnelTypeDynamic, ID: "common", Name: "Lab", BindPort: 1080,
	}
	other := web
	other.ID = "other"
	hosts := []config.SSHConnection{
		{ID: "first", Name: "First", Host: "first.invalid", Tunnels: []config.TunnelConfig{web}},
		{ID: "second", Name: "Second", Host: "second.invalid",
			Tunnels: []config.TunnelConfig{other, proxy}},
	}
	m.connectionList.SetConnections(hosts)
	key := func(k string) { m.Update(actionKey(k)) }
	key("T")
	key("3")
	if id, i := m.dashboard.Selected(); id != "second" || i != 1 {
		t.Fatal("wrong filtered row", id, i)
	}
	key("4")
	key("ctrl+g")
	if m.connectionTest == nil || m.connectionTest.id != "second" {
		t.Fatal("wrong test host")
	}
	key("esc")
	key("ctrl+p")
	if m.upstreamMenu == nil || m.upstreamMenu.hostID != "second" {
		t.Fatal("wrong upstream host")
	}
	key("esc")
	key("3")
	key("ctrl+d")
	if m.state != StateAddTunnel || m.tunnelForm.Tunnel().Name != "Lab copy" ||
		m.tunnelForm.Connection.ID != "second" {
		t.Fatal("duplicate opened against wrong listener")
	}
}

func TestNetworkRestartRequiresConfirmation(t *testing.T) {
	host := workspaceEndpoint(t)
	m := NewModel()
	defer m.Close()
	m.Init()
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	rule := config.TunnelConfig{ID: "sample", Name: "Fixture", Type: config.TunnelTypeDynamic,
		BindPort: l.Addr().(*net.TCPAddr).Port}
	l.Close()
	host.Tunnels = []config.TunnelConfig{rule}
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 26})
	m.Update(LoadConnectionsFinishedMsg{Connections: []config.SSHConnection{host}})
	m.Update(actionKey("T"))
	change := runCommand(t, m.requestToggle(host, rule)).(components.TunnelChange)
	if change.Err != nil {
		t.Fatal(change.Err)
	}
	e := tunnel.GetEngine()
	old := e.Proxy(change.ID)
	m.Update(actionKey("R"))
	if m.listenerPrompt == nil || !strings.Contains(m.View(), "Restart listener?") {
		t.Fatal(m.View())
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y"), Paste: true})
	if m.listenerPrompt == nil || e.Proxy(change.ID) != old {
		t.Fatal("unreviewed restart")
	}
	_, cmd := m.Update(actionKey("y"))
	result := firstCommand(t, cmd).(components.TunnelChange)
	if result.Err != nil || e.Proxy(change.ID) == old || e.Proxy(change.ID) == nil {
		t.Fatal("loopback restart failed", result.Err)
	}
}
