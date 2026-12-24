package components

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// SSHPassphraseForm collects a temporary private-key passphrase or SSH login password.
type SSHPassphraseForm struct {
	KeyFile    string
	textInput  textinput.Model
	Connection config.SSHConnection
	submitted  bool
	canceled   bool
	width      int
	height     int
}

// NewSSHPassphraseForm creates a masked SSH credential prompt.
func NewSSHPassphraseForm(conn config.SSHConnection) *SSHPassphraseForm {
	ti := textinput.New()
	ti.Placeholder = "Key Passphrase or Password"
	ti.EchoMode = textinput.EchoPassword
	ti.Focus()
	ti.Width = 50
	ti.PromptStyle = focusedStyle
	ti.TextStyle = focusedStyle

	return &SSHPassphraseForm{
		textInput:  ti,
		Connection: conn,
	}
}

// Init returns the initial Bubble Tea command for this component.
func (f *SSHPassphraseForm) Init() tea.Cmd {
	return textinput.Blink
}

// Update handles a Bubble Tea event and returns any follow-up command.
func (f *SSHPassphraseForm) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		f.SetSize(msg.Width, msg.Height)
		return f, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "esc", "ctrl+c":
			f.canceled = true
			return f, nil
		case "enter":
			f.submitted = true
			return f, nil
		}
	}

	var cmd tea.Cmd
	f.textInput, cmd = f.textInput.Update(msg)
	return f, cmd
}

// View renders the current state within the assigned terminal cells.
func (f *SSHPassphraseForm) View() string {
	label, detail := "Password", f.Connection.Username+"@"+f.Connection.Host
	if f.KeyFile != "" {
		label, detail = "Passphrase", f.KeyFile
	}
	return formCard(
		f.width,
		f.height,
		"Authenticate   /   "+theme.Label(f.Connection.Name),
		[]string{
			theme.Muted(theme.Label(detail)),
			"",
			formField(min(64, f.width-6), label, f.textInput, true),
			"",
			theme.Muted("Used for this connection only."),
		},
		"",
	)
}

// SetSize updates the available cell dimensions after a terminal resize.
func (f *SSHPassphraseForm) SetSize(width, height int) {
	f.width = width
	f.height = height
}

// IsSubmitted reports whether the form is ready for its parent to process.
func (f *SSHPassphraseForm) IsSubmitted() bool {
	return f.submitted
}

// IsCanceled reports whether the user dismissed this control.
func (f *SSHPassphraseForm) IsCanceled() bool {
	return f.canceled
}

// Value returns the current input for the parent action.
func (f *SSHPassphraseForm) Value() string {
	return f.textInput.Value()
}
