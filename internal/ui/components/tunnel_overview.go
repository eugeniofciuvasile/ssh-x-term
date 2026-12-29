package components

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

type overviewRoute struct {
	key     string
	shared  string
	gateway routeHost
	tunnel  config.TunnelConfig
	index   int
}

// TunnelOverview displays the loaded provider's routes and aggregate counters
// for this SXT process. No secrets or packet samples enter the dashboard.
type TunnelOverview struct {
	services                serviceNames
	suggested               routeHost
	routes                  []overviewRoute
	hostCount, index, frame int
	runtimes                map[string]tunnel.RuntimeInfo
	live, starting, failed  int
	clients, forward, reply int64
	series                  trafficSeries
}

// NewTunnelOverview selects the first route for the highlighted host if present.
func NewTunnelOverview(hosts []config.SSHConnection, hostID string) *TunnelOverview {
	d := &TunnelOverview{hostCount: len(hosts), services: indexServiceNames(hosts)}
	byPort := make(map[int][]int)
	for _, c := range hosts {
		host := routeProfile(c, nil)
		if c.ID == hostID || d.suggested.id == "" {
			d.suggested = host
		}
		if c.ID == hostID && len(c.Tunnels) > 0 {
			d.index = len(d.routes)
		}
		for index, t := range c.Tunnels {
			t.Notes = ""
			r := overviewRoute{
				key: c.TunnelKey(t.ID), gateway: host, tunnel: t, index: index,
			}
			bind := tunnel.ListenerFor(host.host, t)
			for _, i := range byPort[t.BindPort] {
				other := &d.routes[i]
				existing := tunnel.ListenerFor(other.gateway.host, other.tunnel)
				if !bind.Overlaps(existing) {
					continue
				}
				if other.shared == "" {
					other.shared = sharedWarning(existing, t.Name+" ("+host.name+")")
				}
				r.shared = sharedWarning(bind, other.tunnel.Name+" ("+other.gateway.name+")")
				// A wildcard may overlap multiple distinct addresses.
				if !bind.RequiresApproval() {
					break
				}
			}
			byPort[t.BindPort] = append(byPort[t.BindPort], len(d.routes))
			d.routes = append(d.routes, r)
		}
	}
	return d
}

// Sample aggregates per-listener deltas so restarted counters cannot cause
// a discontinuity or spike in an unrelated listener's throughput graph.
func (d *TunnelOverview) Sample(now time.Time, all map[string]tunnel.RuntimeInfo) {
	d.live, d.starting, d.failed, d.clients = 0, 0, 0, 0
	counters := make(map[string]tunnel.RuntimeInfo, len(all))
	for id, rt := range all {
		rt.Config = config.TunnelConfig{}
		rt.LastError = ""
		counters[id] = rt
		switch rt.Status {
		case tunnel.StatusActive:
			d.live++
			d.clients += rt.ActiveConns
			last := d.runtimes[id]
			if last.Status == tunnel.StatusActive && last.StartedAt == rt.StartedAt {
				d.forward += max(0, rt.BytesIn-last.BytesIn)
				d.reply += max(0, rt.BytesOut-last.BytesOut)
			}
		case tunnel.StatusStarting, tunnel.StatusRetrying:
			d.starting++
		case tunnel.StatusError:
			d.failed++
		}
	}
	d.runtimes = counters
	d.series.sample(now, "overview", tunnel.RuntimeInfo{
		Status: tunnel.StatusActive, BytesIn: d.forward, BytesOut: d.reply,
	})
	if theme.Motion {
		d.frame++
	}
}

// Selected identifies the host and tunnel position in the active provider.
func (d *TunnelOverview) Selected() (string, int) {
	if len(d.routes) == 0 {
		return "", -1
	}
	r := d.routes[d.index]
	return r.gateway.id, r.index
}

// Move changes the selected route, clamping at the list boundaries.
func (d *TunnelOverview) Move(delta int) {
	d.index = max(0, min(d.index+delta, len(d.routes)-1))
}

// Jump selects the first or last item without changing the saved order.
func (d *TunnelOverview) Jump(last bool) {
	d.index = 0
	if last {
		d.index = max(0, len(d.routes)-1)
	}
}

