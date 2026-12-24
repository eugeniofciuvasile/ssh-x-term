package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

func (m *Model) shellMouse(msg tea.MouseMsg) tea.Cmd {
	if m.desk.command != "" {
		return nil
	}
	if l := m.desk.list; l != nil {
		switch msg.Button {
		case tea.MouseButtonWheelUp:
			return m.paneListKey("up")
		case tea.MouseButtonWheelDown:
			return m.paneListKey("down")
		case tea.MouseButtonLeft:
			idx := l.start(m.listHeight()) + msg.Y - 3
			if msg.Action == tea.MouseActionPress && msg.Y >= 3 && msg.Y < m.height-2 &&
				idx < len(l.entries) {
				l.index = idx
				return m.paneListKey("enter")
			}
		}
		return nil
	}
	if m.desk.help {
		switch msg.Button {
		case tea.MouseButtonWheelUp:
			return m.tileKey(actionKey("up"))
		case tea.MouseButtonWheelDown:
			return m.tileKey(actionKey("down"))
		}
		return nil
	}
	tab := m.desk.current()
	if msg.Y == 0 && msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft &&
		msg.X >= m.tabOffset() {
		start, n, width := m.tabStrip()
		if index := (msg.X - m.tabOffset()) / width; index < n {
			return m.showTab(start + index)
		}
		return nil
	}
	bounds := tab.geometry(m.width, m.listHeight())
	for i, p := range tab.panes {
		r := bounds[i]
		x, y := msg.X-r.x, msg.Y-r.y-1
		if y == 0 && x >= 0 && x < r.w && msg.Button == tea.MouseButtonLeft &&
			msg.Action == tea.MouseActionPress {
			tab.active = i
			return m.showTab(m.desk.active)
		}
		if x <= 0 || x >= r.w-1 || y <= 0 || y >= r.h-1 {
			continue
		}
		if i != tab.active || m.desk.tiles {
			if msg.Action == tea.MouseActionPress {
				tab.active = i
				return m.showTab(m.desk.active)
			}
			return nil
		}
		msg.X, msg.Y = x-1, y
		return p.send(msg)
	}
	return nil
}

func (m *Model) tabMode() string {
	switch {
	case m.desk.list != nil:
		return "PANES"
	case m.desk.help:
		return "HELP"
	case m.desk.command != "":
		return "COMMAND"
	case m.desk.tiles:
		return "TILES"
	default:
		return "SXT"
	}
}

func (m *Model) tabOffset() int { return len(m.tabMode()) + 3 }

func (m *Model) tabStrip() (int, int, int) {
	w := m.width - m.tabOffset()
	n := min(len(m.desk.tabs), max(1, (w-1)/16))
	start := min(max(0, m.desk.active-n/2), len(m.desk.tabs)-n)
	width := max(4, min(29, w/n))
	return start, n, width
}

func (m *Model) tabBar() string {
	w := m.width
	if len(m.desk.tabs) == 0 {
		return ""
	}
	start, n, width := m.tabStrip()
	line := theme.Chip(m.tabMode()) + " "
	for i := start; i < start+n; i++ {
		t := m.desk.tabs[i]
		label := fmt.Sprintf("%d ", i+1)
		if len(t.panes) > 1 {
			label += fmt.Sprintf("×%d ", len(t.panes))
		}
		for _, p := range t.panes {
			if p.unread {
				label += "• "
				break
			}
		}
		label += theme.Label(t.panes[t.active].name)
		if i == m.desk.active {
			line += theme.Chip(theme.Fit(label, width-3)) + " "
		} else {
			line += theme.Muted(theme.Fit(" "+label, width))
		}
	}
	if count := m.queue.active(); count > 0 {
		line += theme.Accent("  " + theme.CountLabel(count, "transfer", "transfers"))
	}
	return theme.Chrome(theme.Fit(line, w))
}

// shellView renders the same row boundaries used for sizing and hit testing.
func (m *Model) shellView() string {
	if m.desk.list != nil {
		return m.desk.list.view(m.width, m.listHeight())
	}
	if m.desk.help {
		return m.tileHelpView()
	}
	tab := m.desk.current()
	w, h := m.width, m.listHeight()
	bounds := tab.geometry(w, h)
	var rows, cells []string
	top := 0
	for i, p := range tab.panes {
		r := bounds[i]
		if r.w == 0 {
			continue
		}
		if r.y != top {
			rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, cells...))
			cells = nil
			top = r.y
		}
		content := p.term.View()
		if p.auth != nil {
			content = theme.Muted("  Focus this pane to authenticate.")
		}
		label := fmt.Sprintf("#%d  %s", p.id, p.name)
		aside := ""
		switch {
		case tab.zoom && len(tab.panes) > 1:
			aside = "Zoom"
		case r.w == w && r.h == h && len(tab.panes) > 1:
			aside = fmt.Sprintf("%d / %d", i+1, len(tab.panes))
		case m.desk.tiles && i == tab.active:
			aside = "Focus"
		case p.unread:
			aside = "•"
		}
		cells = append(cells, theme.Panel(r.w, r.h, label, aside, content, i == tab.active))
	}
	rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, cells...))
	return strings.Join(rows, "\n")
}
