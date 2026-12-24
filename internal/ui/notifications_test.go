package ui

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func TestNotificationLifecycle(t *testing.T) {
	m := NewModel()
	m.Update(tea.WindowSizeMsg{Width: 92, Height: 24})
	m.Update(LoadConnectionsFinishedMsg{Err: errors.New("open config: denied")})
	old := m.alerts.popup.id
	m.Update(runeKey("j"))
	if !strings.Contains(m.View(), "open config: denied") {
		t.Fatal("a key discarded a popup")
	}
	m.Update(LoadConnectionsFinishedMsg{Err: errors.New("second failure")})
	m.Update(expirePopup(old))
	if m.alerts.popup == nil || m.alerts.popup.text != "second failure" {
		t.Fatal("old timer dismissed a newer popup")
	}
	m.Update(expirePopup(m.alerts.popup.id))
	m.Update(tea.KeyMsg{Type: tea.KeyF8})
	if !m.alerts.open || !strings.Contains(m.View(), "second failure") {
		t.Fatal("expired item unavailable")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m.success("Files", "Newer item")
	if !strings.Contains(m.View(), "open config: denied") {
		t.Fatal("selection moved during inspection")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m.Update(runeKey("D"))
	if len(m.alerts.items) != 0 {
		t.Fatal("did not clear history")
	}
}

func TestAlertBoundsAndRedaction(t *testing.T) {
	m := NewModel()
	m.problem("Test", "\x1b[31mfailed\x1b[0m\npassword: test-secret\nBW_SESSION=example-key")
	text := m.alerts.popup.text
	if strings.Contains(text, "test-secret") || strings.Contains(text, "example-key") ||
		strings.Contains(text, "\x1b") {
		t.Fatal("unexpected message content")
	}
	m.problem("Hosts", strings.Repeat("東京☁️ long text ", 90))
	for _, width := range []int{18, 32, 51, 60, 101, 135} {
		m.Update(tea.WindowSizeMsg{Width: width, Height: 19})
		frame := m.View()
		if lipgloss.Height(frame) != 19 {
			t.Fatal("popup changed geometry")
		}
		for _, row := range strings.Split(frame, "\n") {
			if lipgloss.Width(row) != width {
				t.Fatalf("expected %d, got %d: %q", width, lipgloss.Width(row), ansi.Strip(row))
			}
		}
	}
	m.settings.Popups = "history"
	m.alerts.popup = nil
	for i := range 70 {
		m.success("Files", fmt.Sprint(i))
	}
	if m.alerts.popup != nil || len(m.alerts.items) != historyLimit ||
		m.alerts.items[0].text != "69" {
		t.Fatal("invalid history retention")
	}
}

func TestClickToastAndScrollDetails(t *testing.T) {
	m := NewModel()
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 18})
	m.problem("SSH", strings.Repeat("cannot connect ", 90))
	r := m.popupRect()
	m.Update(click(r.x+3, r.y+2))
	if !m.alerts.open || !m.alerts.detail {
		t.Fatal("expected detail view")
	}
	m.Update(tea.MouseMsg{Button: tea.MouseButtonWheelDown})
	if m.alerts.offset == 0 {
		t.Fatal("wheel did not scroll")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyF8})
	m.problem("Files", "error")
	r = m.popupRect()
	m.Update(click(r.x+r.w-3, r.y+1))
	if m.alerts.popup != nil || m.alerts.open {
		t.Fatal("close button missed")
	}
}

func TestPopupMotionKeepsCommandsClear(t *testing.T) {
	m := NewModel()
	m.Update(tea.WindowSizeMsg{Width: 101, Height: 23})
	without := strings.Split(m.View(), "\n")
	m.problem("SSH", "The server is taking too long to reply.")
	id := m.alerts.popup.id
	for i := range popupInset {
		r := m.popupRect()
		if r.y+r.h != m.height-2 {
			t.Fatalf("frame %d leaves %d rows below the popup, want 2", i, m.height-r.y-r.h)
		}
		if i == restPhase && r.x+r.w != m.width-1 {
			t.Fatal("popup should rest just inside the right border")
		}
		screen := strings.Split(m.View(), "\n")
		for y, row := range screen {
			if lipgloss.Width(row) != m.width {
				t.Fatalf("frame %d row %d has %d cells", i, y, lipgloss.Width(row))
			}
			if y >= m.height-2 && row != without[y] {
				t.Fatal("panel border or command bar modified")
			}
		}
		m.Update(popupStep(id))
	}
	if m.alerts.popup != nil {
		t.Fatal("animation did not expire")
	}
}

func TestNoticeWrapsAtWords(t *testing.T) {
	n := notification{
		text: "Edit the source file to change the destination, or rename its display label in SXT.",
	}
	if got := n.lines(popupWidth - 4); len(got) < 2 || !strings.HasPrefix(got[1], "destination,") {
		t.Fatalf("unexpected word wrap %q", got)
	}
}
