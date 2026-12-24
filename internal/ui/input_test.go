package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
)

func click(x, y int) tea.MouseMsg {
	return tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress}
}

func inputFixture(t *testing.T) *Model {
	h := t.TempDir()
	t.Setenv("HOME", h)
	t.Setenv("USERPROFILE", h)
	m := NewModel()
	m.Init()
	m.Update(tea.WindowSizeMsg{Width: 110, Height: 24})
	hosts := []config.SSHConnection{}
	for i := range 40 {
		hosts = append(
			hosts,
			config.SSHConnection{
				ID:       fmt.Sprint(i),
				Name:     fmt.Sprintf("Host %02d", i),
				Favorite: i == 5,
			},
		)
	}
	m.Update(LoadConnectionsFinishedMsg{Connections: hosts})
	return m
}

func TestMouseHostNavigation(t *testing.T) {
	m := inputFixture(t)
	m.Update(click(13, 5))
	if m.connectionList.HighlightedConnection().ID != "1" {
		t.Fatal("wrong row")
	}
	m.Update(tea.MouseMsg{Button: tea.MouseButtonWheelDown, X: 20, Y: 6})
	if m.connectionList.HighlightedConnection().ID != "4" {
		t.Fatal("wheel ignored")
	}
	m.Update(click(17, 1))
	if len(m.connectionList.List().VisibleItems()) != 1 {
		t.Fatal("favorite tab ignored")
	}
	m.Update(click(9, 4))
	m.Update(click(9, 4))
	if m.state != StateSSHTerminal || m.desk.focused().ref.ID != "5" {
		t.Fatal("double click did not use filtered selection")
	}
}

func TestMouseOffPersists(t *testing.T) {
	m := inputFixture(t)
	header := ansi.Strip(m.header())
	m.Update(click(lipgloss.Width(strings.Split(header, ", Settings")[0])+1, 0))
	if m.preferences == nil {
		t.Fatal("no settings")
	}
	m.Update(click(50, 9))
	if m.preferences.draft.Mouse {
		t.Fatal("toggle failed")
	}
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil || m.settings.Mouse {
		t.Fatal("mouse still enabled")
	}
	m.Update(click(13, 7))
	if m.connectionList.HighlightedConnection().ID != "0" {
		t.Fatal("disabled mouse changed selection")
	}
	fresh := NewModel()
	fresh.Init()
	if fresh.settings.Mouse {
		t.Fatal("mouse reset after restart")
	}
}

func TestShortcutCaptureAndTextInputs(t *testing.T) {
	m := inputFixture(t)
	m.Update(runeKey(","))
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeySpace})
	m.Update(runeKey("t"))
	if !m.capturing() || m.preferences.warning == "" {
		t.Fatal("shortcut conflict accepted")
	}
	m.Update(runeKey("z"))
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.settings.Shortcuts["hosts.files"] != "z" {
		t.Fatal("binding missing")
	}
	m.Update(runeKey("s"))
	if m.state != StateConnectionList {
		t.Fatal("old key still active")
	}
	if !strings.Contains(ansi.Strip(m.View()), "z Files") {
		t.Fatal("hint not remapped")
	}
	m.Update(runeKey("/"))
	m.Update(runeKey("z"))
	if m.connectionList.List().FilterValue() != "z" {
		t.Fatal("shortcut consumed filter text")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m.Update(runeKey("z"))
	if m.state != StateSCPFileManager {
		t.Fatal("custom shortcut failed")
	}
}

func TestSettingsUpgrade(t *testing.T) {
	h := t.TempDir()
	t.Setenv("HOME", h)
	t.Setenv("USERPROFILE", h)
	dir := filepath.Join(h, ".config", "ssh-x-term")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		filepath.Join(dir, "settings.json"),
		[]byte(`{"version":1,"theme":"Dusk","startup":"local","glyphs":"safe"}`),
		0600,
	); err != nil {
		t.Fatal(err)
	}
	s, err := config.LoadSettings()
	if err != nil || !s.Mouse || s.PopupSeconds != 5 || s.Theme != "Dusk" {
		t.Fatalf("legacy settings: %v %+v", err, s)
	}
}

func TestFileMouseTargets(t *testing.T) {
	s := components.NewSCPManager(config.SSHConnection{})
	s.Update(tea.WindowSizeMsg{Width: 100, Height: 22})
	s.Update(components.SCPConnectionMsg{WorkingDir: "/"})
	if s.PointFile(76, 4, 0) != "" {
		t.Fatal("selected missing file")
	}
	if s.HintPairs()[2] != "g" {
		t.Fatal("click did not activate remote pane")
	}
}
