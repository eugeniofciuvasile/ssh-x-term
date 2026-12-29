package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

func (d *TunnelOverview) panels(w int, l overviewLayout) string {
	h := l.art + 2
	if len(d.routes) == 0 {
		title, action := "Plan a route", "Press r to start with a saved SSH connection."
		if d.page == ProxiesPage {
			title, action = "SOCKS5 listeners", "Press a to create a loopback proxy."
		}
		if d.suggested.id == "" {
			action = "Add a host before planning a route."
		}
		return theme.Panel(w, h, title, "", theme.Muted("  "+action), false)
	}
	r := d.routes[d.index]
	rt := d.runtimes[r.key]
	left := w - l.side
	var main, side string
	switch d.page {
	case ProxiesPage:
		main = d.proxyPanel(left, h, r, rt, l.side == 0)
		if l.side > 0 {
			side = d.clientsPanel(l.side, h, rt)
		}
	case GatewaysPage:
		main = d.gatewayPanel(left, h, r, rt)
		if l.side > 0 {
			side = d.routeMap(l.side, h)
		}
	case ActivityPage:
		main = d.timeline(left, h)
		if l.side > 0 {
			side = d.routeMap(l.side, h)
		}
	default:
		main = d.scene(left, h, r, rt)
		if l.side > 0 {
			side = d.routeMap(l.side, h)
		}
	}
	if side == "" {
		return main
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, main, side)
}

func (d *TunnelOverview) scene(w, h int, r overviewRoute, rt tunnel.RuntimeInfo) string {
	nodes, links := d.services.monitorScene(r.gateway, r.tunnel, d.reveal)
	state := "Preview"
	scope := ""
	switch {
	case rt.Recovering():
		state = recoveryDetail(rt)
	case rt.Status == tunnel.StatusActive:
		state = "Live"
		if rt.Paused {
			state = "Paused"
		}
		scope = gatewayLabel(rt)
		if w >= 94 {
			scope = theme.CountLabel(int(rt.ActiveConns), "client", "clients") + " · " + scope
		}
	case rt.Status == tunnel.StatusError:
		state = "Failed"
	case rt.Status == tunnel.StatusStarting:
		state = "Starting"
	}
	title := state + " · " + strings.ToUpper(string(r.tunnel.Type)) + " · " +
		theme.Label(r.tunnel.Name)
	if w >= 110 {
		title += " · " + routeLegend(r.tunnel.Type)
	}
	if scope != "" && w >= 44 {
		title = theme.Clip(title, w-lipgloss.Width(scope)-10)
	}
	art := renderScene(nodes, links, w-2, h-2, d.frame, -1, rt.Rate)
	return theme.Panel(w, h, title, scope, art, false)
}

func routeKind(t config.TunnelConfig) string {
	switch t.Type {
	case config.TunnelTypeDynamic:
		return "SOCKS5"
	case config.TunnelTypeRemote:
		return "Reverse"
	default:
		return "Local"
	}
}

// A branch denotes profile ownership, independently of forwarding direction.
type branchRow struct {
	index   int
	gateway bool
}

// Both rendering and hit testing use the same window around the selection.
func (d *TunnelOverview) branches(h int) []branchRow {
	count := max(1, (h-3)/2)
	start := min(max(0, d.index-count/2), max(0, len(d.routes)-count))
	var rows []branchRow
	for i := start; i < len(d.routes) && len(rows) < h-3; i++ {
		if i == start || d.routes[i].gateway.id != d.routes[i-1].gateway.id {
			if len(rows)+2 > h-3 {
				break
			}
			rows = append(rows, branchRow{index: i, gateway: true})
		}
		rows = append(rows, branchRow{index: i})
	}
	return rows
}

// PointMap selects a branch or its first visible child. Clicks in the
// client panel never change a route or disconnect a proxy client.
func (d *TunnelOverview) PointMap(w, h, x, y int) bool {
	l := d.layout(w, h)
	if d.page == ProxiesPage || l.side == 0 || x <= w-l.side || x >= w-1 {
		return false
	}
	row := y - l.stats - 2
	if row < 0 || row >= l.art-1 {
		return false
	}
	branches := d.branches(l.art + 2)
	if row >= len(branches) {
		return false
	}
	d.selectRoute(branches[row].index)
	return true
}

