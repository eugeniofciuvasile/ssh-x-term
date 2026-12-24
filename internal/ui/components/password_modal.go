package components

import (
	"time"

	"github.com/atotto/clipboard"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// PasswordEntry pairs a sensitive value with a label for the credential picker.
type PasswordEntry struct {
	Label    string
	Password string
}

// PasswordModal presents masked credentials until the user explicitly reveals one.
type PasswordModal struct {
	write       func(string) (tea.Cmd, error)
	revealUntil time.Time
	reveal      bool
	entries     []PasswordEntry
	index       int
	copied      bool
	canceled    bool
	width       int
	height      int
}

// ClipboardErrorMsg reports an unavailable clipboard without including its contents.
type ClipboardErrorMsg struct{}

type resetCopiedMsg struct{}
type hideCredentialMsg time.Time

// NewPasswordModal creates a password modal.
func NewPasswordModal(password string) *PasswordModal {
	return &PasswordModal{
		entries: []PasswordEntry{{Label: "Password", Password: password}},
	}
}

// NewMultiPasswordModal creates a multi password modal.
func NewMultiPasswordModal(entries []PasswordEntry) *PasswordModal {
	return &PasswordModal{
		entries: entries,
	}
}

// Init returns the initial Bubble Tea command for this component.
func (m *PasswordModal) Init() tea.Cmd {
	return nil
}

// CopyToClipboard writes text to the platform clipboard and reports provider failures.
func CopyToClipboard(text string) error {
	return clipboard.WriteAll(text)
}

// Update handles a Bubble Tea event and returns any follow-up command.
func (m *PasswordModal) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.SetSize(msg.Width, msg.Height)
		return m, nil

	case hideCredentialMsg:
		if m.revealUntil.Equal(time.Time(msg)) {
			m.reveal = false
		}
		return m, nil
	case resetCopiedMsg:
		m.copied = false
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "v":
			m.reveal = !m.reveal
			if m.reveal {
				const duration = 10 * time.Second
				until := time.Now().Add(duration)
				m.revealUntil = until
				return m, tea.Tick(duration, func(time.Time) tea.Msg {
					return hideCredentialMsg(until)
				})
			}
		case "up", "k":
			m.reveal = false
			if m.index > 0 {
				m.index--
				m.copied = false
			}
		case "down", "j":
			m.reveal = false
			if m.index < len(m.entries)-1 {
				m.index++
				m.copied = false
			}
		case "c", "C":
			if len(m.entries) > 0 && m.entries[m.index].Password != "" {
				if m.write == nil {
					return m, nil
				}
				expiry, err := m.write(m.entries[m.index].Password)
				if err != nil {
					return m, func() tea.Msg { return ClipboardErrorMsg{} }
				}
				m.copied = true
				return m, tea.Batch(expiry, tea.Tick(
					2*time.Second,
					func(time.Time) tea.Msg { return resetCopiedMsg{} },
				))
			}
		case "esc", "enter", "q":
			m.canceled = true
			return m, nil
		case "ctrl+c":
			m.canceled = true
			return m, nil
		}
	}

	return m, nil
}

// View renders the current state within the assigned terminal cells.
func (m *PasswordModal) View() string {
	rows := []string{""}
	for i, entry := range m.entries {
		value := "••••••••"
		if entry.Password == "" {
			value = "Not stored"
		} else if m.reveal && m.index == i {
			value = theme.Clean(entry.Password)
		}
		line := "  " + theme.Fit(entry.Label, 17) + value
		if i == m.index {
			line = theme.Selection("›"+line[1:], min(64, m.width-6))
		}
		rows = append(rows, line)
	}
	hint := "v  Reveal     c  Copy     Esc  Close"
	if m.reveal {
		hint = "v  Hide       c  Copy     Esc  Close"
	}
	if m.copied {
		hint = "Copied to clipboard"
	}
	rows = append(rows, "", theme.Muted(hint))
	return formCard(m.width, m.height, "Credentials", rows, "")
}

// SetSize updates the available cell dimensions after a terminal resize.
func (m *PasswordModal) SetSize(width, height int) {
	m.width = width
	m.height = height
}

// IsCanceled reports whether the user dismissed this control.
func (m *PasswordModal) IsCanceled() bool {
	return m.canceled
}
