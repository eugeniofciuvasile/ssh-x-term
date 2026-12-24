package components

import (
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

type organizationItem struct {
	organization config.Organization
}

// FilterValue returns the searchable label for this list item.
func (i organizationItem) FilterValue() string { return i.organization.Name }

// Title returns the primary label for the row.
func (i organizationItem) Title() string { return i.organization.Name }

// Description returns the secondary text for the row.
func (i organizationItem) Description() string { return "" }

// BitwardenOrganizationList presents organizations alongside the personal vault action.
type BitwardenOrganizationList struct {
	list           list.Model
	organizations  []config.Organization
	selectedOrg    *config.Organization
	highlightedOrg *config.Organization
}

// NewBitwardenOrganizationList creates a Bitwarden organization list.
func NewBitwardenOrganizationList(organizations []config.Organization) *BitwardenOrganizationList {
	items := make([]list.Item, len(organizations))
	for i, org := range organizations {
		items[i] = organizationItem{organization: org}
	}
	delegate := list.NewDefaultDelegate()
	delegate.SetHeight(1)
	delegate.SetSpacing(0)
	l := list.New(items, delegate, 60, 20)
	l.SetShowTitle(false)
	l.SetShowStatusBar(false)
	l.SetShowHelp(false)
	l.SetShowPagination(false)
	l.DisableQuitKeybindings()

	var highlighted *config.Organization
	if len(organizations) > 0 {
		highlighted = &organizations[0]
	}

	return &BitwardenOrganizationList{
		list:           l,
		organizations:  organizations,
		highlightedOrg: highlighted,
	}
}

// Init returns the initial Bubble Tea command for this component.
func (cl *BitwardenOrganizationList) Init() tea.Cmd { return nil }

// Update handles a Bubble Tea event and returns any follow-up command.
func (cl *BitwardenOrganizationList) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		cl.SetSize(msg.Width, msg.Height)
		return cl, nil
	case tea.KeyMsg:
		if cl.list.FilterState() == list.Filtering {
			newList, cmd := cl.list.Update(msg)
			cl.list = newList
			return cl, cmd
		}
		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("enter"))):
			if selectedItem := cl.list.SelectedItem(); selectedItem != nil {
				if orgItem, ok := selectedItem.(organizationItem); ok {
					cl.selectedOrg = &orgItem.organization
					return cl, nil
				}
			}
		}
	}
	newList, cmd := cl.list.Update(msg)
	cl.list = newList
	if item := cl.list.SelectedItem(); item != nil {
		if orgItem, ok := item.(organizationItem); ok {
			cl.highlightedOrg = &orgItem.organization
		}
	} else {
		cl.highlightedOrg = nil
	}
	return cl, cmd
}

// View renders the current state within the assigned terminal cells.
func (cl *BitwardenOrganizationList) View() string {
	return vaultList(cl.list, "organizations")
}

// SelectedOrganization returns the confirmed organization, or nil while browsing.
func (cl *BitwardenOrganizationList) SelectedOrganization() *config.Organization {
	return cl.selectedOrg
}

// HighlightedOrganization returns the organization at the current cursor position.
func (cl *BitwardenOrganizationList) HighlightedOrganization() *config.Organization {
	return cl.highlightedOrg
}

// SetOrganizations replaces the organization list after a refresh.
func (cl *BitwardenOrganizationList) SetOrganizations(organizations []config.Organization) {
	cl.organizations = organizations
	items := make([]list.Item, len(organizations))
	for i, org := range organizations {
		items[i] = organizationItem{organization: org}
	}
	cl.list.SetItems(items)
}

// List returns the underlying list for coordinated navigation and filtering.
func (cl *BitwardenOrganizationList) List() *list.Model { return &cl.list }

// Reset clears the pending selection before returning to this screen.
func (cl *BitwardenOrganizationList) Reset() {
	cl.selectedOrg = nil
	cl.list.Select(0)
	if len(cl.organizations) > 0 {
		cl.highlightedOrg = &cl.organizations[0]
	} else {
		cl.highlightedOrg = nil
	}
}

// SetSize updates the available cell dimensions after a terminal resize.
func (cl *BitwardenOrganizationList) SetSize(width, height int) {
	if width <= 0 {
		width = 60
	}
	if height <= 0 {
		height = 20
	}
	cl.list.SetWidth(width)
	// Use full available height for the list
	cl.list.SetHeight(height)
}
