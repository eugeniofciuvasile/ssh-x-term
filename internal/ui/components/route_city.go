package components

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// routeCity keeps the protocol and direction lanes aligned with each device.
// Bright markers are driven by the latest counter sample, never the frame clock alone.
func routeCity(
	nodes [3]routeNode, links [2]string, w, h, frame, selected int,
	rate tunnel.RateSample, angle int,
) string {
	if !theme.Motion {
		frame = -1
	}
	height := h - 3
	width := min(2*height+2, w/3-8)
	if !modelView() {
		width = iconWidth
	}
	var models [3][]string
	for i, n := range nodes {
		models[i] = device(n, width, height, angle, frame)
	}
	reverse := nodes[0].icon == service
	rows := []string{nodeLabels(nodes, w, selected, 0)}
	for y := range height {
		var row strings.Builder
		x := 0
		for i := range nodes {
			left := (2*i+1)*w/6 - width/2
			if i == 0 {
				row.WriteString(strings.Repeat(" ", left))
			} else {
				row.WriteString(bridge(left-x, y-height/2, links[i-1], frame, reverse, rate))
			}
			row.WriteString(models[i][y])
			x = left + width
		}
		rows = append(rows, row.String()+strings.Repeat(" ", w-x))
	}
	rows = append(rows, nodeLabels(nodes, w, selected, 1), nodeLabels(nodes, w, selected, 2))
	return strings.Join(rows, "\n")
}

func bridge(w, y int, protocol string, frame int, reverse bool, rate tunnel.RateSample) string {
	if !modelView() {
		switch y {
		case 0:
			return theme.Muted(centerCell(protocol, w))
		case -1, 1:
			color, active := theme.P.Accent, rate.Forward > 0
			if y == 1 {
				reverse, active, color = !reverse, rate.Reply > 0, theme.P.Link
			}
			return iconLane(w, frame, reverse, active, color)
		default:
			return strings.Repeat(" ", w)
		}
	}
	switch y {
	case -2:
		return theme.Muted(centerCell(protocol, w))
	case 0, 1:
		path := make([]rune, w)
		color := theme.P.Accent
		active := rate.Forward > 0
		if y == 1 {
			reverse, active, color = !reverse, rate.Reply > 0, theme.P.Link
		}
		signal(path, frame, reverse, active)
		return theme.Ink(color).Render(string(path))
	default:
		// A dim receding grid provides depth, independent of traffic.
		dots := []rune(strings.Repeat(" ", w))
		for i := range dots {
			if (i+2*y)%6 == 0 {
				dots[i] = '.'
				if frame >= 0 && y < 0 && (i+frame-y)%11 == 1 {
					dots[i] = '+'
				}
			}
		}
		return theme.Ink(theme.P.Line).Render(string(dots))
	}
}

// Only the active end of a thin connector carries a moving highlight.
func iconLane(width, frame int, reverse, active bool, color lipgloss.Color) string {
	line, marker, arrow := "─", "●", "▶"
	if reverse {
		arrow = "◀"
	}
	if !colorModels() {
		line, marker, arrow = "-", "o", ">"
		if reverse {
			arrow = "<"
		}
	}
	bright := theme.Ink(color)
	base := theme.Ink(tint(color, 50))
	track := func(n int) string { return base.Render(strings.Repeat(line, n)) }
	n := width - 1
	body := track(n)
	if frame >= 0 && active && n > 1 {
		head := frame % n
		trail := min(head, 3)
		lead, rest := track(head-trail), track(n-head-1)
		tail := strings.Repeat(line, trail)
		body = lead + bright.Render(tail+marker) + rest
		if reverse {
			body = rest + bright.Render(marker+tail) + lead
		}
	}
	if reverse {
		return bright.Render(arrow) + body
	}
	return body + bright.Render(arrow)
}

func nodeLabels(nodes [3]routeNode, w, selected, field int) string {
	var row strings.Builder
	for i, n := range nodes {
		width := (i+1)*w/3 - i*w/3
		label := centerCell([]string{n.role, n.name, n.endpoint}[field], width)
		switch {
		case field == 0 && selected == i:
			label = theme.Selection(label, width)
		case field == 0:
			label = theme.Ink(n.color).Bold(true).Render(label)
		case field == 1:
			label = theme.Text(label)
		default:
			label = theme.Muted(label)
		}
		row.WriteString(label)
	}
	return row.String()
}

// A moving marker means bytes were counted during the latest interval.
// Arrowheads remain visible when idle. Marker speed carries no measurement.
func signal(path []rune, frame int, reverse, active bool) {
	line, marker, arrow := '─', '◆', '▶'
	if theme.Plain() {
		line, marker, arrow = '-', 'o', '>'
	}
	for i := range path {
		path[i] = line
	}
	if reverse {
		arrow = '◀'
		if theme.Plain() {
			arrow = '<'
		}
		path[0] = arrow
	} else {
		path[len(path)-1] = arrow
	}
	if frame >= 0 && active && len(path) > 2 {
		x := 1 + frame%(len(path)-2)
		if reverse {
			x = len(path) - 1 - x
		}
		path[x] = marker
	}
}
