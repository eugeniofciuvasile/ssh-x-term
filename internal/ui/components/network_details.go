package components

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

func detail(label, value string) string {
	return theme.Muted("  "+theme.Fit(label, 13)) + theme.Text(theme.Label(value))
}

func (d *TunnelOverview) proxyPanel(
	w, h int, r overviewRoute, rt tunnel.RuntimeInfo, inline bool,
) string {
	policy := "No login"
	if r.password {
		policy = "Password required"
	}
	admit := "Stopped"
	if rt.Status == tunnel.StatusActive {
		admit = "Accepting"
		if rt.Paused {
			admit = "Paused"
		} else if r.tunnel.MaxClients > 0 &&
			rt.ActiveConns >= int64(r.tunnel.MaxClients) {
			admit = "At capacity"
		}
	} else if rt.Recovering() {
		admit = recoveryDetail(rt)
	} else if rt.Status != "" {
		admit = string(rt.Status)
	}
	lines := []string{
		"  " + theme.Accent(theme.Label(r.tunnel.Name)) + "   " + tunnelStatus(rt),
		detail("Listener", address(r.tunnel.BindHost, r.tunnel.BindPort)),
		detail("Gateway", r.gateway.name),
		detail("Login", policy),
		detail("Admission", admit),
		detail("Clients", fmt.Sprintf("%d   ·   %s", rt.ActiveConns, r.tunnel.ClientLimitLabel())),
		detail("Traffic", formatBytes(rt.BytesIn)+" out · "+formatBytes(rt.BytesOut)+" back"),
	}
	if inline && h > 11 && len(d.proxyTable.rows) > 0 {
		lines = append(lines, "", theme.Muted(clientSummary("CLIENT", "STATE", "SENT", "REPLY")))
		lines = append(lines, d.clientLines(w-2, h-2-len(lines))...)
	}
	if rt.Status == tunnel.StatusActive && h >= 11 {
		actions := theme.Accent("  p") + " Pause / resume   " + theme.Accent("Ctrl+L") + " Clients"
		lines = append(lines, "", actions)
	}
	body := deviceDetails(w-2, h-2, proxyHub, theme.P.Accent, lines, d.frame)
	return theme.Panel(w, h, "SOCKS5 proxy", gatewayLabel(rt), body, false)
}

func deviceDetails(w, h int, kind machine, color lipgloss.Color, lines []string, frame int) string {
	if !theme.Motion {
		frame = -1
	}
	body := strings.Repeat("\n", max(0, (h-len(lines))/2)) + strings.Join(lines, "\n")
	if w < 62 || h < 7 {
		return body
	}
	width := min(32, w-44, h*2)
	if !modelView() {
		width = iconWidth + 2
	}
	model := device(routeNode{icon: kind, color: color}, width, h, 32, frame)
	return lipgloss.JoinHorizontal(lipgloss.Top,
		strings.Join(model, "\n"), theme.Frame(body, w-width, h))
}

func clientSummary(id, state, sent, reply string) string {
	return "  " + theme.Fit(id, 8) + theme.Fit(state, 11) +
		theme.Right(sent, 10) + theme.Right(reply, 12)
}

func (d *TunnelOverview) clientLines(w, n int) []string {
	var lines []string
	for i, c := range d.proxyTable.rows {
		if i >= n {
			break
		}
		v := d.proxyTable.values(c, false)
		text := clientSummary(v[0], v[1], v[3], v[4])
		lines = append(lines, theme.Fit(text, w))
	}
	return lines
}

func (d *TunnelOverview) clientsPanel(w, h int, rt tunnel.RuntimeInfo) string {
	lines := []string{theme.Muted(clientSummary("CLIENT", "STATE", "SENT", "REPLY"))}
	if rt.Status != tunnel.StatusActive || len(d.proxyTable.rows) == 0 {
		lines = append(lines, "", theme.Muted("  No connected clients"))
	} else {
		lines = append(lines, d.clientLines(w-2, h-5)...)
	}
	lines = append(lines, "", theme.Muted("  Destinations hidden  ·  Ctrl+L to manage"))
	return theme.Panel(w, h, "Live clients", fmt.Sprint(rt.ActiveConns),
		strings.Join(lines, "\n"), false)
}

