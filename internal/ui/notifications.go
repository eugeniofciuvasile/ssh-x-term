package ui

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ssh"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

const historyLimit = 50

type notification struct {
	id           uint64
	at           time.Time
	source, text string
	failed       bool
	change       *ssh.HostKeyChange
}

type notifications struct {
	items         []notification // newest first, memory only
	sequence      uint64
	popup         *notification
	phase         int
	open, detail  bool
	index, offset int
	feedback      string
	review        *keyReview
}

type expirePopup uint64
type copyResult struct {
	err   error
	label string
}

var sensitiveField = regexp.MustCompile(
	`(?i)\b((?:sxt_)?(?:bw_)?(?:password|client_?secret|session)|passphrase|authorization|` +
		`(?:access[_-]?|refresh[_-]?)?token|secret|otp|api[_-]?key)` +
		`\s*[:=]\s*[^\r\n]*`,
)
var privateBlock = regexp.MustCompile(`(?is)-----BEGIN [^-]*PRIVATE KEY-----.*`)

func messageText(text string) string {
	text = ansi.Strip(text)
	text = privateBlock.ReplaceAllString(text, "[private key removed]")
	text = sensitiveField.ReplaceAllString(text, "$1=[redacted]")
	text = strings.TrimSpace(theme.Clean(text))
	if len(text) > 8192 {
		text = theme.Clip(text, 2048)
	}
	return text
}

func (m *Model) notify(item notification) {
	n := &m.alerts
	item.text = messageText(item.text)
	if item.text == "" {
		return
	}
	n.sequence++
	item.id, item.at, item.source = n.sequence, time.Now(), theme.Clean(item.source)
	n.items = append([]notification{item}, n.items...)
	if len(n.items) > historyLimit {
		n.items = n.items[:historyLimit]
	}
	if n.open {
		if len(n.items) > 1 {
			n.index = min(n.index+1, len(n.items)-1)
		}
		return
	}
	if m.settings.Popups == "history" || m.settings.Popups == "errors" && !item.failed {
		return
	}
	n.popup = &item
	n.phase = 0
}

func (m *Model) problem(source, text string) {
	m.notify(notification{source: source, text: text, failed: true})
}

func (m *Model) success(source, text string) {
	m.notify(notification{source: source, text: text})
}

func (m *Model) connectionProblem(source, prefix string, err error) *ssh.HostKeyChange {
	var change *ssh.HostKeyChange
	if errors.As(err, &change) {
		m.notify(notification{source: source, text: change.Error(), failed: true, change: change})
		if change.Unknown() && !m.alerts.open && m.challenge == nil && !m.queue.visible &&
			m.palette == nil && m.layouts == nil {
			return change
		}
		return nil
	}
	m.problem(source, prefix+err.Error())
	return nil
}

func (n *notifications) show(detail bool) {
	popup := n.popup
	n.popup = nil
	n.open = true
	n.detail = detail && len(n.items) > 0
	n.index, n.offset = 0, 0
	if detail && popup != nil {
		for i, entry := range n.items {
			if entry.id == popup.id {
				n.index = i
				break
			}
		}
	}
	n.feedback = ""
}

func (n *notifications) copy() tea.Cmd {
	if len(n.items) == 0 {
		return nil
	}
	text := n.items[n.index].text
	if !n.open && n.popup != nil && !n.popup.at.IsZero() {
		text = n.popup.text
	}
	return func() tea.Msg {
		return copyResult{err: components.CopyToClipboard(text), label: "Message copied"}
	}
}

func (m *Model) notificationKey(k tea.KeyMsg) tea.Cmd {
	n := &m.alerts
	n.feedback = ""
	if n.review != nil {
		return m.reviewKey(k)
	}
	switch k.String() {
	case "r":
		if !k.Paste && len(n.items) > 0 {
			m.reviewHostKey(n.items[n.index].change, nil)
		}
	case "esc", "q", "f8":
		if n.detail && k.String() == "esc" {
			n.detail = false
			n.offset = 0
		} else {
			n.open = false
			n.index = 0
			n.offset = 0
		}
	case "y", "f9":
		return n.copy()
	case "enter":
		n.detail = !n.detail && len(n.items) > 0
		n.offset = 0
	case "up", "k", "down", "j", "pgup", "pgdown":
		delta := 1
		if k.String() == "up" || k.String() == "k" || k.String() == "pgup" {
			delta = -1
		}
		if k.String() == "pgup" || k.String() == "pgdown" {
			delta *= max(1, m.listHeight()-6)
		}
		if n.detail {
			lines := n.items[n.index].lines(m.width - 6)
			n.offset = max(0, min(n.offset+delta, len(lines)-max(1, m.listHeight()-5)))
		} else {
			n.index = max(0, min(n.index+delta, len(n.items)-1))
		}
	case "D":
		n.items = nil
		n.index, n.offset = 0, 0
		n.detail = false
	}
	return nil
}

