package components

import (
	"math"

	"github.com/charmbracelet/lipgloss"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// Icons are drawn in a 20-unit square. They share the terminal pixel encoder
// with the optional solid models and need no icon font or image protocol.
type iconPalette struct {
	line, fill, paper lipgloss.Color
}

func drawIcon(node routeNode, width, rows int, cursor bool) []string {
	w, h := width*quality, rows*2*quality
	p := projection{w, h, make([]pixel, w*h)}
	// Even dimensions keep the straight strokes on pixel boundaries.
	size := min(20, width-width%2, rows*2)
	scale := 20 / float64(size*quality)
	colors := iconPalette{node.color, tint(node.color, 14), theme.P.Canvas}
	for i := range p.pixels {
		x := (float64(i%w) + .5 - float64(w)/2) * scale
		y := (float64(i/w) + .5 - float64(h)/2) * scale
		p.pixels[i].ink = colors.sample(node.icon, x, y, cursor)
	}
	return p.rows()
}

// rounded reports membership in a rounded rectangle centered at the origin.
func rounded(x, y, halfWidth, halfHeight, radius float64) bool {
	dx := max(0, math.Abs(x)-halfWidth+radius)
	dy := max(0, math.Abs(y)-halfHeight+radius)
	return dx*dx+dy*dy <= radius*radius
}

func (p iconPalette) sample(kind machine, x, y float64, cursor bool) lipgloss.Color {
	switch kind {
	case workstation:
		// Monitor, stand and terminal prompt.
		switch {
		case rounded(x, y-8, 5, 1, .9), math.Abs(x) < 1 && y > 4 && y < 8:
			return p.line
		case rounded(x, y+2, 8, 5, 1):
			if x >= -5.8 && x <= -1 && math.Abs(x+2+math.Abs(y+2)) < 1.25 {
				return p.line
			}
			if cursor && rounded(x-3, y, 2.5, 1, .5) {
				return p.line
			}
			return p.fill
		case rounded(x, y+2, 10, 7, 2.2):
			return p.line
		}
	case serverRack:
		// Three front-facing drives with a status light and inset vent.
		dy := y - 6*math.Round(y/6)
		if math.Abs(y) <= 8 && rounded(x, dy, 9, 2, 1.1) {
			if math.Hypot(x+6, dy) < 1.15 || rounded(x-4, dy, 3, 1, .55) {
				return p.paper
			}
			return p.line
		}
	case service:
		// A globe represents a network destination, regardless of protocol.
		r := math.Hypot(x, y)
		if r <= 9.5 {
			if r >= 7.9 || math.Abs(y) < 1 || math.Abs(math.Hypot(2*x, y)-8.5) < 1.55 {
				return p.line
			}
			return p.fill
		}
	case proxyHub:
		// A single listening socket fans out to multiple client choices.
		d := min(math.Hypot(x+6, y), math.Hypot(x-6, math.Abs(y)-6))
		switch {
		case d < 1.65:
			return p.fill
		case d < 3.6, math.Abs(x) < 1 && math.Abs(y) < 7:
			return p.line
		case x <= 0 && x >= -6 && math.Abs(y) < 1:
			return p.line
		case x >= 0 && x <= 6 && math.Abs(math.Abs(y)-6) < 1:
			return p.line
		}
	}
	return p.paper
}
