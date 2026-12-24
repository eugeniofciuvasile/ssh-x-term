package ui

import (
	"slices"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
)

func (m *Model) getActiveComponent() tea.Model {
	switch m.state {
	case StateBitwardenConfig:
		return m.bitwardenForm
	case StateBitwardenLogin:
		return m.bitwardenLoginForm
	case StateBitwardenUnlock:
		return m.bitwardenUnlockForm
	case StateOrganizationSelect:
		return m.bitwardenOrganizationList
	case StateCollectionSelect:
		return m.bitwardenCollectionList
	case StateConnectionList:
		return m.connectionList
	case StateAddConnection, StateEditConnection:
		return m.connectionForm
	case StateSCPFileManager:
		return m.scpManager
	case StateSSHPassphrase:
		return m.sshPassphraseForm
	case StateTunnelManager:
		return m.tunnelManager
	case StateAddTunnel, StateEditTunnel:
		return m.tunnelForm
	case StateTunnelGraph:
		return m.tunnelGraph
	default:
		return nil
	}
}

func (m *Model) handleComponentResult(model tea.Model, cmd tea.Cmd) tea.Cmd {
	switch m.state {
	case StateBitwardenConfig:
		m.bitwardenForm = model.(*components.BitwardenConfigForm)
		return m.finishVaultSetup(cmd)
	case StateBitwardenLogin:
		m.bitwardenLoginForm = model.(*components.BitwardenLoginForm)
		if m.bitwardenLoginForm.IsCanceled() {
			m.bitwardenLoginForm = nil
			m.returnLocal()
			return nil
		}
		if m.bitwardenLoginForm.IsSubmitted() {
			m.loading = true
			return m.vaultRequest(
				loginBitwardenCmd(
					m.bitwardenManager,
					m.bitwardenLoginForm.Password(),
					m.bitwardenLoginForm.OTP(),
				),
			)
		}
		return nil

	case StateBitwardenUnlock:
		m.bitwardenUnlockForm = model.(*components.BitwardenUnlockForm)
		if m.bitwardenUnlockForm.IsCanceled() {
			m.bitwardenUnlockForm = nil
			m.returnLocal()
			return nil
		}
		if m.bitwardenUnlockForm.IsSubmitted() {
			m.loading = true
			return m.vaultRequest(
				unlockBitwardenCmd(m.bitwardenManager, m.bitwardenUnlockForm.Password()),
			)
		}
		return nil

	case StateOrganizationSelect:
		m.bitwardenOrganizationList = model.(*components.BitwardenOrganizationList)
		if org := m.bitwardenOrganizationList.SelectedOrganization(); org != nil {
			m.loading = true
			m.storageBackend = m.bitwardenManager
			return m.vaultRequest(loadBitwardenCollectionsCmd(m.bitwardenManager, org.ID))
		}

	case StateCollectionSelect:
		m.bitwardenCollectionList = model.(*components.BitwardenCollectionList)
		if collection := m.bitwardenCollectionList.SelectedCollection(); collection != nil {
			m.loading = true
			m.bitwardenManager.SetSelectedCollection(collection)
			m.storageBackend = m.bitwardenManager
			return m.vaultRequest(
				loadBitwardenConnectionsByCollectionCmd(m.bitwardenManager, collection.ID),
			)
		}

	case StateConnectionList:
		if selected := m.handleConnectionList(model); selected != nil {
			return selected
		}
		return cmd

	case StateAddConnection, StateEditConnection:
		m.connectionForm = model.(*components.ConnectionForm)
		if m.connectionForm.IsCanceled() {
			m.connectionForm = nil
			m.state = StateConnectionList
			m.connectionList.SetSize(m.width, m.listHeight())
			m.connectionList.Reset()
			return nil
		}
		if m.connectionForm.IsSubmitted() {
			m.loading = true
			conn := m.connectionForm.Connection()
			return tea.Batch(
				saveConnectionCmd(
					m.storageBackend,
					m.bitwardenManager,
					m.bitwardenCollectionList,
					m.bitwardenOrganizationList,
					conn,
					m.state == StateEditConnection,
				),
				m.spinner.Tick,
			)
		}
	case StateSCPFileManager:
		m.scpManager = model.(*components.SCPManager)
		if m.scpManager.IsFinished() {
			if err := m.scpManager.ConnectionError(); err != nil {
				m.connectionProblem("SFTP", "Failed to connect: ", err)
			}
			m.scpManager = nil
			m.state = StateConnectionList
			m.connectionList.SetSize(m.width, m.listHeight())
			m.connectionList.Reset()
			return nil
		}
	case StateSSHPassphrase:
		m.sshPassphraseForm = model.(*components.SSHPassphraseForm)
		if m.sshPassphraseForm.IsCanceled() {
			m.state = StateConnectionList
			m.connectionList.SetSize(m.width, m.listHeight())
			m.sshPassphraseForm = nil
			action := m.pendingAction
			m.pendingAction = ""
			if action == "terminal" {
				return m.closePane()
			}
			return nil
		}
		if m.sshPassphraseForm.IsSubmitted() {
			// Get the updated connection with password/passphrase
			updatedConn := m.sshPassphraseForm.Connection
			if m.sshPassphraseForm.KeyFile != "" {
				updatedConn.Passphrase = m.sshPassphraseForm.Value()
			} else {
				updatedConn.LoginPassword = m.sshPassphraseForm.Value()
			}

			action := m.pendingAction
			m.sshPassphraseForm = nil
			m.pendingAction = ""

			if action == "scp" {
				// Retry SFTP with the supplied credential.
				m.scpManager = components.NewSCPManager(updatedConn)
				m.state = StateSCPFileManager

				initCmd := m.scpManager.Init()
				contentHeight := max(m.height-headerHeight-footerHeight, 12)
				sizeMsg := tea.WindowSizeMsg{
					Width:  m.width,
					Height: contentHeight,
				}
				_, sizeCmd := m.scpManager.Update(sizeMsg)
				return tea.Batch(initCmd, sizeCmd)
			}
			p := m.desk.focused()
			p.term = components.NewTerminalComponent(updatedConn)
			p.auth = nil
			p.width, p.height = 0, 0
			return m.showTab(m.desk.active)
		}
	case StateTunnelGraph:
		m.tunnelGraph = model.(*components.TunnelGraphView)
		if m.tunnelGraph.IsFinished() {
			m.tunnelGraph = nil
			m.state = StateTunnelManager
			return m.tunnelManager.Init()
		}
	case StateAddTunnel, StateEditTunnel:
		m.tunnelForm = model.(*components.TunnelForm)
		if m.tunnelForm.IsCanceled() {
			m.tunnelForm = nil
			m.state = StateTunnelManager
			return m.tunnelManager.Init()
		}
		if m.tunnelForm.IsSubmitted() {
			tun := m.tunnelForm.Tunnel()
			conn := m.tunnelForm.Connection
			if id := m.tunnelForm.GatewayID(); id != conn.ID {
				hosts := m.connectionList.Connections
				i := slices.IndexFunc(
					hosts,
					func(c config.SSHConnection) bool { return c.ID == id },
				)
				if i < 0 || m.state == StateEditTunnel {
					m.problem("Tunnels", "Gateway unavailable. Reopen the route picker.")
					m.tunnelForm = nil
					m.state = StateTunnelManager
					return m.tunnelManager.Init()
				}
				conn = hosts[i]
			}
			conn.Tunnels = slices.Clone(conn.Tunnels)
			if m.state == StateEditTunnel {
				for i, t := range conn.Tunnels {
					if t.ID == tun.ID {
						conn.Tunnels[i] = tun
						break
					}
				}
			} else {
				conn.Tunnels = append(conn.Tunnels, tun)
			}
			idx := slices.IndexFunc(
				conn.Tunnels,
				func(t config.TunnelConfig) bool { return t.ID == tun.ID },
			)
			m.tunnelForm = nil
			m.state = StateTunnelManager
			return m.saveTunnels(conn, idx, "")
		}
	}
	return cmd
}

func (m *Model) resetConnectionState() {
	if m.inVault() && !m.bitwardenManager.IsPersonalVault() && m.bitwardenCollectionList != nil {
		m.bitwardenCollectionList.Reset()
		m.state = StateCollectionSelect
		return
	}
	if m.inVault() && m.bitwardenOrganizationList != nil {
		m.resetCollectionState()
	}
}

func (m *Model) resetCollectionState() {
	if m.bitwardenCollectionList != nil {
		m.bitwardenCollectionList.Reset()
	}
	if m.bitwardenOrganizationList != nil {
		m.bitwardenOrganizationList.Reset()
	}
	m.bitwardenManager.SetPersonalVault(false)
	m.state = StateOrganizationSelect
}

func (m *Model) askCredential(c config.SSHConnection, keyFile string) {
	m.sshPassphraseForm = components.NewSSHPassphraseForm(c)
	m.sshPassphraseForm.KeyFile = keyFile
	m.sshPassphraseForm.SetSize(m.width, m.listHeight())
	m.pendingAction = "terminal"
	if m.state == StateSCPFileManager {
		m.pendingAction = "scp"
		m.scpManager = nil
	}
	m.state = StateSSHPassphrase
}
