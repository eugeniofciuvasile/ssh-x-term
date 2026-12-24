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

type routeNode struct {
	name, endpoint, detail string
	color                  lipgloss.Color
}

// View renders the current state within the assigned terminal cells.
func (tg *TunnelGraphView) View() string {
	w, h := tg.width, tg.height
	if len(tg.Tunnels) == 0 {
		return theme.Card(w, h, "Topology", "No tunnels configured.")
	}
	t := tg.Tunnels[tg.selectedIdx]
	rt := tg.engine.GetRuntimeInfo(t.ID)
	nav := theme.Between(
		theme.Chip(strings.ToUpper(string(t.Type)))+"  "+theme.Text(theme.Label(t.Name)),
		theme.Muted(fmt.Sprintf("‹  %d / %d  › ", tg.selectedIdx+1, len(tg.Tunnels))),
		w,
	)
	if tg.mode != ViewModeTopology {
		mode := "Hex + ASCII"
		if tg.mode == ViewModeASCII {
			mode = "ASCII"
		}
		if tg.paused {
			mode += "    Frozen"
		}
		if tg.copied {
			mode += "    Copied"
		}
		return theme.Frame(
			strings.Join(
				[]string{
					nav,
					theme.Rule(w),
					theme.Accent(" Capture on    " + mode),
					"",
					tg.viewport.View(),
				},
				"\n",
			),
			w,
			h,
		)
	}
	nodes := []routeNode{
		{"Local listener", address(t.BindHost, t.BindPort), "This machine", theme.P.Accent},
		{
			"SSH gateway",
			address(tg.Connection.Host, tg.Connection.Port),
			tg.Connection.Username,
			theme.P.Link,
		},
		{"Remote target", address(t.TargetHost, t.TargetPort), "Service", theme.P.Gold},
	}
	links := []string{"SSH", "TCP"}
	explain := "Connections to this computer travel through SSH to the remote service."
	switch t.Type {
	case config.TunnelTypeRemote:
		nodes[0].name, nodes[0].detail = "Remote listener", "SSH server"
		nodes[2].name, nodes[2].detail = "Local service", "This machine"
		links[0], links[1] = "TCP", "SSH"
		explain = "Connections on the SSH server travel back to a service on this computer."
	case config.TunnelTypeDynamic:
		nodes[0].name = "SOCKS5 proxy"
		nodes[2].name = "Destination"
		nodes[2].endpoint, nodes[2].detail = "Chosen by client", "Per request"
		explain = "Each SOCKS5 client chooses a destination through the SSH gateway."
	}
	preview := "Route preview · no listener"
	if rt.Status == tunnel.StatusActive {
		preview = "Connection path"
	} else if rt.Status == tunnel.StatusStarting {
		preview = "Opening listener…"
	}
	if tg.paused {
		preview += "   ·   Frozen"
	}
	lines := []string{
		nav,
		theme.Rule(w),
		theme.Between(" "+tunnelStatus(rt), theme.Muted(preview+" "), w),
	}
	if h >= 17 {
		lines = append(lines, "")
	}
	diagram := tg.drawRoute(nodes, links, w, h)
	lines = append(lines, strings.Split(diagram, "\n")...)
	if h >= 18 {
		lines = append(lines, "")
	}
	if len(lines)+4 < h {
		lines = append(lines, theme.Muted(" "+explain))
	}
	if len(lines)+5 < h {
		lines = append(lines, "")
	}
	uptime := "—"
	if !rt.StartedAt.IsZero() {
		uptime = time.Since(rt.StartedAt).Truncate(time.Second).String()
	}
	lines = append(lines, theme.Rule(w))
	if w >= 63 {
		var labels, values string
		for i, stat := range []string{
			fmt.Sprint(rt.ActiveConns),
			formatBytes(rt.BytesIn),
			formatBytes(rt.BytesOut),
			uptime,
		} {
			size := w / 4
			if i == 3 {
				size = w - 3*size
			}
			labels += theme.Muted(
				theme.Fit("  "+[]string{"CLIENTS", "FORWARD →", "REPLY ←", "UPTIME"}[i], size),
			)
			values += theme.Accent(theme.Fit("  "+stat, size))
		}
		lines = append(lines, labels, values)
	} else {
		lines = append(
			lines,
			theme.Text(fmt.Sprintf(" %d clients    %s", rt.ActiveConns, uptime)),
			theme.Accent(" ↑ "+formatBytes(rt.BytesOut)+"    ↓ "+formatBytes(rt.BytesIn)),
		)
	}
	if rt.Status == tunnel.StatusActive && h-len(lines) >= 4 && w >= 42 {
		lines = append(
			lines,
			"",
			tg.traffic.chart(w, "Forward →", 0),
			tg.traffic.chart(w, "Reply   ←", 1),
		)
	}
	if rt.LastError != "" {
		lines = append(lines, errorStyle.Render(" ! "+theme.Label(rt.LastError)))
	}
	return theme.Frame(strings.Join(lines, "\n"), w, h)
}

