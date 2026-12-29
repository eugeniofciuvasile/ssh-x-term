package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/list"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

func (m *Model) helpPairs() []string {
	hint := func(pairs ...string) []string { return pairs }
	if m.challenge != nil {
		return hint("Enter", "Continue", "Esc", "Cancel authentication")
	}
	if m.alerts.open {
		if review := m.alerts.review; review != nil {
			if review.saving {
				return nil
			}
			if review.change.Unknown() {
				return hint(
					"Tab",
					"Choose",
					"Enter",
					"Select",
					"Esc",
					"Cancel",
					"Y",
					review.action(),
				)
			}
			return hint("Enter", review.action(), "Esc", "Cancel")
		}
		if n := &m.alerts; len(n.items) > 0 && n.items[n.index].change != nil {
			if n.detail {
				return hint("r", "Review key", "y", "Copy", "↑↓", "Scroll", "Esc", "History")
			}
			return hint(
				"r", "Review key", "Enter", "Inspect", "y", "Copy", "Esc", "Close",
				"D", "Clear history",
			)
		}
		if m.alerts.detail {
			return hint("y", "Copy", "↑↓", "Scroll", "Esc", "History", "F8", "Close")
		}
		return hint("Enter", "Inspect", "y", "Copy", "Esc", "Close", "D", "Clear history")
	}
	if m.connectionTest != nil {
		return m.connectionTest.hints()
	}
	if m.upstreamMenu != nil {
		return m.upstreamMenu.hints()
	}
	if m.proxyClients != nil {
		return m.proxyClients.hints()
	}
	if v := m.inspector; v != nil {
		if len(v.pages) > 1 {
			return hint("Esc", "Back", "↑↓", "Scroll", "Tab", "Next hop", "PgUp/PgDn", "Page")
		}
		return hint("Esc", "Back", "↑↓", "Scroll", "PgUp/PgDn", "Page")
	}
	if p := m.listenerPrompt; p != nil {
		if !p.fits(m.width, m.height-2) {
			return hint("Esc", "Cancel")
		}
		if !p.restart.IsZero() {
			return hint("Esc", "Cancel", "y", "Restart")
		}
		return hint("Esc", "Cancel", "y", "Start once")
	}
	if m.state == StateBitwardenConfig {
		return hint(
			"Tab", "Next",
			"Enter", "Choose",
			"Ctrl+S", m.bitwardenForm.Action(),
			"Esc", "Cancel",
		)
	}
	if m.tagMenu != nil {
		if m.tagMenu.input != nil {
			return hint("Enter", "Apply", "Esc", "Cancel")
		}
		actions := hint(
			"Esc", "Cancel", "Space", "Assign", "p", "Primary", "n", "New",
			"r", "Rename", "d", "Delete unused", "K", "Up", "J", "Down",
		)
		if m.tagMenu.actionRow(m.listHeight()) >= m.listHeight()-1 || m.width < 47 {
			return append(m.tagMenu.saveActions(), actions...)
		}
		return actions
	}
	if m.trustEditor != nil {
		if m.trustEditor.confirm {
			return hint("y", "Confirm", "Esc", "Cancel")
		}
		return hint("Tab", "Method", "Enter", "Review", "Esc", "Cancel", "Ctrl+U", "Clear")
	}
	if m.preferences != nil {
		if m.capturing() {
			return hint("Esc", "Cancel binding")
		}
		if m.preferences.shortcuts {
			return hint(
				"Tab", "General", "Space", "Rebind", "Enter", "Save", "Esc", "Cancel",
				"⌫", "Default",
			)
		}
		if m.preferences.index == vaultOption {
			return hint("Enter", "Manage Bitwarden", "Tab", "Shortcuts", "Esc", "Cancel")
		}
		return hint(
			"Tab", "Shortcuts", "Enter", "Save", "B", "Bitwarden",
			"Esc", "Cancel", "↑↓", "Setting", "←→", "Change", "r", "Reset",
		)
	}
	if m.confirmQuit {
		return hint("y", "Quit", "Esc", "Cancel")
	}
	if m.layouts != nil {
		if m.layouts.input != nil {
			return hint("Enter", "Save", "Esc", "Cancel")
		}
		return hint("n", "Save as", "Enter", "Restore", "d", "Delete", "Esc", "Back")
	}
	if m.queue.visible {
		if m.queue.detail {
			return hint("Esc", "Back", "↑↓", "Scroll", "PgUp/PgDn", "Page")
		}
		label := "Pause"
		if len(m.queue.jobs) > 0 && m.queue.jobs[m.queue.index].status == "Paused" {
			label = "Resume"
		}
		return hint(
			"Enter", "Details", "p", label, "c", "Cancel", "Esc", "Back", "↑↓", "Select",
			"d", "Clear finished",
		)
	}
	if m.loading {
		if m.vaultPending {
			return hint("Esc", "Cancel vault request")
		}
		return hint("Ctrl+C", "Quit")
	}
	if m.palette != nil {
		return hint("↑↓", "Choose", "Enter", "Run", "Esc", "Close")
	}
	switch m.state {
	case StateConnectionList:
		cl := m.connectionList
		if p := m.loginPicker; p != nil {
			if p.removing {
				return hint("y", "Remove", "Esc", "Keep")
			}
			return hint(
				"Enter", "SSH", "Ctrl+F", "Files", "Esc", "Back", "↑↓", "Logins",
				"Tab", "Field", "Ctrl+S", "Save",
			)
		}
		if cl.IsShowingPasswordModal() {
			return hint("v", "Reveal / hide", "c", "Copy", "Esc", "Close")
		}
		if cl.IsShowingRenameModal() {
			return hint("Enter", "Save", "Esc", "Cancel")
		}
		if cl.IsShowingDeleteConfirm() {
			return hint("Esc", "Cancel")
		}
		if cl.List().FilterState() == list.Filtering {
			return hint("Enter", "Connect", "↑↓", "Select", "Esc", "Clear")
		}
		if m.desk.picker != "" {
			label := "Open split"
			if m.desk.picker == pickTab {
				label = "Open tab"
			} else if m.desk.picker == pickReplace {
				label = "Replace and keep old tab"
			}
			return hint("Enter", label, "/", "Search", "Esc", "Cancel")
		}
		if len(m.desk.tabs) > 0 {
			target := "New tab"
			if m.settings.NewWindow && !m.inVault() {
				target = "Window"
			}
			return hint(
				"Enter", target, "Space", "Resume", "v", "Split", "T", "Network", "w", "Layouts",
				"Ctrl+G", "Test", "Q", "Queue", "?", "Actions", "/", "Search",
			)
		}
		return hint(
			"Enter", "Connect", "/", "Search", "?", "Actions", "s", "Files",
			"t", "Tunnels", "Ctrl+G", "Test", "Ctrl+P", "Proxy", "T", "Network", "w", "Layouts",
			"Q", "Queue", "*", "Star", "f", "Pin",
			"a", "New", "Ctrl+T", "Theme", "q", "Quit",
		)
	case StateTunnelOverview:
		if recovery := m.recoveryHints(); recovery != nil {
			return recovery
		}
		switch m.dashboard.Page() {
		case components.GatewaysPage:
			return hint("Ctrl+G", "Test SSH", "Ctrl+P", "Upstream",
				"↑↓", "Route", "←→", "Views", "Esc", "Hosts")
		case components.ProxiesPage:
			return hint("Ctrl+L", "Clients", "p", "Pause / resume",
				"Space", "Toggle", "a", "New proxy",
				"e", "Edit", "Ctrl+D", "Duplicate", "R", "Restart", "Esc", "Hosts")
		}
		pairs := hint("Space", "Toggle", "g", "Topology", "Tab", "Charts")
		if key, _ := m.selectedProxy(); key != "" {
			pairs = append(pairs, "Ctrl+L", "Clients")
		}
		return append(pairs, "V", "Service", "r", "Plan", "Enter", "Manage",
			"e", "Edit", "R", "Restart",
			"Ctrl+D", "Duplicate", "Esc", "Hosts")
	case StateTunnelManager:
		if m.tunnelManager.Confirming() {
			return hint("y", "Remove", "Esc", "Cancel")
		}
		if recovery := m.recoveryHints(); recovery != nil {
			return recovery
		}
		pairs := hint("Space", "Toggle")
		if key, _ := m.selectedProxy(); key != "" {
			pairs = append(pairs, "Ctrl+L", "Clients")
		}
		pairs = append(pairs, "r", "Plan route", "Ctrl+P", "SOCKS5")
		if _, ok := m.tunnelManager.ProxyAddress(); ok {
			pairs = append(pairs, "Ctrl+Y", "Copy address")
		}
		return append(pairs, "T", "Network", "g", "Topology", "a", "New", "e", "Edit",
			"d", "Delete", "Esc", "Hosts")
	case StateTunnelGraph:
		if recovery := m.recoveryHints(); recovery != nil {
			return recovery
		}
		pairs := hint("Space", "Toggle", "←→", "Switch", "V", "Service",
			"x", "Inspect", "Esc", "Back")
		if m.tunnelGraph != nil && m.tunnelGraph.CanRotate() {
			pairs = append(pairs, "[ ]", "Rotate")
		}
		return append(pairs, "f", "Freeze", "m", "Format", "y", "Copy")
	case StateAddTunnel, StateEditTunnel:
		if m.tunnelForm.PickingRoute() {
			return hint("Enter", "Choose", "/", "Search", "Backspace", "Back",
				"Esc", "Cancel", "↑↓", "Select")
		}
		if access := m.tunnelForm.ProxyAccessHints(); access != nil {
			return access
		}
		return hint(
			"Tab", "Next", "Ctrl+R", "Plan route", "Ctrl+S", "Save",
			"Ctrl+E", "Reconnect", "Ctrl+T", "Type", "Ctrl+A", "Auto-start", "Esc", "Back",
		)
	case StateSSHTerminal:
		if m.desk.list != nil {
			return hint(
				"Enter", "Focus", "s", "Swap", "J", "Join here", "Esc", "Back",
				"↑↓", "Select",
			)
		}
		if m.desk.help {
			return hint("Esc", "Back", "j", "Down", "k", "Up", ":", "Command")
		}
		if m.desk.tiles {
			return hint(
				"Esc", "Shell", "hjkl", "Focus", "HJKL", "Move", "p", "Panes",
				"|", "Columns", "-", "Rows", "=", "Grid", ":", "Command", "?", "Help",
			)
		}
		term := m.desk.focused().term
		prefix := m.shellPrefixLabel()
		if term.PrefixActive() {
			return hint(
				"m", "Tiles", "p", "Panes", ":", "Command", "?", "Help",
				"t", "New tab", "h", "Hosts", "v", "Split", "s", "Stack",
				"i", "History", "Tab", "Pane", "1–9", "Tab", "r", "Replace",
				"x", "Close", "z", "Zoom",
			)
		}
		if term.HostKeyChange() != nil {
			return hint(
				"r", "Review host key", "h", "Hosts", "Esc", "Close pane",
				prefix, "Actions",
			)
		}
		if term.IsSessionClosed() {
			return hint("h", "Hosts", "Esc", "Close pane", prefix, "Actions")
		}
		if term.Busy() {
			return hint("Esc", "Cancel connection", prefix, "Actions")
		}
		return hint(
			prefix, "Actions",
			prefix+" "+m.keyLabel(shellKeys, "h"), "Hosts",
			prefix+" "+m.keyLabel(shellKeys, "x"), "Close",
			"PgUp/Dn", "Scroll",
		)
	case StateSCPFileManager:
		return m.scpManager.HintPairs()
	case StateBitwardenLogin:
		return hint(
			"Enter",
			"Continue",
			"Ctrl+O",
			"Browser SSO",
			"Ctrl+R",
			"Reconfigure",
			"Esc",
			"Local",
		)
	case StateBitwardenUnlock:
		return hint("Enter", "Continue", "Ctrl+R", "Reconfigure", "Esc", "Local")
	case StateOrganizationSelect:
		return hint(
			"o", "Personal vault", "Enter", "Organization",
			"Ctrl+R", "Reconfigure", "/", "Search", "Esc", "Local",
		)
	case StateCollectionSelect:
		return hint("Enter", "Collection", "Ctrl+R", "Reconfigure", "/", "Search", "Esc", "Back")
	case StateAddConnection, StateEditConnection:
		if m.connectionForm != nil && m.connectionForm.Review() != nil {
			return hint("Tab", "Choose", "Enter", "Select", "Esc", "Back", "Y", "Back up and apply")
		}
		if m.connectionForm != nil && m.connectionForm.PickingIdentity() {
			return hint("↑↓", "Browse", "Enter", "Choose key", "Ctrl+U", "Clear", "Esc", "Back")
		}
		return hint(
			"Tab", "Next", "Ctrl+P", "Method", "Ctrl+U", "Clear",
			"Ctrl+S", "Save", "Esc", "Cancel",
		)
	default:
		return hint("Enter", "Continue", "Tab", "Next", "Esc", "Back")
	}
}

