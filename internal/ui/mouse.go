package ui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

type pointerState struct {
	x, y  int
	hover bool
	last  string
	when  time.Time
}

func (p *pointerState) double(target string) bool {
	now := time.Now()
	if target != "" && p.last == target && now.Sub(p.when) < 400*time.Millisecond {
		p.last = ""
		return true
	}
	p.last, p.when = target, now
	return false
}

// dispatch sends a canonical action to the reducer, bypassing physical key
// translation. Clicks and the command palette share the keyboard handlers.
func (m *Model) dispatch(k string) tea.Cmd {
	if k == "" {
		return nil
	}
	_, cmd := m.update(actionKey(k))
	return cmd
}

func (m *Model) mouse(msg tea.MouseMsg) tea.Cmd {
	if !m.settings.Mouse {
		return nil
	}
	x, y := msg.X, msg.Y
	if x < 0 || x >= m.width || y < 0 || y >= m.height {
		return nil
	}
	m.pointer.x, m.pointer.y, m.pointer.hover = x, y, true
	click := msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft
	delta := 0
	switch msg.Button {
	case tea.MouseButtonWheelUp:
		delta = -1
	case tea.MouseButtonWheelDown:
		delta = 1
	}
	if delta != 0 {
		m.pointer.last = ""
	}
	if m.listenerPrompt != nil && !m.alerts.open && y != m.height-1 {
		return nil
	}
	if r := m.popupRect(); x >= r.x && x < r.x+r.w && y >= r.y && y < r.y+r.h {
		if !click {
			return nil
		}
		if y == r.y+1 && x >= r.x+r.w-4 {
			m.alerts.popup = nil
			return nil
		}
		if y == r.y+r.h-2 {
			a, b := m.popupKeys()
			_, target := theme.HintBar(r.w-2, []string{a, "History", b, "Copy"}, -1, x-r.x-1)
			if target == 2 {
				return m.alerts.copy()
			}
			if target == 0 {
				m.alerts.show(false)
				return nil
			}
		}
		m.alerts.show(true)
		return nil
	}
	if click && y == m.height-1 {
		if m.alerts.open && m.alerts.feedback != "" {
			m.alerts.feedback = ""
			return nil
		}
		_, k := m.footer(x)
		if strings.ContainsAny(k, "↑↓←→–") || k == "" {
			return nil
		}
		if m.state == StateSSHTerminal && !m.alerts.open && !m.queue.visible && m.layouts == nil {
			if m.desk.managing() || m.desk.focused().term.PrefixActive() {
				return m.shellKey(actionKey(k))
			}
			if k == "esc" || k == "r" || k == "h" {
				return m.dispatch(k)
			}
			prefix := strings.ToLower(m.shellPrefixLabel())
			if k == prefix {
				return m.shellKey(tea.KeyMsg{Type: tea.KeyCtrlCloseBracket})
			}
			for _, action := range []string{"h", "x"} {
				if k == m.shellPrefixLabel()+" "+m.keyLabel(shellKeys, action) {
					m.shellKey(tea.KeyMsg{Type: tea.KeyCtrlCloseBracket})
					return m.shellKey(actionKey(action))
				}
			}
			return nil
		}
		return m.dispatch(k)
	}
	if m.alerts.open {
		if review := m.alerts.review; review != nil {
			if click && !review.saving {
				d := review.dialog(m.width, m.listHeight())
				if d.Fits() {
					return m.dispatch(d.Hit(x, y-1))
				}
			}
			return nil
		}
		if delta != 0 {
			if delta < 0 {
				return m.dispatch("up")
			}
			return m.dispatch("down")
		}
		if click && !m.alerts.detail && y >= 3 && y < m.height-2 {
			i := m.historyStart() + y - 3
			if i < len(m.alerts.items) {
				m.alerts.index = i
				m.alerts.detail = true
				m.alerts.offset = 0
				m.alerts.feedback = ""
			}
		}
		return nil
	}
	if v := m.connectionTest; v != nil {
		if v.report.Status == "" && click {
			d := v.preview(m.width, m.height-2)
			if d.Fits() {
				return m.dispatch(d.Hit(x, y-1))
			}
		}
		if delta < 0 {
			return m.dispatch("up")
		}
		if delta > 0 {
			return m.dispatch("down")
		}
		return nil
	}
	if m.upstreamMenu != nil {
		return m.upstreamMouse(x, y-1, delta, click)
	}
	if v := m.proxyClients; v != nil {
		if v.confirming() {
			d := v.dialog(m.width, m.height-2)
			if click && d.Fits() {
				return m.dispatch(d.Hit(x, y-1))
			}
		} else if delta != 0 {
			v.table.Move(delta)
		} else if click {
			v.table.Point(m.width, m.height-2, y-1)
		}
		return nil
	}
	if m.inspector != nil || m.queue.visible && m.queue.detail {
		if delta < 0 {
			return m.dispatch("up")
		}
		if delta > 0 {
			return m.dispatch("down")
		}
		return nil
	}
	if m.state == StateSSHTerminal && !m.queue.visible && m.layouts == nil {
		return m.shellMouse(msg)
	}
	if !click && delta == 0 {
		return nil
	}
	if y == 0 && click {
		header := ansi.Strip(m.header())
		contains := func(label string) bool {
			i := strings.LastIndex(header, label)
			if i < 0 {
				return false
			}
			start := lipgloss.Width(header[:i])
			return x >= start && x < start+lipgloss.Width(label)
		}
		if contains(fmt.Sprintf("F8 Inbox %d", len(m.alerts.items))) {
			m.alerts.show(false)
			return nil
		}
		if m.keyScope() == hostKeys {
			if m.inVault() && contains(m.keyLabel(hostKeys, "L")+" Lock") {
				return m.dispatch("L")
			}
			if contains(m.keyLabel(hostKeys, "B") + " Setup") {
				return m.dispatch("B")
			}
			if contains(", Settings") {
				return m.dispatch(",")
			}
			if contains(m.keyLabel(hostKeys, "b")+" Bitwarden") ||
				contains(m.keyLabel(hostKeys, "b")+" Local") {
				return m.dispatch("b")
			}
			if contains(theme.P.Name) {
				return m.dispatch("ctrl+t")
			}
		}
		return nil
	}
	if m.loading || m.confirmQuit || m.trustEditor != nil {
		return nil
	}
	y-- // The first row belongs to the application header.
	if m.state == StateBitwardenConfig {
		if click && m.bitwardenForm.Point(x, y) {
			return m.dispatch("enter")
		}
		return nil
	}
	if m.tagMenu != nil {
		return m.tagMouse(x, y, delta)
	}
	if m.preferences != nil {
		return m.settingsMouse(x, y, delta)
	}
	if m.palette != nil {
		items := m.filteredActions()
		if delta != 0 {
			m.palette.index = max(0, min(len(items)-1, m.palette.index+delta))
			return nil
		}
		size := max(1, min(11, m.height-10))
		start := min(max(0, m.palette.index-size/2), max(0, len(items)-size))
		row := components.CardRow(m.width, m.listHeight(), 2+min(size, len(items)), x, y) - 2
		if row >= 0 && start+row < len(items) {
			m.palette.index = start + row
			return m.dispatch("enter")
		}
		return nil
	}
	if m.queue.visible {
		n := len(m.queue.jobs)
		size := max(1, m.listHeight()-10)
		start := min(max(0, m.queue.index-size/2), max(0, n-size))
		if delta != 0 {
			m.queue.index = max(0, min(n-1, m.queue.index+delta))
		} else if y >= 1 && y <= size && start+y-1 < n {
			m.queue.index = start + y - 1
			if m.pointer.double(fmt.Sprintf("transfer:%p", m.queue.jobs[m.queue.index])) {
				return m.dispatch("enter")
			}
		}
		return nil
	}
	if m.layouts != nil {
		menu := m.layouts
		if menu.input != nil || menu.confirm != "" {
			return nil
		}
		n := len(menu.store.Layouts)
		size := max(1, m.listHeight()-9)
		start := max(0, menu.index-size+1)
		if delta != 0 {
			menu.index = max(0, min(n-1, menu.index+delta))
		} else if y >= 3 && y < size+3 && start+y-3 < n {
			menu.index = start + y - 3
			return m.dispatch("enter")
		}
		return nil
	}
	switch m.state {
	case StateConnectionList:
		cl := m.connectionList
		if m.loginPicker != nil || cl.IsShowingDeleteConfirm() || cl.IsShowingPasswordModal() ||
			cl.IsShowingRenameModal() {
			return nil
		}
		if delta != 0 {
			cl.SelectHost(cl.List().Index() + 3*delta)
			return nil
		}
		if y == 0 {
			return m.dispatch(cl.ClickToolbar(x))
		}
		if i := cl.HostAt(x, y); i >= 0 {
			id := cl.SelectHost(i)
			if x == 2 {
				return m.dispatch("*")
			}
			if x == 3 {
				return m.dispatch("f")
			}
			if m.pointer.double("host:" + id) {
				return m.dispatch("enter")
			}
		}
	case StateSCPFileManager:
		target := m.scpManager.PointFile(x, y, delta*3)
		if target != "" && m.pointer.double("file:"+target) {
			return m.dispatch("enter")
		}
	case StateTunnelOverview:
		if delta != 0 {
			m.dashboard.Move(delta)
			return nil
		}
		if click && y == 0 {
			m.dashboard.PointPage(m.width, x)
			return nil
		}
		if click && m.dashboard.PointMap(m.width, m.listHeight(), x, y) {
			return nil
		}
		if click && m.dashboard.Point(m.width, m.listHeight(), y) {
			id, index := m.dashboard.Selected()
			if m.pointer.double(fmt.Sprintf("overview:%s:%d", id, index)) {
				return m.dispatch("enter")
			}
		}
	case StateTunnelManager:
		target := m.tunnelManager.PointTunnel(y, delta)
		if target != "" && m.pointer.double("tunnel:"+target) {
			return m.dispatch("g")
		}
	case StateTunnelGraph:
		if delta != 0 {
			if delta < 0 {
				return m.dispatch("left")
			}
			return m.dispatch("right")
		}
		if y == 0 && x > m.width-16 {
			if x < m.width-7 {
				return m.dispatch("left")
			}
			return m.dispatch("right")
		}
	case StateOrganizationSelect:
		if y == 1 && click {
			return m.dispatch("o")
		}
		if components.PointVault(m.bitwardenOrganizationList.List(), 3, y, delta) {
			return m.dispatch("enter")
		}
	case StateCollectionSelect:
		if components.PointVault(m.bitwardenCollectionList.List(), 1, y, delta) {
			return m.dispatch("enter")
		}
	case StateAddConnection, StateEditConnection:
		if m.connectionForm.PickingIdentity() && delta != 0 {
			if delta < 0 {
				return m.dispatch("up")
			}
			return m.dispatch("down")
		}
		if click {
			return m.dispatch(m.connectionForm.PointField(x, y))
		}
	case StateAddTunnel, StateEditTunnel:
		if m.tunnelForm.PickingRoute() {
			m.tunnelForm.PointRoute(y, delta)
			return nil
		}
		if click {
			return m.dispatch(m.tunnelForm.PointField(x, y))
		}
	}
	return nil
}

