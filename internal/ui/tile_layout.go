package ui

import (
	"math"
	"slices"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

func (t *shellTab) setLayout(layout string) {
	t.stacked, t.grid, t.zoom = layout == pickRows, layout == pickGrid, false
}

// geometry is the single source of pane rectangles for PTY sizing, rendering,
// directional motion and mouse hit testing. An empty rectangle is hidden.
func (t *shellTab) geometry(w, h int) []rect {
	n := len(t.panes)
	out := make([]rect, n)
	cols, rows := w/38, h/8
	if n > 2 && cols*rows < n {
		cols, rows = w/28, h/7
	}
	if n == 1 || t.zoom || cols*rows < n {
		out[t.active] = rect{0, 0, w, h}
		return out
	}
	// Keep the requested layout when possible. Otherwise use a balanced
	// grid with as many columns as necessary to stay within the row budget.
	columns := n
	if t.stacked {
		columns = 1
	}
	if t.grid || columns > cols || (n+columns-1)/columns > rows {
		columns = min(cols, max((n+rows-1)/rows, int(math.Ceil(math.Sqrt(float64(n))))))
	}
	rowCount := (n + columns - 1) / columns
	for row, offset := 0, 0; row < rowCount; row++ {
		count := (n - offset + rowCount - row - 1) / (rowCount - row)
		top, bottom := row*h/rowCount, (row+1)*h/rowCount
		for col := range count {
			left, right := col*w/count, (col+1)*w/count
			out[offset+col] = rect{left, top, right - left, bottom - top}
		}
		offset += count
	}
	return out
}

func (t *shellTab) neighbor(direction string, w, h int) int {
	bounds := t.geometry(w, h)
	current := bounds[t.active]
	if current.w == w && current.h == h {
		step := 1
		if direction == "h" || direction == "k" {
			step = -1
		}
		return (t.active + step + len(bounds)) % len(bounds)
	}
	// In uneven rows choose the neighbor sharing the longest border.
	target, best := t.active, 0
	for i, r := range bounds {
		var overlap int
		switch direction {
		case "h", "l":
			if direction == "h" && r.x+r.w != current.x ||
				direction == "l" && r.x != current.x+current.w {
				continue
			}
			overlap = min(current.y+current.h, r.y+r.h) - max(current.y, r.y)
		case "j", "k":
			if direction == "k" && r.y+r.h != current.y ||
				direction == "j" && r.y != current.y+current.h {
				continue
			}
			overlap = min(current.x+current.w, r.x+r.w) - max(current.x, r.x)
		}
		if overlap > best {
			target, best = i, overlap
		}
	}
	return target
}

func (m *Model) moveFocus(dir string, swap bool) tea.Cmd {
	t := m.desk.current()
	next := t.neighbor(dir, m.width, m.listHeight())
	if swap {
		t.panes[t.active], t.panes[next] = t.panes[next], t.panes[t.active]
	}
	t.active = next
	return m.showTab(m.desk.active)
}

func (m *Model) moveTab(index int) tea.Cmd {
	s := &m.desk
	if index < 0 || index >= len(s.tabs) {
		m.problem("Tabs", "No tab at that position")
		return nil
	}
	t := s.current()
	s.tabs = slices.Delete(s.tabs, s.active, s.active+1)
	s.tabs = slices.Insert(s.tabs, index, t)
	return m.showTab(index)
}

// transferPane moves a live component and its event owner together. Moving
// never closes a session or replays credentials, even when a tab disappears.
func (m *Model) transferPane(from *shellTab, index int, to *shellTab) tea.Cmd {
	s := &m.desk
	if from == to {
		return nil
	}
	if to != nil && len(to.panes) >= config.MaxWorkspacePanes {
		m.problem("Tiles", "Destination tab is full")
		return nil
	}
	p := from.panes[index]
	if to == nil {
		if len(from.panes) == 1 {
			return nil
		}
		to = &shellTab{}
		s.tabs = append(s.tabs, to)
	}
	from.panes = slices.Delete(from.panes, index, index+1)
	if len(from.panes) == 0 {
		i := slices.Index(s.tabs, from)
		s.tabs = slices.Delete(s.tabs, i, i+1)
	} else {
		if from.active > index || from.active >= len(from.panes) {
			from.active--
		}
		from.zoom = false
	}
	to.active, to.zoom = len(to.panes), false
	to.panes = append(to.panes, p)
	return m.showTab(slices.Index(s.tabs, to))
}

func (m *Model) paneByID(action string, id int) tea.Cmd {
	s := &m.desk
	for j, t := range s.tabs {
		for i, p := range t.panes {
			if p.id != id {
				continue
			}
			switch action {
			case "swap":
				current := s.current()
				t.panes[i], current.panes[current.active] = s.focused(), p
			case "join":
				if t != s.current() {
					return m.transferPane(t, i, s.current())
				}
			}
			t.active = i
			return m.showTab(j)
		}
	}
	m.problem("Tiles", "No open pane with that ID")
	return nil
}
