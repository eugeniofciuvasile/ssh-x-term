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

// A gateway action follows the selected route even when Hosts still has
// a different highlighted profile. Revalidate it when accepting a dialog.
func (m *Model) networkHost() *config.SSHConnection {
	if m.state != StateTunnelOverview || m.dashboard == nil {
		return m.connectionList.HighlightedConnection()
	}
	id, i := m.dashboard.Selected()
	if i < 0 {
		return m.connectionList.HighlightedConnection()
	}
	for j := range m.connectionList.Connections {
		c := &m.connectionList.Connections[j]
		if c.ID == id && i < len(c.Tunnels) &&
			c.TunnelKey(c.Tunnels[i].ID) == m.dashboard.SelectedKey() {
			return c
		}
	}
	return nil
}

func (m *Model) dashboardKey(key string) tea.Cmd {
	d := m.dashboard
	switch key {
	case "esc", "q", "T":
		m.dashboard = nil
		m.state = StateConnectionList
	case "1", "2", "3", "4", "5":
		d.ShowPage(components.NetworkPage(key[0] - '1'))
	case "left", "h":
		d.CyclePage(-1)
	case "right", "l":
		d.CyclePage(1)
	case "ctrl+g":
		m.previewTest()
	case "ctrl+p":
		m.openUpstreams()
	case "p":
		if id, _ := d.SelectedProxy(); id != "" {
			if p := tunnel.GetEngine().Proxy(id); p != nil {
				if s, ok := p.Snapshot(false); ok {
					p.SetPaused(!s.Paused)
				}
			}
		}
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
	case "enter", "g", "r", " ", "e", "a", "ctrl+d", "R":
		_, index := d.Selected()
		if index < 0 && key != "a" && key != "r" {
			return nil
		}
		c := m.networkHost()
		if c == nil {
			m.problem("Network", "Choose a connection on Hosts and reopen Network Center.")
			return nil
		}
		return m.openDashboardRoute(*c, index, key)
	}
	return nil
}

func (m *Model) openDashboardRoute(c config.SSHConnection, index int, key string) tea.Cmd {
	switch key {
	case " ":
		return m.requestToggle(c, c.Tunnels[index])
	case "R":
		m.reviewRestart(c, c.Tunnels[index])
		return nil
	case "e":
		if tunnel.GetEngine().GetRuntimeInfo(m.dashboard.SelectedKey()).Status.Busy() {
			m.problem("Network", "Stop the listener before editing.")
			return nil
		}
	}
	proxy := m.dashboard.Page() == components.ProxiesPage
	m.dashboard = nil
	m.currentTunnelConn = &c
	m.tunnelManager = components.NewTunnelManager(c)
	m.tunnelManager.SetSize(m.width, m.listHeight())
	m.tunnelManager.Select(index)
	m.state = StateTunnelManager
	var event tea.Msg
	switch key {
	case "e":
		event = components.TunnelEditRequestMsg{Connection: c, Tunnel: c.Tunnels[index]}
	case "a", "r":
		event = components.TunnelAddRequestMsg{
			Connection: c, Proxy: proxy && key == "a", Plan: key == "r",
		}
	case "ctrl+d":
		m.tunnelForm = components.DuplicateTunnel(c, c.Tunnels[index])
		m.tunnelForm.SetRouteHosts(m.connectionList.Connections, m.tags)
		m.tunnelForm.SetSize(m.width, m.listHeight())
		m.state = StateAddTunnel
		return m.tunnelForm.Init()
	case "g":
		event = components.TunnelOpenGraphMsg{Connection: c, SelectedIdx: index}
	default:
		return m.tunnelManager.Init()
	}
	_, cmd := m.tunnelEvent(event)
	return cmd
}
