package components

import (
	"time"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

type overviewRoute struct {
	password bool
	key      string
	shared   string
	gateway  routeHost
	tunnel   config.TunnelConfig
	index    int
}

// TunnelOverview displays the loaded provider's routes and aggregate counters
// for this SXT process. No secrets or packet samples enter the dashboard.
type TunnelOverview struct {
	services                serviceNames
	suggested               routeHost
	catalog                 []overviewRoute
	lookup                  map[string]int
	page                    NetworkPage
	preferred               string
	proxyTable              ProxyTable
	proxyStart              time.Time
	routes                  []overviewRoute
	hostCount, index, frame int
	runtimes                map[string]tunnel.RuntimeInfo
	live, starting, failed  int
	clients, forward, reply int64
	series, routeSeries     trafficSeries
	perRoute, reveal        bool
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
				password: t.ProxyRef != "",
			}
			r.tunnel.ProxyRef, r.tunnel.ProxyUser = "", ""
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
	d.catalog = d.routes
	d.lookup = make(map[string]int, len(d.catalog))
	for i, r := range d.catalog {
		d.lookup[r.key] = i
	}
	d.preferred = d.SelectedKey()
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
	d.sampleClients(now)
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
	d.selectRoute(max(0, min(d.index+delta, len(d.routes)-1)))
}

// Jump selects the first or last item without changing the saved order.
func (d *TunnelOverview) Jump(last bool) {
	if last {
		d.selectRoute(max(0, len(d.routes)-1))
	} else {
		d.selectRoute(0)
	}
}

func (d *TunnelOverview) selectRoute(index int) {
	if d.index != index {
		d.index = index
		d.resetDetails()
		d.preferred = d.SelectedKey()
	}
}

// ToggleCharts switches only the rate charts. Summary counters stay global.
func (d *TunnelOverview) ToggleCharts() {
	if len(d.routes) > 0 {
		d.perRoute = !d.perRoute
		d.routeSeries = trafficSeries{}
	}
}

// ChartScope labels the current chart source in the application header.
func (d *TunnelOverview) ChartScope() string {
	if d.perRoute {
		return "Selected route"
	}
	return "All SXT traffic"
}

// ToggleService changes the visibility of the selected fixed destination.
func (d *TunnelOverview) ToggleService() {
	if len(d.routes) > 0 && d.routes[d.index].tunnel.Type != config.TunnelTypeDynamic {
		d.reveal = !d.reveal
	}
}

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
