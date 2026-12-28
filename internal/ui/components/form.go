package components

import (
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

const (
	fieldName = iota
	fieldHost
	fieldPort
	fieldUser
	fieldIdentity
	fieldSecret
	fieldSudo
	fieldSave
)

// ConnectionForm keeps the original profile separate from editable values
// and from the immutable file change awaiting approval.
type ConnectionForm struct {
	original             config.SSHConnection
	inputs               [fieldSave]textinput.Model
	focus                int
	editing, usePassword bool
	submitted, canceled  bool
	width, height        int
	errorMessage         string
	picker               *identityPicker
	review               *config.SSHConfigEdit
	approve              bool
}

// NewConnectionForm creates a draft. Imported secrets are always entered blind.
func NewConnectionForm(conn *config.SSHConnection) *ConnectionForm {
	m := &ConnectionForm{editing: conn != nil}
	c := config.SSHConnection{Port: 22, UsePassword: true}
	if conn != nil {
		c = *conn
		if c.Imported {
			c.Password, c.SudoPassword = "", ""
		}
	}
	m.original, m.usePassword = c, c.UsePassword
	values := [...]string{
		c.Name, c.Host, strconv.Itoa(c.Port), c.Username, c.KeyFile, c.Password, c.SudoPassword,
	}
	labels := [...]string{
		"Display name", "Hostname or IP", "22", "Login name", "~/.ssh/id_ed25519",
		"Optional", "Optional",
	}
	for i, value := range values {
		in := textinput.New()
		in.Prompt = ""
		in.Placeholder = labels[i]
		in.PlaceholderStyle = theme.Ink(theme.P.Muted)
		if i == fieldSecret || i == fieldSudo {
			in.EchoMode = textinput.EchoPassword
			in.EchoCharacter = '•'
			if c.Imported {
				in.Placeholder = "Leave blank to keep saved secret"
			}
		}
		in.SetValue(value)
		m.inputs[i] = in
	}
	m.selectField(fieldName)
	return m
}

// Init starts the text cursor.
func (m *ConnectionForm) Init() tea.Cmd { return textinput.Blink }

func (m *ConnectionForm) selectField(index int) tea.Cmd {
	if m.focus != fieldSave {
		m.inputs[m.focus].Blur()
	}
	m.focus = index
	if index == fieldSave {
		return nil
	}
	return m.inputs[index].Focus()
}

func (m *ConnectionForm) move(step int) tea.Cmd {
	next := (m.focus + step + fieldSave + 1) % (fieldSave + 1)
	if next == fieldIdentity && m.usePassword {
		next += step
	}
	return m.selectField(next)
}

// Update handles navigation synchronously so rapid Tab and Enter presses
// cannot land in a different field while an earlier key is still queued.
func (m *ConnectionForm) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch k := msg.(type) {
	case tea.WindowSizeMsg:
		m.SetSize(k.Width, k.Height)
		return m, nil
	case tea.KeyMsg:
		if m.review != nil {
			m.reviewKey(k)
			return m, nil
		}
		if m.picker != nil {
			return m, m.pickIdentity(k)
		}
		m.errorMessage = ""
		switch k.Type {
		case tea.KeyEsc, tea.KeyCtrlC:
			m.canceled = true
			return m, nil
		case tea.KeyCtrlS:
			return m, m.submit()
		case tea.KeyEnter:
			if m.focus == fieldSave {
				return m, m.submit()
			}
			return m, m.move(1)
		case tea.KeyTab, tea.KeyDown:
			return m, m.move(1)
		case tea.KeyShiftTab, tea.KeyUp:
			return m, m.move(-1)
		case tea.KeyCtrlP:
			m.inputs[fieldSecret].Reset()
			m.usePassword = !m.usePassword
			if m.usePassword {
				return m, m.selectField(fieldSecret)
			}
			return m, m.selectField(fieldIdentity)
		case tea.KeyCtrlK:
			if !m.usePassword {
				m.selectField(fieldIdentity)
				m.picker = newIdentityPicker()
			}
			return m, nil
		case tea.KeyCtrlU:
			if m.focus != fieldSave {
				m.inputs[m.focus].Reset()
			}
			return m, nil
		}
	}
	if m.focus == fieldSave || m.picker != nil || m.review != nil {
		return m, nil
	}
	var cmd tea.Cmd
	m.inputs[m.focus], cmd = m.inputs[m.focus].Update(msg)
	return m, cmd
}

// SetSize updates field viewports without moving the cursor in long paths.
func (m *ConnectionForm) SetSize(width, height int) {
	m.width, m.height = width, height
	for i := range m.inputs {
		in := &m.inputs[i]
		in.Width = m.inputWidth(i)
		in.SetCursor(in.Position())
	}
}

// IsCanceled reports whether the draft was discarded.
func (m *ConnectionForm) IsCanceled() bool { return m.canceled }

// IsSubmitted reports whether a valid draft or confirmed review is ready.
func (m *ConnectionForm) IsSubmitted() bool { return m.submitted }

// Connection builds the draft without changing any source-specific metadata.
func (m *ConnectionForm) Connection() config.SSHConnection {
	c := m.original
	value := func(i int) string { return strings.TrimSpace(m.inputs[i].Value()) }
	c.Name, c.Host, c.Username = value(fieldName), value(fieldHost), value(fieldUser)

	c.Port = 22
	if raw := value(fieldPort); raw != "" {
		c.Port, _ = strconv.Atoi(raw)
	}
	c.UsePassword = m.usePassword
	if !m.usePassword || !c.Imported {
		c.KeyFile = value(fieldIdentity)
	}
	c.Password = m.inputs[fieldSecret].Value()
	c.SudoPassword = m.inputs[fieldSudo].Value()
	return c
}

func (m *ConnectionForm) submit() tea.Cmd {
	c := m.Connection()
	fail := func(index int, message string) tea.Cmd {
		m.errorMessage = message
		return m.selectField(index)
	}
	switch {
	case c.Name == "":
		return fail(fieldName, "Enter a display name.")
	case c.Host == "":
		return fail(fieldHost, "Enter a hostname or IP address.")
	case c.Port < 1 || c.Port > 65535:
		return fail(fieldPort, "Use a port from 1 to 65535.")
	case c.Username == "":
		return fail(fieldUser, "Enter a login name.")
	case !c.UsePassword && c.KeyFile == "" && len(c.PrivateKey) == 0:
		if !c.Imported || m.original.UsePassword || m.original.KeyFile != "" {
			return fail(fieldIdentity, "Enter a path or press Ctrl+K to choose a key.")
		}
	}
	if c.ID == "" {
		name := strings.ReplaceAll(c.Name, " ", "_")
		m.original.ID = name + "_" + strconv.FormatInt(time.Now().UnixNano(), 10)
	}
	m.submitted = true
	return nil
}
