package components

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

// BitwardenUnlockForm collects the master password for a locked vault.
type BitwardenUnlockForm struct {
	Account       config.BitwardenConfig
	passwordInput textinput.Model
	submitted     bool
	canceled      bool
	errorMsg      string
	width         int
	height        int
}

// NewBitwardenUnlockForm creates a Bitwarden unlock form.
func NewBitwardenUnlockForm() *BitwardenUnlockForm {
	ti := textinput.New()
	ti.Placeholder = "Vault Password"
	ti.EchoMode = textinput.EchoPassword
	ti.Focus()
	ti.Width = 50
	// Apply our generic input styles
	ti.PromptStyle = focusedStyle
	ti.TextStyle = focusedStyle

	return &BitwardenUnlockForm{
		passwordInput: ti,
	}
}

// Init returns the initial Bubble Tea command for this component.
func (f *BitwardenUnlockForm) Init() tea.Cmd {
	return textinput.Blink
}

// Update handles resizing, cancellation and password submission.
func (f *BitwardenUnlockForm) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if f.submitted || f.canceled {
		return f, nil
	}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		f.SetSize(msg.Width, msg.Height)
		return f, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			f.canceled = true
			return f, nil
		case "enter":
			if f.passwordInput.Value() == "" {
				f.errorMsg = "Password required"
				return f, nil
			}
			f.submitted = true
			return f, nil
		}
	}
	var cmd tea.Cmd
	f.passwordInput, cmd = f.passwordInput.Update(msg)
	return f, cmd
}

// View shows the selected server and account alongside the unlock prompt.
func (f *BitwardenUnlockForm) View() string {
	return vaultCredentialCard(
		f.width,
		f.height,
		f.Account,
		"Unlock Bitwarden",
		"Password",
		f.passwordInput,
		f.errorMsg,
	)
}

// SetSize updates the available cell dimensions after a terminal resize.
func (f *BitwardenUnlockForm) SetSize(width, height int) {
	f.width = width
	f.height = height
}

// IsSubmitted reports whether the form is ready for its parent to process.
func (f *BitwardenUnlockForm) IsSubmitted() bool {
	return f.submitted
}

// IsCanceled reports whether the user dismissed this control.
func (f *BitwardenUnlockForm) IsCanceled() bool {
	return f.canceled
}

// Password returns the submitted master password for the immediate authentication step.
func (f *BitwardenUnlockForm) Password() string {
	return f.passwordInput.Value()
}

// SetError shows an authentication error in the form.
func (f *BitwardenUnlockForm) SetError(msg string) {
	f.errorMsg = msg
}

// ResetSubmitted allows the form to process another submission.
func (f *BitwardenUnlockForm) ResetSubmitted() {
	f.submitted = false
}
