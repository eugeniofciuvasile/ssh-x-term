package components

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// RenameModal edits the display label of a single connection.
type RenameModal struct {
	textInput   textinput.Model
	currentName string
	host        string
	confirmed   bool
	canceled    bool
	width       int
	height      int
}

// NewRenameModal creates a rename modal.
func NewRenameModal(currentName, host string) *RenameModal {
	ti := textinput.New()
	ti.SetValue(currentName)
	ti.Focus()
	ti.CharLimit = 100
	ti.Width = 40
	ti.Prompt = "New Name: "
	ti.PromptStyle = focusedStyle
	ti.TextStyle = focusedStyle

	return &RenameModal{
		textInput:   ti,
		currentName: currentName,
		host:        host,
	}
}

// Init returns the initial Bubble Tea command for this component.
func (m *RenameModal) Init() tea.Cmd {
	return textinput.Blink
}

// Update handles a Bubble Tea event and returns any follow-up command.
func (m *RenameModal) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.SetSize(msg.Width, msg.Height)
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			if m.textInput.Value() != "" {
				m.confirmed = true
				return m, nil
			}
		case "esc":
			m.canceled = true
			return m, nil
		case "ctrl+c":
			m.canceled = true
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.textInput, cmd = m.textInput.Update(msg)
	return m, cmd
}

// View renders the current state within the assigned terminal cells.
func (m *RenameModal) View() string {
	return formCard(
		m.width,
		m.height,
		"Rename   /   "+theme.Label(m.host),
		[]string{
			"",
			formField(min(64, m.width-6), "Name", m.textInput, true),
			"",
			theme.Muted("Enter  Save     Esc  Cancel"),
		},
		"",
	)
}

// SetSize updates the available cell dimensions after a terminal resize.
func (m *RenameModal) SetSize(width, height int) {
	m.width = width
	m.height = height
}

// IsConfirmed reports whether the user explicitly confirmed the action.
func (m *RenameModal) IsConfirmed() bool {
	return m.confirmed
}

// IsCanceled reports whether the user dismissed this control.
func (m *RenameModal) IsCanceled() bool {
	return m.canceled
}

// Value returns the current input for the parent action.
func (m *RenameModal) Value() string {
	return m.textInput.Value()
}
