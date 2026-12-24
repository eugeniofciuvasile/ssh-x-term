package components

import (
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

type collectionItem struct {
	collection config.Collection
}

// FilterValue returns the searchable label for this list item.
func (i collectionItem) FilterValue() string { return i.collection.Name }

// Title returns the primary label for the row.
func (i collectionItem) Title() string { return i.collection.Name }

// Description returns the secondary text for the row.
func (i collectionItem) Description() string { return "" }

// BitwardenCollectionList presents the collections of the selected organization.
type BitwardenCollectionList struct {
	list                  list.Model
	collections           []config.Collection
	selectedCollection    *config.Collection
	highlightedCollection *config.Collection
}

// NewBitwardenCollectionList creates a Bitwarden collection list.
func NewBitwardenCollectionList(collections []config.Collection) *BitwardenCollectionList {
	items := make([]list.Item, len(collections))
	for i, col := range collections {
		items[i] = collectionItem{collection: col}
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

	var highlighted *config.Collection
	if len(collections) > 0 {
		highlighted = &collections[0]
	}

	return &BitwardenCollectionList{
		list:                  l,
		collections:           collections,
		highlightedCollection: highlighted,
	}
}

// Init returns the initial Bubble Tea command for this component.
func (cl *BitwardenCollectionList) Init() tea.Cmd { return nil }

// Update handles a Bubble Tea event and returns any follow-up command.
func (cl *BitwardenCollectionList) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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
				if colItem, ok := selectedItem.(collectionItem); ok {
					cl.selectedCollection = &colItem.collection
					return cl, nil
				}
			}
		}
	}
	newList, cmd := cl.list.Update(msg)
	cl.list = newList
	if item := cl.list.SelectedItem(); item != nil {
		if colItem, ok := item.(collectionItem); ok {
			cl.highlightedCollection = &colItem.collection
		}
	} else {
		cl.highlightedCollection = nil
	}
	return cl, cmd
}

// View renders the current state within the assigned terminal cells.
func (cl *BitwardenCollectionList) View() string {
	return vaultList(cl.list, "collections")
}

// SelectedCollection returns the confirmed collection, or nil while browsing.
func (cl *BitwardenCollectionList) SelectedCollection() *config.Collection {
	return cl.selectedCollection
}

// HighlightedCollection returns the collection at the current cursor position.
func (cl *BitwardenCollectionList) HighlightedCollection() *config.Collection {
	return cl.highlightedCollection
}

// SetCollections replaces the collection list after a refresh.
func (cl *BitwardenCollectionList) SetCollections(collections []config.Collection) {
	cl.collections = collections
	items := make([]list.Item, len(collections))
	for i, collection := range collections {
		items[i] = collectionItem{collection: collection}
	}
	cl.list.SetItems(items)
}

// List returns the underlying list for coordinated navigation and filtering.
func (cl *BitwardenCollectionList) List() *list.Model { return &cl.list }

// Reset clears the pending selection before returning to this screen.
func (cl *BitwardenCollectionList) Reset() {
	cl.selectedCollection = nil
	cl.list.Select(0)
	if len(cl.collections) > 0 {
		cl.highlightedCollection = &cl.collections[0]
	} else {
		cl.highlightedCollection = nil
	}
}

// SetSize updates the available cell dimensions after a terminal resize.
func (cl *BitwardenCollectionList) SetSize(width, height int) {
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
