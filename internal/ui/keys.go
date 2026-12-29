package ui

import (
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
)

func (m *Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.alerts.open {
		return m, m.notificationKey(msg)
	}
	if m.connectionTest != nil {
		return m, m.testKey(msg)
	}
	if m.upstreamMenu != nil {
		return m, m.upstreamKey(msg)
	}
	if m.proxyClients != nil {
		return m, m.proxyKey(msg)
	}
	if m.inspector != nil {
		m.inspectKey(msg)
		return m, nil
	}
	if m.listenerPrompt != nil {
		return m, m.listenerKey(msg)
	}
	if (m.state != StateSSHTerminal || m.layouts != nil || m.queue.visible) && !m.capturing() {
		switch msg.Type {
		case tea.KeyF8:
			m.alerts.show(false)
			return m, nil
		case tea.KeyF9:
			return m, m.alerts.copy()
		}
	}
	if m.state == StateBitwardenConfig {
		return m.forward(msg)
	}
	if m.tagMenu != nil {
		return m, m.tagKey(msg)
	}
	if m.trustEditor != nil {
		m.profileTrustKey(msg)
		return m, nil
	}
	if m.preferences != nil {
		m.settingsKey(msg)
		return m, nil
	}
	if m.loading {
		if m.vaultPending && (msg.Type == tea.KeyEsc || msg.Type == tea.KeyCtrlC) {
			m.loading = false
			m.returnLocal()
			m.success("Bitwarden", "Vault request canceled")
			return m, nil
		}
		if key.Matches(msg, key.NewBinding(key.WithKeys("ctrl+c"))) {
			return m, m.requestQuit()
		}
		return m, nil
	}

	if m.state == StateBitwardenLogin && msg.Type == tea.KeyCtrlO && !msg.Paste {
		return m, m.startBrowserLogin()
	}
	if msg.Type == tea.KeyCtrlR {
		switch m.state {
		case StateBitwardenUnlock,
			StateBitwardenLogin,
			StateOrganizationSelect,
			StateCollectionSelect:
			m.configureVault(true)
			return m, nil
		}
	}
	if m.confirmQuit {
		m.confirmQuit = false
		if msg.String() == "y" {
			return m, tea.Quit
		}
		return m, nil
	}
	if m.layouts != nil {
		return m, m.layoutKey(msg)
	}
	if m.queue.visible {
		return m, m.queueKey(msg)
	}
	if m.palette != nil {
		return m.updateActions(msg)
	}
	if m.state == StateSSHTerminal {
		return m, m.shellKey(msg)
	}
	if m.state == StateSCPFileManager && m.scpManager.Browsing() {
		switch msg.String() {
		case "Q":
			m.queue.visible = true
			return m, nil
		case "u", "g":
			job, err := m.scpManager.PrepareTransfer(msg.String() == "u")
			if err != nil {
				m.problem("SFTP", err.Error())
				return m, nil
			}
			return m, m.enqueue(job)
		}
	}
	if msg.Type == tea.KeyCtrlR && !msg.Paste {
		if key := m.selectedRecoveryKey(); key != "" {
			tunnel.GetEngine().RetryNow(key)
			return m, nil
		}
	}
	if msg.Type == tea.KeyCtrlL && !msg.Paste && (m.state == StateTunnelOverview ||
		m.state == StateTunnelManager && !m.tunnelManager.Confirming()) {
		return m, m.openProxyClients()
	}
	switch m.state {
	case StateConnectionList:
		return m.hostKey(msg)
	case StateTunnelOverview:
		if msg.Paste {
			return m, nil
		}
		return m, m.dashboardKey(msg.String())
	case StateTunnelManager:
		if msg.String() == "T" && !m.tunnelManager.Confirming() {
			return m, m.openDashboard()
		}
		if m.tunnelManager.Confirming() {
			_, cmd := m.tunnelManager.Update(msg)
			return m, cmd
		}
		if msg.Type == tea.KeyCtrlP && !msg.Paste {
			return m.tunnelEvent(components.TunnelAddRequestMsg{
				Connection: m.tunnelManager.Connection, Proxy: true,
			})
		}
		if msg.Type == tea.KeyCtrlY && !msg.Paste {
			return m, m.copyProxyAddress()
		}
		if key.Matches(msg, key.NewBinding(key.WithKeys("esc", "q"))) {
			m.tunnelManager = nil
			m.currentTunnelConn = nil
			m.state = StateConnectionList
			if m.storageBackend != nil {
				m.connectionList.SetConnections(m.storageBackend.ListConnections())
			}
			return m, nil
		}
	case StateTunnelGraph:
		if key.Matches(msg, key.NewBinding(key.WithKeys("esc", "q", "v", "g"))) {
			m.tunnelGraph.StopInspection()
			m.tunnelManager.Select(m.tunnelGraph.SelectedIndex())
			m.tunnelGraph = nil
			m.tunnelManager.SetSize(m.width, m.listHeight())
			m.state = StateTunnelManager
			return m, m.tunnelManager.Init()
		}
	case StateCollectionSelect:
		if m.bitwardenCollectionList != nil {
			listModel := m.bitwardenCollectionList.List()
			if listModel != nil && listModel.FilterState() == list.Filtering {
				newList, cmd := listModel.Update(msg)
				*listModel = newList
				return m, cmd
			}
			switch {
			case key.Matches(msg, key.NewBinding(key.WithKeys("esc"))):
				m.resetCollectionState()
				return m, nil
			}
		}
	case StateOrganizationSelect:
		if m.bitwardenOrganizationList != nil {
			listModel := m.bitwardenOrganizationList.List()
			if listModel != nil && listModel.FilterState() == list.Filtering {
				newList, cmd := listModel.Update(msg)
				*listModel = newList
				return m, cmd
			}
			switch {
			case key.Matches(msg, key.NewBinding(key.WithKeys("esc"))):
				m.returnLocal()
				return m, nil
			case key.Matches(msg, key.NewBinding(key.WithKeys("o"))):
				return m, m.loadPersonalVaultConnections()
			}
		}
	}
	return m.forward(msg)
}
