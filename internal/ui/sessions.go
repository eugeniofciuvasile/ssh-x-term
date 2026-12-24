package ui

import (
	"fmt"
	"slices"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
)

// The component pointer is a unique generation, including after authentication
// retries. Never route a delayed read or handshake by tab index or current focus.
type shellEvent struct {
	owner *components.TerminalComponent
	msg   tea.Msg
}

type pane struct {
	id            int
	term          *components.TerminalComponent
	ref           config.ProfileRef
	name          string
	auth          tea.Msg
	unread        bool
	width, height int
}

type shellTab struct {
	panes               []*pane
	active              int
	stacked, grid, zoom bool
}

type sessions struct {
	list       *paneList
	tabs       []*shellTab
	active     int
	picker     string
	nextID     int
	tiles      bool
	command    string
	help       bool
	helpOffset int
}

func (s *sessions) current() *shellTab {
	if s.active < 0 || s.active >= len(s.tabs) {
		return nil
	}
	return s.tabs[s.active]
}

func (s *sessions) focused() *pane {
	if tab := s.current(); tab != nil {
		return tab.panes[tab.active]
	}
	return nil
}

func (s *sessions) find(t *components.TerminalComponent) *pane {
	for _, tab := range s.tabs {
		for _, p := range tab.panes {
			if p.term == t {
				return p
			}
		}
	}
	return nil
}

func (s *sessions) close() {
	for _, t := range s.tabs {
		for _, p := range t.panes {
			p.term.Close()
		}
	}
}

func newPane(c config.SSHConnection, source string) *pane {
	if c.OneTime {
		source = "once"
	}
	return &pane{
		term: components.NewTerminalComponent(c),
		name: c.Name,
		ref:  config.ProfileRef{Source: source, ID: c.WorkspaceID()},
	}
}

func (p *pane) send(msg tea.Msg) tea.Cmd {
	owner := p.term
	_, cmd := owner.Update(msg)
	if cmd == nil {
		return nil
	}
	return func() tea.Msg { return shellEvent{owner, cmd()} }
}

type rect struct{ x, y, w, h int }

func (m *Model) resizeTab(tab *shellTab) tea.Cmd {
	var cmds []tea.Cmd
	bounds := tab.geometry(m.width, m.listHeight())
	for i, p := range tab.panes {
		if p.id == 0 {
			m.desk.nextID++
			p.id = m.desk.nextID
		}
		r := bounds[i]
		if r.w == 0 {
			if p.width > 0 {
				continue
			}
			// Restored hidden panes still need initial PTY dimensions.
			r.w, r.h = m.width, m.listHeight()
		}
		w, h := max(1, r.w-2), max(2, r.h-2)
		if p.width == w && p.height == h {
			continue
		}
		p.width, p.height = w, h
		cmds = append(cmds, p.send(tea.WindowSizeMsg{Width: w, Height: h}))
	}
	return tea.Batch(cmds...)
}

func (m *Model) showTab(index int) tea.Cmd {
	if index < 0 || index >= len(m.desk.tabs) {
		return nil
	}
	if old := m.desk.current(); old != nil {
		for _, p := range old.panes {
			p.term.ClearPrefix()
		}
	}
	m.desk.active = index
	m.desk.picker = ""
	m.state = StateSSHTerminal
	p := m.desk.focused()
	p.unread = false
	cmd := m.resizeTab(m.desk.current())
	if p.auth != nil && !m.desk.managing() {
		_, prompt := m.update(p.auth)
		return tea.Batch(cmd, prompt)
	}
	return cmd
}

func (m *Model) addShell(c config.SSHConnection) tea.Cmd {
	source := "local"
	if m.inVault() {
		source = "vault"
	}
	p := newPane(c, source)
	tab := m.desk.current()
	if tab != nil {
		switch m.desk.picker {
		case pickColumns, pickRows:
			if len(tab.panes) >= config.MaxWorkspacePanes {
				m.problem("Shell", "This tab is full. Open a new tab instead.")
				return nil
			}
			tab.active++
			tab.panes = slices.Insert(tab.panes, tab.active, p)
			tab.setLayout(m.desk.picker)
			return m.showTab(m.desk.active)
		case pickReplace:
			old := tab.panes[tab.active]
			tab.panes[tab.active] = p
			// Preserve the original session even if the new handshake fails.
			m.desk.tabs = append(m.desk.tabs, &shellTab{panes: []*pane{old}})
			return m.showTab(m.desk.active)
		}
	}
	m.desk.tabs = append(m.desk.tabs, &shellTab{panes: []*pane{p}})
	return m.showTab(len(m.desk.tabs) - 1)
}

func (m *Model) closePane() tea.Cmd {
	tab := m.desk.current()
	if tab == nil {
		return nil
	}
	tab.panes[tab.active].term.Close()
	tab.panes = slices.Delete(tab.panes, tab.active, tab.active+1)
	tab.active, tab.zoom = max(0, min(tab.active, len(tab.panes)-1)), false
	if len(tab.panes) == 0 {
		m.desk.tabs = slices.Delete(m.desk.tabs, m.desk.active, m.desk.active+1)
	}
	if len(m.desk.tabs) == 0 {
		m.desk.active = 0
		m.state = StateConnectionList
		m.connectionList.Reset()
		return nil
	}
	return m.showTab(min(m.desk.active, len(m.desk.tabs)-1))
}

func (m *Model) onShell(event shellEvent) tea.Cmd {
	p := m.desk.find(event.owner)
	if p == nil {
		if result, ok := event.msg.(components.SSHSessionMsg); ok && result.Session != nil {
			result.Session.Close()
		}
		return nil
	}
	foreground := !m.desk.managing() && m.state == StateSSHTerminal && p == m.desk.focused() &&
		m.layouts == nil &&
		!m.queue.visible &&
		!m.alerts.open
	switch result := event.msg.(type) {
	case components.SSHSessionMsg:
		if result.Error != nil {
			m.connectionProblem("SSH", p.name+" · ", result.Error)
		}
	case components.SSHErrorMsg:
		if result.Err != nil && result.Err.Error() != "session closed" {
			m.problem("SSH", p.name+" · "+result.Err.Error())
		}
	}
	switch event.msg.(type) {
	case components.SSHPasswordRequiredMsg, components.SSHPassphraseRequiredMsg:
		p.auth = event.msg
		if foreground {
			return m.showTab(m.desk.active)
		}
		p.unread = true
		return nil
	case components.SSHOutputMsg, components.SSHErrorMsg:
		p.unread = !foreground
	}
	return p.send(event.msg)
}

const (
	pickColumns = "side by side"
	pickRows    = "stacked"
	pickGrid    = "grid"
	pickTab     = "new tab"
	pickReplace = "replace"
)

func (m *Model) splitPicker(direction string) {
	tab := m.desk.current()
	if tab == nil {
		return
	}
	if (direction == pickColumns || direction == pickRows) &&
		len(tab.panes) >= config.MaxWorkspacePanes {
		m.problem(
			"Shell",
			fmt.Sprintf("This tab has %d panes. Open a new tab instead.", config.MaxWorkspacePanes),
		)
		return
	}
	m.desk.exitMode()
	m.desk.picker = direction
	m.state = StateConnectionList
}