// footer renders and hit-tests the same row. The key returned is canonical,
// so mouse actions never depend on the user's keyboard layout.
func (m *Model) footer(hit int) (string, string) {
	if m.state == StateSSHTerminal && !m.alerts.open && m.desk.command != "" {
		if m.desk.command == "g" {
			return theme.Fit(
				" "+theme.Accent("g")+"  t Next tab   T Previous tab   Esc Back",
				m.width,
			), ""
		}
		return theme.Between(
			theme.Accent(" "+m.desk.command+"▏"),
			theme.Muted("Enter Run   Esc Cancel "),
			m.width,
		), ""
	}
	pairs := m.helpPairs()
	display := append([]string(nil), pairs...)
	scope := m.keyScope()
	for i := 0; i < len(display); i += 2 {
		k := display[i]
		if strings.HasPrefix(k, "Ctrl+") {
			k = strings.ToLower(k)
		}
		if remapped := m.keyLabel(scope, k); remapped != k {
			display[i] = remapped
		}
	}
	hover := -1
	if m.pointer.hover && m.pointer.y == m.height-1 {
		hover = m.pointer.x
	}
	row, index := theme.HintBar(m.width, display, hover, hit)
	if index < 0 {
		return row, ""
	}
	k := pairs[index]
	if len(k) > 1 && !strings.HasPrefix(k, m.shellPrefixLabel()+" ") {
		k = strings.ToLower(k)
	}
	if k == "space" {
		k = " "
	}
	if k == "⌫" {
		k = "backspace"
	}
	return row, k
}
