package ui

import (
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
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
