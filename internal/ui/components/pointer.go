package components

import (
	"fmt"

	"github.com/charmbracelet/bubbles/list"
)

// HostAt returns a visible result index using component-relative coordinates.
func (cl *ConnectionList) HostAt(x, y int) int {
	side, _, _, size, start := cl.tableBounds()
	i := start + y - 3
	if x < 1 || x >= hostTableWidth(cl.width, side)-1 || y < 3 || y >= size+3 ||
		i >= len(cl.list.VisibleItems()) {
		return -1
	}
	return i
}

// SelectHost moves focus without opening a connection or guessing a backing
// index when search or a favorites filter is active.
func (cl *ConnectionList) SelectHost(index int) string {
	if len(cl.list.VisibleItems()) == 0 {
		return ""
	}
	if cl.list.FilterState() == list.Filtering {
		if cl.list.FilterValue() == "" {
			cl.list.ResetFilter()
		} else {
			cl.list.SetFilterState(list.FilterApplied)
		}
	}
	cl.list.Select(max(0, min(index, len(cl.list.VisibleItems())-1)))
	cl.syncHighlight()
	if cl.highlightedConn == nil {
		return ""
	}
	return cl.highlightedConn.ID
}

// ClickToolbar returns the canonical action at a toolbar position.
func (cl *ConnectionList) ClickToolbar(x int) string {
	if cl.list.FilterState() != list.Unfiltered {
		return ""
	}
	_, k := cl.toolbar(x)
	return k
}

// PointFile focuses a pane and optionally a row. Its stable return value
// lets the parent distinguish a double click from two independent clicks.
func (s *SCPManager) PointFile(x, y, delta int) string {
	if !s.Browsing() {
		return ""
	}
	if s.width >= 72 {
		pane := 0
		if x >= s.width/2 {
			pane = 1
		}
		if pane != s.activePanel {
			s.clearFilter()
			s.activePanel = pane
		}
	}
	p := s.getActivePanel()
	if delta != 0 {
		p.SelectedIdx = max(0, min(p.SelectedIdx+delta, len(p.Files)-1))
		return ""
	}
	size := max(1, s.height-5)
	start := min(max(0, p.SelectedIdx-size+1), max(0, len(p.Files)-size))
	index := start + y - 3
	if y < 3 || y >= size+3 || index >= len(p.Files) {
		return ""
	}
	p.SelectedIdx = index
	return fmt.Sprintf("%d/%s/%s", s.activePanel, p.Path, p.Files[index].Name)
}

// PointTunnel applies the same scroll offset used by the manager table.
func (tm *TunnelManager) PointTunnel(y, delta int) string {
	if tm.confirm {
		return ""
	}
	if delta != 0 {
		tm.Select(tm.selectedIndex + delta)
		return ""
	}
	size := max(1, tm.height-6)
	start := min(max(0, tm.selectedIndex-size/2), max(0, len(tm.Tunnels)-size))
	i := start + y - 2
	if y < 2 || y >= size+2 || i >= len(tm.Tunnels) {
		return ""
	}
	tm.Select(i)
	return tm.Tunnels[i].ID
}

// CardRow maps a click to a content row inside a centered theme.Card.
func CardRow(w, h, rows, x, y int) int {
	if w < 10 || h < 5 {
		return -1
	}
	inner := min(64, w-6)
	left := (w-inner-4)/2 + 2
	top := (h-min(rows+4, h))/2 + 3
	if x < left || x >= left+inner || y < top || y >= top+rows {
		return -1
	}
	return y - top
}

// PointField focuses a connection field. Saving still requires confirmation.
func (f *ConnectionForm) PointField(x, y int) string {
	fields := []int{0, 1, 2, 3, -1, -2}
	start := max(0, f.keyList.Index()-1)
	if !f.usePassword {
		fields = append(fields, 4)
		if f.dropdownOpen {
			for i := start; i < min(start+3, len(f.keyList.Items())); i++ {
				fields = append(fields, 10+i)
			}
		}
	}
	fields = append(fields, 5, 6, -1, 8)
	if f.errorMessage != "" {
		fields = append(fields, -1)
	}
	row := CardRow(f.width, f.height, len(fields), x, y)
	if row < 0 {
		return ""
	}
	index := fields[row]
	if index == -2 {
		return "ctrl+p"
	}
	if index < 0 {
		return ""
	}
	if index >= 10 {
		f.keyList.Select(index - 10)
		return "enter"
	}
	f.focusIndex = index
	f.dropdownOpen = index == 4
	for i := range f.inputs {
		if i == index {
			f.inputs[i].Focus()
			f.inputs[i].TextStyle = focusedStyle
		} else {
			f.inputs[i].Blur()
			f.inputs[i].TextStyle = blurredStyle
		}
	}
	return ""
}

// PointField selects a tunnel input or its type and auto-start controls.
func (f *TunnelForm) PointField(x, y int) string {
	fields := []int{0, -1, -2, -1, 1, 2, -1}
	if string(f.tunnelType) != "dynamic" {
		fields = append(fields, 3, 4)
	}
	fields = append(fields, 5, -1, -3, -1, len(f.inputs))
	if f.errorMessage != "" {
		fields = append(fields, -1)
	}
	row := CardRow(f.width, f.height, len(fields), x, y)
	if row < 0 {
		return ""
	}
	switch fields[row] {
	case -1:
		return ""
	case -2:
		return "ctrl+t"
	case -3:
		return "ctrl+a"
	}
	f.focusIndex = fields[row]
	f.updateFocus()
	return ""
}

// PointVault chooses an organization or collection without submitting it.
func PointVault(l *list.Model, header, y, delta int) bool {
	if l.FilterState() == list.Filtering {
		return false
	}
	start := max(0, l.Index()-max(1, l.Height()-header)+1)
	index := start + y - header
	if delta != 0 {
		index = max(0, min(l.Index()+delta, len(l.VisibleItems())-1))
	}
	if index >= len(l.VisibleItems()) || delta == 0 && y < header {
		return false
	}
	l.Select(index)
	return delta == 0
}
