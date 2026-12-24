package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
)

func (m *Model) handleConnectionList(model tea.Model) tea.Cmd {
	m.connectionList = model.(*components.ConnectionList)
	if conn := m.connectionList.SelectedConnection(); conn != nil {
		return m.handleSelectedConnection(conn)
	}
	return nil
}

func (m *Model) handleSelectedConnection(conn *config.SSHConnection) tea.Cmd {
	if conn.Options != nil && len(conn.Options.Blocked) > 0 {
		m.connectionList.Reset()
		m.problem("SSH", strings.Join(conn.Options.Blocked, ", "))
		return nil
	}
	// Use Bubble Tea commands so failures are visible in the inbox.
	var cmds []tea.Cmd
	connection := *conn
	for _, tun := range connection.Tunnels {
		if tun.AutoStart && tun.Enabled {
			if tunnel.ListenerFor(connection.Host, tun).RequiresApproval() {
				m.problem("Tunnels", tun.Name+" needs approval. Start it manually from Tunnels.")
				continue
			}
			cmds = append(cmds, startRoute(m.lifetime, connection, tun, tunnel.LoopbackOnly, nil))
		}
	}
	m.connectionList.Reset()
	if m.desk.picker == "" && !conn.OneTime && m.settings.NewWindow &&
		m.storageBackend == m.sshConfigManager {
		err := launchWindow(windowArgs(conn.ID, m.SystemConfigPath))
		if err == nil {
			m.success("SSH", "Opened a new window")
			return tea.Batch(cmds...)
		}
		m.problem("SSH", "Window unavailable · using an in-app tab ("+err.Error()+")")
	}
	return tea.Batch(append(cmds, m.addShell(connection))...)
}

// Child processes reload the same shared defaults using an absolute path.
func windowArgs(id, system string) []string {
	args := []string{"-c", id}
	if system != "" {
		args = append(args, "-system-config", system)
	}
	return args
}
