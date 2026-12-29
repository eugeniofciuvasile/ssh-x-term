package ui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

type dashboardTick struct {
	owner *components.TunnelOverview
	at    time.Time
}

func (m *Model) openDashboard() tea.Cmd {
	hostID := ""
	if c := m.connectionList.HighlightedConnection(); c != nil {
		hostID = c.ID
	}
	if m.currentTunnelConn != nil {
		hostID = m.currentTunnelConn.ID
	}
	m.currentTunnelConn = nil
	m.tunnelManager = nil
	m.state = StateTunnelOverview
	m.dashboard = components.NewTunnelOverview(m.connectionList.Connections, hostID)
	return m.sampleDashboard(time.Now())
}

func (m *Model) sampleDashboard(now time.Time) tea.Cmd {
	d := m.dashboard
	engine := tunnel.GetEngine()
	if m.proxyClients == nil {
		engine.MeasureGateway(d.SelectedKey())
	}
	d.Sample(now, engine.ListAllRuntimes())
	delay := time.Second
	if theme.Motion && m.proxyClients == nil {
		delay = 120 * time.Millisecond
	}
	return tea.Tick(delay, func(at time.Time) tea.Msg { return dashboardTick{d, at} })
}

func (m *Model) dashboardView() string {
	shells := 0
	for _, tab := range m.desk.tabs {
		for _, p := range tab.panes {
			if !p.term.IsSessionClosed() && !p.term.Busy() {
				shells++
			}
		}
	}
	return m.dashboard.View(m.width, m.listHeight(), shells, m.queue.active())
}

func (m *Model) dashboardKey(key string) tea.Cmd {
	d := m.dashboard
	switch key {
	case "esc", "q", "T":
		m.dashboard = nil
		m.state = StateConnectionList
	case "tab":
		d.ToggleCharts()
	case "V":
		d.ToggleService()
	case "up", "k":
		d.Move(-1)
	case "down", "j":
		d.Move(1)
	case "home":
		d.Jump(false)
	case "end":
		d.Jump(true)
	case "enter", "g", "r", " ":
		id, index := d.Selected()
		if index < 0 {
			if key != "r" {
				return nil
			}
			if host := m.connectionList.HighlightedConnection(); host != nil {
				id = host.ID
			}
		}
		for _, c := range m.connectionList.Connections {
			if c.ID == id {
				return m.openDashboardRoute(c, index, key)
			}
		}
		m.problem("Tunnels", "Choose a connection on Hosts before planning a route.")
	}
	return nil
}

func (m *Model) openDashboardRoute(c config.SSHConnection, index int, key string) tea.Cmd {
	if key == " " {
		if index < 0 || index >= len(c.Tunnels) {
			return nil
		}
		return m.requestToggle(c, c.Tunnels[index])
	}
	m.dashboard = nil
	m.currentTunnelConn = &c
	m.tunnelManager = components.NewTunnelManager(c)
	m.tunnelManager.SetSize(m.width, m.listHeight())
	m.tunnelManager.Select(index)
	m.state = StateTunnelManager
	switch key {
	case "g":
		_, cmd := m.tunnelEvent(components.TunnelOpenGraphMsg{Connection: c, SelectedIdx: index})
		return cmd
	case "r":
		_, cmd := m.tunnelEvent(components.TunnelAddRequestMsg{Connection: c, Plan: true})
		return cmd
	}
	return m.tunnelManager.Init()
}
