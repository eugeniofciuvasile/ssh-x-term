package components

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// routeHost deliberately excludes credentials. A target contributes only
// its resolved address. The SSH profile owns the tunnel and its credentials.
type routeHost struct {
	id, name, host, search string
	port                   int
	blocked                bool
}

type routeStep int

const (
	fromStep routeStep = iota
	viaStep
	toStep
)

type routeChoice struct {
	name, detail string
	host         *routeHost
	custom       bool
	dynamic      bool
}

// routePicker holds a draft until the destination is accepted. A local
// listener uses the gateway's network. A remote listener uses our network.
type routePicker struct {
	frame     int
	step      routeStep
	kind      config.TunnelType
	gateway   routeHost
	target    string
	query     string
	searching bool
	items     []routeChoice
	index     int
}

func routeProfile(c config.SSHConnection, tags *config.HostTags) routeHost {
	keys := []string{c.Name, c.Host, c.HostPattern, c.Username}
	keys = append(keys, tags.For(c)...)
	return routeHost{
		id: c.ID, name: c.Name, host: c.Host, port: c.Port,
		search:  strings.ToLower(strings.Join(keys, " ")),
		blocked: c.Options != nil && len(c.Options.Blocked) > 0,
	}
}

// SetRouteHosts snapshots display fields from the active provider only.
func (f *TunnelForm) SetRouteHosts(hosts []config.SSHConnection, tags *config.HostTags) {
	f.hosts = make([]routeHost, 0, len(hosts))
	f.savedPorts = make(map[int][]tunnel.Binding)
	for _, c := range hosts {
		for _, rule := range c.Tunnels {
			if rule.Type == config.TunnelTypeRemote ||
				(f.editing && c.ID == f.Connection.ID && rule.ID == f.tunnel.ID) {
				continue
			}
			bind := tunnel.ListenerFor(c.Host, rule)
			f.savedPorts[rule.BindPort] = append(f.savedPorts[rule.BindPort], bind)
		}
		if c.ID != "" && c.Host != "" {
			f.hosts = append(f.hosts, routeProfile(c, tags))
		}
	}
	if f.editing && f.tunnelType == config.TunnelTypeDynamic {
		f.updatePortStatus()
	}
}

// OpenRoutePicker lets the operator plan a forward without starting a tunnel.
func (f *TunnelForm) OpenRoutePicker() {
	f.picker = &routePicker{
		gateway: f.gateway, kind: f.tunnelType,
		target: f.inputs[3].Value(),
	}
	if f.tunnelType == config.TunnelTypeDynamic {
		f.picker.target = ""
	}
	f.pickStep(fromStep)
}

// PickingRoute reports whether the routing dialog owns keyboard input.
func (f *TunnelForm) PickingRoute() bool { return f.picker != nil }

// GatewayID identifies the profile to which this draft will be saved.
func (f *TunnelForm) GatewayID() string { return f.gateway.id }

func (f *TunnelForm) pickStep(step routeStep) {
	p := f.picker
	p.step, p.query, p.searching = step, "", false
	f.filterRoutes()
}

