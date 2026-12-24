package ui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
)

func tileFixture(t *testing.T, n int) *Model {
	t.Helper()
	m := NewModel()
	t.Cleanup(m.Close)
	m.Update(tea.WindowSizeMsg{Width: 160, Height: 36})
	for i := 1; i <= n; i++ {
		if i > 1 {
			m.splitPicker(pickColumns)
		}
		id := fmt.Sprint(i)
		m.addShell(config.SSHConnection{Name: "Pane " + id, ID: id})
	}
	return m
}

func prefixAction(m *Model, key string) {
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlCloseBracket})
	m.Update(actionKey(key))
}

func exCommand(m *Model, line string) {
	prefixAction(m, ":")
	for _, ch := range line {
		m.Update(runeKey(string(ch)))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
}

func TestTileCoverage(t *testing.T) {
	for n := 1; n <= config.MaxWorkspacePanes; n++ {
		m := tileFixture(t, n)
		tab := m.desk.current()
		for _, layout := range []string{pickColumns, pickRows, pickGrid} {
			tab.setLayout(layout)
			for _, size := range [][2]int{
				{32, 9},
				{60, 26},
				{80, 24},
				{111, 37},
				{169, 49},
				{360, 28},
			} {
				w, h := size[0], size[1]
				m.Update(tea.WindowSizeMsg{Width: w, Height: h})
				bounds := tab.geometry(w, h-2)
				total := 0
				for i, r := range bounds {
					if r.w == 0 {
						continue
					}
					if r.x < 0 || r.y < 0 || r.x+r.w > w || r.y+r.h > h-2 {
						t.Fatal("out of bounds", bounds)
					}
					for _, o := range bounds[:i] {
						if r.x < o.x+o.w && o.x < r.x+r.w && r.y < o.y+o.h && o.y < r.y+r.h {
							t.Fatal("overlap", bounds)
						}
					}
					total += r.w * r.h
					if tab.panes[i].width != r.w-2 || tab.panes[i].height != r.h-2 {
						t.Fatal("incorrect PTY size", bounds)
					}
				}
				if total != w*(h-2) || bounds[tab.active].w == 0 {
					t.Fatal("gap or missing focus", bounds)
				}
				screen := m.View()
				if lipgloss.Height(screen) != h || lipgloss.Width(screen) != w {
					t.Fatalf("geometry %dx%d failed with %d panes", w, h, n)
				}
				if !strings.Contains(ansi.Strip(screen), fmt.Sprintf("#%d ", n)) {
					t.Fatal("missing active ID", screen)
				}
			}
		}
	}
}

func TestTileModeMotionSwapMouseAndZoom(t *testing.T) {
	m := tileFixture(t, 4)
	prefixAction(m, "m")
	key := func(k string) { m.Update(actionKey(k)) }
	key("=")
	key("k")
	key("h")
	if m.desk.focused().id != 1 {
		t.Fatal("failed directional focus")
	}
	key("L")
	key("J")
	tab := m.desk.current()
	if tab.active != 3 || m.desk.focused().id != 1 || tab.panes[0].id != 2 {
		t.Fatal("failed to swap panes")
	}
	m.Update(click(2, 3))
	if m.desk.focused().id != 2 {
		t.Fatal("mouse focus")
	}
	key("z")
	key("tab")
	if m.desk.focused().id != 4 || !tab.zoom {
		t.Fatal("zoom focus")
	}
	key("-")
	if !tab.stacked || tab.zoom || tab.geometry(160, 34)[3].y == 0 {
		t.Fatal("rows")
	}
	key("|")
	if tab.stacked || tab.geometry(160, 34)[3].x == 0 {
		t.Fatal("columns")
	}
	key("esc")
	if m.desk.managing() {
		t.Fatal("mode did not return to shell")
	}
}

func TestPaneTransactionsAndTabNumbers(t *testing.T) {
	m := tileFixture(t, 3)
	original := m.desk.focused()
	prefixAction(m, "r")
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.desk.focused() != original || m.state != StateSSHTerminal {
		t.Fatal("replace cancel")
	}
	exCommand(m, "replace")
	m.addShell(config.SSHConnection{ID: "fresh", Name: "Replacement"})
	if m.desk.focused().id != 4 || m.desk.tabs[1].panes[0] != original ||
		original.term.IsFinished() {
		t.Fatal("replacement lost original")
	}
	prefixAction(m, "2")
	if m.desk.focused() != original {
		t.Fatal("tab 2")
	}
	prefixAction(m, "<")
	if m.desk.active != 0 || m.desk.focused() != original {
		t.Fatal("move tab")
	}
	exCommand(m, "swap #2")
	if m.desk.focused() != original || m.desk.active != 1 || m.desk.tabs[0].panes[0].id != 2 {
		t.Fatal("swap across tabs")
	}
	exCommand(m, "join 2")
	if len(m.desk.tabs) != 1 || m.desk.focused().id != 2 || len(m.desk.current().panes) != 4 {
		t.Fatal("join removed wrong tab")
	}
	exCommand(m, "pane 3")
	if m.desk.focused() != original {
		t.Fatal("jump to pane")
	}
	prefixAction(m, "d")
	if len(m.desk.tabs) != 2 || m.desk.active != 1 || m.desk.focused() != original {
		t.Fatal("detach")
	}
	exCommand(m, "move 1")
	if len(m.desk.tabs) != 1 || m.desk.focused() != original {
		t.Fatal("move last pane")
	}
	for i := 0; i < 10; i++ {
		m.addShell(config.SSHConnection{ID: fmt.Sprint(i), Name: "new"})
	}
	exCommand(m, "tabmove 10")
	if m.desk.active != 9 || m.desk.focused().id != 14 {
		t.Fatal("double-digit tab move")
	}
	exCommand(m, "tab 11")
	if m.desk.active != 10 || m.desk.focused().id != 13 {
		t.Fatal("double-digit tab switch")
	}
	exCommand(m, "tab 0")
	exCommand(m, "pane 900")
	if m.desk.active != 10 || len(m.desk.tabs) != 11 {
		t.Fatal("invalid command changed sessions")
	}
}

func TestPaneListAndPendingAuthentication(t *testing.T) {
	m := tileFixture(t, 2)
	p := m.desk.focused()
	m.addShell(config.SSHConnection{Name: "next"})
	prefixAction(m, "p")
	m.Update(runeKey("k"))
	m.Update(
		shellEvent{
			p.term,
			components.SSHPasswordRequiredMsg{Connection: config.SSHConnection{Name: "pending"}},
		},
	)
	if m.state != StateSSHTerminal || m.desk.list == nil {
		t.Fatal("stole focus from list")
	}
	m.Update(runeKey("J"))
	if m.state != StateSSHPassphrase || m.desk.focused() != p {
		t.Fatal("wrong authentication owner")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.desk.focused().id != 3 || !p.term.IsFinished() {
		t.Fatal("cancel closed wrong pane")
	}
	exCommand(m, "ls")
	m.Update(click(4, 3))
	if m.desk.focused().id != 1 || m.desk.managing() {
		t.Fatal("list mouse focus")
	}
	prefixAction(m, "?")
	if !strings.Contains(m.View(), "Workspace commands") {
		t.Fatal("help missing")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
}

func TestNinePaneWorkspace(t *testing.T) {
	m := tileFixture(t, config.MaxWorkspacePanes)
	prefixAction(m, "=")
	prefixAction(m, "s")
	if m.state != StateSSHTerminal || m.desk.picker != "" {
		t.Fatal("overfull tab accepted")
	}
	layout := m.desk.layout("nine")
	if err := layout.Validate(); err != nil || !layout.Tabs[0].Grid {
		t.Fatal(layout, err)
	}
	layout.Tabs[0].Panes = append(
		layout.Tabs[0].Panes,
		config.ProfileRef{ID: "10", Source: "local"},
	)
	if layout.Validate() == nil {
		t.Fatal("invalid layout accepted")
	}
}

func TestTileCommandsStayLocalAfterMove(t *testing.T) {
	c := workspaceEndpoint(t)
	m := NewModel()
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 106, Height: 26})
	first := m.onShell(runCommand(t, m.addShell(c)).(shellEvent))
	owner := m.desk.focused()
	second := m.onShell(runCommand(t, m.addShell(c)).(shellEvent))
	prefixAction(m, "g")
	m.Update(runeKey("T"))
	if m.desk.focused() != owner {
		t.Fatal("gT did not focus the previous tab")
	}
	prefixAction(m, "m")
	m.Update(runeKey(":join 2"))
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m.Update(runeKey("hL"))
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Paste: true, Runes: []rune(":close")})
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.desk.focused() != owner || len(m.desk.tabs) != 1 || m.desk.current().active != 1 {
		t.Fatal("moving lost the live shell")
	}
	m.Update(runeKey("original"))
	event := runCommand(t, first).(shellEvent)
	if string(event.msg.(components.SSHOutputMsg).Data) != "original" {
		t.Fatal("command or motion leaked to remote terminal")
	}
	m.onShell(event)
	prefixAction(m, "tab")
	m.Update(runeKey("other"))
	event = runCommand(t, second).(shellEvent)
	if string(event.msg.(components.SSHOutputMsg).Data) != "other" {
		t.Fatal("incorrect routing after join")
	}
	m.onShell(event)
}

