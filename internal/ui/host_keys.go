package ui

import (
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

func (m *Model) hostKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.aliasUser != nil {
		switch msg.Type {
		case tea.KeyEsc, tea.KeyCtrlC:
			m.aliasUser, m.pendingAlias = nil, ""
			return m, nil
		case tea.KeyEnter:
			user, alias := m.aliasUser.Value(), m.pendingAlias
			if user == "" {
				return m, nil
			}
			m.aliasUser, m.pendingAlias = nil, ""
			if m.sshConfigManager == nil || !config.ValidAlias(user) {
				m.problem("Hosts", "Invalid SSH user")
				return m, nil
			}
			conn, err := m.sshConfigManager.Resolve(alias, user)
			if err != nil {
				m.problem("Hosts", err.Error())
				return m, nil
			}
			return m, m.handleSelectedConnection(&conn)
		}
		var cmd tea.Cmd
		*m.aliasUser, cmd = m.aliasUser.Update(msg)
		return m, cmd
	}
	// The list owns input while a host dialog is open.
	if m.connectionList.IsShowingDeleteConfirm() || m.connectionList.IsShowingPasswordModal() ||
		m.connectionList.IsShowingRenameModal() {
		model, cmd := m.connectionList.Update(msg)
		m.connectionList = model.(*components.ConnectionList)
		return m, cmd
	}

	listModel := m.connectionList.List()
	if listModel.FilterState() == list.Filtering ||
		(listModel.FilterState() == list.FilterApplied && msg.String() == "esc") {
		model, cmd := m.connectionList.Update(msg)
		return m, m.handleComponentResult(model, cmd)
	}
	switch msg.String() {
	case "#":
		m.openTags()
		return m, nil
	case "O":
		m.cycleTagOrder()
		return m, nil
	case "H":
		if c := m.connectionList.HighlightedConnection(); c != nil {
			m.openProfileTrust(*c)
		}
		return m, nil
	case "w":
		m.openWorkspaces()
		return m, nil
	case "Q":
		m.queue.visible = true
		return m, nil
	case " ":
		return m, m.showTab(m.desk.active)
	case "v", "V":
		if c := m.connectionList.HighlightedConnection(); c != nil {
			direction := "side by side"
			if msg.String() == "V" {
				direction = "stacked"
			}
			m.splitPicker(direction)
			if m.desk.picker != "" {
				return m, m.handleSelectedConnection(c)
			}
		}
		return m, nil
	case "ctrl+k", "?":
		m.palette = newActionMenu()
		return m, nil
	case ",":
		m.openSettings()
		return m, nil
	case "ctrl+t":
		next := m.settings
		next.Theme = theme.At(theme.Lookup(theme.P.Name) + 1).Name
		if m.saveSettings(next) {
			m.current.Theme = next.Theme
			m.preview(m.current)
			m.success("Settings", "Theme saved · "+next.Theme)
		}
		return m, nil
	case "tab", "shift+tab":
		delta := 1
		if msg.String() == "shift+tab" {
			delta = -1
		}
		m.connectionList.CycleScope(delta)
		return m, nil
	case "*":
		if c := m.connectionList.HighlightedConnection(); c != nil {
			if err := m.storageBackend.SetFavorite(c.ID, !c.Favorite); err != nil {
				m.problem("Hosts", err.Error())
			} else {
				m.connectionList.SetConnections(m.storageBackend.ListConnections())
			}
		}
		return m, nil
	case "L":
		return m, m.lockVault()
	case "B":
		m.configureVault(false)
		return m, nil
	case "b":
		if m.inVault() {
			m.returnLocal()
			return m, nil
		}
		return m, m.openVault()
	case "esc":
		if m.desk.picker != "" {
			return m, m.showTab(m.desk.active)
		}
		if m.connectionList.TagFilter != "" {
			m.applyTags(m.tags, "")
			return m, nil
		}
		if m.connectionList.Scoped() {
			m.connectionList.CycleScopeToAll()
			return m, nil
		}
		m.resetConnectionState()
		return m, nil
	case "q":
		return m, m.requestQuit()
	case "ctrl+c":
		return m, m.requestQuit()
	case "u":
		if c := m.connectionList.HighlightedConnection(); c != nil && c.Options != nil {
			input := textinput.New()
			input.Prompt = "Username  "
			input.CharLimit = 128
			input.Width = 32
			m.aliasUser, m.pendingAlias = &input, c.HostPattern
			return m, input.Focus()
		}
		return m, nil
	case "a":
		m.connectionForm = components.NewConnectionForm(nil)
		m.connectionForm.SetSize(m.width, m.listHeight())
		m.state = StateAddConnection
		return m, m.connectionForm.Init()
	case "e":
		if selectedItem := m.connectionList.HighlightedConnection(); selectedItem != nil {
			if selectedItem.Imported {
				m.problem(
					"Read-only profile",
					"Edit the source file to change the destination, or rename its "+
						"display label in SXT.",
				)
				return m, nil
			}
			m.connectionForm = components.NewConnectionForm(selectedItem)
			m.connectionForm.SetSize(m.width, m.listHeight())
			m.state = StateEditConnection
			return m, m.connectionForm.Init()
		}
	case "r":
		// Rename connection
		m.connectionList.ShowRename()
		return m, nil
	case "d", "D":
		// Pass to connectionList for delete confirmation handling
		model, cmd := m.connectionList.Update(msg)
		m.connectionList = model.(*components.ConnectionList)
		return m, cmd
	case "p", "P":
		// Show password modal for highlighted connection
		if conn := m.connectionList.HighlightedConnection(); conn != nil {
			// Fetch full connection with password
			fullConn, ok := m.storageBackend.GetConnection(conn.ID)
			if ok {
				m.connectionList.ShowPassword(fullConn, m.writeCredential)
				return m, nil
			}
		}
	case "f":
		// Pin/Unpin connection
		return m, m.connectionList.TogglePinned()
	case "K":
		// Move connection up
		return m, m.connectionList.MoveUp()
	case "J":
		// Move connection down
		return m, m.connectionList.MoveDown()
	case "c", "C":
		return m, m.copyCredential()
	case "s":
		// Open SCP file manager
		if selectedItem := m.connectionList.HighlightedConnection(); selectedItem != nil {
			m.scpManager = components.NewSCPManager(*selectedItem)
			m.state = StateSCPFileManager
			m.connectionList.Reset()

			// Send initial size to SCP manager
			m.scpManager.SetPrompt(m.promptFor(m.scpManager))
			initCmd := m.scpManager.Init()
			contentHeight := max(m.height-headerHeight-footerHeight, 12)
			sizeMsg := tea.WindowSizeMsg{
				Width:  m.width,
				Height: contentHeight,
			}
			_, sizeCmd := m.scpManager.Update(sizeMsg)
			return m, tea.Batch(initCmd, sizeCmd)
		}
	case "T":
		return m, m.openDashboard()
	case "t":
		// Open Tunnel Manager for highlighted connection
		if selectedItem := m.connectionList.HighlightedConnection(); selectedItem != nil {
			conn := *selectedItem
			m.currentTunnelConn = &conn
			m.tunnelManager = components.NewTunnelManager(conn)
			m.tunnelManager.SetSize(m.width, m.listHeight())
			m.state = StateTunnelManager
			return m, m.tunnelManager.Init()
		}
	case "o":
		next := m.settings
		next.NewWindow = !next.NewWindow
		if m.saveSettings(next) {
			m.current.NewWindow = next.NewWindow
			if next.NewWindow {
				m.success("Settings", "New window for local profiles")
			} else {
				m.success("Settings", "Open in an in-app tab")
			}
		}
		return m, nil
	}
	return m.forward(msg)
}

func (m *Model) copyCredential() tea.Cmd {
	selected := m.connectionList.HighlightedConnection()
	if selected == nil {
		return nil
	}
	conn, ok := m.storageBackend.GetConnection(selected.ID)
	if !ok {
		return nil
	}
	if conn.Password != "" && conn.SudoPassword != "" {
		m.connectionList.ShowPassword(conn, m.writeCredential)
		return nil
	}
	value := conn.Password
	if value == "" {
		value = conn.SudoPassword
	}
	if value == "" {
		m.problem("Credentials", "No password stored for this connection.")
		return nil
	}
	cmd, err := m.writeCredential(value)
	if err != nil {
		m.problem("Clipboard", "Could not copy the selected credential.")
	} else {
		m.success("Clipboard", "Credential copied.")
		return cmd
	}
	return nil
}
