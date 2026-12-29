package components

import (
	"strings"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// routeCity keeps link lanes at fixed positions as the three models rotate.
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
	var models [3][]string
	for i, n := range nodes {
		if colorModels() {
			models[i] = device(n, width, height, angle, frame)
		} else {
			width = 16
			models[i] = make([]string, height)
			for y := range height {
				line := ""
				if j := y - (height-6)/2; j >= 0 && j < 6 {
					line = asciiSprites[n.icon][j]
					if n.icon == workstation && j == 2 && frame >= 0 && frame%8 >= 4 {
						line = strings.Replace(line, ">_", "> ", 1)
					}
				}
				models[i][y] = theme.Ink(n.color).Render(centerCell(line, width))
			}
		}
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