func (f *TunnelForm) filterRoutes() {
	p := f.picker
	p.items, p.index = nil, 0
	query := strings.ToLower(p.query)
	add := func(option routeChoice, selected bool) {
		text := strings.ToLower(option.name + " " + option.detail)
		if option.host != nil {
			text += " " + option.host.search
		}
		if !strings.Contains(text, query) {
			return
		}
		if selected && query == "" {
			p.index = len(p.items)
		}
		p.items = append(p.items, option)
	}
	switch p.step {
	case fromStep:
		local := routeChoice{name: "This computer", detail: "Local listener"}
		add(local, p.kind != config.TunnelTypeRemote)
	case viaStep:
		if p.kind == config.TunnelTypeRemote {
			add(routeChoice{name: "This computer", detail: "Local SSH client"}, true)
			return
		}
	case toStep:
		label := "Gateway itself"
		if p.kind == config.TunnelTypeRemote {
			label = "This computer"
		}
		if p.kind != config.TunnelTypeRemote {
			add(routeChoice{
				name: "SOCKS5 proxy", detail: "Client chooses destination", dynamic: true,
			}, p.kind == config.TunnelTypeDynamic)
		}
		fixed := p.kind != config.TunnelTypeDynamic
		local := p.target == "" || p.target == "127.0.0.1"
		add(routeChoice{name: label, detail: "127.0.0.1"}, fixed && local)
		custom := routeChoice{name: "Custom address", detail: "Edit in form", custom: true}
		add(custom, fixed && !local)
	}
	for i := range f.hosts {
		host := &f.hosts[i]
		detail := host.host
		selected := p.kind != config.TunnelTypeDynamic && p.target == host.host &&
			p.target != "127.0.0.1"
		if p.step != toStep {
			if host.blocked || f.editing && host.id != f.Connection.ID {
				continue
			}
			detail = address(host.host, host.port)
			selected = host.id == p.gateway.id &&
				(p.step == viaStep || p.kind == config.TunnelTypeRemote)
		}
		add(routeChoice{name: host.name, detail: detail, host: host}, selected)
	}
}

func (p routePicker) preview() routePicker {
	if len(p.items) == 0 {
		return p
	}
	item := p.items[p.index]
	switch p.step {
	case fromStep:
		if item.host != nil {
			p.kind = config.TunnelTypeRemote
			p.gateway = *item.host
		} else if p.kind == config.TunnelTypeRemote {
			p.kind = config.TunnelTypeLocal
		}
	case viaStep:
		if item.host != nil {
			p.gateway = *item.host
		}
	case toStep:
		if item.dynamic {
			p.kind, p.target = config.TunnelTypeDynamic, ""
			return p
		}
		if p.kind == config.TunnelTypeDynamic {
			p.kind = config.TunnelTypeLocal
		}
		switch {
		case item.host != nil:
			p.target = item.host.host
		case !item.custom:
			p.target = "127.0.0.1"
		case p.target == "127.0.0.1":
			p.target = ""
		}
	}
	return p
}

func (f *TunnelForm) acceptRouteStep() {
	if len(f.picker.items) == 0 {
		return
	}
	p := f.picker.preview()
	*f.picker = p
	if p.step == fromStep {
		f.pickStep(viaStep)
		return
	}
	if p.step == viaStep {
		f.pickStep(toStep)
		return
	}
	kind := p.kind
	if kind != f.tunnelType || p.gateway.id != f.gateway.id {
		// Never carry an exposed listener or auto-start to a different host.
		f.inputs[1].SetValue("127.0.0.1")
		f.autoStart, f.reconnect = false, false
	}
	f.gateway, f.tunnelType = p.gateway, kind
	f.inputs[3].SetValue(p.target)
	f.inputs[3].CursorEnd()
	f.customTarget = p.items[p.index].custom
	f.focusIndex = 4
	switch {
	case kind == config.TunnelTypeDynamic:
		f.focusIndex = 2
		if f.inputs[0].Value() == "" {
			f.inputs[0].SetValue("SOCKS5")
		}
	case f.customTarget:
		f.focusIndex = 3
	case f.inputs[0].Value() == "":
		f.focusIndex = 0
	}
	f.picker = nil
	f.errorMessage = ""
	f.updateFocus()
	f.updatePortStatus()
}

func (f *TunnelForm) routeKey(key tea.KeyMsg) {
	p := f.picker
	if p.searching {
		switch key.Type {
		case tea.KeyEsc:
			p.query, p.searching = "", false
		case tea.KeyBackspace:
			_, n := utf8.DecodeLastRuneInString(p.query)
			p.query = p.query[:len(p.query)-n]
		case tea.KeySpace, tea.KeyRunes:
			text := theme.Clean(string(key.Runes))
			if key.Type == tea.KeySpace {
				text = " "
			}
			if len(p.query)+len(text) <= 96 {
				p.query += text
			}
		case tea.KeyEnter, tea.KeyUp, tea.KeyDown:
			p.searching = false
			f.routeKey(key)
			return
		default:
			return
		}
		f.filterRoutes()
		return
	}
	switch key.String() {
	case "esc", "ctrl+c", "ctrl+r":
		f.picker = nil
	case "/":
		p.searching = true
	case "up", "k":
		p.index = max(0, p.index-1)
	case "down", "j":
		p.index = min(max(0, len(p.items)-1), p.index+1)
	case "home":
		p.index = 0
	case "end":
		p.index = max(0, len(p.items)-1)
	case "shift+tab", "left", "backspace":
		if p.step > fromStep {
			f.pickStep(p.step - 1)
		}
	case "enter", "tab", "right":
		f.acceptRouteStep()
	}
}

