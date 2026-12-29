package components

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

func TestRemoteServiceAndListener(t *testing.T) {
	hosts := routeFixture()
	rule := config.TunnelConfig{
		ID: "front", Name: "Web", Type: config.TunnelTypeRemote,
		BindHost: "0.0.0.0", BindPort: 9999, TargetHost: hosts[1].Host, TargetPort: 80,
	}
	hosts[0].Tunnels = []config.TunnelConfig{rule}
	names := indexServiceNames(hosts)
	gateway := routeProfile(hosts[0], nil)
	nodes, links := names.scene(gateway, rule)
	if nodes[0].name != "Store" || nodes[0].endpoint != "store.example.invalid:80" ||
		nodes[1].name != "This computer" || nodes[2].name != "Gateway" ||
		nodes[2].endpoint != "0.0.0.0:9999" || links != [2]string{"TCP", "SSH"} {
		t.Fatal(nodes, links)
	}
	graph := NewTunnelGraphView(hosts[0], 0)
	graph.SetServiceNames(hosts)
	overview := NewTunnelOverview(hosts, hosts[0].ID)
	graph.SetSize(118, 34)
	for _, screen := range []string{graph.View(), overview.View(118, 34, 0, 0)} {
		if !strings.Contains(screen, "Hidden") || strings.Contains(screen, "Store") ||
			strings.Contains(screen, rule.TargetHost) {
			t.Fatal("fixed destination visible before reveal", screen)
		}
	}
	overview.ToggleService()
	graph.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("V")})
	for _, width := range []int{56, 118, 180} {
		graph.SetSize(width, 34)
		for _, screen := range []string{graph.View(), overview.View(width, 34, 0, 0)} {
			checkFrame(t, screen, width, 34)
			for _, text := range []string{"Store", "This computer", "Gateway", "0.0.0.0:9999"} {
				if !strings.Contains(screen, text) {
					t.Fatalf("missing %q in %s", text, screen)
				}
			}
		}
	}
	if route(rule) != "store.example.invalid:80 ← 0.0.0.0:9999" {
		t.Fatalf("wrong request direction: %s", route(rule))
	}
	rule.Type = config.TunnelTypeLocal
	nodes, links = names.scene(gateway, rule)
	if nodes[0].name != "This computer" || nodes[2].name != "Store" ||
		links != [2]string{"SSH", "TCP"} {
		t.Fatal(nodes, links)
	}
}

func TestAmbiguousAddressesAndListenerWarnings(t *testing.T) {
	hosts := routeFixture()
	hosts[1].Host = hosts[0].Host
	if name := indexServiceNames(hosts)[hosts[0].Host]; name != "" {
		t.Fatal("guessed a profile", name)
	}
	first := config.TunnelConfig{Name: "Web", Type: config.TunnelTypeRemote, BindPort: 9999}
	second := first
	second.Name = "Other"
	second.BindHost = "127.0.0.1"
	warning := sharedListener([]config.TunnelConfig{first, second}, 0)
	if !strings.Contains(warning, "Other") {
		t.Fatal("duplicate listener not flagged")
	}
	second.Type = config.TunnelTypeLocal
	if sharedListener([]config.TunnelConfig{first, second}, 0) != "" {
		t.Fatal("conflated local and remote sockets")
	}
}
