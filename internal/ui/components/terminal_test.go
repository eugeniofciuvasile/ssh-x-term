package components

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

func TestTerminalWorkspaceKeys(t *testing.T) {
	tc := NewTerminalComponent(config.SSHConnection{})
	tc.loading = false
	prefix := tea.KeyMsg{Type: tea.KeyCtrlCloseBracket}
	esc := tea.KeyMsg{Type: tea.KeyEsc}
	for _, k := range []tea.KeyMsg{esc, esc, prefix, esc, prefix, prefix} {
		tc.handleKey(k)
		if tc.finished {
			t.Fatal("remote escape or literal prefix disconnected the session")
		}
	}
	if tc.PrefixActive() {
		t.Fatal("prefix should have been consumed")
	}
	tc.handleKey(prefix)
	if !tc.PrefixActive() {
		t.Fatal("missing shortcut hints")
	}
	tc.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("x")})
	if !tc.finished {
		t.Fatal("explicit disconnect did not close the session")
	}
}

func TestClosedSessionEsc(t *testing.T) {
	tc := NewTerminalComponent(config.SSHConnection{})
	tc.sessionClosed = true
	tc.handleKey(tea.KeyMsg{Type: tea.KeyEsc})
	if !tc.finished {
		t.Fatal("cannot return to host list")
	}
}
