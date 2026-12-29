package components

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

func TestNetworkCenter(t *testing.T) {
	hosts := routeFixture()
	fixed := config.TunnelConfig{ID: "one", Name: "Web", Type: config.TunnelTypeLocal,
		BindPort: 9000, TargetHost: "secret.example", TargetPort: 80}
	proxy := config.TunnelConfig{ID: "one", Name: "Studio", Type: config.TunnelTypeDynamic,
		BindPort: 1080, ProxyRef: "private-ref", ProxyUser: "sensitive-user", MaxClients: 8}
	hosts[0].Tunnels = []config.TunnelConfig{fixed}
	fixed.ID, fixed.Type = "two", config.TunnelTypeRemote
	hosts[1].Tunnels = []config.TunnelConfig{fixed, proxy}
	d := NewTunnelOverview(hosts, hosts[0].ID)
	if !d.PointMap(132, 30, 110, 8) || d.SelectedKey() != hosts[1].TunnelKey("one") {
		t.Fatal("map click missed the original route")
	}
	d.Jump(false)
	d.ToggleService()
	d.PointPage(132, 29)
	want := hosts[1].TunnelKey("one")
	if key, _ := d.SelectedProxy(); d.Page() != ProxiesPage || key != want || d.reveal {
		t.Fatal("proxy selection is not scoped", d.Page(), key)
	}
	if host, i := d.Selected(); host != hosts[1].ID || i != 1 {
		t.Fatal("filtered index was used as source position")
	}
	if d.routes[0].tunnel.ProxyRef != "" || d.routes[0].tunnel.ProxyUser != "" {
		t.Fatal("retained proxy credentials")
	}
	d.Sample(time.Now(), map[string]tunnel.RuntimeInfo{want: {
		Status: tunnel.StatusActive, ActiveConns: 2, GatewayRTT: 5 * time.Millisecond,
	}})
	if s := d.View(132, 30, 0, 0); !strings.Contains(s, "Password required") ||
		!strings.Contains(s, "Live clients") || !strings.Contains(s, "Limit 8") {
		t.Fatal(s)
	}
	d.CyclePage(1)
	if d.SelectedKey() != want {
		t.Fatal("gateway targeted another profile")
	}
	d.CyclePage(-2)
	if len(d.routes) != 2 {
		t.Fatal("proxy leaked into fixed routes")
	}
	for page := OverviewPage; page <= ActivityPage; page++ {
		d.ShowPage(page)
		sizes := [][2]int{
			{32, 9}, {44, 15}, {72, 19}, {82, 24}, {108, 28}, {136, 32}, {186, 55},
		}
		for _, size := range sizes {
			w, h := size[0], size[1]
			s := d.View(w, h, 2, 1)
			checkFrame(t, s, w, h)
			for _, private := range []string{"sensitive-user", "private-ref", "secret.example"} {
				if strings.Contains(s, private) {
					t.Fatal("unmasked data", page, w)
				}
			}
			l := d.layout(w, h)
			if l.table >= 4 && len(d.routes) > 0 && !d.Point(w, h, h-l.table+2) {
				t.Fatal("unreachable first table row", page, w)
			}
		}
	}
}

func TestProjectedDevices(t *testing.T) {
	previous := theme.Route3D
	theme.Route3D = true
	defer func() { theme.Route3D = previous }()
	old := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(0)
	defer lipgloss.SetColorProfile(old)
	host := routeHost{name: "Gateway"}
	nodes, links := routeNodes(config.TunnelTypeRemote, host, "listen", "target")
	for _, n := range nodes {
		render := func(angle int) string {
			return strings.Join(device(n, 28, 14, angle, 0), "\n")
		}
		first := render(14)
		checkFrame(t, first, 28, 14)
		if first == render(68) || !strings.Contains(first, "▀") {
			t.Fatal("flat model", n.icon)
		}
	}
	before := theme.Motion
	defer func() { theme.Motion = before }()
	theme.Motion = false
	rate := tunnel.RateSample{Forward: 200, Reply: 600}
	scene := func(frame int) string { return sceneAt(nodes, links, 108, 15, frame, -1, rate, 32) }
	if scene(0) != scene(8) {
		t.Fatal("animated in reduced motion")
	}
	checkFrame(t, scene(0), 108, 15)
	graph := NewTunnelGraphView(config.SSHConnection{}, 0)
	for range 50 {
		graph.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("]")})
	}
	if graph.angle != 68 {
		t.Fatal("camera not bounded")
	}
}

func TestManagerMapAndDuplicate(t *testing.T) {
	c := routeFixture()[0]
	source := config.TunnelConfig{ID: "original", Name: "Desk", BindHost: "0.0.0.0", BindPort: 9999,
		Type: config.TunnelTypeDynamic, ProxyUser: "client", ProxyRef: "old", MaxClients: 3,
		Reconnect: true, AutoStart: true}
	c.Tunnels = []config.TunnelConfig{source}
	manager := NewTunnelManager(c)
	for _, size := range [][2]int{{46, 16}, {74, 22}, {130, 38}} {
		manager.SetSize(size[0], size[1])
		checkFrame(t, manager.View(), size[0], size[1])
		if manager.PointTunnel(manager.sceneHeight()+2, 0) != source.ID {
			t.Fatal("route hit area misaligned")
		}
	}
	draft := DuplicateTunnel(c, source)
	rule := draft.Tunnel()
	if rule.ID == source.ID || rule.ProxyRef != "" || rule.BindHost != "127.0.0.1" ||
		rule.BindPort != 0 || rule.MaxClients != 3 || rule.AutoStart || rule.Reconnect {
		t.Fatal("duplicate inherited listener identity, exposure or credentials")
	}
	draft.inputs[2].SetValue("12000")
	draft.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	if draft.IsSubmitted() || !strings.Contains(draft.errorMessage, "Ctrl+K") {
		t.Fatal("protected duplicate submitted without a fresh password")
	}
}
