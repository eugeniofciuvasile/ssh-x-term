package components

import (
	"slices"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

// DeleteConnectionMsg identifies the profile whose removal was confirmed.
type DeleteConnectionMsg struct {
	Connection config.SSHConnection
}

// RenameConnectionMsg requests a display label change for one profile.
type RenameConnectionMsg struct {
	Connection config.SSHConnection
	NewName    string
}

// TogglePinnedMsg requests a pin change for the selected ID.
type TogglePinnedMsg struct {
	Connection config.SSHConnection
}

// MoveConnectionUpMsg requests a move toward the start of the active pin group.
type MoveConnectionUpMsg struct {
	Connection config.SSHConnection
}

// MoveConnectionDownMsg requests a move toward the end of the active pin group.
type MoveConnectionDownMsg struct {
	Connection config.SSHConnection
}

type connectionItem struct {
	search     string
	connection *config.SSHConnection
}

// FilterValue returns the searchable label for this list item.
func (i connectionItem) FilterValue() string { return i.search }

// Cache searchable metadata when the inventory changes. Never index credentials.
func newConnectionItem(c *config.SSHConnection, tags []string) connectionItem {
	fields := []string{c.Name, c.HostPattern, c.Host, c.Username}
	return connectionItem{connection: c, search: strings.Join(append(fields, tags...), " ")}
}

// ConnectionList coordinates the host table, search scopes and host-specific dialogs.
type ConnectionList struct {
	Upstreams       *config.Upstreams
	list            list.Model
	Connections     []config.SSHConnection
	selectedConn    *config.SSHConnection
	highlightedConn *config.SSHConnection

	// Delete confirmation dialog
	showDeleteConfirm bool
	deleteConfirm     *DeleteConfirmation
	pendingDelete     *config.SSHConnection

	// Password modal
	showPasswordModal bool
	passwordModal     *PasswordModal

	// Rename modal
	showRenameModal bool
	renameModal     *RenameModal

	width, height, scope, first int
	SearchKey, TagsKey, SortKey string
	Tags                        *config.HostTags
	TagFilter                   string
	measured                    hostMeasurements
	tagNumbers                  map[string]int
	favorites, pinned           int
}

// NewConnectionList creates the host list with stable ordering and no active filter.
func NewConnectionList(connections []config.SSHConnection) *ConnectionList {
	delegate := list.NewDefaultDelegate()
	delegate.SetHeight(1)
	delegate.SetSpacing(0)
	l := list.New(nil, delegate, 80, 20)
	l.SetShowTitle(false)
	l.SetShowStatusBar(false)
	l.SetShowPagination(false)
	l.SetShowHelp(false)
	l.DisableQuitKeybindings()
	cl := &ConnectionList{list: l}
	cl.SetSize(80, 20)
	cl.SetConnections(connections)
	return cl
}

// Init returns the initial Bubble Tea command for this component.
func (cl *ConnectionList) Init() tea.Cmd { return nil }

// Update handles a Bubble Tea event and returns any follow-up command.
func (cl *ConnectionList) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	// If delete confirmation is showing, delegate to it
	if cl.showDeleteConfirm && cl.deleteConfirm != nil {
		var confirmModel tea.Model
		confirmModel, cmd = cl.deleteConfirm.Update(msg)
		cl.deleteConfirm = confirmModel.(*DeleteConfirmation)

		// Check if user confirmed or canceled
		if cl.deleteConfirm.IsConfirmed() {
			// User confirmed - send delete message
			cl.showDeleteConfirm = false
			if cl.pendingDelete != nil {
				deleteMsg := DeleteConnectionMsg{Connection: *cl.pendingDelete}
				cl.pendingDelete = nil
				return cl, func() tea.Msg { return deleteMsg }
			}
		} else if cl.deleteConfirm.IsCanceled() {
			// User canceled - close dialog
			cl.showDeleteConfirm = false
			cl.pendingDelete = nil
			cl.deleteConfirm = nil
		}

		return cl, cmd
	}

	// If password modal is showing, delegate to it
	if cl.showPasswordModal && cl.passwordModal != nil {
		var modalModel tea.Model
		modalModel, cmd = cl.passwordModal.Update(msg)
		cl.passwordModal = modalModel.(*PasswordModal)

		if cl.passwordModal.IsCanceled() {
			cl.showPasswordModal = false
			cl.passwordModal = nil
		}

		return cl, cmd
	}

	// If rename modal is showing, delegate to it
	if cl.showRenameModal && cl.renameModal != nil {
		var modalModel tea.Model
		modalModel, cmd = cl.renameModal.Update(msg)
		cl.renameModal = modalModel.(*RenameModal)

		if cl.renameModal.IsConfirmed() {
			cl.showRenameModal = false
			if cl.highlightedConn != nil {
				renameMsg := RenameConnectionMsg{
					Connection: *cl.highlightedConn,
					NewName:    cl.renameModal.Value(),
				}
				cl.renameModal = nil
				return cl, func() tea.Msg { return renameMsg }
			}
			cl.renameModal = nil
		} else if cl.renameModal.IsCanceled() {
			cl.showRenameModal = false
			cl.renameModal = nil
		}

		return cl, cmd
	}

	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		cl.SetSize(msg.Width, msg.Height)
		// Also update delete confirmation if it exists
		if cl.deleteConfirm != nil {
			cl.deleteConfirm.SetSize(msg.Width, msg.Height)
		}
		// Also update password modal if it exists
		if cl.passwordModal != nil {
			cl.passwordModal.SetSize(msg.Width, msg.Height)
		}
		// Also update rename modal if it exists
		if cl.renameModal != nil {
			cl.renameModal.SetSize(msg.Width, msg.Height)
		}
		return cl, nil

	case tea.KeyMsg:
		if cl.list.FilterState() == list.Filtering {
			switch msg.Type {
			case tea.KeyEsc:
				cl.list.ResetFilter()
			case tea.KeyEnter, tea.KeyUp, tea.KeyDown:
				if cl.list.FilterValue() == "" {
					cl.list.ResetFilter()
				} else {
					cl.list.SetFilterState(list.FilterApplied)
				}
				cl.syncHighlight()
				return cl.Update(msg)
			default:
				input, _ := cl.list.FilterInput.Update(msg)
				cl.list.SetFilterText(input.Value())
				cl.list.SetFilterState(list.Filtering)
			}
			cl.syncHighlight()
			return cl, nil
		}
		if msg.String() == "/" {
			cl.list.SetFilterText(cl.list.FilterValue())
			cl.list.SetFilterState(list.Filtering)
			cl.syncHighlight()
			return cl, nil
		}
		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("enter"))):
			if selectedItem := cl.list.SelectedItem(); selectedItem != nil {
				if connItem, ok := selectedItem.(connectionItem); ok {
					cl.selectedConn = connItem.connection
					return cl, nil
				}
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("d", "D"))):
			// Show delete confirmation for highlighted connection
			if cl.highlightedConn != nil {
				cl.pendingDelete = cl.highlightedConn
				cl.deleteConfirm = NewDeleteConfirmation(cl.highlightedConn.Name)
				cl.deleteConfirm.hideOnly = cl.highlightedConn.Imported
				cl.deleteConfirm.SetSize(cl.width, cl.height)
				cl.showDeleteConfirm = true
				return cl, nil
			}
		}
	}

	newList, cmd := cl.list.Update(msg)
	cl.list = newList
	cl.syncHighlight()
	return cl, cmd
}

