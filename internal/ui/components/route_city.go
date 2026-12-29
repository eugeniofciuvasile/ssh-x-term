package components

import (
	"strings"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// routeCity draws in cells so the skyline, sprites and links share the same
// projection. The skyline is deterministic across frames and resizes.
func routeCity(
	nodes [3]routeNode, links [2]string, w, h, frame, selected int, rate tunnel.RateSample,
) string {
	if !theme.Motion {
		frame = -1
	}
	base := h - 3
	reverse := nodes[0].icon == service
	centers := [3]int{w / 6, w / 2, w - w/6 - 1}
	rows := []string{nodeLabels(nodes, w, selected, 0)}
	for y := 1; y <= base; y++ {
		row := skyline(y, w, base, frame)
		for j, protocol := range links {
			left, right := centers[j]+8, centers[j+1]-8
			if y == base-3 {
				text := centerCell(protocol, right-left)
				copy(row[left:right], []rune(text))
			}
			switch y {
			case base - 2:
				signal(row[left:right], frame, reverse, rate.Forward > 0)
			case base - 1:
				signal(row[left:right], frame, !reverse, rate.Reply > 0)
			}
		}
		for i, n := range nodes {
			x := centers[i] - 8
			sprite := sprites[n.icon]
			if theme.Plain() {
				sprite = asciiSprites[n.icon]
			}
			line := y - base + 5
			if line == 2 && n.icon == workstation && frame >= 0 && frame%8 < 4 {
				sprite[line] = strings.Replace(sprite[line], ">_", "> ", 1)
			}
			if line >= 0 {
				copy(row[x:x+16], []rune(centerCell(sprite[line], 16)))
			}
		}
		rows = append(rows, tintRow(row, nodes, centers, y, base))
	}
	rows = append(rows, nodeLabels(nodes, w, selected, 1), nodeLabels(nodes, w, selected, 2))
	return strings.Join(rows, "\n")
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

func skyline(y, w, base, frame int) []rune {
	row := []rune(strings.Repeat(" ", w))
	for x := range row {
		block := x / 6
		height := 1 + (block*37+block*block*3+13)%max(2, base-2)
		switch {
		case y == base:
			if (x+y)%5 == 0 {
				row[x] = '/'
			} else if x%2 == 0 {
				row[x] = '_'
			}
		case x%6 != 5 && y >= base-height:
			if y == base-height {
				row[x] = '_'
			} else if x%6 == 0 || x%6 == 4 {
				row[x] = '|'
			} else if (x+y)%2 == 0 {
				row[x] = '.'
				if frame >= 0 && (block*3+y*5+(frame+4)/5)%11 == 0 {
					row[x] = '+'
				}
			}
		case (x*23+y*19)%53 == 0:
			row[x] = '.'
		}
	}
	return row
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

// Group consecutive cells of one color to bound styling work on wide terminals.
func tintRow(row []rune, nodes [3]routeNode, centers [3]int, y, base int) string {
	var out strings.Builder
	color := theme.P.Line
	start := 0
	for x, r := range row {
		c := theme.P.Line
		if r == '+' {
			c = theme.P.Gold
		}
		if x >= centers[0] && x < centers[2] {
			switch y {
			case base - 2:
				c = theme.P.Accent
			case base - 1:
				c = theme.P.Link
			}
			if r == '◆' || r == 'o' {
				c = theme.P.Gold
			}
		}
		if y == base-3 && x > centers[0] && x < centers[2] {
			c = theme.P.Muted
		}
		for i, center := range centers {
			if x >= center-8 && x < center+8 && y >= base-5 {
				c = nodes[i].color
			}
		}
		if c != color {
			out.WriteString(theme.Ink(color).Render(string(row[start:x])))
			start, color = x, c
		}
	}
	out.WriteString(theme.Ink(color).Render(string(row[start:])))
	return out.String()
}