func TestGridWorkspaceRestoreAllocatesFreshIDs(t *testing.T) {
	m := inputFixture(t)
	for i := range 5 {
		if i > 0 {
			m.splitPicker(pickColumns)
		}
		c := config.SSHConnection{
			ID:       fmt.Sprintf("grid%d", i),
			Name:     "Grid",
			Username: "test",
			Host:     "unused.invalid",
			Port:     22,
		}
		if err := m.sshConfigManager.AddConnection(c); err != nil {
			t.Fatal(err)
		}
		m.addShell(c)
	}
	prefixAction(m, "=")
	exCommand(m, "pane 3")
	m.openWorkspaces()
	m.layoutKey(runeKey("n"))
	m.layoutKey(runeKey("grid"))
	m.layoutKey(tea.KeyMsg{Type: tea.KeyEnter})
	store, err := config.LoadWorkspaces()
	if err != nil || len(store.Layouts) != 1 {
		t.Fatal(err)
	}
	m.restoreLayout(store.Layouts[0])
	if !m.desk.current().grid || m.desk.current().active != 2 || len(m.desk.current().panes) != 5 {
		t.Fatal("lost grid order or focus")
	}
	ids := map[int]bool{}
	for _, tab := range m.desk.tabs {
		for _, p := range tab.panes {
			if p.id == 0 || ids[p.id] {
				t.Fatal("reused ID", p.id)
			}
			ids[p.id] = true
		}
	}
}
