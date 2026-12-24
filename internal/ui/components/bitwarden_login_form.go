package components

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

// BitwardenLoginForm collects the master password and optional second factor in separate steps.
type BitwardenLoginForm struct {
	Account       config.BitwardenConfig
	passwordInput textinput.Model
	otpInput      textinput.Model
	stage         int // 0 = password, 1 = otp
	submitted     bool
	canceled      bool
	errorMsg      string
	width         int
	height        int
}

// NewBitwardenLoginForm creates a Bitwarden login form.
func NewBitwardenLoginForm() *BitwardenLoginForm {
	ti := textinput.New()
	ti.Placeholder = "Master Password"
	ti.EchoMode = textinput.EchoPassword
	ti.Focus()
	ti.Width = 50

	ti.PromptStyle = focusedStyle
	ti.TextStyle = focusedStyle

	return &BitwardenLoginForm{
		passwordInput: ti,
		stage:         0,
	}
}

// Init returns the initial Bubble Tea command for this component.
func (f *BitwardenLoginForm) Init() tea.Cmd {
	return textinput.Blink
}

// Update handles a Bubble Tea event and returns any follow-up command.
func (f *BitwardenLoginForm) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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
			switch f.stage {
			case 0:
				if f.passwordInput.Value() == "" {
					f.errorMsg = "Password required"
					return f, nil
				}
				// Move to Stage 2: OTP
				f.stage = 1
				f.errorMsg = "" // Clear errors

				f.otpInput = textinput.New()
				f.otpInput.EchoMode = textinput.EchoPassword
				f.otpInput.Placeholder = "Six digits or blank if disabled"
				f.otpInput.CharLimit = 7
				f.otpInput.Focus()
				f.otpInput.Width = 40
				f.otpInput.PromptStyle = focusedStyle
				f.otpInput.TextStyle = focusedStyle

				return f, nil
			case 1:
				code := f.otpInput.Value()
				if code != "" && (len(code) != 6 || strings.Trim(code, "0123456789") != "") {
					f.errorMsg = "Enter a six-digit authenticator code."
					return f, nil
				}
				f.submitted = true
				return f, nil
			}
		}
	}

	var cmd tea.Cmd
	switch f.stage {
	case 0:
		f.passwordInput, cmd = f.passwordInput.Update(msg)
	case 1:
		f.otpInput, cmd = f.otpInput.Update(msg)
	}
	return f, cmd
}

// View shows the selected server and account alongside the credential prompt.
func (f *BitwardenLoginForm) View() string {
	if f.stage == 1 {
		return vaultCredentialCard(
			f.width,
			f.height,
			f.Account,
			"Bitwarden   /   Authenticator code",
			"Code",
			f.otpInput,
			f.errorMsg,
		)
	}
	return vaultCredentialCard(
		f.width,
		f.height,
		f.Account,
		"Bitwarden   /   Sign in",
		"Password",
		f.passwordInput,
		f.errorMsg,
	)
}

// SetSize updates the available cell dimensions after a terminal resize.
func (f *BitwardenLoginForm) SetSize(width, height int) {
	f.width = width
	f.height = height
}

// IsSubmitted reports whether the form is ready for its parent to process.
func (f *BitwardenLoginForm) IsSubmitted() bool {
	return f.submitted
}

// IsCanceled reports whether the user dismissed this control.
func (f *BitwardenLoginForm) IsCanceled() bool {
	return f.canceled
}

// Password returns the submitted master password for the immediate authentication step.
func (f *BitwardenLoginForm) Password() string {
	return f.passwordInput.Value()
}

// OTP returns the optional one-time code for this login attempt.
func (f *BitwardenLoginForm) OTP() string {
	return f.otpInput.Value()
}

// SetError shows an authentication error in the form.
func (f *BitwardenLoginForm) SetError(msg string) {
	f.errorMsg = msg
}

// ResetSubmitted allows the form to process another submission.
func (f *BitwardenLoginForm) ResetSubmitted() {
	f.submitted = false
}
