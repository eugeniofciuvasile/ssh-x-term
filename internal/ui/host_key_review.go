package ui

import (
	"fmt"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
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
	files          *config.SSHConnection
	fromHistory    bool
	approve        bool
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
	fromHistory := n.open
	n.popup, n.feedback, n.open = nil, "", true
	n.review = &keyReview{change: change, owner: owner, fromHistory: fromHistory}
}

func (r *keyReview) action() string {
	if r.change.Unknown() {
		if r.owner != nil || r.files != nil {
			return "Trust and retry"
		}
		return "Trust key"
	}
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

func (r *keyReview) dialog(w, h int) *theme.Dialog {
	c := r.change
	title := "Host key changed"
	if c.Unknown() {
		title = "Unknown SSH host"
	}
	d := theme.NewDialog(w, h, title, "Host verification")
	d.Paragraph("Host     "+c.Endpoint(), theme.Text)
	d.Paragraph("Record   "+c.Record(), theme.Muted)
	d.Row(theme.Rule(d.Width))
	if !c.Unknown() {
		d.Paragraph(
			fmt.Sprintf("SAVED   ·   %s   ·   line %d", c.SavedAlgorithm(), c.Line()),
			theme.Muted,
		)
		d.Paragraph(c.Saved(), theme.Text)
	}
	d.Paragraph("PRESENTED   ·   "+c.Algorithm(), theme.Accent)
	d.Paragraph(c.Presented(), theme.Accent)
	d.Row("")
	gold := func(text string) string { return theme.Ink(theme.P.Gold).Render(text) }
	if c.Unknown() {
		d.Paragraph("Verify the full fingerprint with the administrator or server console.", gold)
		d.Paragraph("Trust saves this key in ~/.ssh/known_hosts.", theme.Muted)
	} else {
		d.Paragraph("A changed key can mean interception. Verify the full fingerprint.", gold)
		if c.AddsAlgorithm() {
			d.Paragraph("Add the new key and keep the saved key.", theme.Text)
		} else {
			d.Paragraph("Back up ~/.ssh/known_hosts and replace this record.", theme.Text)
		}
		d.Paragraph(
			"Paste the trusted SHA256 fingerprint or type its last 8 characters.",
			theme.Muted,
		)
		if r.warning != "" {
			d.Paragraph(
				r.warning,
				func(v string) string { return theme.Ink(theme.P.Error).Render(v) },
			)
		} else {
			mask := strings.Repeat("*", min(8, len(r.input)))
			d.Row(theme.Text("Confirm   ") + theme.Accent(mask+"_"))
		}
	}
	d.Row(theme.Rule(d.Width))
	switch {
	case r.saving:
		d.Row(theme.Accent("Saving verified key…"))
	case c.Unknown():
		focus := "esc"
		if r.approve {
			focus = "Y"
		}
		d.Buttons("Esc  Cancel", "Y  "+r.action(), "Y", focus)
	default:
		focus := ""
		if len(r.input) >= 8 {
			focus = "enter"
		}
		d.Buttons("Esc  Cancel", "Enter  "+r.action(), "enter", focus)
	}
	return d
}

func (r *keyReview) view(w, h int) string {
	d := r.dialog(w, h)
	if !d.Fits() {
		return theme.ResizeDialog(w, h)
	}
	return d.View()
}

func (m *Model) reviewKey(k tea.KeyMsg) tea.Cmd {
	n := &m.alerts
	r := n.review
	if r.saving {
		return nil
	}
	if k.Type == tea.KeyEsc || k.Type == tea.KeyCtrlC || (r.change.Unknown() && k.String() == "n") {
		n.review = nil
		n.open = r.fromHistory
		return nil
	}
	if (k.Paste && r.change.Unknown()) || !r.dialog(m.width, m.listHeight()).Fits() {
		return nil
	}
	if r.change.Unknown() {
		switch k.String() {
		case "tab", "shift+tab":
			r.approve = !r.approve
		case "left":
			r.approve = false
		case "right":
			r.approve = true
		case "enter":
			if !r.approve {
				n.review, n.open = nil, r.fromHistory
				return nil
			}
			return r.save()
		case "Y":
			return r.save()
		}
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
		return r.save()
	}
	return nil
}

func (r *keyReview) save() tea.Cmd {
	r.saving = true
	return func() tea.Msg {
		backup, err := r.change.Save()
		return keyReviewResult{r, backup, err}
	}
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
	text := "Saved " + r.change.Record()
	if result.backup != "" {
		text += " · Backup ~/.ssh/" + filepath.Base(result.backup)
	}
	m.success("Host key", text)
	if r.files != nil && m.state == StateConnectionList {
		return m.openFiles(*r.files)
	}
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
