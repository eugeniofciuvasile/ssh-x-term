package components

import (
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/pkg/sshutil"
)

// Scan filenames only when the user requests the picker. Never read key data.
type identityPicker struct {
	paths, matches []string
	query          []rune
	index          int
}

func newIdentityPicker() *identityPicker {
	paths := sshutil.ScanSSHKeys()
	return &identityPicker{paths: paths, matches: paths}
}

func (m *ConnectionForm) pickIdentity(k tea.KeyMsg) tea.Cmd {
	p := m.picker
	switch k.Type {
	case tea.KeyEsc, tea.KeyCtrlC:
		m.picker = nil
	case tea.KeyUp, tea.KeyShiftTab:
		p.index = max(0, p.index-1)
	case tea.KeyDown, tea.KeyTab:
		p.index = max(0, min(len(p.matches)-1, p.index+1))
	case tea.KeyEnter:
		if len(p.matches) > 0 {
			m.inputs[fieldIdentity].SetValue(p.matches[p.index])
			m.inputs[fieldIdentity].CursorEnd()
			m.picker = nil
			return m.selectField(fieldSecret)
		}
	default:
		switch k.Type {
		case tea.KeyBackspace:
			p.query = p.query[:max(0, len(p.query)-1)]
		case tea.KeyCtrlU:
			p.query = nil
		case tea.KeyRunes, tea.KeySpace:
			p.query = append(p.query, k.Runes...)
		}
		p.matches = nil
		p.index = 0
		query := strings.ToLower(string(p.query))
		for _, path := range p.paths {
			if strings.Contains(strings.ToLower(path), query) {
				p.matches = append(p.matches, path)
			}
		}
	}
	return nil
}

func (p *identityPicker) dialog(w, h int) *theme.Dialog {
	d := theme.NewDialog(w, h, "Choose identity", "~/.ssh")
	d.Row(theme.Accent("Filter  ") + theme.Text(theme.Clean(string(p.query))) + "▏")
	d.Row(theme.Rule(d.Width))
	size := max(1, min(9, h-6))
	start := max(0, min(p.index-size/2, len(p.matches)-size))
	for i := start; i < min(start+size, len(p.matches)); i++ {
		name := theme.Label(p.matches[i])
		if i == p.index {
			d.Row(theme.Selection("› "+name, d.Width))
		} else {
			d.Row(theme.Text("  " + name))
		}
		d.Bind(0, d.Width, strconv.Itoa(i))
	}
	if len(p.matches) == 0 {
		d.Row(theme.Muted("No matches. Esc returns to manual entry."))
	}
	d.Row(theme.Rule(d.Width))
	d.Row(
		theme.Between(
			theme.Muted("Type to filter"),
			theme.CountLabel(len(p.matches), "file", "files"),
			d.Width,
		),
	)
	return d
}
