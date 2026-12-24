package components

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// DeleteConfirmation requires an explicit choice before removing or hiding a profile.
type DeleteConfirmation struct {
	connectionName string
	hideOnly       bool
	confirmed      bool
	canceled       bool
	width          int
	height         int
}

// NewDeleteConfirmation creates a delete confirmation.
func NewDeleteConfirmation(connectionName string) *DeleteConfirmation {
	return &DeleteConfirmation{
		connectionName: connectionName,
	}
}

// Init returns the initial Bubble Tea command for this component.
func (d *DeleteConfirmation) Init() tea.Cmd {
	return nil
}

// Update handles a Bubble Tea event and returns any follow-up command.
func (d *DeleteConfirmation) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if d.confirmed || d.canceled {
		return d, nil
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		d.SetSize(msg.Width, msg.Height)
		return d, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "y", "Y":
			d.confirmed = true
			return d, nil
		case "n", "N", "esc":
			d.canceled = true
			return d, nil
		case "ctrl+c":
			d.canceled = true
			return d, nil
		}
	}

	return d, nil
}

// View renders the current state within the assigned terminal cells.
func (d *DeleteConfirmation) View() string {
	title, prompt := "Delete connection", "y  Delete"
	if d.hideOnly {
		title, prompt = "Hide in SXT · original file unchanged", "y  Hide"
	}
	return theme.Card(
		d.width,
		d.height,
		title,
		"\n"+theme.Text(
			theme.Label(d.connectionName),
		)+"\n\n"+errorStyle.Render(
			prompt,
		)+"    "+theme.Muted(
			"Esc  Cancel",
		),
	)
}

// SetSize updates the available cell dimensions after a terminal resize.
func (d *DeleteConfirmation) SetSize(width, height int) {
	d.width = width
	d.height = height
}

// IsConfirmed reports whether the user explicitly confirmed the action.
func (d *DeleteConfirmation) IsConfirmed() bool {
	return d.confirmed
}

// IsCanceled reports whether the user dismissed this control.
func (d *DeleteConfirmation) IsCanceled() bool {
	return d.canceled
}