func (p *routePicker) listBounds(w, h int) (top, start, count int) {
	top = 5
	if w >= 84 && h >= 22 {
		top = min(16, h-10)
		if !modelView() {
			top = min(iconSceneHeight+2, top)
		}
	}
	if h < 13 {
		top = 2
	}
	count = max(1, h-top-3)
	start = min(max(0, p.index-count/2), max(0, len(p.items)-count))
	return
}

// PointRoute selects a row or changes the highlighted option with the wheel.
func (f *TunnelForm) PointRoute(y, delta int) {
	p := f.picker
	if delta != 0 {
		p.index = max(0, min(p.index+delta, len(p.items)-1))
		return
	}
	top, start, count := p.listBounds(f.width, f.height)
	i := start + y - top
	if y >= top && y < top+count && i < len(p.items) {
		p.index = i
		f.acceptRouteStep()
	}
}

func (f *TunnelForm) routeView() string {
	p, w, h := f.picker, f.width, f.height
	view := p.preview()
	kind := view.kind
	nodes, links := routeNodes(kind, view.gateway, f.bindAddress(), f.targetAddress(view.target))
	if p.step == toStep && len(p.items) > 0 && p.items[p.index].host != nil {
		nodes[serviceSlot(kind)].name = p.items[p.index].host.name
	}
	selected := int(p.step)
	if view.kind == config.TunnelTypeRemote {
		selected = 2 - selected
	}
	top, start, count := p.listBounds(w, h)
	var lines []string
	if top > 2 {
		lines = append(
			lines,
			strings.Split(renderRoute(nodes, links, w-2, top-2, p.frame, selected), "\n")...)
	}
	headings := []string{
		"1  LISTENER · Listen on",
		"2  VIA · Forward through",
		"3  SERVICE · Reach service on",
	}
	heading := headings[p.step]
	if p.query != "" || p.searching {
		heading += "   / " + p.query
	}
	if p.searching {
		heading += "▏"
	}
	lines = append(lines, theme.Bar(" "+heading, w-2))
	for i := start; i < min(start+count, len(p.items)); i++ {
		item := p.items[i]
		detail := theme.Clip(theme.Label(item.detail), max(1, (w-5)/2))
		line := theme.Between(theme.Label(item.name), detail+" ", w-4)
		if i == p.index {
			line = theme.Selection("› "+line, w-2)
		} else {
			line = theme.Text("  " + line)
		}
		lines = append(lines, line)
	}
	if len(p.items) == 0 {
		lines = append(lines, theme.Muted("  No matching hosts. Press / to search."))
	}
	note := "Local listener · The SSH gateway connects to the service."
	if view.kind == config.TunnelTypeRemote {
		note = "Remote listener · This computer connects to the service."
	}
	if p.step == toStep {
		note = "Only the target address is copied. Set the service port in the form."
	}
	if kind == config.TunnelTypeDynamic {
		note = "SOCKS5 · Each client chooses its TCP destination."
	}
	lines = append(lines, theme.Muted("  "+note))
	title := fmt.Sprintf("Plan route · %s", strings.ToUpper(string(kind)))
	if w >= 72 {
		title += " · " + routeLegend(kind)
	}
	return theme.Panel(w, h, title, "Preview only", strings.Join(lines, "\n"), true)
}

type routePulse struct{ owner *routePicker }

func (p *routePicker) tick() tea.Cmd {
	if !theme.Motion {
		return nil
	}
	return tea.Tick(120*time.Millisecond, func(time.Time) tea.Msg { return routePulse{p} })
}