func (item notification) lines(width int) []string {
	return strings.Split(ansi.Wrap(theme.Label(item.text), max(width, 1), ""), "\n")
}

func (m *Model) historyStart() int {
	size := max(1, m.listHeight()-3)
	return min(max(0, m.alerts.index-size/2), max(0, len(m.alerts.items)-size))
}

func (m *Model) historyView() string {
	n, w, h := &m.alerts, m.width, m.listHeight()
	if n.review != nil {
		return n.review.view(w, h)
	}
	if len(n.items) == 0 {
		return theme.Card(w, h, "Notifications", "\nNo messages this session.\n")
	}
	item := n.items[n.index]
	if n.detail {
		lines := item.lines(w - 6)
		start := min(n.offset, max(0, len(lines)-max(1, h-5)))
		rows := []string{
			"  " + item.badge() + "   " + theme.Text(
				item.source,
			) + "   " + theme.Muted(
				item.at.Format("15:04:05"),
			),
			"",
		}
		for _, line := range lines[start:] {
			rows = append(rows, "  "+theme.Text(line))
		}
		return theme.Panel(
			w,
			h,
			"Message",
			fmt.Sprintf("%d / %d", n.index+1, len(n.items)),
			strings.Join(rows, "\n"),
			true,
		)
	}
	lines := []string{theme.Muted("   TIME       SOURCE         MESSAGE")}
	start := m.historyStart()
	for i := start; i < min(start+max(1, h-3), len(n.items)); i++ {
		entry := n.items[i]
		icon := entry.icon()
		line := icon + " " + entry.at.Format(
			"15:04:05",
		) + "   " + theme.Fit(
			entry.source,
			14,
		) + " " + theme.Label(
			entry.text,
		)
		if w < 52 {
			line = icon + " " + theme.Label(entry.text)
		}
		if n.index == i {
			line = theme.Selection("› "+line, w-2)
		} else if entry.failed {
			line = theme.Ink(theme.P.Error).Render("  " + line)
		} else {
			line = theme.Text("  " + line)
		}
		lines = append(lines, line)
	}
	if w < 52 {
		lines[0] = theme.Muted("  MESSAGE")
	}
	return theme.Panel(
		w,
		h,
		"Notifications",
		fmt.Sprintf("%d / %d", n.index+1, len(n.items)),
		strings.Join(lines, "\n"),
		true,
	)
}

func (m *Model) copied(result copyResult) {
	n := &m.alerts
	label := result.label
	if result.err != nil {
		label = "Clipboard unavailable. Check your terminal clipboard provider."
	}
	if n.open {
		n.feedback = label
		return
	}
	// Copy feedback is transient. F9 should still copy the original message.
	if m.settings.Popups == "history" || m.settings.Popups == "errors" && result.err == nil {
		return
	}
	n.sequence++
	n.phase = 0
	n.popup = &notification{
		id:     n.sequence,
		source: "Clipboard",
		text:   label,
		failed: result.err != nil,
	}
}

// Provider stderr is not safe to retain or put on the clipboard.
func (m *Model) vaultProblem(err error) {
	detail := "The vault operation failed. Check the Bitwarden CLI session and try again."
	if errors.Is(err, config.ErrVaultIdentity) {
		detail = "CLI account mismatch. Press B on Hosts to review the saved profile."
	} else if errors.Is(err, config.ErrVaultCLIUnavailable) {
		detail = "Bitwarden CLI (bw) was not found. Install it or check PATH."
	}
	m.problem("Bitwarden", detail)
}

func (m *Model) storageProblem(action string, err error) {
	if m.inVault() {
		m.vaultProblem(err)
		return
	}
	m.problem(action, err.Error())
}
