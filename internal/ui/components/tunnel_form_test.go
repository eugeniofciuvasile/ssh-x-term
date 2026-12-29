package components

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestListenerRecoveryDraft(t *testing.T) {
	host := routeFixture()[0]
	f := NewTunnelForm(host, nil)
	f.SetSize(94, 26)
	f.inputs[0].SetValue("Lab")
	if f.Tunnel().Reconnect || !strings.Contains(f.View(), "Ctrl+E") {
		t.Fatal("missing opt-in control", f.View())
	}
	f.Update(tea.KeyMsg{Type: tea.KeyCtrlE})
	f.inputs[1].SetValue("0.0.0.0")
	f.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	if f.IsSubmitted() || !strings.Contains(f.errorMessage, "loopback") {
		t.Fatal("allowed unattended shared bind", f.errorMessage)
	}
	f.inputs[1].SetValue("127.0.0.1")
	f.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	rule := f.Tunnel()
	if !f.IsSubmitted() || !rule.Reconnect || rule.AutoStart {
		t.Fatal("recovery should be independent of auto-start")
	}
	editor := NewTunnelForm(host, &rule)
	if !editor.Tunnel().Reconnect {
		t.Fatal("lost saved preference")
	}
	editor.Update(tea.KeyMsg{Type: tea.KeyCtrlT})
	if editor.Tunnel().Reconnect {
		t.Fatal("carried recovery to a different listener")
	}
}
