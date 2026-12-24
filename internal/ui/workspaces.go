package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

type layoutMenu struct {
	store   *config.Workspaces
	index   int
	input   *textinput.Model
	confirm string
}

func (m *Model) openWorkspaces() {
	store, err := config.LoadWorkspaces()
	if err != nil {
		m.problem("Workspaces", err.Error())
		return
	}
	m.layouts = &layoutMenu{store: store}
}

func (s *sessions) layout(name string) config.Workspace {
	l := config.Workspace{Name: name, Active: s.active}
	for _, t := range s.tabs {
		tab := config.LayoutTab{Active: t.active, Stacked: t.stacked, Grid: t.grid}
		for _, p := range t.panes {
			tab.Panes = append(tab.Panes, p.ref)
		}
		l.Tabs = append(l.Tabs, tab)
	}
	return l
}

// Resolve the complete layout before dialing anything. A missing vault profile
// must never fall back to a local profile with the same ID.
func (m *Model) resolveLayout(l config.Workspace) ([]*shellTab, error) {
	if err := l.Validate(); err != nil {
		return nil, err
	}
	profiles := map[config.ProfileRef]config.SSHConnection{}
	add := func(source string, backend config.Storage) {
		for _, c := range backend.ListConnections() {
			profiles[config.ProfileRef{Source: source, ID: c.WorkspaceID()}] = c
		}
	}
	if m.sshConfigManager != nil {
		add("local", m.sshConfigManager)
	}
	if m.inVault() {
		add("vault", m.bitwardenManager)
	}
	var tabs []*shellTab
	for _, saved := range l.Tabs {
		tab := &shellTab{stacked: saved.Stacked, grid: saved.Grid, active: saved.Active}
		for _, ref := range saved.Panes {
			c, ok := profiles[ref]
			if !ok {
				return nil, fmt.Errorf(
					"missing %s profile · load its source before restoring",
					ref.Source,
				)
			}
			if c.Options != nil && len(c.Options.Blocked) > 0 {
				return nil, fmt.Errorf("%s is blocked by SSH settings", c.Name)
			}
			tab.panes = append(tab.panes, newPane(c, ref.Source))
		}
		tabs = append(tabs, tab)
	}
	return tabs, nil
}

func (m *Model) restoreLayout(l config.Workspace) tea.Cmd {
	tabs, err := m.resolveLayout(l)
	if err != nil {
		m.problem("Workspaces", err.Error())
		return nil
	}
	m.layouts = nil
	start := len(m.desk.tabs)
	m.desk.tabs = append(m.desk.tabs, tabs...)
	cmds := []tea.Cmd{m.showTab(start + l.Active)}
	for _, tab := range tabs {
		cmds = append(cmds, m.resizeTab(tab))
	}
	return tea.Batch(cmds...)
}

func (m *Model) layoutKey(k tea.KeyMsg) tea.Cmd {
	menu := m.layouts
	n := len(menu.store.Layouts)
	if menu.input != nil {
		switch k.Type {
		case tea.KeyEsc:
			menu.input = nil
		case tea.KeyEnter:
			name := strings.TrimSpace(menu.input.Value())
			if name == "" {
				return nil
			}
			if err := menu.store.Add(m.desk.layout(name)); err != nil {
				m.problem("Workspaces", err.Error())
				return nil
			}
			menu.input = nil
			m.success("Workspaces", "Saved "+name)
			menu.index = n
		default:
			var cmd tea.Cmd
			*menu.input, cmd = menu.input.Update(k)
			return cmd
		}
		return nil
	}
	if menu.confirm != "" {
		action := menu.confirm
		menu.confirm = ""
		if k.String() != "y" {
			return nil
		}
		if action == "restore" {
			return m.restoreLayout(menu.store.Layouts[menu.index])
		}
		if err := menu.store.Delete(menu.index); err != nil {
			m.problem("Workspaces", err.Error())
		} else {
			m.success("Workspaces", "Layout removed")
		}
		menu.index = max(0, min(menu.index, len(menu.store.Layouts)-1))
		return nil
	}
	switch k.String() {
	case "esc", "w", "q":
		m.layouts = nil
	case "up", "k":
		menu.index = max(0, menu.index-1)
	case "down", "j":
		menu.index = max(0, min(n-1, menu.index+1))
	case "n":
		if len(m.desk.tabs) == 0 {
			m.problem("Workspaces", "Open a shell before saving a layout")
			return nil
		}
		in := textinput.New()
		in.CharLimit = 60
		in.Width = min(45, max(5, m.width-16))
		in.Placeholder = "Workspace name"
		menu.input = &in
		return in.Focus()
	case "enter", "d":
		if n == 0 {
			return nil
		}
		menu.confirm = "restore"
		if k.String() == "d" {
			menu.confirm = "delete"
		}
	}
	return nil
}

func (m *Model) layoutView() string {
	menu := m.layouts
	if menu.input != nil {
		return theme.Card(
			m.width,
			m.listHeight(),
			"Save current workspace",
			"\n"+menu.input.View()+"\n\n"+theme.Muted(
				"Only profile IDs, splits and focus are saved.",
			),
		)
	}
	w, h := m.width, m.listHeight()
	rows := []string{theme.Muted("  Saved layouts · n saves the current tabs"), ""}
	items := menu.store.Layouts
	size := max(1, h-9)
	start := max(0, menu.index-size+1)
	for i := start; i < min(start+size, len(items)); i++ {
		l := items[i]
		n := 0
		for _, t := range l.Tabs {
			n += len(t.Panes)
		}
		line := theme.Between(
			theme.Label(l.Name),
			theme.CountLabel(
				len(l.Tabs),
				"tab",
				"tabs",
			)+"   "+theme.CountLabel(
				n,
				"shell",
				"shells",
			)+"  ",
			w-5,
		)
		if i == menu.index {
			line = theme.Selection("› "+line, w-2)
		} else {
			line = theme.Text("  " + line)
		}
		rows = append(rows, line)
	}
	if len(items) == 0 {
		rows = append(rows, "  No saved workspaces yet.")
	}
	if menu.confirm == "delete" {
		rows = append(
			rows,
			"",
			theme.Ink(theme.P.Error).Render("Delete this saved layout?  y / Esc"),
		)
	}
	if menu.confirm == "restore" {
		rows = append(
			rows,
			"",
			theme.Accent(" Open fresh shells alongside existing tabs?  y / Esc"),
		)
		tabs, err := m.resolveLayout(items[menu.index])
		if err != nil {
			rows = append(rows, theme.Muted(" "+err.Error()))
		} else {
			for _, tab := range tabs {
				names := []string{}
				for _, p := range tab.panes {
					names = append(names, theme.Label(p.name))
				}
				rows = append(rows, "  "+strings.Join(names, "  +  "))
			}
		}
	}
	return theme.Panel(w, h, "Workspaces", "", strings.Join(rows, "\n"), true)
}
