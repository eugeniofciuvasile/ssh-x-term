package ui

import (
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// Every frame carries its owner. An old timer can never move or dismiss a
// replacement popup, and no animation timer runs while the card is at rest.
type popupStep uint64

const (
	restPhase  = 6
	popupWidth = 42
)

// Slide horizontally so the card stays anchored above the bottom border.
var popupInset = [...]int{5, 4, 3, 2, 2, 1, 1, 1, 2, 3, 5}

func (m *Model) popupTimer() tea.Cmd {
	n := &m.alerts
	if n.popup == nil {
		return nil
	}
	id := n.popup.id
	hold := time.Duration(max(1, m.settings.PopupSeconds)) * time.Second
	if !theme.Motion {
		return tea.Tick(hold, func(time.Time) tea.Msg { return expirePopup(id) })
	}
	delay := 28 * time.Millisecond
	if n.phase == restPhase {
		delay = hold
	}
	return tea.Tick(delay, func(time.Time) tea.Msg { return popupStep(id) })
}

func (m *Model) animatePopup(step popupStep) tea.Cmd {
	n := &m.alerts
	if n.popup == nil || n.popup.id != uint64(step) {
		return nil
	}
	if n.phase == len(popupInset)-1 {
		n.popup = nil
		return nil
	}
	n.phase++
	return m.popupTimer()
}

func (item notification) icon() string {
	if item.failed {
		return "!"
	}
	switch item.source {
	case "Transfers", "SFTP":
		return "⇅"
	case "Settings":
		return "⚙"
	case "Tags":
		return "#"
	case "Tunnel":
		return "↔"
	case "Clipboard":
		return "▤"
	case "Workspaces":
		return "▦"
	default:
		return "✓"
	}
}

func (item notification) badge() string {
	label, color := "Success", theme.P.Good
	if item.failed {
		label, color = "Error", theme.P.Error
	}
	return theme.Ink(theme.P.OnAccent).
		Background(color).
		Bold(true).
		Render(" " + item.icon() + "  " + label + " ")
}

// popupRect keeps rendering and mouse targets aligned above the panel border and footer.
func (m *Model) popupRect() rect {
	if m.connectionTest != nil || m.upstreamMenu != nil ||
		(m.proxyClients != nil && m.proxyClients.confirming()) ||
		(m.connectionForm != nil && m.connectionForm.Review() != nil) ||
		(m.tunnelForm != nil && m.tunnelForm.ReviewingAccess()) ||
		(m.queue.visible && m.queue.detail) ||
		m.inspector != nil || m.loginPicker != nil || m.challenge != nil ||
		m.listenerPrompt != nil ||
		m.alerts.popup == nil || m.alerts.open ||
		m.width < 18 ||
		m.height < 8 {
		return rect{}
	}
	phase := restPhase
	if theme.Motion {
		phase = m.alerts.phase
	}
	w := min(popupWidth, m.width)
	margin := min(popupInset[phase], m.width-w)
	bottom := m.height - footerHeight - 1
	h := min(4+min(3, len(m.alerts.popup.previewLines(w-4))), bottom-headerHeight)
	return rect{m.width - w - margin, bottom - h, w, h}
}

func (item notification) previewLines(width int) []string {
	if item.change != nil {
		title := "Host key changed"
		if item.change.Unknown() {
			title = "Unknown SSH host"
		}
		item.text = title + " · " + item.change.Endpoint() +
			" · Press r in History to review."
	}
	return item.lines(width)
}

func (m *Model) popupKeys() (string, string) {
	if m.state == StateSSHTerminal && m.layouts == nil && !m.queue.visible {
		prefix := m.shellPrefixLabel() + " "
		return prefix + m.keyLabel(shellKeys, "i"), prefix + m.keyLabel(shellKeys, "y")
	}
	return "F8", "F9"
}

func (m *Model) popupCard(r rect) string {
	item := m.alerts.popup
	ink := theme.P.Good
	if item.failed {
		ink = theme.P.Error
	}
	if theme.Motion {
		switch m.alerts.phase {
		case 0, 10:
			ink = theme.P.Line
		case 1, 9:
			ink = theme.P.Muted
		}
	}
	head := theme.Between(" "+item.badge()+"  "+theme.Text(item.source), "× ", r.w-2)
	rows := []string{head}
	text := item.previewLines(r.w - 4)
	for i := 0; i < r.h-4; i++ {
		line := text[i]
		if i == r.h-5 && i+1 < len(text) {
			line = theme.Clip(line, r.w-5) + "…"
		}
		rows = append(rows, " "+theme.Text(line))
	}
	history, copyKey := m.popupKeys()
	hover := -1
	if m.pointer.hover && m.pointer.y == r.y+r.h-2 {
		hover = m.pointer.x - r.x - 1
	}
	buttons, _ := theme.HintBar(r.w-2, []string{history, "History", copyKey, "Copy"}, hover, -1)
	rows = append(rows, buttons)
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ink).
		Render(theme.Frame(strings.Join(rows, "\n"), r.w-2, r.h-2))
	return theme.Paint(theme.Chrome(box))
}

func (m *Model) withPopup(frame string) string {
	r := m.popupRect()
	if r.w == 0 {
		return frame
	}
	lines := strings.Split(frame, "\n")
	for i, row := range strings.Split(m.popupCard(r), "\n") {
		line := lines[r.y+i]
		prefix := theme.Fit(ansi.Cut(line, 0, r.x), r.x)
		suffix := theme.Right(ansi.Cut(line, r.x+r.w, m.width), m.width-r.x-r.w)
		lines[r.y+i] = prefix + row + suffix
	}
	return strings.Join(lines, "\n")
}
