package ui

import (
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

func TestTagsToolbarAndEditor(t *testing.T) {
	m := inputFixture(t)
	cl := m.connectionList
	host := *cl.HighlightedConnection()
	key := func(k string) { m.Update(actionKey(k)) }
	button := func(label string) {
		t.Helper()
		line := ansi.Strip(strings.Split(m.View(), "\n")[1])
		start, _, ok := strings.Cut(line, label)
		if !ok {
			t.Fatalf("missing %q in %s", label, line)
		}
		m.Update(click(lipgloss.Width(start)+1, 1))
	}
	button("# Tags")
	if m.tagMenu == nil {
		t.Fatal("tag click missed")
	}
	key("n")
	key("Zulu")
	key("enter")
	key("esc")
	if len(m.tags.Labels) != 0 {
		t.Fatal("draft was not canceled")
	}
	key("#")
	for _, name := range []string{"Zulu", "Alpha"} {
		key("n")
		key(name)
		key("enter")
	}
	key("p")
	key("K")
	key("enter")
	if !slices.Equal(m.tags.For(host), []string{"Alpha", "Zulu"}) || m.tags.Number("Alpha") != 1 {
		t.Fatal("primary or number not saved")
	}
	if !strings.Contains(ansi.Strip(m.View()), "#1 Alpha +1") {
		t.Fatal("missing tag column")
	}
	button("O Sort")
	if m.tags.Order != config.TagNumberOrder || cl.HighlightedConnection().ID != host.ID {
		t.Fatal("sort or selection lost")
	}
	key("O")
	s, err := config.LoadHostTags()
	if err != nil || s.Order != config.TagNameOrder {
		t.Fatal("order not persisted", err)
	}
	key("#")
	key("down")
	key("f")
	if cl.TagFilter != "Zulu" || len(cl.List().VisibleItems()) != 1 {
		t.Fatal("secondary tag filter")
	}
	key("esc")
	if cl.TagFilter != "" || len(cl.List().VisibleItems()) != 40 {
		t.Fatal("did not clear filter")
	}
	key("O")
	key("/")
	key("Zulu")
	if len(cl.List().VisibleItems()) != 1 || cl.HighlightedConnection().ID != host.ID {
		t.Fatal("tag search")
	}
	key("esc")
	if host.Name != cl.HighlightedConnection().Name {
		t.Fatal("edited host name")
	}
}

func TestTagResponsiveAndMouse(t *testing.T) {
	m := inputFixture(t)
	cl := m.connectionList
	h := *cl.HighlightedConnection()
	m.Update(runeKey("#"))
	m.Update(runeKey("n"))
	m.Update(runeKey("東京 long name"))
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m.Update(click(3, 5))
	if len(m.tagMenu.draft.For(h)) != 0 {
		t.Fatal("checkbox click missed")
	}
	m.Update(click(3, 5))
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	for _, w := range []int{24, 35, 52, 80, 106, 119, 150} {
		m.Update(tea.WindowSizeMsg{Width: w, Height: 23})
		frame := m.View()
		if lipgloss.Height(frame) != 23 {
			t.Fatal("wrapped")
		}
		for _, line := range strings.Split(frame, "\n") {
			if lipgloss.Width(line) != w {
				t.Fatalf("width %d: %s", w, line)
			}
		}
	}
}

func TestTagSaveActions(t *testing.T) {
	m := inputFixture(t)
	cl := m.connectionList
	host := *cl.HighlightedConnection()
	press := func(key string) { m.Update(actionKey(key)) }
	clickAction := func(label string) {
		t.Helper()
		for y, line := range strings.Split(ansi.Strip(m.View()), "\n") {
			if before, _, ok := strings.Cut(line, label); ok {
				m.Update(click(lipgloss.Width(before)+1, y))
				return
			}
		}
		t.Fatalf("missing action %q", label)
	}
	press("#")
	press("n")
	press("Staging")
	press("enter")
	clickAction("Enter Save & back")
	if m.tagMenu != nil || cl.TagFilter != "" || len(cl.List().VisibleItems()) != 40 {
		t.Fatal("Save & back applied a filter")
	}
	press("#")
	clickAction("f Save & filter")
	if cl.TagFilter != "Staging" || len(cl.List().VisibleItems()) != 1 {
		t.Fatal("filter action did not select the tag")
	}
	press("#")
	press("n")
	press("Second")
	press("enter")
	press("enter")
	if m.tagMenu != nil || cl.TagFilter != "Staging" ||
		!slices.Equal(m.tags.For(host), []string{"Staging", "Second"}) {
		t.Fatal("Enter should save and preserve the original filter")
	}
	press("#")
	clickAction("f Save & clear filter")
	if cl.TagFilter != "" || len(cl.List().VisibleItems()) != 40 {
		t.Fatal("filter action did not clear the active filter")
	}
}

func TestTagSaveErrorKeepsFilter(t *testing.T) {
	m := inputFixture(t)
	m.Update(runeKey("#"))
	m.Update(runeKey("n"))
	m.Update(runeKey("Pending"))
	m.Update(actionKey("enter"))
	other, err := config.LoadHostTags()
	if err != nil {
		t.Fatal(err)
	}
	if err := other.Save(); err != nil {
		t.Fatal(err)
	}
	m.Update(runeKey("f"))
	if m.tagMenu == nil || m.tagMenu.warning == "" || m.tagMenu.filter != "" ||
		m.connectionList.TagFilter != "" {
		t.Fatal("failed save changed the filter or lost draft")
	}
}