type overviewLayout struct{ stats, art, graphs, table, start int }

func (d *TunnelOverview) layout(w, h int) overviewLayout {
	l := overviewLayout{stats: 1, art: 3, graphs: 0}
	if w >= 68 && h >= 16 {
		l.stats = 3
	}
	if w >= 44 && h >= 16 {
		l.graphs = 2
	}
	if w >= 86 && h >= 24 {
		l.art = min(15, h-15)
	}
	if w >= 94 && h >= 26 {
		l.graphs = 6
		l.art = min(15, h-17)
	}
	l.table = max(1, h-l.stats-l.art-l.graphs-2)
	count := max(1, l.table-3)
	l.start = min(max(0, d.index-count/2), max(0, len(d.routes)-count))
	return l
}

// Point selects a route by its rendered row, returning false outside the list.
func (d *TunnelOverview) Point(w, h, y int) bool {
	l := d.layout(w, h)
	row := y - (h - l.table) - 2
	if row < 0 || row >= l.table-3 || row+l.start >= len(d.routes) {
		return false
	}
	d.index = l.start + row
	return true
}

// View uses the same dimensions as Point. Shell and transfer counts reflect
// this workspace, including tabs outside the current provider.
func (d *TunnelOverview) View(w, h, shells, jobs int) string {
	l := d.layout(w, h)
	sections := []string{d.stats(w, l.stats, shells, jobs)}
	routeTitle := "Plan your first route · r"
	art := "  No configured routes. Press r to plan one from a saved connection."
	if len(d.routes) == 0 && d.suggested.id != "" {
		nodes, links := routeNodes(
			config.TunnelTypeLocal,
			d.suggested,
			"Choose a listener",
			"Choose a service",
		)
		art = renderRoute(nodes, links, w-2, l.art, -d.frame-2, -1)
	}
	if len(d.routes) > 0 {
		r := d.routes[d.index]
		t := r.tunnel
		nodes, links := d.services.scene(r.gateway, t)
		frame := -d.frame - 2
		state := "Preview"
		rt := d.runtimes[r.key]
		if rt.Recovering() {
			state = recoveryDetail(rt)
		}
		if rt.Status == tunnel.StatusActive {
			state, frame = "Live", d.frame
			if d.runtimes[r.key].Paused {
				state = "Paused"
			}
		}
		routeTitle = state + " · " + strings.ToUpper(string(t.Type)) + " · " + theme.Label(t.Name)
		if w >= 72 {
			routeTitle += " · " + routeLegend(t.Type)
		}
		art = renderRoute(nodes, links, w-2, l.art, frame, -1)
	}
	scope := fmt.Sprintf("%d hosts · %d routes", d.hostCount, len(d.routes))
	sections = append(sections, theme.Panel(w, l.art+2, routeTitle, scope, art, false))
	if l.graphs == 6 {
		left := w / 2
		sections = append(sections, lipgloss.JoinHorizontal(lipgloss.Top,
			d.series.bars(left, "Forward", 0), d.series.bars(w-left, "Reply", 1)))
	} else if l.graphs > 0 {
		sections = append(
			sections,
			d.series.chart(w, "Forward", 0),
			d.series.chart(w, "Reply  ", 1),
		)
	}
	sections = append(sections, d.table(w, l))
	return theme.Frame(strings.Join(sections, "\n"), w, h)
}

func (d *TunnelOverview) stats(w, h, shells, jobs int) string {
	if h == 1 {
		return theme.Fit(fmt.Sprintf(" %d live  %d clients  %d errors  %d shells  %d jobs",
			d.live, d.clients, d.failed, shells, jobs), w)
	}
	labels := []string{"Listening", "Starting", "Clients", "Errors", "Shells", "Transfers"}
	values := []int64{
		int64(d.live),
		int64(d.starting),
		d.clients,
		int64(d.failed),
		int64(shells),
		int64(jobs),
	}
	var cards []string
	for i, label := range labels {
		width := (i+1)*w/len(labels) - i*w/len(labels)
		value := theme.Accent(fmt.Sprintf("  %d", values[i]))
		if i == 3 && d.failed > 0 {
			value = theme.Ink(theme.P.Error).Render("  " + fmt.Sprint(d.failed))
		}
		cards = append(cards, theme.Panel(width, 3, label, "", value, false))
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, cards...)
}

