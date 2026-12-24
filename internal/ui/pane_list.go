package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// Keep the pane reference for live status. Actions use its stable ID.
type paneEntry struct {
	*pane
	tab int
}

func (p paneEntry) status() string {
	switch {
	case p.auth != nil:
		return "Login"
	case p.term.Busy():
		return "Opening"
	case p.term.IsSessionClosed():
		return "Closed"
	case p.unread:
		return "Activity"
	default:
		return "Live"
	}
}

type paneList struct {
	entries []paneEntry
	index   int
}

func (m *Model) openPaneList() {
	l := &paneList{}
	s := &m.desk
	for j, t := range s.tabs {
		for _, p := range t.panes {
			if p == s.focused() {
				l.index = len(l.entries)
			}
			l.entries = append(l.entries, paneEntry{p, j + 1})
		}
	}
	s.list = l
}

func (l *paneList) start(h int) int {
	size := max(1, h-3)
	return min(max(0, l.index-size/2), max(0, len(l.entries)-size))
}

func (l *paneList) view(w, h int) string {
	rows := []string{theme.Muted("   ID     TAB   HOST")}
	start := l.start(h)
	for i := start; i < min(start+max(1, h-3), len(l.entries)); i++ {
		p := l.entries[i]
		line := fmt.Sprintf("#%-6d%-6d%s", p.id, p.tab, theme.Label(p.name))
		if w >= 50 {
			line = theme.Between(line, p.status()+"  ", w-4)
		}
		if i == l.index {
			rows = append(rows, theme.Selection("› "+line, w-2))
		} else {
			rows = append(rows, theme.Text("  "+line))
		}
	}
	return theme.Panel(
		w,
		h,
		"Open panes",
		fmt.Sprintf("%d / %d", l.index+1, len(l.entries)),
		strings.Join(rows, "\n"),
		true,
	)
}

func (m *Model) paneListKey(key string) tea.Cmd {
	l := m.desk.list
	switch key {
	case "esc", "p", "q", "ctrl+c":
		m.desk.list = nil
	case "up", "k":
		l.index = max(0, l.index-1)
	case "down", "j":
		l.index = min(len(l.entries)-1, l.index+1)
	case "home":
		l.index = 0
	case "end":
		l.index = len(l.entries) - 1
	case "pgup":
		l.index = max(0, l.index-max(1, m.listHeight()-3))
	case "pgdown":
		l.index = min(len(l.entries)-1, l.index+max(1, m.listHeight()-3))
	case "enter", "s", "J":
		m.desk.list = nil
		return m.paneByID(
			map[string]string{"enter": "pane", "s": "swap", "J": "join"}[key],
			l.entries[l.index].id,
		)
	}
	return nil
}
