package components

import (
	"slices"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

func TestGatewayLabelWithinClockTick(t *testing.T) {
	var rt tunnel.RuntimeInfo
	if gatewayLabel(rt) != "SSH RTT —" {
		t.Fatal("missing reading shown as measured")
	}
	rt.HasGatewayRTT = true
	if gatewayLabel(rt) != "SSH RTT <1 ms" {
		t.Fatal("sub-tick reply shown as missing")
	}
}

func TestRouteChartScope(t *testing.T) {
	host := routeFixture()[0]
	host.Tunnels = []config.TunnelConfig{
		{ID: "a", Name: "First", Type: config.TunnelTypeLocal, TargetHost: "private.invalid"},
		{ID: "b", Name: "Second", Type: config.TunnelTypeRemote, TargetHost: "second.invalid"},
	}
	now := time.Now()
	metrics := func(rate int64, delay time.Duration) tunnel.RuntimeInfo {
		return tunnel.RuntimeInfo{
			StartedAt: now, Status: tunnel.StatusActive, GatewayRTT: delay,
			HasGatewayRTT: true,
			Rate:          tunnel.RateSample{At: now, Forward: rate, Reply: 2 * rate},
		}
	}
	d := NewTunnelOverview([]config.SSHConnection{host}, host.ID)
	d.Sample(now, map[string]tunnel.RuntimeInfo{
		host.TunnelKey("a"): metrics(4096, 29*time.Millisecond),
		host.TunnelKey("b"): metrics(1024, 500*time.Microsecond),
	})
	d.ToggleCharts()
	charts := func() string { return d.charts(136, d.layout(136, 34)) }
	view := func() string { return d.View(136, 34, 0, 0) }
	if s := view(); d.ChartScope() != "Selected route" || !strings.Contains(s, "SSH RTT 29 ms") ||
		!strings.Contains(charts(), "4.0 KB/s") || !strings.Contains(charts(), "8.0 KB/s") {
		t.Fatal("selected route measurements missing", s)
	}
	d.ToggleService()
	if !strings.Contains(view(), "private.invalid") {
		t.Fatal("explicit reveal missing")
	}
	d.Move(1)
	if s := view(); strings.Contains(s, "second.invalid") ||
		strings.Contains(charts(), "8.0 KB/s") ||
		!strings.Contains(charts(), "1.0 KB/s") || !strings.Contains(s, "SSH RTT <1 ms") {
		t.Fatal("stale or unmasked route", s)
	}
	for _, size := range [][2]int{{32, 10}, {54, 19}, {86, 24}, {118, 68}, {136, 29}, {180, 47}} {
		checkFrame(t, d.View(size[0], size[1], 0, 0), size[0], size[1])
	}
	d.ToggleCharts()
	if d.ChartScope() != "All SXT traffic" || strings.Contains(charts(), "1.0 KB/s") {
		t.Fatal("aggregate view contains individual rates")
	}
	g := NewTunnelGraphView(host, 0)
	g.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("V")})
	g.Update(tea.KeyMsg{Type: tea.KeyRight})
	if g.reveal || strings.Contains(g.View(), "second.invalid") {
		t.Fatal("graph kept the previous destination reveal")
	}
}

func TestDirectionalIndicators(t *testing.T) {
	path := make([]rune, 12)
	signal(path, 1, false, true)
	forward := string(path)
	signal(path, 1, true, true)
	if forward == string(path) || path[0] == []rune(forward)[0] {
		t.Fatal("arrows did not reverse")
	}
	signal(path, 1, false, false)
	idle := string(path)
	signal(path, 4, false, false)
	if idle != string(path) || idle == forward {
		t.Fatal("idle lane animated")
	}
	signal(path, -1, false, true)
	if idle != string(path) {
		t.Fatal("pulse during reduced motion")
	}
	original := theme.Motion
	defer func() { theme.Motion = original }()
	theme.Motion = false
	nodes, links := routeNodes(config.TunnelTypeRemote, routeHost{}, "bind", "target")
	draw := func(frame int) string {
		rate := tunnel.RateSample{Forward: 1, Reply: 3}
		return renderScene(nodes, links, 114, 12, frame, -1, rate)
	}
	if draw(2) != draw(8) {
		t.Fatal("reduced motion ignored")
	}
}

func TestFrozenRouteRetiresOldSamples(t *testing.T) {
	host := routeFixture()[0]
	host.Tunnels = []config.TunnelConfig{{ID: "inactive", Type: config.TunnelTypeLocal}}
	g := NewTunnelGraphView(host, 0)
	g.paused = true
	g.traffic = trafficSeries{start: time.Now(), history: [2][]int64{{1}, {2}}}
	g.mode = ViewModeHexDump
	g.captureStart = g.traffic.start
	g.viewport.SetContent("sensitive")
	if strings.Contains(g.View(), "sensitive") {
		t.Fatal("stale packet shown before the next refresh")
	}
	g.Update(graphTick{g})
	if g.mode != ViewModeTopology || len(g.traffic.history[0]) > 0 ||
		strings.Contains(g.viewport.View(), "sensitive") {
		t.Fatal("frozen view retained a closed listener")
	}
}

func TestPeakColumns(t *testing.T) {
	rates := []tunnel.RateSample{{Forward: 1}, {Forward: 77, Reply: 3}, {Reply: 7}, {Forward: 2}}
	columns := peakColumns(rates, 2)
	if !slices.Equal(columns[0], []int64{77, 2}) || !slices.Equal(columns[1], []int64{3, 7}) {
		t.Fatal(columns)
	}
}
