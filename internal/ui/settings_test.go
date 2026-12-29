package ui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

func TestSettingsPreviewAndPersistence(t *testing.T) {
	h := t.TempDir()
	t.Setenv("HOME", h)
	t.Setenv("USERPROFILE", h)
	for _, env := range []string{"SXT_THEME", "SXT_GLYPHS", "SXT_REDUCED_MOTION"} {
		t.Setenv(env, "")
	}
	m := NewModel()
	m.Init()
	defer m.preview(config.DefaultSettings())
	m.Update(LoadConnectionsFinishedMsg{})
	m.Update(runeKey(","))
	if m.preferences == nil {
		t.Fatal("missing settings")
	}
	for _, width := range []int{44, 80, 118, 180} {
		m.Update(tea.WindowSizeMsg{Width: width, Height: 26})
		for range theme.Count() {
			m.Update(tea.KeyMsg{Type: tea.KeyRight})
			screen := m.View()
			if !strings.Contains(screen, theme.P.Name) || lipgloss.Width(screen) != width ||
				lipgloss.Height(screen) != 26 {
				t.Fatal("preview misaligned", theme.P.Name, width, screen)
			}
		}
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRight})
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	file := filepath.Join(h, ".config", "ssh-x-term", "settings.json")
	if _, err := os.Stat(file); !errors.Is(err, os.ErrNotExist) || theme.P.Name != "Lagoon" {
		t.Fatal("preview persisted")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlT})
	m.Update(runeKey("o"))
	s, err := config.LoadSettings()
	if err != nil || s.Theme != "Dusk" || !s.NewWindow {
		t.Fatal("quick preferences", err, s)
	}
	m.Update(runeKey(","))
	for range 2 {
		m.Update(tea.KeyMsg{Type: tea.KeyDown})
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRight})
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyRight})
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	fresh := NewModel()
	fresh.Init()
	if !fresh.startupVault || !fresh.settings.NewWindow || theme.Motion || theme.P.Name != "Dusk" {
		t.Fatal("restart lost defaults")
	}
	_, cmd := fresh.Update(LoadConnectionsFinishedMsg{})
	if cmd == nil || fresh.bitwardenManager == nil {
		t.Fatal("vault did not start")
	}
	fresh.Update(BitwardenStatusMsg{Err: errors.New("vault unavailable")})
	if fresh.inVault() || fresh.storageBackend != fresh.sshConfigManager ||
		fresh.state != StateConnectionList {
		t.Fatal("vault fallback failed")
	}
	fresh.Update(LoadConnectionsFinishedMsg{})
	if fresh.bitwardenManager != nil {
		t.Fatal("vault startup repeated after local refresh")
	}
	fresh.Update(runeKey("b"))
	fresh.Update(BitwardenStatusMsg{LoggedIn: true})
	fresh.Update(tea.KeyMsg{Type: tea.KeyEsc})
	s, err = config.LoadSettings()
	if err != nil || s.Startup != "bitwarden" {
		t.Fatal("temporary switch changed startup")
	}
}

func TestSettingsRejectStaleWriter(t *testing.T) {
	h := t.TempDir()
	t.Setenv("HOME", h)
	t.Setenv("USERPROFILE", h)
	a, _ := config.LoadSettings()
	b, _ := config.LoadSettings()
	draft := a
	draft.Theme = "Mint"
	if err := a.Save(draft); err != nil {
		t.Fatal(err)
	}
	if err := b.Save(b); err == nil {
		t.Fatal("stale preferences replaced changes")
	}
}

func TestRoutePreferences(t *testing.T) {
	m := inputFixture(t)
	defer m.Close()
	defer applyMetrics(config.DefaultSettings())
	if m.settings.RouteHistoryMinutes != 5 || !m.settings.GatewayTiming {
		t.Fatal("new route preference defaults")
	}
	key := func(k string) { m.Update(actionKey(k)) }
	key(",")
	key("up")
	if !strings.Contains(m.View(), "Gateway timing") {
		t.Fatal(m.View())
	}
	key("right")
	key("up")
	key("up")
	key("left")
	key("left")
	if m.preferences.draft.RouteHistoryMinutes != 0 {
		t.Fatal("missing history off option")
	}
	key("enter")
	s, err := config.LoadSettings()
	if err != nil || s.RouteHistoryMinutes != 0 || s.GatewayTiming {
		t.Fatal("measurement opt-outs did not persist", err)
	}
	s.RouteHistoryMinutes = 31
	if err := m.settings.Save(s); err == nil {
		t.Fatal("accepted out-of-bounds route history")
	}
}

func TestRouteStylePreference(t *testing.T) {
	m := inputFixture(t)
	defer m.Close()
	defer m.preview(config.DefaultSettings())
	key := func(k string) { m.Update(actionKey(k)) }
	if theme.Route3D {
		t.Fatal("expected icons by default")
	}
	key(",")
	key("up")
	key("up")
	key("right")
	if !theme.Route3D || !strings.Contains(m.View(), "Route style") {
		t.Fatal(m.View())
	}
	key("esc")
	if theme.Route3D {
		t.Fatal("cancel kept draft style")
	}
	key(",")
	key("up")
	key("up")
	key("right")
	key("enter")
	fresh := NewModel()
	fresh.Init()
	defer fresh.Close()
	if !fresh.settings.Route3D || !theme.Route3D {
		t.Fatal("style not restored")
	}
}
