package ui

import (
	"context"
	"errors"
	"slices"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
)

func (m *Model) tunnelEvent(event tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := event.(type) {
	case components.TunnelAddRequestMsg:
		hosts := m.connectionList.Connections
		if msg.Proxy {
			m.tunnelForm = components.NewProxyForm(msg.Connection, hosts, m.tags)
		} else {
			m.tunnelForm = components.NewTunnelForm(msg.Connection, nil)
			m.tunnelForm.SetRouteHosts(hosts, m.tags)
			if msg.Plan {
				m.tunnelForm.OpenRoutePicker()
			}
		}
		m.tunnelForm.SetSize(m.width, m.listHeight())
		m.state = StateAddTunnel
		return m, m.tunnelForm.Init()

	case components.TunnelEditRequestMsg:
		key := msg.Connection.TunnelKey(msg.Tunnel.ID)
		status := tunnel.GetEngine().GetRuntimeInfo(key).Status
		if status == tunnel.StatusActive || status == tunnel.StatusStarting {
			m.problem("Tunnels", "Stop the tunnel before editing its route.")
			return m, nil
		}
		m.tunnelForm = components.NewTunnelForm(msg.Connection, &msg.Tunnel)
		m.tunnelForm.SetRouteHosts(m.connectionList.Connections, m.tags)
		m.tunnelForm.SetSize(m.width, m.listHeight())
		m.state = StateEditTunnel
		return m, m.tunnelForm.Init()

	case components.TunnelDeleteRequestMsg:
		idx := m.tunnelManager.SelectedIndex()
		conn := msg.Connection
		conn.Tunnels = slices.Clone(conn.Tunnels)
		for i, tun := range conn.Tunnels {
			if tun.ID == msg.TunnelID {
				conn.Tunnels = append(conn.Tunnels[:i], conn.Tunnels[i+1:]...)
				break
			}
		}
		return m, m.saveTunnels(conn, idx, msg.TunnelID)
	case tunnelSaved:
		m.loading = false
		if msg.err != nil {
			m.storageProblem("Tunnels", msg.err)
			return m, m.tunnelManager.Init()
		}
		m.connectionList.SetConnections(m.storageBackend.ListConnections())
		m.currentTunnelConn = &msg.conn
		m.tunnelManager = components.NewTunnelManager(msg.conn)
		m.tunnelManager.SetSize(m.width, m.listHeight())
		m.tunnelManager.Select(msg.index)
		m.success("Tunnels", "Tunnel settings saved")
		return m, m.tunnelManager.Init()
	case components.TunnelToggleMsg:
		key := msg.Connection.TunnelKey(msg.Tunnel.ID)
		if m.listenerPrompt != nil || m.currentTunnelConn == nil ||
			(m.state != StateTunnelManager && m.state != StateTunnelGraph) ||
			m.currentTunnelConn.TunnelKey(msg.Tunnel.ID) != key {
			return m, nil
		}
		return m, m.requestToggle(msg.Connection, msg.Tunnel)
	case components.TunnelChange:
		if errors.Is(msg.Err, context.Canceled) {
			return m, nil
		}
		if msg.Err != nil {
			unknown := m.connectionProblem("Tunnel", "", msg.Err)
			if unknown != nil && (m.state == StateTunnelManager || m.state == StateTunnelGraph) {
				m.reviewHostKey(unknown, nil)
			}
		} else {
			rt := tunnel.GetEngine().GetRuntimeInfo(msg.ID)
			if rt.Status == tunnel.StatusActive {
				m.success("Tunnel", "Listening · "+rt.Config.Name)
			} else {
				m.success("Tunnel", "Tunnel stopped")
			}
		}
		return m, nil
	case components.TunnelOpenGraphMsg:
		conn := msg.Connection

		m.currentTunnelConn = &conn
		m.tunnelGraph = components.NewTunnelGraphView(conn, msg.SelectedIdx)
		m.tunnelGraph.SetServiceNames(m.connectionList.Connections)
		contentHeight := max(m.height-headerHeight-footerHeight, 3)
		m.tunnelGraph.SetSize(m.width, contentHeight)
		m.state = StateTunnelGraph
		return m, m.tunnelGraph.Init()

	}
	return m, nil
}

type tunnelSaved struct {
	conn  config.SSHConnection
	index int
	err   error
}

// Snapshot the edit before leaving the UI thread. Only stop a removed tunnel
// once its definition was successfully removed from storage.
func (m *Model) saveTunnels(conn config.SSHConnection, index int, removeID string) tea.Cmd {
	backend := m.storageBackend
	m.loading = true
	return tea.Batch(m.spinner.Tick, func() tea.Msg {
		err := backend.EditConnection(conn)
		if err == nil {
			if removeID != "" {
				_ = tunnel.GetEngine().StopTunnel(conn.TunnelKey(removeID))
			}
			if vault, ok := backend.(*config.BitwardenManager); ok {
				if updated, ok := vault.GetConnection(conn.ID); ok {
					conn = updated
				}
			}
		}
		return tunnelSaved{conn, index, err}
	})
}

// Capture only the address. A delayed clipboard operation must not hold
// the profile or pick up a different route after the cursor moves.
func (m *Model) copyProxyAddress() tea.Cmd {
	addr, ok := m.tunnelManager.ProxyAddress()
	if !ok {
		m.problem("Tunnels", "Select a running loopback SOCKS5 proxy to copy its address.")
		return nil
	}
	return func() tea.Msg {
		return copyResult{err: components.CopyToClipboard(addr), label: "Proxy address copied"}
	}
}
