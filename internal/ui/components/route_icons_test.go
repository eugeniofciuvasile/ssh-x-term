package components

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

func TestNetworkIcons(t *testing.T) {
	profile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(0)
	defer lipgloss.SetColorProfile(profile)
	old, motion := theme.Route3D, theme.Motion
	defer func() { theme.Route3D, theme.Motion = old, motion }()
	theme.Route3D, theme.Motion = false, true
	icons := map[string]bool{}
	for kind := range machineCount {
		n := routeNode{icon: kind, color: theme.P.Accent}
		view := func() string { return strings.Join(device(n, 24, 12, 32, 0), "\n") }
		icon := view()
		checkFrame(t, icon, 24, 12)
		if icons[icon] || !strings.Contains(icon, "▀") {
			t.Fatal("missing distinct icon", kind)
		}
		icons[icon] = true
		theme.Route3D = true
		if view() == icon {
			t.Fatal("stale icon in 3D mode")
		}
		theme.Route3D = false
		if view() != icon {
			t.Fatal("stale model in icon mode")
		}
	}
	nodes, links := routeNodes(config.TunnelTypeDynamic, routeHost{}, "loopback", "")
	if nodes[0].icon != proxyHub {
		t.Fatal("proxy displayed as a workstation")
	}
	for _, size := range [][2]int{{32, 3}, {72, 9}, {86, 12}, {136, 16}, {192, 21}} {
		w, h := size[0], size[1]
		view := renderScene(nodes, links, w, h, 4, -1, tunnel.RateSample{Forward: 42})
		checkFrame(t, view, w, h)
	}
	for _, reverse := range []bool{false, true} {
		lane := func(frame int, rate int64) string {
			sample := tunnel.RateSample{Forward: rate}
			return ansi.Strip(bridge(14, 0, "SSH", frame, reverse, sample))
		}
		if lane(0, 0) != lane(5, 0) || lane(-1, 42) != lane(0, 0) {
			t.Fatal("false traffic")
		}
		first, next := lane(2, 42), lane(5, 42)
		if lipgloss.Width(first) != 14 || !strings.Contains(first, "●") ||
			(strings.Index(first, "●") > strings.Index(next, "●")) != reverse {
			t.Fatal("pulse moved in wrong direction", first, next)
		}
	}
}
