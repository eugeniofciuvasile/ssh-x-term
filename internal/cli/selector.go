package cli

import (
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// SelectorModel tracks the cursor and filter for the compact launcher.
type SelectorModel struct {
	tags            *config.HostTags
	connections     []config.SSHConnection
	filteredIndices []int
	cursor          int
	filter          string
	choice          *config.SSHConnection
	quitting        bool
	width           int
	height          int
}

// NewSelector creates a quick picker using the same display order as Hosts.
func NewSelector(connections []config.SSHConnection) *SelectorModel {
	if settings, err := config.LoadSettings(); err == nil {
		if v := os.Getenv("SXT_THEME"); v != "" {
			settings.Theme = v
		}
		if v := os.Getenv("SXT_GLYPHS"); v != "" {
			settings.Glyphs = v
		}
		theme.Configure(settings.Theme, settings.Glyphs, settings.ReducedMotion)
	}
	indices := make([]int, len(connections))
	for i := range indices {
		indices[i] = i
	}

	ordered := config.SortedConnections(connections)
	tags, _ := config.LoadHostTags()
	tags.Group(ordered)
	return &SelectorModel{
		tags:            tags,
		connections:     ordered,
		filteredIndices: indices,
		cursor:          0,
		filter:          "",
		width:           80,
		height:          20,
	}
}

// Init returns the initial Bubble Tea command for this component.
func (m *SelectorModel) Init() tea.Cmd {
	return nil
}

// Update handles a Bubble Tea event and returns any follow-up command.
func (m *SelectorModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC, tea.KeyEsc:
			m.quitting = true
			return m, tea.Quit

		case tea.KeyEnter:
			if len(m.filteredIndices) > 0 && m.cursor < len(m.filteredIndices) {
				idx := m.filteredIndices[m.cursor]
				m.choice = &m.connections[idx]
			}
			return m, tea.Quit

		case tea.KeyUp:
			if m.cursor > 0 {
				m.cursor--
			}

		case tea.KeyDown:
			if m.cursor < len(m.filteredIndices)-1 {
				m.cursor++
			}

		case tea.KeyBackspace, tea.KeyDelete:
			if len(m.filter) > 0 {
				_, size := utf8.DecodeLastRuneInString(m.filter)
				m.filter = m.filter[:len(m.filter)-size]
				m.updateFilter()
			}

		case tea.KeyRunes, tea.KeySpace:
			// Add character to filter
			if msg.Type == tea.KeySpace {
				m.filter += " "
			} else if len(msg.Runes) > 0 {
				m.filter += string(msg.Runes)
			}
			m.updateFilter()
		}
	}

	return m, nil
}

func (m *SelectorModel) updateFilter() {
	m.cursor = 0
	if m.filter == "" {
		// No filter, show all
		m.filteredIndices = make([]int, len(m.connections))
		for i := range m.filteredIndices {
			m.filteredIndices[i] = i
		}
		return
	}

	// Match the same profile fields and tag labels as Hosts.
	filterLower := strings.ToLower(m.filter)
	m.filteredIndices = []int{}
	for i, conn := range m.connections {
		if strings.Contains(strings.ToLower(conn.Name), filterLower) ||
			strings.Contains(strings.ToLower(conn.Host), filterLower) ||
			strings.Contains(strings.ToLower(conn.HostPattern), filterLower) ||
			strings.Contains(strings.ToLower(conn.Username), filterLower) ||
			strings.Contains(strings.ToLower(strings.Join(m.tags.For(conn), " ")), filterLower) {
			m.filteredIndices = append(m.filteredIndices, i)
		}
	}
}

// View renders the current state within the assigned terminal cells.
func (m *SelectorModel) View() string {
	if m.choice != nil || m.quitting {
		return ""
	}

	w := max(1, m.width-1)
	n := len(m.filteredIndices)
	start := max(0, m.cursor-min(10, max(1, m.height-6))+1)
	rows := []string{
		theme.Between(
			theme.Chip("SXT")+"  "+theme.Accent("Quick connect"),
			theme.Muted(fmt.Sprintf("%d hosts ", n)),
			w,
		),
		theme.Clip(" "+theme.Muted("Search  ")+theme.Text(theme.Label(m.filter)+"▏"), w),
		theme.Rule(w),
	}
	for i := start; i < min(start+min(10, max(1, m.height-6)), n); i++ {
		c := m.connections[m.filteredIndices[i]]
		name := theme.Label(c.Name)
		if c.Pinned {
			name = "↑ " + name
		}
		if c.Favorite {
			name = "★ " + name
		}
		if c.Options != nil && len(c.Options.Blocked) > 0 {
			name = "! " + name
		}
		if labels := m.tags.For(c); len(labels) > 0 {
			name += fmt.Sprintf("  ·  #%d %s", m.tags.Number(labels[0]), theme.Label(labels[0]))
		}
		host := theme.Label(fmt.Sprintf("%s@%s:%d", c.Username, c.Host, c.Port))
		row := theme.Between(name, host+" ", max(0, w-2))
		if i == m.cursor {
			rows = append(rows, theme.Selection("› "+row, w))
		} else {
			rows = append(rows, theme.Text("  "+row))
		}
	}
	if n == 0 {
		rows = append(rows, theme.Muted("  No matches"))
	}
	rows = append(rows, theme.Hints(w, "↑↓", "Select", "Enter", "Connect", "Esc", "Cancel"))
	return theme.Paint(theme.Chrome(strings.Join(rows, "\n")))
}

// Choice returns the confirmed profile, or nil if selection was canceled.
func (m *SelectorModel) Choice() *config.SSHConnection {
	return m.choice
}
