package components

import (
	"fmt"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ssh"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

func checkFrame(t *testing.T, view string, w, h int) {
	t.Helper()
	if !utf8.ValidString(view) || lipgloss.Height(view) != h {
		t.Fatalf("invalid frame at %dx%d (actual height %d)\n%s", w, h, lipgloss.Height(view), view)
	}
	for i, row := range strings.Split(view, "\n") {
		if got := lipgloss.Width(row); got != w {
			t.Fatalf("row %d width %d, want %d: %s", i, got, w, row)
		}
	}
}

func fileFixture() *SCPManager {
	s := NewSCPManager(
		config.SSHConnection{Name: "App", Username: "test", Host: "app.example", Port: 22},
	)
	s.loading = false
	s.status = "Connected"
	for _, p := range []*Panel{&s.localPanel, &s.remotePanel} {
		p.Path = "/home/review/project/very-long-name/subdirectory"
		for i := range 50 {
			p.Files = append(
				p.Files,
				ssh.FileInfo{
					Name:  fmt.Sprintf("item%02d-東京 configuration.yaml", i),
					IsDir: i < 2,
					Perm:  "-rw-r--r--",
					Owner: "1000",
					Group: "1000",
					Size:  162321,
				},
			)
		}
	}
	return s
}

func TestFilePanesRespectCellBudget(t *testing.T) {
	s := fileFixture()
	for _, w := range []int{38, 60, 71, 72, 80, 95, 116, 119, 154, 190, 238} {
		s.Update(tea.WindowSizeMsg{Width: w, Height: 23})
		screen := s.View()
		checkFrame(t, screen, w, 23)
		text := ansi.Strip(screen)
		if strings.Contains(text, "REMOTE") != (w >= 72) {
			t.Fatal("wrong number of panes", text)
		}
		if !strings.Contains(text, "item17") {
			t.Fatal("unexpected wrapped rows", text)
		}
		if w < 150 && strings.Contains(strings.Split(text, "\n")[4], "1000:1000") {
			t.Fatal("owner should be collapsed")
		}
	}
	s.Update(tea.KeyMsg{Type: tea.KeyEnd})
	if !strings.Contains(s.View(), "item49") {
		t.Fatal("selected row outside viewport")
	}
}

func TestFileFilterIsLocalAndCancelable(t *testing.T) {
	s := fileFixture()
	s.Update(tea.KeyMsg{Type: tea.KeyTab})
	for _, key := range []string{"/", "4", "7", "東"} {
		_, cmd := s.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
		if cmd != nil {
			t.Fatal("filter must not start a walk")
		}
	}
	if len(s.remotePanel.Files) != 1 {
		t.Fatal(s.remotePanel.Files)
	}
	_, cmd := s.Update(tea.KeyMsg{Type: tea.KeyCtrlF})
	if cmd == nil {
		t.Fatal("missing explicit search")
	}
	s.Update(tea.KeyMsg{Type: tea.KeyEsc})
	s.Update(cmd())
	if len(s.remotePanel.Files) != 50 {
		t.Fatal("late search result replaced directory")
	}
}

func TestTopologyAnimationAndSizing(t *testing.T) {
	before := theme.Motion
	defer func() { theme.Motion = before }()
	theme.Motion = true
	for _, kind := range []config.TunnelType{
		config.TunnelTypeLocal,
		config.TunnelTypeRemote,
		config.TunnelTypeDynamic,
	} {
		c := config.SSHConnection{
			Name:     "Edge",
			Username: "admin",
			Host:     "gateway.example",
			Port:     22,
			Tunnels: []config.TunnelConfig{
				{
					ID:         "test",
					Name:       "Metrics",
					Type:       kind,
					BindHost:   "127.0.0.1",
					BindPort:   9000,
					TargetHost: "example.internal",
					TargetPort: 9090,
				},
			},
		}
		g := NewTunnelGraphView(c, 0)
		for _, w := range []int{42, 75, 80, 98, 116, 192} {
			g.SetSize(w, 22)
			checkFrame(t, g.View(), w, 22)
		}
		first := g.View()
		for range 6 {
			g.Update(graphTick{g})
		}
		if !strings.Contains(first, "Route preview") {
			t.Fatal("expected labeled preview")
		}
		if kind != config.TunnelTypeDynamic && first == g.View() {
			t.Fatal("missing terminal cursor animation")
		}
		g.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("f")})
		still := g.View()
		g.Update(graphTick{g})
		if still != g.View() {
			t.Fatal("freeze did not stop animation")
		}
	}
}

func TestHostSearchAndFavoriteView(t *testing.T) {
	cl := NewConnectionList(
		[]config.SSHConnection{
			{ID: "1", Name: "Alpha"},
			{ID: "2", Name: "Production", Favorite: true},
		},
	)
	for _, r := range "/prod" {
		cl.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	if len(cl.List().VisibleItems()) != 1 {
		t.Fatal("wrong matches", cl.View())
	}
	cl.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if c := cl.SelectedConnection(); c == nil || c.ID != "2" {
		t.Fatal("expected Enter to open filtered match")
	}
	cl.Reset()
	cl.Update(tea.KeyMsg{Type: tea.KeyEsc})
	cl.CycleScope(1)
	if c := cl.HighlightedConnection(); c == nil || c.ID != "2" {
		t.Fatal("favorite view lost item")
	}
}

func TestPasswordIsMaskedByDefault(t *testing.T) {
	m := NewPasswordModal("synthetic-value")
	m.SetSize(80, 24)
	if strings.Contains(m.View(), "synthetic-value") {
		t.Fatal("opened with credential visible")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("v")})
	if !strings.Contains(m.View(), "synthetic-value") {
		t.Fatal("explicit reveal had no effect")
	}
}

func TestResizeRetainsHistory(t *testing.T) {
	vt := NewVTerminal(32, 3)
	vt.Write([]byte("one\r\ntwo\r\nthree\r\nfour"))
	vt.Resize(40, 2)
	if !strings.Contains(vt.Render(), "four") {
		t.Fatal("newest line lost")
	}
	vt.ScrollToTop()
	if !strings.Contains(vt.Render(), "one") {
		t.Fatal("lost scrollback")
	}
}

func TestThroughputUsesElapsedTime(t *testing.T) {
	var history trafficSeries
	start := time.Unix(100, 0)
	rt := tunnel.RuntimeInfo{Status: tunnel.StatusActive, StartedAt: start, BytesIn: 500}
	history.sample(start, "a", rt)
	rt.BytesIn += 4096
	history.sample(start.Add(2*time.Second), "a", rt)
	if !strings.Contains(history.chart(80, "Forward", 0), "2.0 KB/s") {
		t.Fatal("incorrect rate")
	}
	history.sample(start.Add(3*time.Second), "b", rt)
	if len(history.history[0]) != 0 {
		t.Fatal("history crossed tunnels")
	}
}
