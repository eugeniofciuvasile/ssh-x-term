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

// Exercise the color renderer even if the developer's shell requests ASCII.
func useColorRoutes(t *testing.T) {
	t.Helper()
	profile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(0)
	t.Cleanup(func() { lipgloss.SetColorProfile(profile) })
	if theme.Plain() {
		name, reduced := theme.P.Name, !theme.Motion
		theme.Configure(name, "safe", reduced)
		t.Cleanup(func() { theme.Configure(name, "plain", reduced) })
	}
}

func TestNetworkIcons(t *testing.T) {
	useColorRoutes(t)
	old, motion := theme.Route3D, theme.Motion
	defer func() { theme.Route3D, theme.Motion = old, motion }()
	theme.Route3D, theme.Motion = false, true
	icons := map[string]bool{}
	for kind := range machineCount {
		n := routeNode{icon: kind, color: theme.P.Accent}
		view := func() string { return strings.Join(device(n, 24, 12, 32, 0), "\n") }
		icon := view()
		checkFrame(t, icon, 24, 12)
		if icons[icon] || strings.Contains(icon, "▀") || !strings.Contains(icon, "╭") {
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
			return ansi.Strip(bridge(14, -1, "SSH", frame, reverse, sample))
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

func TestCompactRouteIcons(t *testing.T) {
	profile := lipgloss.ColorProfile()
	defer lipgloss.SetColorProfile(profile)
	plain := theme.Plain()
	for kind, lines := range lineIcons {
		for _, line := range lines {
			if lipgloss.Width(line) != 13 {
				t.Fatalf("icon %d has a misaligned row %q", kind, line)
			}
		}
		node := routeNode{icon: machine(kind), color: theme.P.Accent}
		lipgloss.SetColorProfile(0)
		for _, height := range []int{5, 6, 7, 10, 18} {
			rows := drawIcon(node, iconWidth, height, true)
			checkFrame(t, strings.Join(rows, "\n"), iconWidth, height)
			for i, line := range lines {
				got := ansi.Strip(rows[height/2-2+i])
				if plain {
					line = asciiIcon.Replace(line)
				}
				if got != " "+line+" " {
					t.Fatalf("icon %d lost alignment at %d rows", kind, height)
				}
			}
		}
		lipgloss.SetColorProfile(3)
		ascii := strings.Join(drawIcon(node, iconWidth, 5, true), "\n")
		if strings.IndexFunc(ascii, func(r rune) bool { return r > 127 }) >= 0 {
			t.Fatalf("non-ASCII fallback %q", ascii)
		}
	}
}
