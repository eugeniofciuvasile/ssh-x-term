package ui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
)

func (m *Model) vaultEvent(event tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := event.(type) {
	case BitwardenStatusMsg:
		m.loading = false
		if msg.Err != nil {
			m.vaultProblem(msg.Err)
			m.returnLocal()
			return m, nil
		}
		if !msg.LoggedIn {
			if m.bitwardenManager.External() {
				m.configureVault(true)
			} else {
				m.promptVaultLogin()
			}
		} else if !msg.Unlocked {
			m.promptVaultUnlock()
		} else {
			m.loading = true
			return m, m.vaultRequest(loadBitwardenOrganizationsCmd(m.bitwardenManager))
		}
		return m, nil

	case BitwardenLoadOrganizationsMsg:
		m.loading = false
		if msg.Err != nil {
			m.returnLocal()
			m.vaultProblem(msg.Err)
			return m, nil
		}
		m.bitwardenOrganizationList = components.NewBitwardenOrganizationList(msg.Organizations)
		m.bitwardenOrganizationList.SetSize(m.width, m.listHeight())
		m.state = StateOrganizationSelect
		return m, nil

	case BitwardenLoadCollectionsMsg:
		m.loading = false
		if msg.Err != nil {
			m.vaultProblem(msg.Err)
			return m, nil
		}
		m.bitwardenCollectionList = components.NewBitwardenCollectionList(msg.Collections)
		m.bitwardenCollectionList.SetSize(m.width, m.listHeight())
		m.state = StateCollectionSelect
		return m, nil

	case BitwardenLoadConnectionsByCollectionMsg:
		m.loading = false
		if msg.Err != nil {
			m.vaultProblem(msg.Err)
			return m, nil
		}
		if m.state == StateConnectionList && m.connectionList != nil &&
			!(m.inVault() && m.connectionList == m.localList) {
			m.connectionList.SetConnections(msg.Connections)
		} else {
			m.connectionList = components.NewConnectionList(nil)
			m.connectionList.Tags = m.tags
			m.connectionList.SetConnections(msg.Connections)
		}
		m.connectionList.SetSize(m.width, m.listHeight())
		m.state = StateConnectionList
		return m, nil

	case BitwardenLoginResultMsg:
		m.loading = false
		if !msg.Success || msg.Err != nil {
			m.promptVaultLogin()
			m.problem("Bitwarden", "Sign-in failed. Check your account and two-factor code.")
			return m, nil
		}
		m.storageBackend = m.bitwardenManager
		m.loading = true
		m.bitwardenLoginForm = nil
		return m, m.vaultRequest(loadBitwardenOrganizationsCmd(m.bitwardenManager))

	case BitwardenUnlockResultMsg:
		m.loading = false
		if !msg.Success || msg.Err != nil {
			m.promptVaultUnlock()
			m.problem("Bitwarden", "Unlock failed. Check the master password.")
			return m, nil
		}
		m.storageBackend = m.bitwardenManager
		m.loading = true
		m.bitwardenUnlockForm = nil
		return m, m.vaultRequest(loadBitwardenOrganizationsCmd(m.bitwardenManager))

	}
	return m, nil
}