func (cl *ConnectionList) syncHighlight() {
	_, _, _, _, cl.first = cl.tableBounds()
	if item := cl.list.SelectedItem(); item != nil {
		if connItem, ok := item.(connectionItem); ok {
			cl.highlightedConn = connItem.connection
		}
	} else {
		cl.highlightedConn = nil
	}
}

// SelectedConnection returns the profile confirmed for connection, or nil.
func (cl *ConnectionList) SelectedConnection() *config.SSHConnection { return cl.selectedConn }

// HighlightedConnection returns the profile under the cursor in the current visible results.
func (cl *ConnectionList) HighlightedConnection() *config.SSHConnection {
	return cl.highlightedConn
}

// IsShowingDeleteConfirm reports whether removal confirmation owns keyboard input.
func (cl *ConnectionList) IsShowingDeleteConfirm() bool {
	return cl.showDeleteConfirm
}

// IsShowingPasswordModal reports whether the credential picker owns keyboard input.
func (cl *ConnectionList) IsShowingPasswordModal() bool {
	return cl.showPasswordModal
}

// IsShowingRenameModal reports whether the rename dialog owns keyboard input.
func (cl *ConnectionList) IsShowingRenameModal() bool {
	return cl.showRenameModal
}

// ShowPassword opens the masked credential picker for a fully resolved profile.
func (cl *ConnectionList) ShowPassword(
	conn config.SSHConnection,
	write func(string) (tea.Cmd, error),
) {
	entries := []PasswordEntry{}
	if conn.Password != "" {
		label := "Password"
		if !conn.UsePassword {
			label = "Key Passphrase"
		}
		entries = append(entries, PasswordEntry{Label: label, Password: conn.Password})
	}
	if conn.SudoPassword != "" {
		entries = append(
			entries,
			PasswordEntry{Label: "Sudo Password", Password: conn.SudoPassword},
		)
	}

	if len(entries) == 0 {
		cl.passwordModal = NewPasswordModal("")
	} else {
		cl.passwordModal = NewMultiPasswordModal(entries)
	}

	cl.passwordModal.write = write
	cl.passwordModal.SetSize(cl.width, cl.height)
	cl.showPasswordModal = true
}

