package components

import (
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// View renders the form.
func (m *ConnectionForm) View() string {
	title := "New SSH connection"
	if m.editing {
		title = "Edit connection"
	}
	w := min(64, m.width-6)
	field := func(i int, label string) string {
		return formField(w, label, m.inputs[i], m.focusIndex == i)
	}
	rows := []string{field(0, "Name"), field(1, "Host"), field(2, "Port"), field(3, "Username"), ""}
	mode := theme.Chip("Password") + "  " + theme.Muted("Key file")
	if !m.usePassword {
		mode = theme.Muted(" Password  ") + theme.Chip("Key file")
	}
	rows = append(rows, mode+"   "+theme.Muted("Ctrl+P"))
	if !m.usePassword {
		rows = append(rows, field(4, "Identity"))
		if m.dropdownOpen && len(m.keyList.Items()) > 0 {
			at := m.keyList.Index()
			start := max(0, at-1)
			for i := start; i < min(start+3, len(m.keyList.Items())); i++ {
				label := "    " + theme.Label(m.keyList.Items()[i].FilterValue())
				if i == at {
					label = theme.Selection(label, w)
				} else {
					label = theme.Muted(label)
				}
				rows = append(rows, label)
			}
		}
		rows = append(rows, field(5, "Passphrase"))
	} else {
		rows = append(rows, field(5, "Password"))
	}
	rows = append(rows, field(6, "Sudo password"), "")
	button := blurredButton
	if m.focusIndex == 8 {
		button = focusedButton
	}
	rows = append(rows, button+"   "+theme.Muted("Esc  Cancel"))
	return formCard(m.width, m.height, title, rows, m.errorMessage)
}
