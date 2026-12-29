package ui

import (
	"fmt"
	"strings"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

var screenNames = map[AppState]string{
	StateConnectionList: "Hosts",
	StateAddConnection:  "Hosts  /  New",
	StateEditConnection: "Hosts  /  Edit",
	StateSSHTerminal:    "Shell",
	StateSCPFileManager: "Files  /  SFTP",

	StateTunnelOverview:     "System overview",
	StateTunnelManager:      "Tunnels",
	StateAddTunnel:          "Tunnels  /  New",
	StateEditTunnel:         "Tunnels  /  Edit",
	StateTunnelGraph:        "Tunnels  /  Topology",
	StateBitwardenConfig:    "Bitwarden  /  Setup",
	StateBitwardenLogin:     "Bitwarden  /  Sign in",
	StateBitwardenUnlock:    "Bitwarden  /  Unlock",
	StateOrganizationSelect: "Bitwarden  /  Organizations",
	StateCollectionSelect:   "Bitwarden  /  Collections",
}

func (m *Model) header() string {
	if m.alerts.review != nil {
		return theme.Chip(
			"SXT",
		) + "  " + theme.Accent(
			"SSH",
		) + "  /  " + theme.Text(
			"Host verification",
		)
	}
	if m.alerts.open {
		return theme.Between(
			theme.Chip("SXT")+"  "+theme.Accent("Notifications"),
			theme.Muted("Session history  "),
			m.width,
		)
	}
	if m.proxyClients != nil {
		return theme.Between(theme.Chip("SXT")+"  "+theme.Accent("SOCKS5  /  Live clients"),
			theme.Muted(m.settings.Theme+"  "), m.width)
	}
	if m.state == StateSSHTerminal && m.layouts == nil && !m.queue.visible {
		return theme.Paint(m.tabBar())
	}
	left := theme.Chip("SXT") + "  " + theme.Accent(screenNames[m.state])
	if theme.Motion && m.busy() {
		left += "  " + m.spinner.View()
	}
	right := theme.Muted(theme.P.Name) + "  "
	switch m.state {
	case StateConnectionList:
		source, switchTo := "Local", "Bitwarden"
		if m.inVault() {
			source, switchTo = "Bitwarden", "Local"
		}
		left += theme.Muted("  /  ") + theme.Text(source)
		if m.settings.NewWindow && !m.inVault() {
			left += theme.Muted("  ·  New window")
		}
		right = theme.Accent(",") + " Settings   " + right
		if m.inVault() {
			right = theme.Accent(m.keyLabel(hostKeys, "L")) + " Lock   " + right
		}
		if m.width >= 88 {
			right = theme.Accent(m.keyLabel(hostKeys, "B")) + " Setup   " + right
		}
		right = theme.Accent(m.keyLabel(hostKeys, "b")) + " " + theme.Text(switchTo) + "   " + right
	case StateTunnelOverview:
		provider := "Local"
		if m.inVault() {
			provider = "Bitwarden"
		}
		left += theme.Muted("  /  " + provider + " routes · " + m.dashboard.ChartScope())
	case StateTunnelManager, StateTunnelGraph:
		if m.currentTunnelConn != nil {
			left += theme.Muted("  /  ") + theme.Text(theme.Label(m.currentTunnelConn.Name))
		}
	case StateSCPFileManager:
		if m.scpManager != nil {
			right = theme.Text(m.scpManager.Destination()) + "  "
		}
	}
	if m.desk.picker != "" && m.state == StateConnectionList {
		title, detail := "Split", m.desk.picker+" · Select host"
		switch m.desk.picker {
		case pickTab:
			title, detail = "New tab", "Select host"
		case pickReplace:
			title, detail = fmt.Sprintf(
				"Replace #%d",
				m.desk.focused().id,
			), "Select host · Current session moves to its own tab"
		}
		left = theme.Chip(title) + "  " + theme.Accent(detail)
	} else if len(m.desk.tabs) > 0 {
		left += theme.Accent("   " + theme.CountLabel(len(m.desk.tabs), "tab", "tabs"))
	}
	if n := m.queue.active(); n > 0 {
		label := theme.CountLabel(n, "job", "jobs")
		if scope := m.keyScope(); scope == hostKeys || scope == fileKeys {
			label = m.keyLabel(scope, "Q") + " " + label
		}
		left += theme.Accent("   " + label)
	}
	if m.width < 48 {
		right = ""
	}
	if m.width >= 48 {
		right = theme.Accent(
			"F8",
		) + theme.Muted(
			fmt.Sprintf(" Inbox %d   ", len(m.alerts.items)),
		) + right
	}
	return theme.Between(left, right, m.width)
}

// View renders the current state within the assigned terminal cells.
func (m *Model) View() string {
	w, h := m.width, m.height
	if h <= 1 {
		return theme.Frame(m.header(), w, h)
	}
	var body string
	switch {
	case m.challenge != nil:
		body = m.challenge.view(w, h-2)
	case m.alerts.open:
		body = m.historyView()
	case m.connectionTest != nil:
		body = m.connectionTest.view(w, h-2)
	case m.upstreamMenu != nil:
		body = m.upstreamMenu.view(w, h-2)
	case m.proxyClients != nil:
		body = m.proxyClients.view(w, h-2)
	case m.inspector != nil:
		body = m.inspector.view(w, h-2)
	case m.listenerPrompt != nil:
		body = m.listenerPrompt.view(w, h-2)
	case m.state == StateBitwardenConfig:
		body = m.bitwardenForm.View()
	case m.tagMenu != nil:
		body = m.tagsView()
	case m.trustEditor != nil:
		body = m.trustEditor.view(w, h-2)
	case m.preferences != nil:
		body = m.settingsView()
	case m.confirmQuit:
		body = theme.Card(
			w,
			h-2,
			"Quit SXT?",
			"Close "+theme.CountLabel(len(m.desk.tabs), "tab", "tabs")+"?   y  Quit    Esc  Stay",
		)
	case m.layouts != nil:
		body = m.layoutView()
	case m.queue.visible:
		body = m.queueView()
	case m.state == StateTunnelOverview:
		body = m.dashboardView()
	case m.state == StateSSHTerminal:
		body = m.shellView()
	case m.palette != nil:
		body = m.actionsView()
	case m.loginPicker != nil:
		body = m.loginPicker.view(w, h-2)
	case m.browserLogin:
		body = theme.Card(w, h-2, "Bitwarden · Single sign-on",
			"Complete sign-in in your browser.\n\nEsc cancels the request in SXT.")
	case m.loading:
		label := "Loading hosts…"
		if m.bitwardenManager != nil {
			label = "Opening Bitwarden…"
		}
		if m.state == StateAddConnection || m.state == StateEditConnection {
			label = "Saving host…"
		}

		body = theme.Card(w, h-2, "Working", theme.Text(label))
	case m.state == StateConnectionList:
		hover := -1
		if m.pointer.hover {
			hover = m.connectionList.HostAt(m.pointer.x, m.pointer.y-1)
		}
		body = m.connectionList.RenderHosts(m.activityLines(), hover)
	default:
		if active := m.getActiveComponent(); active != nil {
			body = active.View()
		}
	}
	footer, _ := m.footer(-1)
	if m.alerts.open && m.alerts.feedback != "" {
		footer = theme.Accent(" "+m.alerts.feedback) + "   " + theme.Muted("Esc  Back")
	}
	parts := []string{m.header()}
	if h > 2 {
		parts = append(parts, theme.Frame(body, w, h-2))
	}
	if !m.alerts.open && m.state == StateSSHTerminal && m.layouts == nil && !m.queue.visible {
		parts = append(parts, theme.Paint(theme.Chrome(theme.Fit(footer, w))))
		return m.withPopup(strings.Join(parts, "\n"))
	}
	return m.withPopup(
		theme.Paint(theme.Chrome(strings.Join(append(parts, theme.Fit(footer, w)), "\n"))),
	)
}

func (m *Model) activityLines() []string {
	var rows []string
	if len(m.desk.tabs) > 0 {
		rows = append(rows, theme.Accent(" Space")+" Resume active tab")
		for i, tab := range m.desk.tabs {
			if i == 6 {
				rows = append(rows, theme.Muted(fmt.Sprintf(" + %d more tabs", len(m.desk.tabs)-i)))
				break
			}
			line := fmt.Sprintf("%d  %s", i+1, theme.Label(tab.panes[tab.active].name))
			if i == m.desk.active {
				rows = append(rows, theme.Accent("› "+line))
			} else {
				rows = append(rows, theme.Text("  "+line))
			}
		}
	}
	if len(m.queue.jobs) > 0 {
		rows = append(
			rows,
			"",
			theme.Accent(" Q")+fmt.Sprintf(" Transfers · %d pending", m.queue.active()),
		)
		for i := len(m.queue.jobs) - 1; i >= max(0, len(m.queue.jobs)-3); i-- {
			j := m.queue.jobs[i]
			rows = append(rows, "  "+theme.Muted(j.status)+"  "+theme.Label(j.job.Name))
		}
	}
	return rows
}
