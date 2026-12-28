package ui

import (
	"slices"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
)

func (m *Model) hostEvent(event tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := event.(type) {
	case SaveConnectionResultMsg:
		if m.connectionForm != nil && (msg.Review != nil || (msg.Err != nil && !m.inVault())) {
			m.loading = false
			m.connectionForm.Resume(msg.Review)
			m.connectionForm.SetSize(m.width, m.listHeight())
			if msg.Err != nil {
				if msg.Backup != "" {
					m.problem("Save host", msg.Err.Error()+" · Backup at "+msg.Backup)
				} else {
					m.storageProblem("Save host", msg.Err)
				}
			}
			return m, nil
		}
		m.connectionForm = nil
		m.state = StateConnectionList
		m.loading = true // spinner continues while reloading connections
		if msg.Err != nil {
			m.storageProblem("Save host", msg.Err)
		} else if msg.Backup != "" {
			m.success("SSH config", "Saved. Backup at "+msg.Backup)
		} else {
			m.success("Hosts", "Connection saved")
		}
		return m, tea.Batch(
			loadConnectionsCmd(m.storageBackend),
			m.spinner.Tick,
		)

	case DeleteConnectionResultMsg:
		m.state = StateConnectionList
		m.loading = true // spinner continues while reloading connections
		if msg.Err != nil {
			m.storageProblem("Remove host", msg.Err)
		} else {
			m.success("Hosts", "Connection removed from the list")
		}
		return m, tea.Batch(
			loadConnectionsCmd(m.storageBackend),
			m.spinner.Tick,
		)

	case components.DeleteConnectionMsg:
		// User confirmed deletion - delete the connection
		if m.storageBackend != nil {
			m.loading = true
			return m, tea.Batch(
				deleteConnectionCmd(m.storageBackend, msg.Connection.ID),
				m.spinner.Tick,
			)
		}
		return m, nil

	case components.RenameConnectionMsg:
		if m.storageBackend == nil {
			return m, nil
		}
		msg.Connection.Name = msg.NewName
		m.loading = true
		return m, tea.Batch(
			saveConnectionCmd(m.storageBackend, nil, nil, nil, msg.Connection, true),
			m.spinner.Tick,
		)

	case components.TogglePinnedMsg:
		if err := m.storageBackend.SetPinned(
			msg.Connection.ID,
			!msg.Connection.Pinned,
		); err != nil {
			m.problem("Hosts", err.Error())
		} else {
			m.connectionList.SetConnections(m.storageBackend.ListConnections())
		}
		return m, nil
	case components.MoveConnectionUpMsg:
		m.moveConnection(msg.Connection.ID, -1)
		return m, nil
	case components.MoveConnectionDownMsg:
		m.moveConnection(msg.Connection.ID, 1)
		return m, nil
	case LoadConnectionsFinishedMsg:
		m.loading = false
		startVault := m.startupVault
		m.startupVault = false
		if msg.Err != nil {
			if startVault {
				return m, m.openVault()
			}
			m.storageProblem("Load hosts", msg.Err)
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
		if startVault {
			return m, m.openVault()
		}
		return m, nil

	}
	return m, nil
}

func (m *Model) moveConnection(id string, delta int) {
	if m.connectionList.TagFilter != "" || (m.tags != nil && m.tags.Order != config.ManualOrder) {
		m.problem(
			"Hosts",
			"Clear the tag filter and switch to Manual sorting before reordering hosts.",
		)
		return
	}
	if m.connectionList.Scoped() || m.connectionList.List().FilterState() != list.Unfiltered {
		m.problem("Hosts", "Select All and clear the search before reordering")
		return
	}
	ranked := slices.Clone(m.connectionList.Connections)
	i := slices.IndexFunc(ranked, func(c config.SSHConnection) bool { return c.ID == id })
	j := i + delta
	if i < 0 || j < 0 || j >= len(ranked) || ranked[i].Pinned != ranked[j].Pinned {
		return
	}
	ranked[i], ranked[j] = ranked[j], ranked[i]
	if err := m.storageBackend.SaveOrder(ranked); err != nil {
		m.problem("Hosts", err.Error())
		return
	}
	m.connectionList.SetConnections(m.storageBackend.ListConnections())
}
