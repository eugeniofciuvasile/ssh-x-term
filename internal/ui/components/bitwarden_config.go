package components

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// BitwardenConfigForm edits the local server and email without collecting credentials.
type BitwardenConfigForm struct {
	inputs              [2]textinput.Model
	focus               int
	connect             bool
	external            bool
	account             config.BitwardenConfig
	submitted, canceled bool
	warning             string
	width, height       int
}

// NewBitwardenConfigForm displays a saved selection or the current CLI identity.
func NewBitwardenConfigForm(
	profile config.BitwardenConfig,
	external, connect bool,
) *BitwardenConfigForm {
	f := &BitwardenConfigForm{connect: connect, external: external}
	for i := range f.inputs {
		f.inputs[i] = textinput.New()
		f.inputs[i].Prompt = ""
		f.inputs[i].CharLimit = 320
	}
	f.inputs[0].Placeholder = config.BitwardenCloud
	f.inputs[1].Placeholder = "you@example.com"
	f.inputs[0].SetValue(profile.ServerURL)
	f.inputs[1].SetValue(profile.Email)
	f.setFocus(0)
	return f
}

// Init starts cursor blinking for the active field.
func (f *BitwardenConfigForm) Init() tea.Cmd { return textinput.Blink }

func (f *BitwardenConfigForm) setFocus(index int) {
	f.focus = index
	for i := range f.inputs {
		if i == index {
			f.inputs[i].Focus()
		} else {
			f.inputs[i].Blur()
		}
	}
}

func (f *BitwardenConfigForm) submit() {
	if f.focus == 3 {
		f.account = config.BitwardenConfig{}
	} else {
		account, err := config.BitwardenAccount(f.inputs[0].Value(), f.inputs[1].Value())
		if err != nil {
			f.warning = err.Error()
			return
		}
		f.account = account
	}
	f.submitted = true
}

// Update handles both field navigation and explicit profile selection.
func (f *BitwardenConfigForm) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if f.submitted || f.canceled {
		return f, nil
	}
	count := 4
	if f.connect {
		count = 3
	}
	switch k := msg.(type) {
	case tea.WindowSizeMsg:
		f.SetSize(k.Width, k.Height)
		return f, nil
	case tea.KeyMsg:
		f.warning = ""
		switch k.Type {
		case tea.KeyCtrlC, tea.KeyEsc:
			f.canceled = true
			return f, nil
		case tea.KeyCtrlS:
			f.submit()
			return f, nil
		case tea.KeyEnter:
			if f.focus >= 2 {
				f.submit()
				return f, nil
			}
			fallthrough
		case tea.KeyTab, tea.KeyDown:
			f.setFocus((f.focus + 1) % count)
			return f, nil
		case tea.KeyShiftTab, tea.KeyUp:
			f.setFocus((f.focus + count - 1) % count)
			return f, nil
		}
	}
	if f.focus < len(f.inputs) {
		var cmd tea.Cmd
		f.inputs[f.focus], cmd = f.inputs[f.focus].Update(msg)
		return f, cmd
	}
	return f, nil
}

func (f *BitwardenConfigForm) rows() []string {
	w := max(1, min(64, f.width-6))
	label := "Save profile"
	if f.connect {
		label = "Save & connect"
	}
	button := func(index int, name string) string {
		if f.focus == index {
			return theme.Chip(name)
		}
		return theme.Muted(" " + name)
	}
	status := "SXT profile · separate CLI storage"
	if f.external {
		status = "Using the existing Bitwarden CLI"
	}
	if f.connect {
		status = "Set up a separate SXT profile"
	}
	rows := []string{
		theme.Muted(status),
		"",
		formField(w, "Server", f.inputs[0], f.focus == 0),
		formField(w, "Email", f.inputs[1], f.focus == 1),
		"",
		button(2, label),
	}
	if !f.connect {
		rows = append(rows, button(3, "Use existing CLI"))
	}
	rows = append(rows, "")
	if f.warning != "" {
		rows = append(
			rows,
			theme.Ink(theme.P.Error).Render(ansi.Wrap(theme.Label(f.warning), w, "")),
		)
	} else {
		rows = append(
			rows,
			theme.Muted(ansi.Wrap("Blank server uses US · EU https://vault.bitwarden.eu", w, "")),
			theme.Muted(ansi.Wrap("Saves separately. Other CLI sessions stay signed in.", w, "")),
		)
	}
	return rows
}

// View renders the Bitwarden account card.
func (f *BitwardenConfigForm) View() string {
	return theme.Card(f.width, f.height, "Bitwarden account", strings.Join(f.rows(), "\n"))
}

// Point selects an input or activates a visible button using card-relative cells.
func (f *BitwardenConfigForm) Point(x, y int) bool {
	rows := f.rows()
	row := CardRow(f.width, f.height, lipgloss.Height(strings.Join(rows, "\n")), x, y)
	switch row {
	case 2, 3:
		f.setFocus(row - 2)
	case 5, 6:
		left := (f.width-min(64, f.width-6)-4)/2 + 2
		if row == 6 && f.connect || x-left >= lipgloss.Width(rows[row]) {
			return false
		}
		f.setFocus(row - 3)
		return true
	}
	return false
}

// SetSize updates the card and the scrolling text inputs together.
func (f *BitwardenConfigForm) SetSize(width, height int) {
	f.width, f.height = width, height
	w := min(64, width-6)
	for i := range f.inputs {
		f.inputs[i].Width = max(1, w-min(15, max(7, w/3))-6)
	}
}

// Result returns the chosen account and whether the user submitted or canceled.
func (f *BitwardenConfigForm) Result() (config.BitwardenConfig, bool, bool) {
	return f.account, f.submitted, f.canceled
}

// Retry keeps user edits available after a storage error.
func (f *BitwardenConfigForm) Retry(err error) { f.submitted = false; f.warning = err.Error() }

// Action describes the effect of submitting the current selection.
func (f *BitwardenConfigForm) Action() string {
	if f.focus == 3 {
		return "Use existing CLI"
	}
	if f.connect {
		return "Save & connect"
	}
	return "Save profile"
}

// Keep the identity visible while typing a password or second factor.
func vaultCredentialCard(
	w, h int,
	account config.BitwardenConfig,
	title, label string,
	input textinput.Model,
	warning string,
) string {
	width := max(1, min(64, w-6))
	server := ansi.Wrap(theme.Label(account.ServerURL), width, "")
	email := ansi.Wrap(theme.Label(account.Email), width, "")
	return formCard(
		w,
		h,
		title,
		[]string{
			theme.Muted(server),
			theme.Text(email),
			"",
			formField(width, label, input, true),
			"",
		},
		warning,
	)
}
