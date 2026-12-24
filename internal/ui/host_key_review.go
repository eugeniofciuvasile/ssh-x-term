package ui

import (
	"fmt"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ssh"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// A review owns the original mismatch, even when other tabs report errors.
// Only a review started on the failed pane can reconnect that pane.
type keyReview struct {
	change         *ssh.HostKeyChange
	owner          *components.TerminalComponent
	input, warning string
	saving         bool
}

type keyReviewResult struct {
	review *keyReview
	backup string
	err    error
}

func (m *Model) reviewHostKey(change *ssh.HostKeyChange, owner *components.TerminalComponent) {
	if change == nil {
		return
	}
	n := &m.alerts
	n.popup, n.feedback, n.open = nil, "", true
	n.review = &keyReview{change: change, owner: owner}
}

func (r *keyReview) action() string {
	if r.change.AddsAlgorithm() {
		if r.owner != nil {
			return "Add and retry"
		}
		return "Add key"
	}
	if r.owner != nil {
		return "Save and retry"
	}
	return "Save key"
}

func (r *keyReview) body(w int) string {
	c := r.change
	width := max(1, w-6)
	var rows []string
	add := func(s string, style func(string) string) {
		for _, line := range strings.Split(ansi.Wrap(theme.Clean(s), width, ""), "\n") {
			rows = append(rows, "  "+style(line))
		}
	}
	add("Host   "+c.Endpoint(), theme.Text)
	add("Record   "+c.Record(), theme.Text)
	add(
		fmt.Sprintf("~/.ssh/known_hosts   ·   line %d   ·   Backup before update", c.Line()),
		theme.Muted,
	)
	add("Saved fingerprint   ·   "+c.SavedAlgorithm(), theme.Muted)
	add(c.Saved(), theme.Text)
	add("Presented fingerprint   ·   "+c.Algorithm(), theme.Muted)
	add(c.Presented(), theme.Accent)
	if c.AddsAlgorithm() {
		add("Add the new key and keep the saved key.", theme.Text)
	} else {
		add("Replace the saved key with the new key.", theme.Text)
	}
	add(
		"A changed key can mean interception. Verify the full fingerprint "+
			"with your administrator or server console.",
		func(v string) string { return theme.Ink(theme.P.Gold).Render(v) },
	)
	add(
		"After verification, type its last 8 characters or paste the full SHA256 fingerprint.",
		theme.Text,
	)
	switch {
	case r.saving:
		add("Saving verified key…", theme.Accent)
	case r.warning != "":
		add(r.warning, func(v string) string { return theme.Ink(theme.P.Error).Render(v) })
	default:
		add("Confirm   "+strings.Repeat("*", min(8, len(r.input)))+"_", theme.Accent)
	}
	return strings.Join(rows, "\n")
}

func (r *keyReview) fits(w, h int) bool {
	return w >= 32 && lipgloss.Height(r.body(w)) <= h-2
}

func (r *keyReview) view(w, h int) string {
	if !r.fits(w, h) {
		return theme.Card(
			w,
			h,
			"Host key changed",
			ansi.Wrap(
				"Enlarge the terminal to review both fingerprints. Esc cancels.",
				max(1, w-6),
				"",
			),
		)
	}
	return theme.Panel(w, h, "Host key changed", r.action(), r.body(w), true)
}

func (m *Model) reviewKey(k tea.KeyMsg) tea.Cmd {
	n := &m.alerts
	r := n.review
	if r.saving {
		return nil
	}
	if k.Type == tea.KeyEsc || k.Type == tea.KeyCtrlC {
		n.review = nil
		n.open = r.owner == nil
		return nil
	}
	if !r.fits(m.width, m.listHeight()) {
		return nil
	}
	r.warning = ""
	fp := r.change.Presented()
	switch k.Type {
	case tea.KeyCtrlU:
		r.input = ""
	case tea.KeyBackspace:
		if len(r.input) > 0 {
			r.input = r.input[:len(r.input)-1]
		}
	case tea.KeyRunes:
		s := string(k.Runes)
		if k.Paste {
			s = strings.TrimSpace(s)
			if s != fp {
				r.input = ""
				r.warning = "Pasted fingerprint does not match. Check the trusted source."
				return nil
			}
			r.input = fp
		} else if len(r.input)+len(s) <= len(fp) && printableFingerprintText(s) {
			r.input += s
		}
	case tea.KeyEnter:
		if r.input != fp && r.input != fp[len(fp)-8:] {
			r.input, r.warning = "", "Fingerprint does not match. Check the trusted source."
			return nil
		}
		r.input = ""
		r.saving = true
		return func() tea.Msg {
			backup, err := r.change.Save()
			return keyReviewResult{r, backup, err}
		}
	}
	return nil
}

func (m *Model) finishKeyReview(result keyReviewResult) tea.Cmd {
	n := &m.alerts
	r := n.review
	if r == nil || result.review != r {
		return nil
	}
	n.review, n.open, n.detail, n.index, n.offset = nil, false, false, 0, 0
	if result.err != nil {
		m.problem("Host key", result.err.Error())
		return nil
	}
	for i := range n.items {
		if n.items[i].change == r.change {
			n.items[i].change = nil
		}
	}
	m.success(
		"Host key",
		"Updated "+r.change.Record()+" · Backup ~/.ssh/"+filepath.Base(result.backup),
	)
	for _, tab := range m.desk.tabs {
		for _, p := range tab.panes {
			retry := r.owner == p.term && m.state == StateSSHTerminal && p == m.desk.focused()
			if next := p.term.ResolveHostKey(r.change, retry); next != nil {
				p.term, p.width, p.height = next, 0, 0
				return m.resizeTab(m.desk.current())
			}
		}
	}
	return nil
}

// printableFingerprintText excludes control characters from the review fields.
func printableFingerprintText(value string) bool {
	return strings.IndexFunc(value, func(r rune) bool { return r < 33 || r > 126 }) < 0
}
