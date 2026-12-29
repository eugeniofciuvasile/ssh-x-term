package components

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

func routeFixture() []config.SSHConnection {
	return []config.SSHConnection{
		{ID: "first", Name: "Gateway", Host: "edge.example.invalid", Port: 2222},
		{ID: "second", Name: "Store", Host: "store.example.invalid", Port: 2200},
	}
}

func TestRoutePickerDirections(t *testing.T) {
	hosts := routeFixture()
	f := NewTunnelForm(hosts[0], nil)
	f.SetRouteHosts(hosts, nil)
	key := func(k tea.KeyType) { f.Update(tea.KeyMsg{Type: k}) }
	f.OpenRoutePicker()
	key(tea.KeyEnter)
	key(tea.KeyDown)
	key(tea.KeyEnter)
	key(tea.KeyEnd)
	key(tea.KeyUp)
	key(tea.KeyEnter)
	got := f.Tunnel()
	if got.Type != config.TunnelTypeLocal || f.GatewayID() != "second" ||
		got.TargetHost != hosts[0].Host || got.TargetPort != 8080 {
		t.Fatalf("local route or service port changed: %+v", got)
	}
	f.inputs[1].SetValue("0.0.0.0")
	f.autoStart = true
	f.OpenRoutePicker()
	key(tea.KeyDown)
	key(tea.KeyEnter)
	if len(f.picker.items) != 1 || f.picker.items[0].name != "This computer" {
		t.Fatal("remote listeners must use the workstation as their client")
	}
	key(tea.KeyEnter)
	key(tea.KeyHome)
	key(tea.KeyEnter)
	got = f.Tunnel()
	if got.Type != config.TunnelTypeRemote || f.GatewayID() != "first" ||
		got.BindHost != "127.0.0.1" || got.AutoStart || got.TargetHost != "127.0.0.1" {
		t.Fatalf("unsafe or incorrect reverse route: %+v", got)
	}
}

func TestRouteSearchCancelAndEdit(t *testing.T) {
	hosts := routeFixture()
	saved := config.TunnelConfig{
		ID: "alpha", Name: "report", Type: config.TunnelTypeLocal, BindHost: "127.0.0.1",
		BindPort: 12340, TargetHost: "original", TargetPort: 9000, Enabled: true,
	}
	tags := &config.HostTags{Assignments: map[string][]string{"local:second": {"Blue"}}}
	f := NewTunnelForm(hosts[0], &saved)
	f.SetRouteHosts(hosts, tags)
	f.OpenRoutePicker()
	f.routeKey(tea.KeyMsg{Type: tea.KeyEnter})
	if len(f.picker.items) != 1 {
		t.Fatal("edit allowed a different owner")
	}
	f.routeKey(tea.KeyMsg{Type: tea.KeyEnter})
	for _, s := range []string{"/", "blue"} {
		f.routeKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)})
	}
	if len(f.picker.items) != 1 || f.picker.items[0].host.id != "second" {
		t.Fatal("tag search")
	}
	f.routeKey(tea.KeyMsg{Type: tea.KeyEsc})
	f.routeKey(tea.KeyMsg{Type: tea.KeyEsc})
	if f.PickingRoute() || f.Tunnel() != saved || f.IsSubmitted() {
		t.Fatal("canceled edit changed the definition")
	}
}

