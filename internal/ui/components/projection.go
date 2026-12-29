package components

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// A terminal cell holds two square pixels. Orthographic rays point toward
// the viewer along +x, -y, +z. The highest visible z wins at each pixel.
type projection struct {
	width, height int
	pixels        []pixel
}

type pixel struct {
	x, y, dx, dy, depth float64
	ink                 lipgloss.Color
}

func project(width, rows, angle int) projection {
	h := rows * 2
	p := projection{width, h, make([]pixel, width*h)}
	s, c := math.Sincos(float64(angle) * math.Pi / 180)
	scale := min(float64(width)/27, float64(h)/27)
	for i := range p.pixels {
		x := (float64(i%width) + .5 - float64(width)/2) / scale
		y := ((float64(i/width)+.5-float64(h)/2)/scale - 7) / .48
		p.pixels[i] = pixel{
			x: c*x + s*y, y: s*x - c*y, dx: s * 1.83, dy: -c * 1.83,
			depth: math.Inf(-1), ink: theme.P.Canvas,
		}
	}
	return p
}

type finish struct{ front, side, top lipgloss.Color }

func solid(color lipgloss.Color) finish { return finish{color, color, color} }

// box intersects each ray with three slabs. The exiting slab also determines
// the visible face, including when part of one object occludes another.
func (p projection) box(x, y, z, w, d, h float64, paint finish) {
	for i := range p.pixels {
		r := &p.pixels[i]
		top := z + h
		side, front := (x+w-r.x)/r.dx, (y-r.y)/r.dy
		exit := min(top, side, front)
		if exit < r.depth || exit < max(z, (x-r.x)/r.dx, (y+d-r.y)/r.dy) {
			continue
		}
		r.depth = exit
		switch exit {
		case top:
			r.ink = paint.top
		case side:
			r.ink = paint.side
		default:
			r.ink = paint.front
		}
	}
}

// cylinder uses the nearest quadratic root facing the camera. The two
// planar caps constrain the same interval used for a box.
func (p projection) cylinder(radius, z, height float64, paint finish) {
	for i := range p.pixels {
		r := &p.pixels[i]
		a := r.dx*r.dx + r.dy*r.dy
		b := r.x*r.dx + r.y*r.dy
		c := r.x*r.x + r.y*r.y - radius*radius
		discriminant := b*b - a*c
		if discriminant < 0 {
			continue
		}
		root := math.Sqrt(discriminant)
		exit := min(z+height, (-b+root)/a)
		if exit < r.depth || exit < max(z, (-b-root)/a) {
			continue
		}
		r.depth = exit
		switch {
		case exit == z+height:
			r.ink = paint.top
		case r.x+exit*r.dx > radius*.6:
			r.ink = paint.side
		default:
			r.ink = paint.front
		}
	}
}

func parse(c lipgloss.Color) int {
	n, _ := strconv.ParseUint(strings.TrimPrefix(string(c), "#"), 16, 24)
	return int(n)
}
func tint(ink lipgloss.Color, percent int) lipgloss.Color {
	a, b := parse(ink), parse(theme.P.Canvas)
	var rgb int
	for shift := 0; shift <= 16; shift += 8 {
		channel := ((a>>shift&255)*percent + (b>>shift&255)*(100-percent)) / 100
		rgb |= channel << shift
	}
	return lipgloss.Color(fmt.Sprintf("#%06x", rgb))
}

// Average a 3x3 group before encoding the two halves of each terminal
// cell. Thin bevels and sloped edges remain visible at small sizes.
const quality = 3

func (p projection) resolve() projection {
	w, h := p.width/quality, p.height/quality
	out := projection{w, h, make([]pixel, w*h)}
	for i := range out.pixels {
		var r, g, b int
		for dy := range quality {
			k := (i/w*quality+dy)*p.width + i%w*quality
			for dx := range quality {
				v := parse(p.pixels[k+dx].ink)
				r += v >> 16
				g += (v >> 8) & 255
				b += v & 255
			}
		}
		const count = quality * quality
		color := fmt.Sprintf("#%02X%02X%02X", r/count, g/count, b/count)
		out.pixels[i].ink = lipgloss.Color(color)
	}
	return out
}

// rows groups identical color pairs so drawing a face costs one styled run.
func (p projection) rows() []string {
	p = p.resolve()
	out := make([]string, p.height/2)
	for y := range out {
		row := p.pixels[2*y*p.width:]
		var line strings.Builder
		for x := 0; x < p.width; {
			top, bottom := row[x].ink, row[x+p.width].ink
			end := x + 1
			for end < p.width && row[end].ink == top && row[end+p.width].ink == bottom {
				end++
			}
			if top == theme.P.Canvas && bottom == top {
				line.WriteString(strings.Repeat(" ", end-x))
			} else {
				style := theme.Ink(top).Background(bottom)
				line.WriteString(style.Render(strings.Repeat("▀", end-x)))
			}
			x = end
		}
		out[y] = line.String()
	}
	return out
}
