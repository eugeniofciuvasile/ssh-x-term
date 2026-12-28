package components

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// Resume returns to a draft after validation or a failed save.
func (m *ConnectionForm) Resume(review *config.SSHConfigEdit) {
	m.submitted, m.approve, m.review = false, false, review
}

// Review returns the precise change awaiting explicit approval, if any.
func (m *ConnectionForm) Review() *config.SSHConfigEdit { return m.review }

func (m *ConnectionForm) reviewKey(k tea.KeyMsg) {
	if k.Paste {
		return
	}
	if k.Type == tea.KeyEsc || k.Type == tea.KeyCtrlC || k.String() == "n" {
		m.Resume(nil)
		return
	}
	if !m.reviewDialog().Fits() {
		return
	}
	switch k.String() {
	case "tab", "shift+tab":
		m.approve = !m.approve
	case "left":
		m.approve = false
	case "right":
		m.approve = true
	case "enter":
		if m.approve {
			m.submitted = true
		} else {
			m.Resume(nil)
		}
	case "Y":
		m.submitted = true
	}
}

func (m *ConnectionForm) reviewDialog() *theme.Dialog {
	d := theme.NewDialog(m.width, m.height, "Review SSH config", "Private backup")
	lines := m.review.Preview()
	d.Paragraph(lines[0], theme.Accent)
	d.Row(theme.Rule(d.Width))
	for _, s := range lines[1:] {
		d.Paragraph(s, theme.Text)
	}
	d.Row("")
	d.Paragraph("Other SSH clients share this file. SXT will save a backup first.", theme.Muted)
	d.Row(theme.Rule(d.Width))
	focus := "esc"
	if m.approve {
		focus = "Y"
	}
	d.Buttons("Esc  Back", "Y  Back up and apply", "Y", focus)
	return d
}
