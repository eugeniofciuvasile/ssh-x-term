package ui

import (
	"context"
	"errors"
	"fmt"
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
		if status.Busy() {
			m.problem("Tunnels", "Stop the tunnel before editing its route.")
			return m, nil
		}
		m.tunnelForm = components.NewTunnelForm(msg.Connection, &msg.Tunnel)
		m.tunnelForm.SetRouteHosts(m.connectionList.Connections, m.tags)
		m.tunnelForm.SetSize(m.width, m.listHeight())
		m.state = StateEditTunnel
		return m, m.tunnelForm.Init()

	case components.TunnelDeleteRequestMsg:
		return m, m.saveTunnel(msg.Connection, config.TunnelConfig{}, msg.TunnelID, "")
	case tunnelSaved:
		m.loading = false
		if msg.err != nil && !errors.Is(msg.err, config.ErrProxyCleanup) {
			if errors.Is(msg.err, config.ErrProxyKeyring) {
				m.problem("Proxy", msg.err.Error())
			} else {
				m.storageProblem("Tunnels", msg.err)
			}
			if m.tunnelForm != nil {
				m.tunnelForm.ResumeTunnel()
				m.tunnelForm.SetSize(m.width, m.listHeight())
				return m, nil
			}
			return m, m.tunnelManager.Init()
		}
		m.tunnelForm = nil
		m.state = StateTunnelManager
		m.connectionList.SetConnections(m.storageBackend.ListConnections())
		m.currentTunnelConn = &msg.conn
		m.tunnelManager = components.NewTunnelManager(msg.conn)
		m.tunnelManager.SetSize(m.width, m.listHeight())
		m.tunnelManager.Select(msg.index)
		if msg.err != nil {
			m.problem("Proxy", msg.err.Error())
		} else {
			m.success("Tunnels", "Tunnel settings saved")
		}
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
			} else if rt.Status == tunnel.StatusStopped {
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
func (m *Model) saveTunnel(
	conn config.SSHConnection, next config.TunnelConfig, removeID, password string,
) tea.Cmd {
	backend := m.storageBackend
	index := m.tunnelManager.SelectedIndex()
	m.loading = true
	return tea.Batch(m.spinner.Tick, func() tea.Msg {
		saved, err := config.SaveTunnel(backend, conn, next, removeID, password)
		if err == nil || errors.Is(err, config.ErrProxyCleanup) {
			if removeID != "" {
				_ = tunnel.GetEngine().StopTunnel(conn.TunnelKey(removeID))
			}
			if vault, ok := backend.(*config.BitwardenManager); ok {
				if updated, ok := vault.GetConnection(conn.ID); ok {
					saved = updated
				}
			}
			if removeID == "" {
				index = slices.IndexFunc(saved.Tunnels, func(t config.TunnelConfig) bool {
					return t.ID == next.ID
				})
			}
		}
		return tunnelSaved{saved, index, err}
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

func (m *Model) waitForRecovery() tea.Msg {
	select {
	case event := <-m.recoveryEvents:
		return event
	case <-m.lifetime.Done():
		return nil
	}
}

func (m *Model) reportRecovery(msg tunnel.RecoveryEvent) {
	rt := tunnel.GetEngine().GetRuntimeInfo(msg.Key)
	if rt.Status != msg.Status || rt.Attempt != msg.Attempt {
		return
	}
	port := fmt.Sprintf("Port %d", rt.Config.BindPort)
	switch msg.Status {
	case tunnel.StatusRetrying:
		m.problem("Tunnels", port+" disconnected. Retrying. Clients must reconnect.")
	case tunnel.StatusActive:
		m.success("Tunnels", port+" restored. Reconnect interrupted clients.")
	case tunnel.StatusError:
		m.problem("Tunnels", port+" · "+rt.LastError)
	}
}
