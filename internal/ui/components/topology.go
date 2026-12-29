package components

import (
	"fmt"
	"strings"
	"time"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// View renders the current state within the assigned terminal cells.
func (tg *TunnelGraphView) View() string {
	w, h := tg.width, tg.height
	if len(tg.Tunnels) == 0 {
		return theme.Card(w, h, "Topology", "No tunnels configured.")
	}
	t := tg.Tunnels[tg.selectedIdx]
	rt := tg.engine.GetRuntimeInfo(tg.Connection.TunnelKey(t.ID))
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
	nodes, links := tg.services.scene(routeProfile(tg.Connection, nil), t)
	requests, replies := routeDirections(t.Type)
	explain := "The listener on this computer forwards through SSH to the service."
	switch t.Type {
	case config.TunnelTypeRemote:
		explain = "The SSH server listens. This computer opens the target connection."
	case config.TunnelTypeDynamic:
		explain = "Each SOCKS5 client chooses a destination through the SSH gateway."
	}
	preview := "Route preview · no listener"
	if rt.Status == tunnel.StatusActive {
		preview = "Connection path"
	} else if rt.Recovering() {
		preview = recoveryDetail(rt)
		explain = "Interrupted client streams must reconnect."
	} else if rt.Status == tunnel.StatusStarting {
		preview = "Opening listener…"
	}
	if w >= 72 {
		preview += " · " + routeLegend(t.Type)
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
	artHeight := 3
	if w >= 84 && h >= 18 {
		artHeight = min(16, max(9, h-14))
	}
	diagram := renderRoute(nodes, links, w, artHeight, tg.frame, -1)
	lines = append(lines, strings.Split(diagram, "\n")...)
	if h >= 18 {
		lines = append(lines, "")
	}
	if len(lines)+4 < h {
		if warning := sharedListener(tg.Tunnels, tg.selectedIdx); warning != "" {
			lines = append(lines, theme.Ink(theme.P.Gold).Render(" ! "+warning))
		} else {
			lines = append(lines, theme.Muted(" "+explain))
		}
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
		headings := []string{
			"CLIENTS", strings.ToUpper(requests), strings.ToUpper(replies), "UPTIME",
		}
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
				theme.Fit("  "+headings[i], size),
			)
			values += theme.Accent(theme.Fit("  "+stat, size))
		}
		lines = append(lines, labels, values)
	} else {
		lines = append(
			lines,
			theme.Text(fmt.Sprintf(" %d clients    %s", rt.ActiveConns, uptime)),
			theme.Accent(" "+requests+" "+formatBytes(rt.BytesIn)+
				"   "+replies+" "+formatBytes(rt.BytesOut)),
		)
	}
	if rt.Status == tunnel.StatusActive && h-len(lines) >= 4 && w >= 42 {
		lines = append(
			lines,
			"",
			tg.traffic.chart(w, requests, 0),
			tg.traffic.chart(w, replies, 1),
		)
	}
	if rt.LastError != "" {
		lines = append(lines, errorStyle.Render(" ! "+theme.Label(rt.LastError)))
	}
	return theme.Frame(strings.Join(lines, "\n"), w, h)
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
	width := max(1, min(60, w-30))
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
