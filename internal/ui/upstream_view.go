package ui

import (
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

type upstreamEditor struct {
	profile config.Upstream
	inputs  [5]textinput.Model
	index   int
}

func newUpstreamEditor(p config.Upstream) *upstreamEditor {
	if p.ID == "" {
		p.Kind, p.Port = config.SOCKS5, 1080
	}
	e := &upstreamEditor{profile: p}
	for i, value := range []string{p.Name, p.Host, strconv.Itoa(p.Port), p.User, ""} {
		in := textinput.New()
		in.Prompt = ""
		in.SetValue(value)
		in.CursorEnd()
		in.PlaceholderStyle = theme.Ink(theme.P.Muted)
		e.inputs[i] = in
	}
	e.inputs[1].Placeholder = "Hostname or IP without a scheme"
	e.inputs[3].Placeholder = "Optional"
	e.inputs[4].EchoMode = textinput.EchoPassword
	e.inputs[4].EchoCharacter = '•'
	if p.User != "" {
		e.inputs[4].Placeholder = "Blank keeps matching login"
	}
	e.focus(0)
	return e
}

func (e *upstreamEditor) focus(i int) tea.Cmd {
	e.inputs[e.index].Blur()
	e.index = i
	return e.inputs[i].Focus()
}

func (e *upstreamEditor) values() (config.Upstream, string) {
	p := e.profile
	p.Name = strings.TrimSpace(e.inputs[0].Value())
	p.Host = strings.TrimSpace(e.inputs[1].Value())
	p.Port, _ = strconv.Atoi(e.inputs[2].Value())
	p.User = e.inputs[3].Value()
	return p, e.inputs[4].Value()
}

func (e *upstreamEditor) update(k tea.KeyMsg) tea.Cmd {
	switch k.String() {
	case "ctrl+t":
		if e.profile.Kind == config.SOCKS5 {
			e.profile.Kind = config.HTTPConnect
		} else {
			e.profile.Kind = config.SOCKS5
		}
	case "ctrl+d":
		e.profile.LocalDNS = !e.profile.LocalDNS
	case "ctrl+l":
		e.profile.TLS = !e.profile.TLS
	case "tab", "enter", "down":
		return e.focus((e.index + 1) % len(e.inputs))
	case "shift+tab", "up":
		return e.focus((e.index + len(e.inputs) - 1) % len(e.inputs))
	case "ctrl+u":
		e.inputs[e.index].Reset()
	default:
		var cmd tea.Cmd
		e.inputs[e.index], cmd = e.inputs[e.index].Update(k)
		return cmd
	}
	return nil
}

func (e *upstreamEditor) draw(d *theme.Dialog) {
	p := e.profile
	protocol := "SOCKS5"
	if p.Kind == config.HTTPConnect {
		protocol = "HTTP CONNECT"
	}
	via := "Proxy"
	if p.LocalDNS {
		via = "Local"
	}
	security := "Off"
	if p.TLS {
		security = "Verify certificate"
	}
	for _, option := range []struct{ key, label, value string }{
		{"ctrl+t", "Type", protocol},
		{"ctrl+d", "Target DNS", via},
		{"ctrl+l", "Proxy TLS", security},
	} {
		d.Row(theme.Between(theme.Muted(theme.Fit(option.label, 16))+theme.Accent(option.value),
			theme.Muted("Ctrl+"+strings.ToUpper(option.key[5:])), d.Width))
		d.Bind(0, d.Width, option.key)
	}
	d.Row(theme.Rule(d.Width))
	for i, label := range []string{"Name", "Proxy host", "Port", "Username", "Password"} {
		in := e.inputs[i]
		in.Width = max(1, d.Width-20)
		in.SetCursor(in.Position())
		prefix := "  "
		if e.index == i {
			prefix = "› "
		}
		line := theme.Fit(prefix+label, 16) + in.View()
		if i == e.index {
			line = theme.Selection(line, d.Width)
		}
		d.Row(line)
		d.Bind(0, d.Width, strconv.Itoa(i))
	}
	d.Row(theme.Rule(d.Width))
	d.Paragraph("Remote logins require TLS. Passwords stay in the local keyring.", theme.Muted)
}

func (u *upstreamMenu) dialog(w, h int) *theme.Dialog {
	title := "Upstream proxy"
	if u.editor != nil {
		title = "Edit upstream"
		if u.editor.profile.ID == "" {
			title = "New upstream"
		}
	}
	d := theme.NewDialog(w, h, title, theme.Label(u.hostName))
	switch {
	case u.saving:
		d.Row(theme.Muted("Saving proxy settings…"))
	case u.confirm:
		p := u.selected()
		verb := "Delete"
		if u.editor != nil {
			p, _ = u.editor.values()
			verb = "Save"
			uses := theme.CountLabel(u.store.Uses(p.ID), "host", "hosts")
			d.Paragraph("This changes a proxy assigned to "+uses+".", theme.Text)
			if u.editor.profile.User != "" && p.User == "" {
				d.Paragraph("The saved login will be removed.", theme.Accent)
			}
		}
		d.Paragraph(p.Summary(), theme.Text)
		d.Row(theme.Rule(d.Width))
		d.Buttons("Esc  Back", "Y  "+verb, "Y", "esc")
	case u.editor != nil:
		u.editor.draw(d)
		if u.message != "" {
			d.Paragraph(u.message, theme.Accent)
		}
		d.Buttons("Esc  Back", "Ctrl+S  Save", "ctrl+s", "")
	default:
		d.Row(theme.Muted("Current route   ") + theme.Accent(theme.Label(u.effective)))
		d.Row(theme.Rule(d.Width))
		count := max(1, min(10, h-13))
		start := max(0, min(u.index-count/2, len(u.store.Profiles)+1-count))
		for i := start; i < min(start+count, len(u.store.Profiles)+1); i++ {
			id, name, detail := "", "Direct", "Keep any jump host policy"
			if i > 0 {
				p := u.store.Profiles[i-1]
				id, name, detail = p.ID, p.Name, p.Address()
			}
			mark := "  "
			if id == u.assigned {
				mark = "✓ "
			}
			row := theme.Between(mark+theme.Label(name), theme.Label(detail), d.Width-2)
			if i == u.index {
				d.Row(theme.Selection("› "+row, d.Width))
			} else {
				d.Row(theme.Text("  " + row))
			}
			d.Bind(0, d.Width, strconv.Itoa(i))
		}
		d.Row(theme.Rule(d.Width))
		if u.index > 0 {
			d.Paragraph(u.selected().Summary(), theme.Text)
		} else {
			d.Row(theme.Muted("a  Create a SOCKS5 or HTTP CONNECT profile"))
		}
		if u.message != "" {
			d.Paragraph(u.message, theme.Accent)
		}
		d.Buttons("Esc  Back", "Enter  Apply", "enter", "enter")
	}
	return d
}
