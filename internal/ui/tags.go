package ui

import (
	"fmt"
	"slices"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// Category and assignment edits share one draft. Esc never changes the
// saved catalog or the current filter.
type tagMenu struct {
	draft                   *config.HostTags
	host                    *config.SSHConnection
	index                   int
	input                   *textinput.Model
	rename, warning, filter string
	dirty                   bool
}

func (m *Model) openTags() {
	if m.tags == nil {
		m.problem("Tags", "Tag catalog unavailable. Check tags-v1.json.")
		return
	}
	menu := &tagMenu{
		host:   m.connectionList.HighlightedConnection(),
		draft:  m.tags.Draft(),
		filter: m.connectionList.TagFilter,
	}
	if menu.filter != "" {
		menu.index = max(0, slices.Index(menu.draft.Labels, menu.filter))
	} else if menu.host != nil {
		if labels := menu.draft.For(*menu.host); len(labels) > 0 {
			menu.index = menu.draft.Number(labels[0]) - 1
		}
	}
	m.tagMenu = menu
}

func (m *Model) applyTags(t *config.HostTags, filter string) {
	m.tags = t
	cl := m.connectionList
	cl.Tags, cl.TagFilter = t, filter
	cl.SetConnections(cl.Connections)
	if other := m.localList; other != nil && other != cl {
		other.Tags = t
		if !slices.Contains(t.Labels, other.TagFilter) {
			other.TagFilter = ""
		}
		other.SetConnections(other.Connections)
	}
}

// cycleTagOrder persists only the view choice. Manual host ranks stay intact.
func (m *Model) cycleTagOrder() {
	if m.tags == nil {
		m.problem("Tags", "Tag catalog unavailable")
		return
	}
	next := m.tags.Draft()
	switch next.Order {
	case config.ManualOrder:
		next.Order = config.TagNumberOrder
	case config.TagNumberOrder:
		next.Order = config.TagNameOrder
	default:
		next.Order = config.ManualOrder
	}
	if err := next.Save(); err != nil {
		m.problem("Tags", err.Error())
		return
	}
	m.applyTags(next, m.connectionList.TagFilter)
}

func (t *tagMenu) assign(primary bool) {
	if t.host == nil || len(t.draft.Labels) == 0 {
		return
	}
	label := t.draft.Labels[t.index]
	labels := slices.Clone(t.draft.For(*t.host))
	index := slices.Index(labels, label)
	if index >= 0 {
		labels = slices.Delete(labels, index, index+1)
	}
	if primary {
		labels = slices.Insert(labels, 0, label)
	} else if index < 0 {
		labels = append(labels, label)
	}
	t.draft.Set(*t.host, labels)
	t.dirty = true
}

func (m *Model) tagKey(k tea.KeyMsg) tea.Cmd {
	t := m.tagMenu
	t.warning = ""
	labels := t.draft.Labels
	if t.input != nil {
		switch k.Type {
		case tea.KeyEsc, tea.KeyCtrlC:
			t.input = nil
		case tea.KeyEnter:
			name := strings.TrimSpace(t.input.Value())
			if err := t.draft.Label(t.rename, name); err != nil {
				t.warning = err.Error()
				return nil
			}
			if t.rename == "" {
				t.index = len(t.draft.Labels) - 1
				t.assign(false)
			} else if t.rename == t.filter {
				t.filter = name
			}
			t.input = nil
			t.dirty = true
		default:
			var cmd tea.Cmd
			*t.input, cmd = t.input.Update(k)
			return cmd
		}
		return nil
	}
	switch k.String() {
	case "esc", "ctrl+c":
		m.tagMenu = nil
	case "enter", "s", "f":
		if t.dirty {
			if err := t.draft.Save(); err != nil {
				t.warning = err.Error()
				return nil
			}
			m.success("Tags", "Categories saved")
		}
		filter := t.filter
		if k.String() == "f" && len(labels) > 0 {
			if filter == labels[t.index] {
				filter = ""
			} else {
				filter = labels[t.index]
			}
		}
		m.applyTags(t.draft, filter)
		m.tagMenu = nil
	case "up", "k":
		t.index = max(0, t.index-1)
	case "down", "j":
		t.index = max(0, min(t.index+1, len(labels)-1))
	case "home":
		t.index = 0
	case "end":
		t.index = max(0, len(labels)-1)
	case "n", "r":
		in := textinput.New()
		in.Prompt = "New tag  "
		in.Width = min(32, max(6, m.width-21))
		in.CharLimit = 32
		t.rename = ""
		if k.String() == "r" {
			if len(labels) == 0 {
				return nil
			}
			t.rename = labels[t.index]
			in.Prompt = "Rename tag  "
			in.SetValue(t.rename)
			in.CursorEnd()
		}
		t.input = &in
		return in.Focus()
	case " ", "p":
		t.assign(k.String() == "p")
	case "J", "K":
		next := t.index + 1
		if k.String() == "K" {
			next = t.index - 1
		}
		if next >= 0 && next < len(labels) {
			labels[t.index], labels[next] = labels[next], labels[t.index]
			t.index, t.dirty = next, true
		}
	case "d":
		if err := t.draft.RemoveUnused(t.index); err != nil {
			t.warning = err.Error()
			return nil
		}
		if !slices.Contains(t.draft.Labels, t.filter) {
			t.filter = ""
		}
		t.index = max(0, min(t.index, len(t.draft.Labels)-1))
		t.dirty = true
	}
	return nil
}

func (t *tagMenu) window(height int) (start, size int) {
	size = max(1, height-8)
	start = min(max(0, t.index-size/2), max(0, len(t.draft.Labels)-size))
	return
}

// saveActions keeps the two save choices visible next to each other. The
// filter action describes the result for the currently highlighted category.
func (t *tagMenu) saveActions() []string {
	actions := []string{"Enter", "Save & back"}
	if len(t.draft.Labels) == 0 {
		return actions
	}
	label := "Save & filter"
	if t.filter == t.draft.Labels[t.index] {
		label = "Save & clear filter"
	}
	return append(actions, "f", label)
}

func (t *tagMenu) actionRow(height int) int {
	_, size := t.window(height)
	return 5 + max(1, min(size, len(t.draft.Labels)))
}

func (m *Model) tagsView() string {
	t, w, h := m.tagMenu, m.width, m.listHeight()
	if t.input != nil {
		note := "Enter adds to draft · Enter again saves and returns"
		if t.rename != "" {
			note = "Renames this tag across all profiles"
		}
		return theme.Card(
			w,
			h,
			"Tags",
			t.input.View()+"\n\n"+theme.Muted(note)+"\n"+theme.Text(t.warning),
		)
	}
	var assigned []string
	host := "Tag catalog"
	if t.host != nil {
		host = theme.Label(t.host.Name)
		assigned = t.draft.For(*t.host)
	}
	counts := map[string]int{}
	for _, c := range m.connectionList.Connections {
		for _, label := range t.draft.For(c) {
			counts[label]++
		}
	}
	rows := []string{
		theme.Accent("  " + host),
		theme.Muted("  Space assigns · p sets primary · K/J renumbers"),
		"",
	}
	start, size := t.window(h)
	for i := start; i < min(start+size, len(t.draft.Labels)); i++ {
		name := t.draft.Labels[i]
		check := "[ ]"
		if idx := slices.Index(assigned, name); idx == 0 {
			check = "[★]"
		} else if idx > 0 {
			check = "[x]"
		}
		line := theme.Between(
			fmt.Sprintf("%s  #%-3d  %s", check, i+1, theme.Label(name)),
			theme.CountLabel(counts[name], "host", "hosts")+"  ",
			w-4,
		)
		if i == t.index {
			rows = append(rows, theme.Selection("› "+line, w-2))
		} else {
			rows = append(rows, theme.Text("  "+line))
		}
	}
	if len(t.draft.Labels) == 0 {
		rows = append(rows, "  Press n to create your first tag.")
	}
	hover := -1
	if m.pointer.hover && m.pointer.y == t.actionRow(h)+1 {
		hover = m.pointer.x - 1
	}
	buttons, _ := theme.HintBar(w-2, t.saveActions(), hover, -1)
	rows = append(rows, theme.Rule(w-2), buttons)
	if t.warning != "" {
		rows = append(rows, theme.Ink(theme.P.Error).Render("  "+theme.Label(t.warning)))
	}
	state := "Local categories"
	if t.dirty {
		state = "Unsaved changes"
	}
	return theme.Panel(w, h, "Tags", state, strings.Join(rows, "\n"), true)
}

func (m *Model) tagMouse(x, y, delta int) tea.Cmd {
	t := m.tagMenu
	if t.input != nil {
		return nil
	}
	if delta != 0 {
		if delta < 0 {
			return m.tagKey(actionKey("up"))
		}
		return m.tagKey(actionKey("down"))
	}
	start, size := t.window(m.listHeight())
	if y == t.actionRow(m.listHeight()) && y < m.listHeight()-1 {
		actions := t.saveActions()
		if _, hit := theme.HintBar(m.width-2, actions, -1, x-1); hit >= 0 {
			return m.tagKey(actionKey(strings.ToLower(actions[hit])))
		}
	}
	i := start + y - 4
	if y >= 4 && y < 4+size && i < len(t.draft.Labels) {
		t.index = i
		if x >= 2 && x <= 5 {
			t.assign(false)
		}
	}
	return nil
}