// The moving tracer illustrates the configured path. Only counters report
// observed traffic. Reverse channels carry responses on the same connection.
func (tg *TunnelGraphView) drawRoute(nodes []routeNode, links []string, w, h int) string {
	if w < 80 || h < 14 {
		lines := []string{}
		for i, n := range nodes {
			prefix := "○"
			if i == 0 {
				prefix = "╭"
			} else if i == 2 {
				prefix = "╰"
			}
			if theme.Motion && (tg.frame/3)%3 == i {
				prefix = "◆"
			}
			if i > 0 && h >= 13 {
				lines = append(lines, theme.Muted(" │  "+links[i-1]+" ↓"))
			}
			label := theme.Ink(n.color).
				Bold(true).
				Render(" " + prefix + " " + theme.Fit(n.name, 17))
			lines = append(lines, label+theme.Text(theme.Label(n.endpoint)))
		}
		return strings.Join(lines, "\n")
	}
	linkW := min(19, max(7, (w-66)/2))
	nodeW := min(38, (w-2*linkW-2)/3)
	center := func(s string, width int) string {
		s = theme.Clip(theme.Label(s), width)
		return theme.Fit(strings.Repeat(" ", max(0, (width-lipgloss.Width(s))/2))+s, width)
	}
	var parts []string
	for i, n := range nodes {
		if i > 0 {
			track := []rune(strings.Repeat("─", linkW-1) + "▶")
			if theme.Motion {
				pos := tg.frame % (2 * (linkW - 1))
				if pos/(linkW-1) == i-1 {
					head := pos % (linkW - 1)
					if head > 1 {
						track[head-2] = '·'
					}
					if head > 0 {
						track[head-1] = '•'
					}
					track[head] = '◆'
				}
			}
			offset := "\n"
			if h >= 19 {
				offset += "\n"
			}
			parts = append(
				parts,
				offset+theme.Muted(
					center(links[i-1], linkW),
				)+"\n"+theme.Ink(theme.P.Accent).
					Render(string(track)),
			)
		}
		ink := theme.Ink(n.color)
		inner := nodeW - 2
		rows := []string{
			ink.Bold(true).Render(center(n.name, inner)),
			theme.Text(center(n.endpoint, inner)),
			theme.Muted(center(n.detail, inner)),
		}
		if h >= 19 {
			rows = append([]string{""}, append(rows, "")...)
		}
		parts = append(
			parts,
			lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(n.color).
				Render(strings.Join(rows, "\n")),
		)
	}
	return lipgloss.PlaceHorizontal(
		w,
		lipgloss.Center,
		lipgloss.JoinHorizontal(lipgloss.Top, parts...),
	)
}

// Keep recent byte rates only while the graph is visible.
type trafficSeries struct {
	id        string
	start, at time.Time
	totals    [2]int64
	history   [2][]int64
}

func (s *trafficSeries) sample(now time.Time, id string, rt tunnel.RuntimeInfo) {
	totals := [2]int64{rt.BytesIn, rt.BytesOut}
	if s.id != id || rt.Status != tunnel.StatusActive || s.start != rt.StartedAt {
		*s = trafficSeries{id: id, start: rt.StartedAt, at: now, totals: totals}
		return
	}
	elapsed := now.Sub(s.at)
	if elapsed < time.Second {
		return
	}
	for i, n := range totals {
		rate := max(0, int64(float64(n-s.totals[i])/elapsed.Seconds()))
		s.history[i] = append(s.history[i], rate)
		if len(s.history[i]) > 60 {
			s.history[i] = s.history[i][1:]
		}
	}
	s.at, s.totals = now, totals
}

func (s trafficSeries) chart(w int, label string, index int) string {
	samples := s.history[index]
	width := min(60, w-30)
	samples = samples[max(0, len(samples)-width):]
	scale := int64(1)
	for _, n := range samples {
		scale = max(scale, n)
	}
	blocks := []rune("▁▂▃▄▅▆▇█")
	var chart strings.Builder
	value := "Sampling…"
	for _, n := range samples {
		chart.WriteRune(blocks[n*7/scale])
	}
	if len(samples) > 0 {
		value = formatBytes(samples[len(samples)-1]) + "/s"
	}
	color := theme.P.Accent
	if index == 1 {
		color = theme.P.Link
	}
	return "  " + theme.Muted(
		label,
	) + "  " + theme.Ink(color).
		Render(theme.Right(chart.String(), width)) +
		"  " + theme.Text(
		value,
	)
}