func (d *TunnelOverview) routeMap(w, h int) string {
	root := theme.CountLabel(d.hostCount, "host", "hosts")
	lines := []string{theme.Accent("  SXT") + " " + theme.Muted("· "+root)}
	for _, entry := range d.branches(h) {
		i := entry.index
		r := d.routes[i]
		if entry.gateway {
			prefix := "  ├─ "
			if theme.Plain() {
				prefix = "  +- "
			}
			name := prefix + theme.Label(r.gateway.name)
			lines = append(lines, theme.Ink(theme.P.Link).Render(name))
			continue
		}
		rt := d.runtimes[r.key]
		mark := "○"
		switch {
		case rt.Recovering():
			mark = "↻"
		case rt.Status == tunnel.StatusActive:
			mark = "●"
			if rt.Paused {
				mark = "Ⅱ"
			}
		case rt.Status == tunnel.StatusError:
			mark = "!"
		}
		branch := "├"
		if i+1 == len(d.routes) || d.routes[i+1].gateway.id != r.gateway.id {
			branch = "╰"
		}
		if theme.Plain() {
			branch = "+"
			mark = strings.NewReplacer("Ⅱ", "P", "↻", "~").Replace(theme.Chrome(mark))
		}
		prefix := "  │  " + branch + "─" + mark + " "
		if theme.Plain() {
			prefix = "  |  +-" + mark + " "
		}
		label := theme.Between(prefix+theme.Label(r.tunnel.Name), routeKind(r.tunnel)+" ", w-2)
		if d.index == i {
			label = theme.Selection(label, w-2)
		} else if rt.Status.Busy() {
			label = theme.Text(label)
		} else {
			label = theme.Muted(label)
		}
		lines = append(lines, label)
	}
	pos := fmt.Sprintf("%d / %d", d.index+1, len(d.routes))
	return theme.Panel(w, h, "Route map", pos, strings.Join(lines, "\n"), false)
}

func (d *TunnelOverview) table(w int, l overviewLayout) string {
	cols := max(1, w-4)
	// Reserve the right edge for fixed-width numbers before splitting names.
	extra := 0
	if w >= 66 {
		extra += 9
	}
	if w >= 90 {
		extra += 23
	}
	if w >= 108 {
		extra += 9
	}
	if w >= 128 {
		extra += 24
	}
	name := max(1, (cols-14-extra)/2)
	row := func(host, route, state, kind, bind, clients, sent, received string) string {
		line := theme.Fit(host, name) + " " + theme.Fit(route, name) + " " + theme.Fit(state, 12)
		if w >= 66 {
			line += " " + theme.Fit(kind, 8)
		}
		if w >= 90 {
			line += " " + theme.Fit(bind, 22)
		}
		if w >= 108 {
			line += theme.Right(clients, 9)
		}
		if w >= 128 {
			line += theme.Right(sent, 12) + theme.Right(received, 12)
		}
		return theme.Fit(line, cols)
	}
	header := row("GATEWAY", "ROUTE", "STATUS", "TYPE", "LISTENER", "CLIENTS", "FORWARD", "REPLY")
	rows := []string{theme.Muted("  " + header)}
	end := min(len(d.routes), l.start+max(1, l.table-3))
	for i := l.start; i < end; i++ {
		r := d.routes[i]
		rt := d.runtimes[r.key]
		clients, sent, received := "—", "—", "—"
		if rt.Status == tunnel.StatusActive {
			clients = fmt.Sprint(rt.ActiveConns)
			if !rt.Rate.At.IsZero() {
				sent = formatBytes(rt.Rate.Forward) + "/s"
				received = formatBytes(rt.Rate.Reply) + "/s"
			}
		}
		line := row(theme.Label(r.gateway.name), theme.Label(r.tunnel.Name), tunnelStatus(rt),
			routeKind(r.tunnel), theme.Label(address(r.tunnel.BindHost, r.tunnel.BindPort)),
			clients, sent, received)
		if i == d.index {
			line = theme.Selection("› "+ansi.Strip(line), w-2)
		} else {
			line = "  " + line
		}
		rows = append(rows, line)
	}
	title := "Saved tunnels"
	if d.page == ProxiesPage {
		title = "SOCKS5 listeners"
	}
	if len(d.routes) > 0 && d.routes[d.index].shared != "" {
		title = "! " + d.routes[d.index].shared
	}
	pos := fmt.Sprintf("%d / %d", min(len(d.routes), d.index+1), len(d.routes))
	if l.table < 4 && len(rows) > 1 {
		return theme.Frame(rows[1], w, l.table)
	}
	return theme.Panel(w, l.table, title, pos, strings.Join(rows, "\n"), true)
}