func (m *Model) settingsMouse(x, y, delta int) tea.Cmd {
	menu := m.preferences
	if menu.capture {
		return nil
	}
	if delta != 0 {
		if delta < 0 {
			return m.dispatch("up")
		}
		return m.dispatch("down")
	}
	w, h := m.width, m.listHeight()
	if !menu.shortcuts && w >= 94 && x >= max(48, w/2) {
		visible := min(theme.Count(), max(1, h-2))
		start := min(max(0, theme.Lookup(menu.draft.Theme)-visible/2), theme.Count()-visible)
		if y > 0 && y <= visible {
			menu.index = 0
			menu.draft.Theme = theme.At(start + y - 1).Name
			m.preview(menu.draft)
		}
		return nil
	}
	if y == 1 {
		if x >= 2 && x < 26 {
			menu.shortcuts = x >= 12
		}
		return nil
	}
	if menu.shortcuts {
		index := menu.start(h) + y - 3
		if y >= 3 && y < 3+menu.visible(h) && index < len(bindings) {
			menu.keyIndex = index
			menu.capture = true
		}
		return nil
	}
	start, count := menu.options(h)
	if y >= 3 && y < 3+count {
		menu.index = start + y - 3
		if menu.index == vaultOption {
			return m.dispatch("enter")
		}
		if w >= 94 {
			w = max(48, w/2)
		}
		if x >= w/2 {
			if x < w-5 {
				return m.dispatch("left")
			}
			return m.dispatch("right")
		}
	}
	return nil
}
