package ui

import (
	"fmt"
	"slices"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

type loginPicker struct {
	id, label      string
	user, password textinput.Model
	entries        []config.Login
	index          int
	removing       bool
}

func (m *Model) openLogins(c config.SSHConnection) tea.Cmd {
	p := &loginPicker{
		id:       c.ID,
		label:    c.Name,
		index:    -1,
		user:     textinput.New(),
		password: textinput.New(),
	}
	if c.Options != nil && !strings.Contains(c.HostPattern, " ") {
		p.label = c.HostPattern
	}
	if m.sshConfigManager != nil {
		p.entries = m.sshConfigManager.Logins(c.ID)
	}
	p.user.Prompt = "Username  "
	p.user.CharLimit = 128
	p.password.Prompt = "Password  "
	p.password.EchoMode = textinput.EchoPassword
	p.password.CharLimit = 4096
	p.password.Placeholder = "Optional"
	m.loginPicker = p
	return p.user.Focus()
}

func (p *loginPicker) selectEntry(i int) {
	p.index = i
	p.password.Reset()
	p.password.Blur()
	p.user.Focus()
	p.user.Reset()
	if i >= 0 {
		p.user.SetValue(p.entries[i].Username)
		p.user.CursorEnd()
	}
}

func (m *Model) loginKey(k tea.KeyMsg) tea.Cmd {
	p := m.loginPicker
	store := m.sshConfigManager
	user := p.user.Value()
	if (m.width < 38 || m.height < 12) && k.Type != tea.KeyEsc && k.Type != tea.KeyCtrlC {
		return nil
	}
	if p.removing {
		p.removing = false
		if k.String() == "y" && !k.Paste && store != nil {
			err := store.ForgetLogin(p.id, user)
			p.entries = store.Logins(p.id)
			p.selectEntry(-1)
			if err != nil {
				m.problem("Logins", err.Error())
			} else {
				m.success("Logins", "Removed "+user)
			}
		}
		return nil
	}
	switch k.Type {
	case tea.KeyEsc, tea.KeyCtrlC:
		p.password.Reset()
		m.loginPicker = nil
	case tea.KeyUp, tea.KeyDown:
		if p.password.Focused() {
			return nil
		}
		count := len(p.entries) + 1
		step := 1
		if k.Type == tea.KeyUp {
			step = -1
		}
		p.selectEntry((p.index+1+step+count)%count - 1)
	case tea.KeyTab, tea.KeyShiftTab:
		if p.password.Focused() {
			p.password.Blur()
			return p.user.Focus()
		}
		if user == "" {
			return nil
		}
		p.user.Blur()
		return p.password.Focus()
	case tea.KeyCtrlD:
		if p.index >= 0 && !p.password.Focused() {
			p.removing = true
		}
	case tea.KeyCtrlS, tea.KeyEnter, tea.KeyCtrlF:
		if user == "" || k.Paste {
			return nil
		}
		if store == nil {
			m.problem("Logins", "Local profiles unavailable")
			return nil
		}
		if k.Type == tea.KeyCtrlS {
			if err := store.SaveLogin(p.id, user, p.password.Value()); err != nil {
				m.problem("Logins", err.Error())
				return nil
			}
			p.entries = store.Logins(p.id)
			p.selectEntry(
				slices.IndexFunc(
					p.entries,
					func(l config.Login) bool { return l.Username == user },
				),
			)
			m.success("Logins", "Saved "+user)
			return nil
		}
		c, err := store.ConnectAs(p.id, user, p.index >= 0)
		if err != nil {
			m.problem("Logins", err.Error())
			return nil
		}
		c.LoginPassword = p.password.Value()
		p.password.Reset()
		m.loginPicker = nil
		if k.Type == tea.KeyCtrlF {
			return m.openFiles(c)
		}
		return m.handleSelectedConnection(&c)
	default:
		var cmd tea.Cmd
		if p.password.Focused() {
			p.password, cmd = p.password.Update(k)
		} else {
			p.user, cmd = p.user.Update(k)
			if p.user.Value() != user {
				p.index = -1
				p.password.Reset()
			}
		}
		return cmd
	}
	return nil
}

func (p *loginPicker) view(w, h int) string {
	if w < 38 || h < 10 {
		return theme.Card(w, h, "Logins", "Enlarge terminal · Esc to close")
	}
	label := theme.Label(p.label)
	if p.removing {
		return theme.Card(w, h, "Remove saved login?", theme.Label(p.user.Value())+" · "+label+
			"\n\nRemove this login and its saved password?\n\ny  Remove     Esc  Keep")
	}
	title := "Connect once to " + label
	info := fmt.Sprintf("↑↓  %d saved · Type for one use", len(p.entries))
	if p.index >= 0 {
		title = "Saved login · " + label
		entry := p.entries[p.index]
		info = fmt.Sprintf("%d/%d  %s", p.index+1, len(p.entries), theme.Label(entry.Endpoint))
		if entry.Reference != "" {
			info += "  ·  Keyring"
		}
	} else if len(p.entries) == 0 {
		info = "Default login stays unchanged."
	}
	user, password := p.user, p.password
	user.Width = max(1, min(50, w-18))
	password.Width = user.Width
	rows := []string{
		theme.Muted(info),
		"",
		user.View(),
		password.View(),
		"",
		theme.Muted("Ctrl+S saves · Passwords use the keyring."),
	}
	return theme.Card(w, h, title, strings.Join(rows, "\n"))
}

func (m *Model) openFiles(c config.SSHConnection) tea.Cmd {
	m.scpManager = components.NewSCPManager(c)
	m.state = StateSCPFileManager
	m.connectionList.Reset()
	m.scpManager.SetPrompt(m.promptFor(m.scpManager))
	initCmd := m.scpManager.Init()
	height := max(m.height-headerHeight-footerHeight, 12)
	_, sizeCmd := m.scpManager.Update(tea.WindowSizeMsg{Width: m.width, Height: height})
	return tea.Batch(initCmd, sizeCmd)
}