func TestOverviewRatesAndResponsiveScenes(t *testing.T) {
	hosts := routeFixture()
	for i := range hosts {
		hosts[i].Tunnels = []config.TunnelConfig{{
			ID: hosts[i].ID, Name: "Metrics", BindPort: 9000, Type: config.TunnelTypeLocal,
			TargetHost: "example.invalid", TargetPort: 9090,
		}}
	}
	d := NewTunnelOverview(hosts, "second")
	first, second := hosts[0].TunnelKey("first"), hosts[1].TunnelKey("second")
	if id, index := d.Selected(); id != "second" || index != 0 {
		t.Fatal(id, index)
	}
	now := time.Unix(1000, 0)
	active := func(start time.Time, in, out int64) tunnel.RuntimeInfo {
		return tunnel.RuntimeInfo{
			Status:      tunnel.StatusActive,
			StartedAt:   start,
			ActiveConns: 2,
			BytesIn:     in,
			BytesOut:    out,
		}
	}
	d.Sample(now, map[string]tunnel.RuntimeInfo{
		first: active(now, 100, 200), second: active(now, 10, 40),
	})
	d.Sample(now.Add(time.Second), map[string]tunnel.RuntimeInfo{
		first: active(now, 250, 350), second: active(now, 20, 45),
	})
	if d.live != 2 || d.clients != 4 ||
		d.series.history[0][0] != 160 || d.series.history[1][0] != 155 {
		t.Fatal("wrong aggregate throughput")
	}
	d.Sample(now.Add(2*time.Second), map[string]tunnel.RuntimeInfo{
		first: {Status: tunnel.StatusError}, second: active(now.Add(time.Second), 9000, 200),
	})
	if d.failed != 1 || d.live != 1 || d.series.history[0][1] != 0 {
		t.Fatal("spike on restart")
	}
	f := NewTunnelForm(hosts[0], nil)
	f.SetRouteHosts(hosts, nil)
	f.OpenRoutePicker()
	for _, size := range [][2]int{{32, 10}, {54, 19}, {86, 24}, {118, 68}, {136, 29}, {180, 47}} {
		w, h := size[0], size[1]
		f.SetSize(w, h)
		checkFrame(t, d.View(w, h, 3, 2), w, h)
		checkFrame(t, f.View(), w, h)
		checkFrame(t, NewTunnelOverview(nil, "").View(w, h, 0, 0), w, h)
	}
	if !strings.Contains(d.View(136, 29, 3, 2), "Live") {
		t.Fatal("missing route label")
	}
}

func TestRouteMotion(t *testing.T) {
	original := theme.Motion
	defer func() { theme.Motion = original }()
	nodes, links := routeNodes(config.TunnelTypeRemote, routeProfile(routeFixture()[0], nil),
		"127.0.0.1:8000", "127.0.0.1:9000")
	render := func(frame int) string { return renderRoute(nodes, links, 118, 12, frame, -1) }
	theme.Motion = true
	if render(0) == render(6) {
		t.Fatal("terminal cursor is static")
	}
	theme.Motion = false
	if render(0) != render(6) {
		t.Fatal("motion continued after being disabled")
	}
}

func TestOverviewSharedBindingsAcrossProfiles(t *testing.T) {
	hosts := routeFixture()
	rule := config.TunnelConfig{
		ID:       "same",
		Name:     "Web",
		Type:     config.TunnelTypeLocal,
		BindHost: "127.0.0.1",
		BindPort: 9000,
	}
	hosts[0].Tunnels = []config.TunnelConfig{rule}
	rule.Type, rule.BindHost = config.TunnelTypeDynamic, "0.0.0.0"
	hosts[1].Tunnels = []config.TunnelConfig{rule}
	d := NewTunnelOverview(hosts, "first")
	if d.routes[0].key == d.routes[1].key || d.routes[0].shared == "" || d.routes[1].shared == "" {
		t.Fatal("profiles must have distinct handles and share the local port space")
	}
	rule.Type = config.TunnelTypeRemote
	hosts[1].Tunnels = []config.TunnelConfig{rule}
	if NewTunnelOverview(hosts, "first").routes[0].shared != "" {
		t.Fatal("remote socket belongs to a different machine")
	}
}

func TestDynamicFormDropsHiddenTarget(t *testing.T) {
	f := NewTunnelForm(routeFixture()[0], nil)
	f.inputs[0].SetValue("Proxy")
	f.inputs[1].SetValue("0.0.0.0")
	f.inputs[3].SetValue("old.invalid")
	f.autoStart = true
	f.Update(tea.KeyMsg{Type: tea.KeyCtrlT})
	f.Update(tea.KeyMsg{Type: tea.KeyCtrlT})
	if !strings.Contains(f.View(), "No client authentication") {
		t.Fatal("missing SOCKS5 authentication notice")
	}
	f.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	got := f.Tunnel()
	if !f.IsSubmitted() || got.Type != config.TunnelTypeDynamic ||
		got.BindHost != "127.0.0.1" || got.AutoStart ||
		got.TargetHost != "" || got.TargetPort != 0 {
		t.Fatalf("unexpected dynamic route %+v", got)
	}
}
