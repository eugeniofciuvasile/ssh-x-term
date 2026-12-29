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
	if tg.mode != ViewModeTopology && rt.Status == tunnel.StatusActive &&
		tg.captureStart == rt.StartedAt {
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
	nodes, links := tg.services.monitorScene(routeProfile(tg.Connection, nil), t, tg.reveal)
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
		preview = "Connection path · " + gatewayLabel(rt)
	} else if rt.Recovering() {
		preview = recoveryDetail(rt)
		explain = "Interrupted client streams must reconnect."
	} else if rt.Status == tunnel.StatusStarting {
		preview = "Opening listener…"
	}
	if w >= 84 {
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
	if w >= 72 && h >= 18 {
		artHeight = min(21, max(9, h-14))
		if !modelView() {
			artHeight = min(iconSceneHeight, artHeight)
		}
	}
	diagram := sceneAt(nodes, links, w, artHeight, tg.frame, -1, rt.Rate, tg.angle)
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
		clients := theme.CountLabel(int(rt.ActiveConns), "client", "clients")
		lines = append(
			lines,
			theme.Text(" "+clients+"    "+uptime),
			theme.Accent(" "+requests+" "+formatBytes(rt.BytesIn)+
				"   "+replies+" "+formatBytes(rt.BytesOut)),
		)
	}
	if rt.Status == tunnel.StatusActive && tg.traffic.start == rt.StartedAt &&
		h-len(lines) >= 3 && w >= 42 {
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