func (d *TunnelOverview) table(w int, l overviewLayout) string {
	cols := w - 4
	name := max(1, (cols-13)/2)
	if w >= 84 {
		name = min(27, (cols-23)/3)
	}
	row := func(host, tun, state, kind, bind string) string {
		text := theme.Fit(host, name) + " " + theme.Fit(tun, name) + " " + theme.Fit(state, 12)
		if w >= 84 {
			text += " " + theme.Fit(kind, 8) + " " + bind
		}
		return theme.Fit(text, cols)
	}
	rows := []string{theme.Muted("  " + row("HOST", "TUNNEL", "STATUS", "TYPE", "LISTENER"))}
	for i := l.start; i < min(len(d.routes), l.start+max(1, l.table-3)); i++ {
		r := d.routes[i]
		t := r.tunnel
		state := tunnelStatus(d.runtimes[r.key])
		line := row(theme.Label(r.gateway.name), theme.Label(t.Name), state, string(t.Type),
			theme.Label(address(t.BindHost, t.BindPort)))
		if i == d.index {
			line = theme.Selection("› "+ansi.Strip(line), w-2)
		} else {
			line = "  " + line
		}
		rows = append(rows, line)
	}
	if len(d.routes) == 0 {
		rows = append(rows, theme.Muted("  No saved routes in this source."))
	}
	pos := fmt.Sprintf("%d / %d", min(len(d.routes), d.index+1), len(d.routes))
	title := "Saved tunnels"
	if len(d.routes) > 0 && d.routes[d.index].shared != "" {
		title = "! " + d.routes[d.index].shared
	}
	return theme.Panel(w, l.table, title, pos, strings.Join(rows, "\n"), true)
}

// bars draws a bounded, independently scaled four-row history in bytes/sec.
func (s trafficSeries) bars(w int, label string, index int) string {
	samples := s.history[index]
	width := max(1, (w-4)/2)
	samples = samples[max(0, len(samples)-width):]
	peak := int64(1)
	for _, n := range samples {
		peak = max(peak, n)
	}
	value := "Sampling…"
	if len(samples) > 0 {
		value = formatBytes(samples[len(samples)-1]) + "/s"
	}
	color := theme.P.Accent
	if index == 1 {
		color = theme.P.Link
	}
	var rows []string
	for y := 3; y >= 0; y-- {
		var line strings.Builder
		for i := 0; i < width; i++ {
			amount := int64(0)
			if offset := i + len(samples) - width; offset >= 0 {
				amount = samples[offset]
			}
			level := int(float64(amount)*8/float64(peak)) - 2*y
			symbol := "  "
			switch {
			case level > 1:
				symbol = "██"
			case level == 1:
				symbol = "▄▄"
			case y == 0:
				symbol = "··"
			case i%5 == 0:
				symbol = "· "
			}
			if theme.Plain() {
				symbol = asciiBars.Replace(symbol)
			}
			line.WriteString(symbol)
		}
		rows = append(rows, " "+theme.Ink(color).Render(line.String()))
	}
	return theme.Panel(w, 6, label+" · B/s", value, strings.Join(rows, "\n"), false)
}

var asciiBars = strings.NewReplacer("█", "#", "▄", "=", "·", ".")

// SelectedProxy returns the selected dynamic route's scoped key and display name.
func (d *TunnelOverview) SelectedProxy() (key, name string) {
	if len(d.routes) > 0 {
		r := d.routes[d.index]
		if r.tunnel.Type == config.TunnelTypeDynamic {
			return r.key, r.tunnel.Name
		}
	}
	return "", ""
}

// SelectedKey returns the highlighted route's scoped runtime identifier.
func (d *TunnelOverview) SelectedKey() string {
	if len(d.routes) == 0 {
		return ""
	}
	return d.routes[d.index].key
}
