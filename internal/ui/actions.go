package ui

import (
	"fmt"
	"strings"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

type actionMenu struct {
	query string
	index int
}

func newActionMenu() *actionMenu { return &actionMenu{} }

func (m *Model) filteredActions() []action {
	var out []action
	for _, a := range m.actions() {
		if strings.Contains(
			strings.ToLower(a.name+" "+m.keyLabel(hostKeys, a.key)),
			strings.ToLower(m.palette.query),
		) {
			out = append(out, a)
		}
	}
	return out
}

func (m *Model) updateActions(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	menu := m.palette
	items := m.filteredActions()
	switch msg.Type {
	case tea.KeyEsc, tea.KeyCtrlK, tea.KeyCtrlC:
		m.palette = nil
	case tea.KeyUp:
		menu.index = max(0, menu.index-1)
	case tea.KeyDown, tea.KeyTab:
		menu.index = max(0, min(menu.index+1, len(items)-1))
	case tea.KeyBackspace:
		_, size := utf8.DecodeLastRuneInString(menu.query)
		menu.query = menu.query[:len(menu.query)-size]
		menu.index = 0
	case tea.KeyEnter:
		if menu.index >= len(items) {
			return m, nil
		}
		k := items[menu.index].key
		m.palette = nil
		return m.update(actionKey(k))

	case tea.KeySpace, tea.KeyRunes:
		if len(menu.query) < 80 {
			menu.query += msg.String()
		}
		menu.index = 0
	}
	return m, nil
}

type action struct{ key, name string }

func (m *Model) actions() []action {
	source := "Open Bitwarden"
	if m.inVault() {
		source = "Return to local hosts"
	}
	all := []action{
		{"f8", "Notification history"},
		{"f9", "Copy latest notification"},
		{",", "Settings · themes and defaults"},
		{"w", "Saved workspaces"},
		{"Q", "Background transfers"},
		{"/", "Search hosts"},
		{"a", "New connection"},
		{"tab", "Next view · All / Favorites / Pinned"},
		{"b", source},
		{"B", "Reconfigure Bitwarden · server and account"},
		{"ctrl+t", "Change theme · " + theme.P.Name},
	}
	all = append(
		[]action{
			{"#", "Tags · assign, number or filter"},
			{"O", "Sort · manual / tag number / tag name"},
			{"T", "Network Center · tunnels and proxies"},
		},
		all...)
	if m.inVault() {
		all = append([]action{{"L", "Lock Bitwarden in SXT"}}, all...)
	}
	if c := m.connectionList.HighlightedConnection(); c != nil {
		host := []action{
			{"enter", "Connect"},
			{"ctrl+g", "Test SSH connection · diagnostics"},
			{"s", "Browse files with SFTP"},
			{"t", "Manage tunnels"},
			{"ctrl+p", "Upstream proxy · Direct / SOCKS5 / HTTP CONNECT"},
			{"*", "Toggle favorite"},
			{"f", "Toggle pin"},
			{"r", "Rename"},
		}
		host = append(host, action{"H", "Host key verification · fingerprint"})
		if !m.inVault() {
			host = append(host, action{"u", "Connect as · saved logins"})
		}
		if c.Options != nil {
			host = append(host, action{"I", "Inspect SSH settings"})
		}
		host = append(host, action{"e", "Edit connection"})
		remove := "Delete connection"
		if c.Imported {
			remove = "Hide imported connection"
		}
		all = append(host, all...)
		all = append(
			all,
			action{"K", "Move up"},
			action{"J", "Move down"},
			action{"o", "Toggle new window"},
			action{"p", "Credentials"},
			action{"d", remove},
		)
	}
	if len(m.desk.tabs) > 0 {
		all = append(
			all,
			action{" ", "Resume active tab"},
			action{"v", "Split side by side"},
			action{"V", "Split stacked"},
		)
	}
	return append(all, action{"q", "Quit SXT"})
}

func (m *Model) actionsView() string {
	items := m.filteredActions()
	size := max(1, min(11, m.height-10))
	start := min(max(0, m.palette.index-size/2), max(0, len(items)-size))
	width := min(64, max(1, m.width-6))
	rows := []string{theme.Accent("› ") + theme.Text(m.palette.query+"▏"), ""}
	for i := start; i < min(start+size, len(items)); i++ {
		a := items[i]
		line := theme.Between("  "+a.name, m.keyLabel(hostKeys, a.key)+"  ", width)
		if i == m.palette.index {
			line = theme.Selection("›"+line[1:], width)
		} else {
			line = theme.Text(line)
		}
		rows = append(rows, line)
	}
	if len(items) == 0 {
		rows = append(rows, theme.Muted("  No matching actions"))
	}
	return theme.Card(
		m.width,
		m.listHeight(),
		fmt.Sprintf("Actions    %d", len(items)),
		strings.Join(rows, "\n"),
	)
}
