package components

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

type clientLayout struct {
	stats, detail, top, start, count int
}

func (v *ProxyTable) layout(w, h int) clientLayout {
	var l clientLayout
	if w >= 56 && h >= 16 {
		l.stats = 3
	}
	if h >= 11 {
		l.detail = 4
	}
	l.top = 1 + l.stats + 2
	l.count = max(1, h-l.top-l.detail-1)
	l.start = max(0, min(v.index-l.count/2, len(v.rows)-l.count))
	return l
}

// Point selects the displayed client at a body-relative mouse position.
func (v *ProxyTable) Point(w, h, y int) {
	l := v.layout(w, h)
	i := y - l.top
	if i >= 0 && i < l.count && l.start+i < len(v.rows) {
		v.index = l.start + i
	}
}

func (v *ProxyTable) stats(w int) string {
	var sent, received int64
	for _, r := range v.rows {
		sent += r.sentRate
		received += r.receivedRate
	}
	part := w / 3
	card := func(width int, title, value string) string {
		return theme.Panel(width, 3, title, "", theme.Accent("  "+value), false)
	}
	return lipgloss.JoinHorizontal(lipgloss.Top,
		card(part, "Clients", fmt.Sprint(len(v.rows))),
		card(part, "Sent", formatBytes(sent)+"/s"),
		card(w-part*2, "Received", formatBytes(received)+"/s"))
}

func clientColumns(w int, values [8]string) string {
	widths := [...]int{7, 10, 9, 10, 10, 11, 11, max(0, w-75)}
	last := 3
	switch {
	case w >= 89:
		last = 8
	case w >= 74:
		last = 7
	case w >= 50:
		last = 5
	case w < 28:
		last = 2
	}
	var cols []string
	for i := 0; i < last; i++ {
		if i >= 2 && i <= 6 {
			cols = append(cols, theme.Right(values[i], widths[i]))
		} else {
			cols = append(cols, theme.Fit(values[i], widths[i]))
		}
	}
	return theme.Fit(strings.Join(cols, " "), w)
}

func (v *ProxyTable) values(r proxyRow, reveal bool) [8]string {
	address := "Hidden"
	if reveal && r.Destination != "" {
		address = theme.Label(r.Destination)
	}
	age := max(time.Duration(0), v.at.Sub(r.StartedAt)).Truncate(time.Second)
	return [8]string{
		fmt.Sprintf("#%d", r.ID), r.State, age.String(),
		formatBytes(r.Sent), formatBytes(r.Received),
		formatBytes(r.sentRate) + "/s", formatBytes(r.receivedRate) + "/s", address,
	}
}

// View draws the selected live listener, with full statistics for the
// highlighted client even when there is no room for all table columns.
func (v *ProxyTable) View(
	w, h int, route string, paused, reveal bool,
) string {
	l := v.layout(w, h)
	status := theme.Ink(theme.P.Good).Render("● Accepting")
	if v.Limit > 0 && len(v.rows) >= v.Limit {
		status = theme.Ink(theme.P.Gold).Render("● At capacity")
	}
	if paused {
		status = theme.Ink(theme.P.Gold).Render("○ Paused · new clients refused")
	}
	lines := []string{theme.Between(" "+status, theme.Muted(theme.Label(route)+" "), w)}
	if l.stats > 0 {
		lines = append(lines, v.stats(w))
	}
	cols := max(1, w-4)
	labels := [8]string{"ID", "STATE", "AGE", "SENT", "RECEIVED", "SEND/s", "RECV/s", "DESTINATION"}
	rows := []string{theme.Bar("  "+clientColumns(cols, labels), max(1, w-2))}
	for i := l.start; i < min(l.start+l.count, len(v.rows)); i++ {
		line := clientColumns(cols, v.values(v.rows[i], reveal))
		if i == v.index {
			rows = append(rows, theme.Selection("› "+line, w-2))
		} else {
			rows = append(rows, "  "+theme.Text(line))
		}
	}
	if len(v.rows) == 0 {
		empty := "Waiting for SOCKS5 clients…"
		if paused {
			empty = "Paused. Press p to accept new clients."
		}
		rows = append(rows, theme.Muted("  "+empty))
	}
	title := fmt.Sprintf("Clients · %d", len(v.rows))
	if v.Limit > 0 {
		title += fmt.Sprintf(" / %d", v.Limit)
	}
	aside := "Sort · " + proxyOrders[v.order]
	lines = append(lines, theme.Panel(w, l.count+3, title, aside, strings.Join(rows, "\n"), true))
	if l.detail > 0 {
		info := "Destination names hidden"
		if reveal {
			info = "Destinations visible until you hide them or leave"
		}
		detail := theme.Muted("  " + info)
		if len(v.rows) > 0 {
			row := v.values(v.rows[v.index], reveal)
			detail = "  " + theme.Accent(row[0]) + "  " + theme.Text(row[7]) + "\n" +
				theme.Muted(fmt.Sprintf("  ↑ %s  %s    ↓ %s  %s", row[3], row[5], row[4], row[6]))
		}
		lines = append(lines, theme.Panel(w, l.detail, "Connection", info, detail, false))
	}
	return theme.Frame(strings.Join(lines, "\n"), w, h)
}