// ShowRename starts editing the highlighted profile label.
func (cl *ConnectionList) ShowRename() {
	if cl.highlightedConn == nil {
		return
	}
	cl.renameModal = NewRenameModal(cl.highlightedConn.Name, cl.highlightedConn.Host)
	cl.renameModal.SetSize(cl.width, cl.height)
	cl.showRenameModal = true
}

// Rename opens the rename dialog for the current selection.
func (cl *ConnectionList) Rename() tea.Cmd {
	if cl.highlightedConn == nil {
		return nil
	}
	cl.ShowRename()
	return nil
}

// SetConnections refreshes visible profiles and preserves the prior selection by ID when possible.
func (cl *ConnectionList) SetConnections(connections []config.SSHConnection) {
	sorted := config.SortedConnections(connections)
	cl.Tags.Group(sorted)
	cl.measured = hostMeasurements{}
	cl.tagNumbers = nil
	if cl.Tags != nil {
		cl.tagNumbers = make(map[string]int, len(cl.Tags.Labels))
		for i, label := range cl.Tags.Labels {
			cl.tagNumbers[label] = i + 1
		}
	}
	cl.Connections = sorted
	cl.favorites, cl.pinned = 0, 0
	items := make([]list.Item, 0, len(sorted))
	for i, conn := range sorted {
		if conn.Favorite {
			cl.favorites++
		}
		if conn.Pinned {
			cl.pinned++
		}
		if cl.scope == 1 && !conn.Favorite || cl.scope == 2 && !conn.Pinned {
			continue
		}
		tags := cl.Tags.For(conn)
		if cl.TagFilter != "" && !slices.Contains(tags, cl.TagFilter) {
			continue
		}
		cl.measured.include(conn, cl.tagLabel(tags))
		items = append(items, newConnectionItem(&sorted[i], tags))
	}
	query := cl.list.FilterValue()
	index := cl.list.Index()
	cl.list.SetItems(items)
	if query != "" {
		cl.list.SetFilterText(query)
	}
	visible := cl.list.VisibleItems()
	if cl.highlightedConn != nil {
		for i, item := range visible {
			if item.(connectionItem).connection.ID == cl.highlightedConn.ID {
				index = i
				break
			}
		}
	}
	cl.list.Select(max(0, min(index, len(visible)-1)))
	cl.syncHighlight()
}

// TogglePinned requests a pin change for the highlighted host.
func (cl *ConnectionList) TogglePinned() tea.Cmd {
	if cl.highlightedConn == nil {
		return nil
	}
	conn := *cl.highlightedConn
	return func() tea.Msg { return TogglePinnedMsg{Connection: conn} }
}

// MoveUp requests an upward move in manual order.
func (cl *ConnectionList) MoveUp() tea.Cmd {
	if cl.highlightedConn == nil {
		return nil
	}
	conn := *cl.highlightedConn
	return func() tea.Msg { return MoveConnectionUpMsg{Connection: conn} }
}

// MoveDown requests a downward move in manual order.
func (cl *ConnectionList) MoveDown() tea.Cmd {
	if cl.highlightedConn == nil {
		return nil
	}
	conn := *cl.highlightedConn
	return func() tea.Msg { return MoveConnectionDownMsg{Connection: conn} }
}

// List returns the underlying list for coordinated navigation and filtering.
func (cl *ConnectionList) List() *list.Model { return &cl.list }

// Reset clears the pending selection before returning to this screen.
func (cl *ConnectionList) Reset() {
	cl.selectedConn = nil
	cl.syncHighlight()
}

// SetSize updates the available cell dimensions after a terminal resize.
func (cl *ConnectionList) SetSize(width, height int) {
	cl.width, cl.height = width, height
	_, _, _, _, cl.first = cl.tableBounds()
	cl.list.SetSize(max(1, width), max(1, height-4))
}

// CycleScope switches among All, Favorites and Pinned by a signed offset.
func (cl *ConnectionList) CycleScope(delta int) {
	cl.scope = (cl.scope + delta + 3) % 3
	cl.SetConnections(cl.Connections)
}

// CycleScopeToAll returns to the full host list.
func (cl *ConnectionList) CycleScopeToAll() { cl.CycleScope(-cl.scope) }

// Scoped reports whether a Favorites or Pinned filter is active.
func (cl *ConnectionList) Scoped() bool { return cl.scope != 0 }

func authLabel(c config.SSHConnection) string {
	switch {
	case c.Options != nil && len(c.Options.Blocked) > 0:
		return "Blocked"
	case c.Options != nil && !c.Options.PublicKeyAuth &&
		!c.Options.PasswordAuth && c.Options.InteractiveAuth:
		return "Interactive"
	case c.Options != nil && c.Options.PublicKeyAuth && c.Options.PasswordAuth:
		return "Auto"
	case c.UsePassword:
		return "Password"
	case len(c.PrivateKey) > 0:
		return "Vault key"
	case c.KeyFile != "":
		return "Key file"
	default:
		return "Agent"
	}
}
