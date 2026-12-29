package components

import (
	"strconv"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

type proxyDraft struct {
	limit          int
	user, password string
}

type accessEditor struct {
	fields    [3]textinput.Model
	focus     int
	protected bool
	warning   string
}

func newAccessEditor(draft proxyDraft) *accessEditor {
	e := &accessEditor{protected: draft.user != ""}
	for i, value := range []string{strconv.Itoa(draft.limit), draft.user, draft.password} {
		in := textinput.New()
		in.Prompt = ""
		in.SetValue(value)
		in.CursorEnd()
		e.fields[i] = in
	}
	e.fields[2].EchoMode = textinput.EchoPassword
	e.fields[2].EchoCharacter = '•'
	e.fields[0].Focus()
	return e
}

// ReviewingAccess reports whether the proxy access dialog owns input.
func (f *TunnelForm) ReviewingAccess() bool { return f.editor != nil || f.removeAuth }

// ProxyAccessHints describes the current tunnel access dialog and shortcuts.
func (f *TunnelForm) ProxyAccessHints() []string {
	switch {
	case f.removeAuth:
		return []string{"Esc", "Back", "Y", "Remove protection"}
	case f.editor != nil:
		return []string{"Ctrl+P", "Method", "Tab", "Next", "Ctrl+S", "Apply", "Esc", "Back"}
	case f.tunnelType == config.TunnelTypeDynamic:
		return []string{
			"Ctrl+K", "Access", "Ctrl+S", "Save", "Ctrl+E", "Reconnect",
			"Tab", "Next", "Ctrl+R", "Plan", "Esc", "Back",
		}
	}
	return nil
}

// ProxyPassword returns only the newly typed listener password for the save command.
func (f *TunnelForm) ProxyPassword() string {
	if f.tunnelType != config.TunnelTypeDynamic {
		return ""
	}
	return f.access.password
}

// ResumeTunnel restores the draft after a failed storage operation.
func (f *TunnelForm) ResumeTunnel() {
	f.submitted = false
}

func (e *accessEditor) selectField(index int) tea.Cmd {
	e.fields[e.focus].Blur()
	e.focus = index
	return e.fields[index].Focus()
}

func (f *TunnelForm) updateAccess(msg tea.Msg) tea.Cmd {
	e := f.editor
	if k, ok := msg.(tea.KeyMsg); ok {
		if !k.Paste {
			switch k.String() {
			case "esc", "ctrl+c":
				f.editor = nil
				return nil
			case "ctrl+p":
				e.protected = !e.protected
				e.warning = ""
				if e.protected {
					return e.selectField(1)
				}
				e.fields[2].Reset()
				return e.selectField(0)
			case "tab", "down", "shift+tab", "up":
				if !e.protected {
					return nil
				}
				step := 1
				if k.Type == tea.KeyUp || k.Type == tea.KeyShiftTab {
					step = 2
				}
				return e.selectField((e.focus + step) % 3)
			case "enter", "ctrl+s":
				if k.Type == tea.KeyEnter && e.protected && e.focus < 2 {
					return e.selectField(e.focus + 1)
				}
				if f.accessDialog().Fits() {
					return f.applyAccess()
				}
				return nil
			}
		}
		e.warning = ""
	}
	var cmd tea.Cmd
	e.fields[e.focus], cmd = e.fields[e.focus].Update(msg)
	return cmd
}

func (f *TunnelForm) applyAccess() tea.Cmd {
	e := f.editor
	n, err := strconv.ParseUint(e.fields[0].Value(), 10, 16)
	if err != nil {
		e.warning = "Enter 0 to 65535 clients."
		return e.selectField(0)
	}
	draft := proxyDraft{limit: int(n)}
	if e.protected {
		draft.user, draft.password = e.fields[1].Value(), e.fields[2].Value()
		if !config.ValidProxyUser(draft.user) {
			e.warning = "Enter a username of 1 to 255 bytes."
			return e.selectField(1)
		}
		keep := f.tunnel.ProxyRef != "" && f.tunnel.ProxyUser == draft.user
		if (!keep && draft.password == "") || len(draft.password) > 255 {
			e.warning = "Enter a password of 1 to 255 bytes."
			return e.selectField(2)
		}
	}
	if draft.user == "" && f.access.user != "" {
		f.autoStart, f.reconnect = false, false
	}
	f.access, f.editor, f.errorMessage = draft, nil, ""
	return nil
}

func (f *TunnelForm) accessDialog() *theme.Dialog {
	d := theme.NewDialog(f.width, f.height, "SOCKS5 access", "This listener")
	if f.removeAuth {
		d.Paragraph("Remove client authentication?", theme.Accent)
		d.Paragraph("Saving removes the local proxy password. The route will no longer "+
			"require a SOCKS5 login.", theme.Text)
		d.Row(theme.Rule(d.Width))
		d.Buttons("Esc  Back", "Y  Remove", "Y", "esc")
		return d
	}
	e := f.editor
	field := func(i int, label string) {
		in := e.fields[i]
		in.Width = max(1, d.Width-22)
		in.SetCursor(in.Position())
		d.Row(formField(d.Width, label, in, e.focus == i))
		d.Bind(0, d.Width, strconv.Itoa(i))
	}
	field(0, "Client limit")
	d.Row(theme.Muted("  0 means unlimited. Includes pending connections."))
	d.Row(theme.Rule(d.Width))
	mode := "No client authentication"
	if e.protected {
		mode = "Username and password"
	}
	d.Row(theme.Between(theme.Chip(mode), theme.Muted("Ctrl+P  Switch"), d.Width))
	d.Bind(0, d.Width, "ctrl+p")
	if e.protected {
		field(1, "Proxy user")
		field(2, "Password")
		if f.tunnel.ProxyRef != "" && f.tunnel.ProxyUser == e.fields[1].Value() {
			d.Paragraph("Blank keeps the saved password.", theme.Muted)
		}
		gold := func(s string) string { return theme.Ink(theme.P.Gold).Render(s) }
		d.Paragraph("Use a separate password. SOCKS5 sends it in cleartext to this listener.", gold)
		d.Paragraph("The system keyring stores the password on this device.", theme.Muted)
	} else {
		d.Paragraph("Anyone who can reach the listener can request a TCP connection.", theme.Muted)
	}
	if e.warning != "" {
		d.Paragraph(e.warning, func(s string) string { return errorStyle.Render(s) })
	}
	d.Row(theme.Rule(d.Width))
	d.Row(theme.Muted("Apply to the draft, then save the tunnel."))
	d.Buttons("Esc  Back", "Ctrl+S  Apply", "ctrl+s", "")
	return d
}

func (f *TunnelForm) accessPoint(x, y int) string {
	d := f.accessDialog()
	if !d.Fits() {
		return ""
	}
	key := d.Hit(x, y)
	if i, err := strconv.Atoi(key); err == nil && f.editor != nil {
		f.editor.selectField(i)
		return ""
	}
	return key
}

func (f *TunnelForm) submitTunnel() {
	if err := f.validate(); err != nil {
		f.errorMessage = err.Error()
		return
	}
	if f.tunnel.ProxyRef != "" &&
		(f.tunnelType != config.TunnelTypeDynamic || f.access.user == "") {
		f.removeAuth = true
		return
	}
	f.submitted = true
}
