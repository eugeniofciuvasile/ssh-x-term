package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
)

func TestAlternatePrefixAndLiteralHostKey(t *testing.T) {
	c := workspaceEndpoint(t)
	m := NewModel()
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 23})
	read := m.onShell(runCommand(t, m.addShell(c)).(shellEvent))
	m.Update(runeKey("h"))
	if m.state != StateSSHTerminal {
		t.Fatal("intercepted h in a live shell")
	}
	output := runCommand(t, read).(shellEvent)
	if string(output.msg.(components.SSHOutputMsg).Data) != "h" {
		t.Fatal("missing literal h")
	}
	read = m.onShell(output)
	f12 := tea.KeyMsg{Type: tea.KeyF12}
	m.Update(f12)
	m.Update(f12)
	output = runCommand(t, read).(shellEvent)
	if string(output.msg.(components.SSHOutputMsg).Data) != "\x1b[24~" {
		t.Fatal("double F12 was not forwarded")
	}
	m.onShell(output)
	m.Update(f12)
	if !m.desk.focused().term.PrefixActive() {
		t.Fatal("F12 did not open actions")
	}
	m.Update(runeKey("h"))
	if m.state != StateConnectionList || len(m.desk.tabs) != 1 {
		t.Fatal("F12 h lost session")
	}
	m.Update(tea.KeyMsg{Type: tea.KeySpace})
	line, _ := m.footer(-1)
	x := strings.Index(ansi.Strip(line), "Hosts")
	if x < 0 {
		t.Fatal(line)
	}
	m.Update(click(x, m.height-1))
	if m.state != StateConnectionList || m.desk.focused().term.PrefixActive() {
		t.Fatal("click did not open Hosts")
	}
}

func TestFailedPaneHostsAndPrefixHints(t *testing.T) {
	c, _, _, _ := rotatedEndpoint(t)
	m := NewModel()
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 23})
	m.Update(runCommand(t, m.addShell(c)))
	for _, prefix := range []tea.KeyType{tea.KeyCtrlCloseBracket, tea.KeyF12} {
		m.Update(tea.KeyMsg{Type: prefix})
		hints, _ := m.footer(-1)
		if !strings.Contains(ansi.Strip(hints), "i History") {
			t.Fatal("hidden prefix menu", hints)
		}
		m.Update(runeKey("h"))
		if m.state != StateConnectionList {
			t.Fatal("cannot return to Hosts")
		}
		m.Update(tea.KeyMsg{Type: tea.KeySpace})
	}
	m.Update(runeKey("h"))
	if m.state != StateConnectionList || len(m.desk.tabs) != 1 {
		t.Fatal("direct h failed")
	}
}

func TestAlternatePrefixSettings(t *testing.T) {
	m := inputFixture(t)
	configure := func(key tea.KeyType) {
		for _, k := range []tea.KeyType{tea.KeyTab, tea.KeyEnd, tea.KeySpace, key, tea.KeyEnter} {
			m.Update(tea.KeyMsg{Type: k})
		}
	}
	m.Update(runeKey(","))
	configure(tea.KeyF6)
	if m.shellPrefixLabel() != "F6" {
		t.Fatal(m.shellPrefixLabel())
	}
	fresh := NewModel()
	fresh.Init()
	if fresh.shellPrefixLabel() != "F6" {
		t.Fatal("did not persist")
	}
	m.Update(runeKey(","))
	configure(tea.KeyDelete)
	if m.shellPrefixLabel() != "Ctrl+]" {
		t.Fatal("alternate could not be disabled")
	}
	if err := validateBindings(map[string]string{alternatePrefixID: "h"}); err == nil {
		t.Fatal("plain letters cannot be shell prefixes")
	}
}
