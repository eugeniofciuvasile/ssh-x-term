package ui

import (
	"errors"
	"strconv"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

type upstreamMenu struct {
	store                                 *config.Upstreams
	hostID, hostName, assigned, effective string
	index                                 int
	editor                                *upstreamEditor
	confirm, saving                       bool
	message                               string
}

type upstreamResult struct {
	owner *upstreamMenu
	store *config.Upstreams
	id    string
	err   error
}

func (m *Model) openUpstreams() {
	c := m.connectionList.HighlightedConnection()
	if c == nil {
		return
	}
	store, err := config.LoadUpstreams()
	if err != nil {
		m.problem("Upstream", err.Error())
		return
	}
	m.upstreams = store
	u := &upstreamMenu{store: store, hostID: c.ID, hostName: c.Name, assigned: store.Assigned(*c)}
	u.selectID(u.assigned)
	u.describe(*c)
	m.alerts.popup = nil
	m.upstreamMenu = u
}

func (u *upstreamMenu) describe(c config.SSHConnection) {
	u.effective = "Direct"
	p, err := u.store.Route(c)
	if err != nil {
		u.effective = "Blocked"
		u.message = err.Error()
	} else if p != nil {
		u.effective = p.Name
	}
}

func (u *upstreamMenu) selectID(id string) {
	u.index = 0
	for i, p := range u.store.Profiles {
		if p.ID == id {
			u.index = i + 1
			return
		}
	}
}

func (u *upstreamMenu) selected() config.Upstream {
	if u.index == 0 {
		return config.Upstream{}
	}
	return u.store.Profiles[u.index-1]
}

func (u *upstreamMenu) move(n int) {
	u.index = max(0, min(len(u.store.Profiles), u.index+n))
	u.message = ""
}

func (u *upstreamMenu) hints() []string {
	switch {
	case u.saving:
		return nil
	case u.confirm:
		return []string{"Esc", "Back", "Y", "Confirm"}
	case u.editor != nil:
		return []string{
			"Ctrl+S", "Save", "Ctrl+T", "Type", "Ctrl+D", "DNS", "Ctrl+L", "TLS", "Esc", "Back",
		}
	default:
		return []string{
			"Enter", "Apply", "a", "New", "e", "Edit", "d", "Delete", "↑↓", "Select", "Esc", "Back",
		}
	}
}

func (m *Model) upstreamKey(k tea.KeyMsg) tea.Cmd {
	u := m.upstreamMenu
	if u.saving {
		return nil
	}
	if u.confirm {
		if k.Paste {
			return nil
		}
		switch k.String() {
		case "esc", "n", "ctrl+c":
			u.confirm = false
		case "Y":
			if u.dialog(m.width, m.height-2).Fits() {
				return u.write()
			}
		}
		return nil
	}
	u.message = ""
	if u.editor != nil {
		switch k.String() {
		case "esc", "ctrl+c":
			u.editor = nil
		case "ctrl+s":
			if k.Paste || !u.dialog(m.width, m.height-2).Fits() {
				return nil
			}
			if u.store.Uses(u.editor.profile.ID) > 0 {
				u.confirm = true
				return nil
			}
			return u.write()
		default:
			return u.editor.update(k)
		}
		return nil
	}
	if k.Paste {
		return nil
	}
	switch k.String() {
	case "esc", "q", "ctrl+c", "ctrl+p":
		m.upstreamMenu = nil
	case "up", "k":
		u.move(-1)
	case "down", "j":
		u.move(1)
	case "home":
		u.move(-u.index)
	case "end":
		u.move(len(u.store.Profiles))
	case "a":
		u.editor = newUpstreamEditor(config.Upstream{})
	case "e":
		if u.index > 0 {
			u.editor = newUpstreamEditor(u.selected())
		}
	case "d":
		if u.index == 0 {
			return nil
		}
		if u.store.Uses(u.selected().ID) > 0 {
			u.message = "Detach this profile from every host before deleting it."
			return nil
		}
		u.confirm = true
	case "enter":
		if !u.dialog(m.width, m.height-2).Fits() {
			return nil
		}
		c := m.connectionList.HighlightedConnection()
		if c == nil || c.ID != u.hostID {
			u.message = "Host selection changed. Reopen Upstream."
			return nil
		}
		if err := u.store.Assign(*c, u.selected().ID); err != nil {
			u.message = err.Error()
			return nil
		}
		u.describe(*c)
		m.upstreamMenu = nil
		m.success("Upstream", "Next connection · "+u.effective)
	}
	return nil
}

// Run keyring work off the UI thread. Only publish the new catalog after
// the write succeeds and the same picker is still open.
func (u *upstreamMenu) write() tea.Cmd {
	u.saving = true
	draft := *u.store
	remove := u.editor == nil
	p := u.selected()
	var password string
	if !remove {
		p, password = u.editor.values()
	}
	return func() tea.Msg {
		result := upstreamResult{owner: u, store: &draft}
		if remove {
			result.err = draft.Remove(p.ID)
		} else {
			result.id, result.err = draft.SaveProfile(p, password)
		}
		return result
	}
}

func (m *Model) finishUpstream(result upstreamResult) {
	u := m.upstreamMenu
	if u == nil || u != result.owner {
		return
	}
	u.saving, u.confirm = false, false
	if result.err != nil && !errors.Is(result.err, config.ErrUpstreamCleanup) {
		u.message = result.err.Error()
		return
	}
	m.upstreams = result.store
	u.store, u.editor = result.store, nil
	u.selectID(result.id)
	u.message = "Saved. Press Enter to apply to this host."
	if result.id == u.assigned {
		u.message = "Updated for the next connection."
	}
	if result.id == "" {
		u.message = "Proxy removed."
	}
	if c := m.connectionList.HighlightedConnection(); c != nil {
		u.describe(*c)
	}
	if result.err != nil {
		u.message = result.err.Error()
	}
}

func (m *Model) upstreamMouse(x, y, delta int, click bool) tea.Cmd {
	u := m.upstreamMenu
	if u.saving {
		return nil
	}
	if delta != 0 && u.editor == nil && !u.confirm {
		u.move(delta)
		return nil
	}
	if !click {
		return nil
	}
	d := u.dialog(m.width, m.height-2)
	if !d.Fits() {
		return nil
	}
	key := d.Hit(x, y)
	if i, err := strconv.Atoi(key); err == nil {
		if u.editor != nil {
			return u.editor.focus(i)
		}
		u.index = i
		u.message = ""
		return nil
	}
	return m.dispatch(key)
}

func (u *upstreamMenu) view(w, h int) string {
	d := u.dialog(w, h)
	if !d.Fits() {
		return theme.ResizeDialog(w, h)
	}
	return d.View()
}
