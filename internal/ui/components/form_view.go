package components

import (
	"strconv"

	"github.com/charmbracelet/lipgloss"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

func (m *ConnectionForm) labelWidth() int {
	return min(17, max(10, m.width/4))
}

func (m *ConnectionForm) inputWidth(index int) int {
	w := min(70, m.width-6) - m.labelWidth() - 2
	if index == fieldIdentity && m.width >= 52 {
		w -= 15
	}
	return max(1, w)
}

func (m *ConnectionForm) field(d *theme.Dialog, index int, label string) {
	active := m.focus == index
	in := m.inputs[index]
	in.Width = m.inputWidth(index)
	if index == fieldSecret && m.original.Imported && !m.usePassword &&
		m.inputs[fieldIdentity].Value() != m.original.KeyFile {
		in.Placeholder = "Optional for this key"
	}
	prefix := "  "
	style := theme.Muted
	in.TextStyle = theme.Ink(theme.P.Text)
	if active {
		prefix = "› "
		style = theme.Accent
		in.TextStyle = theme.Ink(theme.P.Text).Background(theme.P.Focus)
		in.PlaceholderStyle = theme.Ink(theme.P.Muted).Background(theme.P.Focus)
	}
	name := style(theme.Fit(prefix+label, m.labelWidth()))
	value := theme.Fit(in.View(), in.Width+1)
	if active {
		value = theme.Selection(value, in.Width+1)
	}
	line := name + " " + value
	if index == fieldIdentity && m.width >= 52 {
		line = theme.Between(line, theme.Accent("Ctrl+K")+" "+theme.Text("Browse"), d.Width)
	}
	d.Row(line)
	if index == fieldIdentity && m.width >= 52 {
		d.Bind(d.Width-13, d.Width, "ctrl+k")
	}
	d.Bind(0, d.Width, strconv.Itoa(index))
	if active {
		d.Follow()
	}
}

func (m *ConnectionForm) methodRow(d *theme.Dialog) {
	option := func(label string, active bool) string {
		if active {
			return theme.Chip("● " + label)
		}
		return theme.Muted("  ○ " + label + " ")
	}
	left := option("Password", m.usePassword)
	right := option("Key file", !m.usePassword)
	start := m.labelWidth() + 1
	if d.Width < start+lipgloss.Width(left+right) {
		start = 0
	}
	row := theme.Fit(theme.Muted("  Method"), start) + left + right
	d.Row(row)
	split := start + lipgloss.Width(left)
	if m.usePassword {
		d.Bind(split, split+lipgloss.Width(right), "ctrl+p")
	} else {
		d.Bind(start, split, "ctrl+p")
	}
}

func (m *ConnectionForm) editor() *theme.Dialog {
	title, aside := "New connection", ""
	if m.editing {
		title = "Edit connection"
	}
	if m.original.Options != nil {
		aside = "~/.ssh/config"
	}
	d := theme.NewDialog(m.width, m.height, title, aside)
	spacious := m.height >= 19
	if spacious {
		d.Row("")
	}
	if m.height >= 15 {
		alias := ""
		if m.original.HostPattern != "" {
			alias = "Host  " + theme.Label(m.original.HostPattern)
		}
		d.Row(theme.Between(theme.Accent("DESTINATION"), theme.Muted(alias), d.Width))
	}
	m.field(d, fieldName, "Name")
	m.field(d, fieldHost, "Host")
	m.field(d, fieldPort, "Port")
	m.field(d, fieldUser, "Username")
	if spacious {
		d.Row("")
	}
	if m.height >= 15 {
		d.Row(theme.Between(theme.Accent("AUTHENTICATION"), theme.Muted("Ctrl+P  Switch"), d.Width))
		if d.Width >= 32 {
			d.Bind(d.Width-14, d.Width, "ctrl+p")
		}
	}
	m.methodRow(d)
	if m.usePassword {
		m.field(d, fieldSecret, "Password")
		if spacious {
			d.Row("")
		}
	} else {
		m.field(d, fieldIdentity, "Identity")
		m.field(d, fieldSecret, "Passphrase")
	}
	sudo := "Sudo password"
	if m.labelWidth() < 15 {
		sudo = "Sudo"
	}
	m.field(d, fieldSudo, sudo)
	if m.height >= 15 {
		d.Row(theme.Rule(d.Width))
	}
	if m.errorMessage != "" {
		d.Row(errorStyle.Render(m.errorMessage))
	} else if m.height >= 16 {
		message := "Ctrl+U clears the active field."
		if m.original.Imported {
			message = "Secrets use the keyring. SSH file changes require review."
			if m.focus == fieldIdentity {
				message = "Ctrl+K browses ~/.ssh. Ctrl+U clears the path."
			}
		}
		d.Row(theme.Muted(message))
	}
	if spacious {
		d.Row("")
	}
	focus := ""
	if m.focus == fieldSave {
		focus = "ctrl+s"
	}
	d.Buttons("Esc  Cancel", "Ctrl+S  Save", "ctrl+s", focus)
	if m.focus == fieldSave {
		d.Follow()
	}
	return d
}

func (m *ConnectionForm) dialog() *theme.Dialog {
	if m.review != nil {
		return m.reviewDialog()
	}
	if m.picker != nil {
		return m.picker.dialog(m.width, m.height)
	}
	return m.editor()
}

// View renders the editor, key picker or review using a single layout.
func (m *ConnectionForm) View() string {
	d := m.dialog()
	if m.review != nil && !d.Fits() {
		return theme.ResizeDialog(m.width, m.height)
	}
	return d.View()
}

// PointField handles clicks using the same rows that were painted.
func (m *ConnectionForm) PointField(x, y int) string {
	d := m.dialog()
	if m.review != nil && !d.Fits() {
		return ""
	}
	key := d.Hit(x, y)
	if index, err := strconv.Atoi(key); err == nil {
		if m.picker != nil {
			m.picker.index = index
			return "enter"
		}
		m.selectField(index)
		return ""
	}
	return key
}

// PickingIdentity reports whether the key browser owns keyboard input.
func (m *ConnectionForm) PickingIdentity() bool { return m.picker != nil }
