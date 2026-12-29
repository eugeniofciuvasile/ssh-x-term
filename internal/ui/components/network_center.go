package components

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// NetworkPage selects one lens on the same saved listener inventory.
type NetworkPage int

// Network Center pages follow the displayed number shortcuts.
const (
	OverviewPage NetworkPage = iota
	TunnelsPage
	ProxiesPage
	GatewaysPage
	ActivityPage
)

var pageNames = [...]string{"Overview", "Tunnels", "Proxies", "Gateways", "Activity"}

// Page identifies the current network view.
func (d *TunnelOverview) Page() NetworkPage { return d.page }

// ShowPage filters a copy of the inventory. Every row still holds the
// original profile and tunnel index, even with repeated IDs across hosts.
func (d *TunnelOverview) ShowPage(page NetworkPage) {
	if page < 0 || int(page) >= len(pageNames) || page == d.page {
		return
	}
	d.page, d.index = page, 0
	d.routes = d.catalog
	if page == ProxiesPage || page == TunnelsPage {
		d.routes = nil
		for _, r := range d.catalog {
			if (r.tunnel.Type == config.TunnelTypeDynamic) == (page == ProxiesPage) {
				d.routes = append(d.routes, r)
			}
		}
	}
	for i, r := range d.routes {
		if r.key == d.preferred {
			d.index = i
			break
		}
	}
	if key := d.SelectedKey(); key != "" {
		d.preferred = key
	}
	d.resetDetails()
	d.sampleClients(time.Now())
}

// CyclePage wraps between the first and last network views.
func (d *TunnelOverview) CyclePage(step int) {
	n := len(pageNames)
	d.ShowPage(NetworkPage(((int(d.page)+step)%n + n) % n))
}

func (d *TunnelOverview) resetDetails() {
	d.reveal = false
	d.routeSeries = trafficSeries{}
	d.proxyTable = ProxyTable{}
	d.proxyStart = time.Time{}
}

func (d *TunnelOverview) sampleClients(now time.Time) {
	if d.page != ProxiesPage {
		return
	}
	key := d.SelectedKey()
	rt := d.runtimes[key]
	if rt.StartedAt != d.proxyStart || rt.Status != tunnel.StatusActive {
		d.proxyTable = ProxyTable{}
		d.proxyStart = rt.StartedAt
	}
	if rt.Status != tunnel.StatusActive || now.Sub(d.proxyTable.at) < time.Second {
		return
	}
	if proxy := tunnel.GetEngine().Proxy(key); proxy != nil {
		if s, ok := proxy.Snapshot(false); ok {
			d.proxyTable.Sample(now, s.Clients)
		}
	}
}

func tabWidth(w int) int { return min(13, max(1, w/len(pageNames))) }

// PointPage resolves a navigation click using the same widths as the tab bar.
func (d *TunnelOverview) PointPage(w, x int) {
	if x >= 0 {
		d.ShowPage(NetworkPage(x / tabWidth(w)))
	}
}

func (d *TunnelOverview) navigation(w int) string {
	width := tabWidth(w)
	var b strings.Builder
	for i, label := range pageNames {
		if width < 11 {
			label = []string{"Map", "SSH", "SOCKS", "Hosts", "Log"}[i]
		}
		text := fmt.Sprintf("%d %s", i+1, label)
		if width <= 4 {
			text = fmt.Sprint(i + 1)
		}
		cell := centerCell(text, width)
		if NetworkPage(i) == d.page {
			if !colorModels() {
				cell = theme.Fit(">"+text, width)
			}
			active := theme.Ink(theme.P.OnAccent).Background(theme.P.Accent).Bold(true)
			b.WriteString(active.Render(cell))
		} else {
			b.WriteString(theme.Bar(cell, width))
		}
	}
	if w >= 91 {
		summary := theme.CountLabel(d.hostCount, "host", "hosts") + " · " +
			theme.CountLabel(len(d.catalog), "route", "routes") + "  "
		return theme.Between(b.String(), theme.Muted(summary), w)
	}
	return theme.Fit(b.String(), w)
}

type overviewLayout struct{ stats, art, graphs, table, start, side int }

func (d *TunnelOverview) layout(w, h int) overviewLayout {
	l := overviewLayout{stats: 2, art: 3}
	if h < 13 {
		l.stats = 1
	}
	if h < 10 {
		l.art = -2
	}
	if w >= 44 && h >= 16 {
		l.graphs = 2
	}
	if w >= 94 && h >= 28 {
		l.graphs = 6
	}
	if w >= 74 && h >= 21 {
		l.art = min(21, max(9, h-l.graphs-10))
		if !modelView() {
			l.art = min(iconSceneHeight, l.art)
		}
	}
	if d.page == ProxiesPage || d.page == ActivityPage || d.page == GatewaysPage {
		if h >= 16 {
			l.art = min(19, max(6, h-l.graphs-10))
		}
		if w >= 82 {
			l.side = min(58, w*45/100)
		}
	} else if w >= 108 && l.art >= 9 && d.page == OverviewPage {
		l.side = min(46, min(w-74, w*30/100))
	}
	l.table = max(1, h-l.stats-l.art-l.graphs-2)
	count := max(1, l.table-3)
	l.start = min(max(0, d.index-count/2), max(0, len(d.routes)-count))
	return l
}

// Point selects the displayed route under a table row.
func (d *TunnelOverview) Point(w, h, y int) bool {
	l := d.layout(w, h)
	row := y - (h - l.table) - 2
	if row < 0 || row >= l.table-3 || row+l.start >= len(d.routes) {
		return false
	}
	d.selectRoute(l.start + row)
	return true
}

// View uses a single cell budget for the tab bar, map, charts and route list.
func (d *TunnelOverview) View(w, h, shells, jobs int) string {
	l := d.layout(w, h)
	sections := []string{d.navigation(w)}
	if l.stats == 2 {
		summary := []string{
			theme.Ink(theme.P.Good).Render(fmt.Sprintf("%d live", d.live)),
			fmt.Sprintf("%d pending", d.starting),
			theme.CountLabel(int(d.clients), "client", "clients"),
			theme.CountLabel(d.failed, "error", "errors"),
			theme.CountLabel(shells, "shell", "shells"),
			theme.CountLabel(jobs, "transfer", "transfers"),
		}
		if d.failed > 0 {
			summary[3] = theme.Ink(theme.P.Error).Render(summary[3])
		}
		line := strings.Join(summary, theme.Muted("   ·   "))
		sections = append(sections, theme.Fit("  "+line, w))
	}
	if l.art > 0 {
		sections = append(sections, d.panels(w, l))
	}
	if l.graphs > 0 {
		sections = append(sections, d.charts(w, l))
	}
	sections = append(sections, d.table(w, l))
	return theme.Frame(strings.Join(sections, "\n"), w, h)
}

func (d *TunnelOverview) charts(w int, l overviewLayout) string {
	series := &d.series
	if d.perRoute {
		series = &d.routeSeries
		columns := chartWidth(w)
		if l.graphs == 6 {
			columns = (w/2 - 4) / 2
		}
		key := d.SelectedKey()
		series.refresh(tunnel.GetEngine(), key, d.runtimes[key], columns)
	}
	if l.graphs == 6 {
		left := w / 2
		return lipgloss.JoinHorizontal(lipgloss.Top,
			series.bars(left, "Forward", 0), series.bars(w-left, "Reply", 1))
	}
	return series.chart(w, "Forward", 0) + "\n" + series.chart(w, "Reply  ", 1)
}