func (d *TunnelOverview) gatewayPanel(w, h int, r overviewRoute, rt tunnel.RuntimeInfo) string {
	var live, total, failed int
	var clients int64
	for _, candidate := range d.catalog {
		if candidate.gateway.id != r.gateway.id {
			continue
		}
		total++
		info := d.runtimes[candidate.key]
		if info.Status == tunnel.StatusActive {
			live++
			clients += info.ActiveConns
		}
		if info.Status == tunnel.StatusError {
			failed++
		}
	}
	lines := []string{
		"  " + theme.Accent(theme.Label(r.gateway.name)),
		detail("SSH endpoint", address(r.gateway.host, r.gateway.port)),
		detail("Routes", fmt.Sprintf("%d / %d live  ·  %d failed", live, total, failed)),
		detail("Clients", fmt.Sprint(clients)),
		detail("Selected", r.tunnel.Name),
	}
	if h >= 10 {
		history := tunnel.GetEngine().GatewayHistory(r.key, rt.StartedAt)
		chart := latencyChart(history, min(34, w-6))
		lines = append(lines, "", theme.Accent("  "+gatewayLabel(rt)), chart)
	}
	if h >= 13 {
		lines = append(lines, "", theme.Muted("  Ctrl+G  Test SSH     Ctrl+P  Upstream"))
	}
	body := deviceDetails(w-2, h-2, serverRack, theme.P.Link, lines, d.frame)
	return theme.Panel(w, h, "SSH gateway", "Selected profile", body, false)
}

func latencyChart(samples []time.Duration, width int) string {
	if len(samples) == 0 {
		return theme.Muted("  No recent measurements")
	}
	samples = samples[max(0, len(samples)-max(1, width)):]
	blocks := []rune("▁▂▃▄▅▆▇█")
	if theme.Plain() {
		blocks = []rune(".:-=+*#@")
	}
	peak := time.Nanosecond
	for _, sample := range samples {
		peak = max(peak, sample)
	}
	var b strings.Builder
	for _, sample := range samples {
		b.WriteRune(blocks[sample*7/peak])
	}
	return "  " + theme.Ink(theme.P.Link).Render(b.String())
}

// Resolve events only through the current provider's scoped route keys.
func (d *TunnelOverview) timeline(w, h int) string {
	events := tunnel.GetEngine().Activity()
	lines := []string{theme.Muted("  TIME       EVENT         ROUTE")}
	for i := len(events) - 1; i >= 0 && len(lines) < h-2; i-- {
		ev := events[i]
		idx, ok := d.lookup[ev.Key]
		if !ok {
			continue
		}
		r := d.catalog[idx]
		label := string(ev.Status)
		if ev.Attempt > 0 {
			label += fmt.Sprintf(" %d/%d", ev.Attempt, tunnel.RetryLimit)
		}
		color := theme.P.Muted
		switch ev.Status {
		case tunnel.StatusActive:
			color = theme.P.Good
		case tunnel.StatusRetrying:
			color = theme.P.Gold
		case tunnel.StatusError:
			color = theme.P.Error
		}
		line := theme.Muted("  "+ev.At.Format("15:04:05")+"   ") +
			theme.Ink(color).Render(theme.Fit(label, 14)) +
			theme.Text(theme.Label(r.tunnel.Name+" · "+r.gateway.name))
		lines = append(lines, line)
	}
	if len(lines) == 1 {
		lines = append(lines, "", theme.Muted("  No listener activity in this source yet."))
	}
	return theme.Panel(w, h, "Listener activity", "Recent · local time",
		strings.Join(lines, "\n"), false)
}
