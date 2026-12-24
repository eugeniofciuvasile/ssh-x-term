package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

func (m *Model) shellKey(k tea.KeyMsg) tea.Cmd {
	p := m.desk.focused()
	if m.desk.managing() {
		return m.tileKey(k)
	}
	if !k.Paste && k.Type != tea.KeyRunes && k.Type != tea.KeyCtrlCloseBracket &&
		strings.EqualFold(k.String(), m.shellPrefixLabel()) {
		if p.term.PrefixActive() {
			p.term.ClearPrefix()
			return p.send(k) // Double the alternate prefix to send it to the remote application.
		}
		return p.send(tea.KeyMsg{Type: tea.KeyCtrlCloseBracket})
	}
	if !k.Paste && !p.term.PrefixActive() && p.term.IsSessionClosed() {
		switch k.String() {
		case "h":
			m.state = StateConnectionList
			return nil
		case "r":
			if change := p.term.HostKeyChange(); change != nil {
				m.reviewHostKey(change, p.term)
			} else {
				m.problem(
					"SSH",
					"No host key update is available for this error. Open History for details.",
				)
			}
			return nil
		}
	}
	if p.term.Busy() && !p.term.PrefixActive() && (k.Type == tea.KeyEsc || k.Type == tea.KeyCtrlC) {
		m.success("SSH", "Connection canceled · "+p.name)
		return m.closePane()
	}
	if p.term.PrefixActive() && k.Type != tea.KeyCtrlCloseBracket {
		p.term.ClearPrefix()
		if k.Paste {
			return nil
		}
		// Adjacent keystrokes may arrive as a single rune event in tmux.
		if text := string(
			k.Runes,
		); k.Type == tea.KeyRunes && len(k.Runes) > 1 &&
			strings.HasPrefix(text, m.keyLabel(shellKeys, ":")) {
			m.desk.command = ":"
			k.Runes = k.Runes[1:]
			return m.commandKey(k)
		}
		return m.shellAction(k.String())
	}
	cmd := p.send(k)
	if p.term.IsFinished() {
		return m.closePane()
	}
	return cmd
}

func (s *sessions) managing() bool {
	return s.list != nil || s.tiles || s.command != "" || s.help
}

func (s *sessions) exitMode() {
	s.list = nil
	s.tiles, s.command, s.help, s.helpOffset = false, "", false, 0
}

// shellAction consumes canonical actions after the prefix or in tile mode.
// Keep the original h shortcut for Hosts. Vim motions belong to tile mode.
func (m *Model) shellAction(key string) tea.Cmd {
	s := &m.desk
	t := s.current()
	switch key {
	case "h":
		s.exitMode()
		m.state = StateConnectionList
	case "n", "t":
		m.splitPicker(pickTab)
	case "r":
		m.splitPicker(pickReplace)
	case "v":
		m.splitPicker(pickColumns)
	case "s":
		m.splitPicker(pickRows)
	case "p":
		m.openPaneList()
	case "m", "ctrl+w":
		s.tiles = true
	case "?":
		s.help = true
		s.helpOffset = 0
	case ":":
		s.command = ":"
	case "g":
		s.command = "g"
	case "x":
		s.exitMode()
		return m.closePane()
	case "tab", "shift+tab":
		step := 1
		if key == "shift+tab" {
			step = -1
		}
		t.active = (t.active + step + len(t.panes)) % len(t.panes)
		return m.showTab(s.active)
	case "z":
		t.zoom = !t.zoom
		return m.resizeTab(t)
	case "|", "-", "=":
		t.setLayout(map[string]string{"|": pickColumns, "-": pickRows, "=": pickGrid}[key])
		return m.resizeTab(t)
	case "d":
		return m.transferPane(t, t.active, nil)
	case "right", "]", "gt":
		return m.showTab((s.active + 1) % len(s.tabs))
	case "left", "[", "gT":
		return m.showTab((s.active + len(s.tabs) - 1) % len(s.tabs))
	case "<":
		return m.moveTab(max(0, s.active-1))
	case ">":
		return m.moveTab(min(len(s.tabs)-1, s.active+1))
	case "w":
		s.exitMode()
		m.openWorkspaces()
	case "q":
		s.exitMode()
		m.queue.visible = true
	case "i":
		s.exitMode()
		m.alerts.show(false)
	case "y":
		return m.alerts.copy()
	case "1", "2", "3", "4", "5", "6", "7", "8", "9":
		return m.selectTab(int(key[0] - '1'))
	}
	return nil
}

func (m *Model) selectTab(index int) tea.Cmd {
	if index < 0 || index >= len(m.desk.tabs) {
		m.problem("Tabs", "No tab at that position")
		return nil
	}
	return m.showTab(index)
}

// tileKey owns all input while arranging panes. In particular pasted text,
// Escape and a partial command must never reach a remote shell.
func (m *Model) tileKey(k tea.KeyMsg) tea.Cmd {
	s := &m.desk
	if k.Paste {
		return nil
	}
	if s.list != nil {
		return m.paneListKey(k.String())
	}
	if s.help {
		switch k.String() {
		case "j", "down":
			s.helpOffset++
		case "k", "up":
			s.helpOffset--
		case "pgdown":
			s.helpOffset += max(1, m.listHeight()-3)
		case "pgup":
			s.helpOffset -= max(1, m.listHeight()-3)
		case ":":
			s.help = false
			s.command = ":"
		case "esc", "?", "q", "enter", "ctrl+c":
			s.help = false
		}
		s.helpOffset = min(max(0, s.helpOffset), m.tileHelpLimit())
		return nil
	}
	if s.command != "" {
		return m.commandKey(k)
	}
	key := k.String()
	if k.Type == tea.KeyRunes && len(k.Runes) > 1 {
		if k.Runes[0] == ':' {
			s.command = ":"
			k.Runes = k.Runes[1:]
			return m.commandKey(k)
		}
		if strings.Trim(key, "hjklHJKL") == "" {
			var cmds []tea.Cmd
			for _, motion := range k.Runes {
				dir := string(motion)
				cmds = append(cmds, m.moveFocus(strings.ToLower(dir), strings.ToUpper(dir) == dir))
			}
			return tea.Batch(cmds...)
		}
	}
	switch key {
	case "esc", "enter", "ctrl+c", "m", "ctrl+]":
		s.exitMode()
	case "h", "j", "k", "l":
		return m.moveFocus(key, false)
	case "H", "J", "K", "L":
		return m.moveFocus(strings.ToLower(key), true)
	case "left", "down", "up", "right":
		return m.moveFocus(
			map[string]string{"left": "h", "down": "j", "up": "k", "right": "l"}[key],
			false,
		)
	case "x":
		// Destructive actions require the explicit prefix or :close.
		m.problem("Tiles", "Use :close to disconnect the focused pane")
	default:
		if strings.EqualFold(key, m.shellPrefixLabel()) {
			s.exitMode()
			return nil
		}
		return m.shellAction(key)
	}
	return nil
}
