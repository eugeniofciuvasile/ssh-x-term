package ui

import (
	"fmt"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// The command line recognizes only workspace operations. It never evaluates
// command strings locally or writes them to the selected SSH channel.
func (m *Model) commandKey(k tea.KeyMsg) tea.Cmd {
	s := &m.desk
	if s.command == "g" {
		s.command = ""
		if k.String() == "t" || k.String() == "T" {
			return m.shellAction("g" + k.String())
		}
		return nil
	}
	switch k.Type {
	case tea.KeyEsc, tea.KeyCtrlC:
		s.command = ""
	case tea.KeyCtrlU:
		s.command = ":"
	case tea.KeyBackspace:
		s.command = s.command[:len(s.command)-1]
	case tea.KeyEnter:
		line := s.command[1:]
		s.command = ""
		return m.runShellCommand(line)
	case tea.KeySpace, tea.KeyRunes:
		text := k.String()
		if len(s.command)+len(text) <= 60 &&
			strings.IndexFunc(text, func(r rune) bool { return r < 32 || r > 126 }) < 0 {
			s.command += text
		}
	}
	return nil
}

var commandActions = map[string]string{
	"vsp":         "v",
	"vs":          "v",
	"vsplit":      "v",
	"sp":          "s",
	"split":       "s",
	"tabnew":      "t",
	"tabe":        "t",
	"replace":     "r",
	"tabnext":     "]",
	"tn":          "]",
	"tabn":        "]",
	"tabprevious": "[",
	"tp":          "[",
	"tabp":        "[",
	"detach":      "d",
	"grid":        "=",
	"rows":        "-",
	"columns":     "|",
	"zoom":        "z",
	"close":       "x",
	"q":           "x",
	"hosts":       "h",
	"help":        "?",
	"tiles":       "m",
	"workspaces":  "w",
}

func (m *Model) runShellCommand(line string) tea.Cmd {
	args := strings.Fields(line)
	if len(args) == 0 {
		return nil
	}
	s := &m.desk
	action := args[0]
	if len(args) == 1 {
		if key, ok := commandActions[action]; ok {
			return m.shellAction(key)
		}
		if action == "ls" || action == "tabs" {
			m.openPaneList()
			return nil
		}
		if n, err := strconv.Atoi(action); err == nil && n > 0 {
			return m.selectTab(n - 1)
		}
	}
	if len(args) == 2 {
		n, err := strconv.Atoi(strings.TrimPrefix(args[1], "#"))
		if err == nil && n > 0 {
			switch action {
			case "tab", "tabnext", "tn":
				return m.selectTab(n - 1)
			case "tabmove", "tabm":
				return m.moveTab(n - 1)
			case "pane", "b", "buffer", "swap", "join":
				return m.paneByID(action, n)
			case "move":
				if n <= len(s.tabs) {
					return m.transferPane(s.current(), s.current().active, s.tabs[n-1])
				}
			}
		}
	}
	m.problem("Workspace", "Unknown command or invalid number. Use :help to see commands.")
	return nil
}

// Prefix shortcuts use the current bindings. Tile mode has a fixed keymap.
func (m *Model) tileHelpRows() []string {
	var rows []string
	title := func(label string) { rows = append(rows, theme.Accent("  "+label)) }
	line := func(keys, description string) {
		n := min(19, max(12, m.width/3))
		if len(keys) > n-2 || m.width < 42 {
			rows = append(rows, "  "+theme.Text(keys), "    "+theme.Muted(description))
			return
		}
		rows = append(rows, "  "+theme.Text(theme.Fit(keys, n))+theme.Muted(description))
	}
	prefix := func(keys, description string) {
		for _, k := range strings.Fields(keys) {
			keys = strings.Replace(keys, k, m.keyLabel(shellKeys, k), 1)
		}
		line(keys, description)
	}
	title("AFTER THE PREFIX")
	prefix("m", "Tile mode · Enter or Esc returns to shell")
	prefix("p", "List panes · Enter focuses, s swaps, J joins")
	prefix("t r", "New tab / replace and keep the old shell")
	prefix("v s", "Add a column / row using the host picker")
	line("Tab  Shift+Tab", "Next / previous pane")
	line("1–9  [ ]", "Select tab / previous / next")
	line("gt  gT", "Next / previous tab")
	prefix("< >", "Move the tab left / right")
	prefix("h w x", "Hosts / workspaces / close pane")
	title("TILE MODE")
	line("h j k l", "Focus left / down / up / right")
	line("H J K L", "Swap with the adjacent pane")
	line("|  -  =", "Columns / rows / grid")
	line("z  d", "Zoom / detach to a new tab")
	title("COMMANDS    " + m.keyLabel(shellKeys, ":") + " then Enter")
	line(":pane ID", "Focus a pane by its #ID")
	line(":swap ID", "Exchange places with a pane")
	line(":join ID", "Bring a pane into this tab")
	line(":move N", "Send this pane to tab N")
	line(":tab N", "Select tab N")
	line(":tabmove N", "Reorder current tab")
	line(":ls", "List panes and IDs")
	line(
		":tabnew  :vsplit  :split  :replace  :close",
		":columns  :rows  :grid  :zoom  :detach  :hosts",
	)
	return rows
}

func (m *Model) tileHelpLimit() int {
	return max(0, len(m.tileHelpRows())-max(1, m.listHeight()-2))
}

func (m *Model) tileHelpView() string {
	w, h := m.width, m.listHeight()
	rows := m.tileHelpRows()
	start := min(m.desk.helpOffset, max(0, len(rows)-max(1, h-2)))
	return theme.Panel(
		w,
		h,
		"Workspace commands",
		fmt.Sprintf("%d / %d", start+1, len(rows)),
		strings.Join(rows[start:], "\n"),
		true,
	)
}
