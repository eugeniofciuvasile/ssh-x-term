package components

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
)

func TestPlanDynamicRoute(t *testing.T) {
	hosts := routeFixture()
	f := NewTunnelForm(hosts[0], nil)
	f.SetRouteHosts(hosts, nil)
	f.inputs[1].SetValue("0.0.0.0")
	f.inputs[2].SetValue("12345")
	f.autoStart = true
	key := func(k tea.KeyType) { f.Update(tea.KeyMsg{Type: k}) }
	f.OpenRoutePicker()
	key(tea.KeyEnter)
	key(tea.KeyDown)
	key(tea.KeyEnter)
	for _, text := range []string{"/", "socks5"} {
		f.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(text)})
	}
	if len(f.picker.items) != 1 || !strings.Contains(f.View(), "SOCKS5 proxy") {
		t.Fatal(f.View())
	}
	f.SetSize(100, 30)
	top, _, _ := f.picker.listBounds(f.width, f.height)
	f.PointRoute(top, 0)
	got := f.Tunnel()
	if f.PickingRoute() || f.IsSubmitted() || f.GatewayID() != "second" ||
		got.Type != config.TunnelTypeDynamic || got.TargetHost != "" || got.TargetPort != 0 ||
		got.BindHost != "127.0.0.1" || got.BindPort != 12345 || got.AutoStart {
		t.Fatalf("incorrect proxy draft %+v", got)
	}
	f = NewTunnelForm(hosts[1], &got)
	f.SetRouteHosts(hosts, nil)
	f.OpenRoutePicker()
	for range 3 {
		key(tea.KeyEnter)
	}
	if f.Tunnel() != got || f.IsSubmitted() {
		t.Fatal("planner changed an existing proxy")
	}
	f.OpenRoutePicker()
	key(tea.KeyDown)
	key(tea.KeyEnter)
	key(tea.KeyEnter)
	for _, choice := range f.picker.items {
		if choice.dynamic {
			t.Fatal("reverse listener offered a local SOCKS5 destination")
		}
	}
	key(tea.KeyEsc)
	if f.Tunnel() != got {
		t.Fatal("canceled route changed saved fields")
	}
}

func TestProxyAddress(t *testing.T) {
	saved := config.TunnelConfig{Type: config.TunnelTypeDynamic, BindPort: 1080}
	rt := tunnel.RuntimeInfo{Config: saved, Status: tunnel.StatusActive}
	if addr, ok := proxyAddress(saved, rt); !ok || addr != "127.0.0.1:1080" {
		t.Fatal(addr, ok)
	}
	saved.BindHost = "::1"
	if _, ok := proxyAddress(saved, rt); ok {
		t.Fatal("copied stale binding")
	}
	rt.Config = saved
	if addr, ok := proxyAddress(saved, rt); !ok || addr != "[::1]:1080" {
		t.Fatal(addr, ok)
	}
	statuses := []tunnel.Status{tunnel.StatusStarting, tunnel.StatusError, tunnel.StatusStopped}
	for _, status := range statuses {
		rt.Status = status
		if _, ok := proxyAddress(saved, rt); ok {
			t.Fatal("copied inactive proxy")
		}
	}
	rt.Status = tunnel.StatusActive
	for _, bind := range []string{"0.0.0.0", "::", "example.invalid", "192.0.2.1"} {
		saved.BindHost = bind
		rt.Config = saved
		if _, ok := proxyAddress(saved, rt); ok {
			t.Fatal("copied a non-loopback binding")
		}
	}
	saved.Type, saved.BindHost = config.TunnelTypeLocal, "127.0.0.1"
	rt.Config = saved
	if _, ok := proxyAddress(saved, rt); ok {
		t.Fatal("copied an ordinary forward")
	}
}

func TestQuickProxyPortConflicts(t *testing.T) {
	hosts := routeFixture()
	hosts[1].Tunnels = []config.TunnelConfig{{
		ID: "other", Type: config.TunnelTypeLocal, BindHost: "0.0.0.0", BindPort: 1080,
	}}
	f := NewProxyForm(hosts[0], hosts, nil)
	if port := f.Tunnel().BindPort; port == 1080 || port > 1095 {
		t.Fatalf("suggested conflicting port %d", port)
	}
	f.inputs[2].SetValue("1080")
	f.updatePortStatus()
	if !strings.Contains(f.portStatus, "shared") && !strings.Contains(f.portStatus, "unavailable") {
		t.Fatal("no port conflict warning", f.portStatus)
	}
	for port := 1081; port <= 1095; port++ {
		hosts[1].Tunnels = append(hosts[1].Tunnels, config.TunnelConfig{
			Type: config.TunnelTypeDynamic, BindPort: port,
		})
	}
	f = NewProxyForm(hosts[0], hosts, nil)
	f.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	if f.Tunnel().BindPort != 0 || f.IsSubmitted() ||
		!strings.Contains(f.View(), "enter another port") {
		t.Fatal("expected a manual port when every suggested one is reserved")
	}
}
