package components

import (
	"github.com/charmbracelet/lipgloss"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// The three machines share a 19-unit base, a thin illuminated rim and
// three face tones derived from the active terminal palette.
func drawDevice(node routeNode, width, rows, angle int, cursor bool) []string {
	p := project(width*quality, rows*quality, angle)
	ink := node.color
	body := finish{tint(ink, 79), tint(ink, 44), ink}
	dark := finish{tint(ink, 24), tint(ink, 14), tint(ink, 36)}
	p.box(-9.5, -9.5, 0, 19, 19, 1.3, dark)
	p.box(-9.5, -9.5, 1.3, 19, 19, .8, solid(ink))
	p.box(-9.5, -9.5, 2.1, 19, 19, .8, dark)
	switch node.icon {
	case workstation, proxyHub:
		p.box(-4, 1, 3, 8, 5, 1, body)
		p.box(-1.5, 2, 3, 3, 2, 5, body)
		p.box(-8, 1, 6, 16, 3, 11, body)
		p.box(-7, .8, 7.5, 14, .3, 8.5, solid(theme.P.Canvas))
		for i := range 5 {
			p.box(-5.8+float64(min(i, 4-i)), .5, 13-float64(i), 1.5, .4, 1.4, solid(ink))
		}
		if cursor {
			p.box(-1, .5, 9, 5, .4, 1.2, solid(ink))
		}
		p.box(-6, -7, 3, 12, 4, .9, body)
		for y := -6; y <= -4; y++ {
			p.box(-5, float64(y), 3.9, 10, .5, .1, dark)
		}
	case serverRack:
		p.box(-6.5, -5.5, 3, 13, 11, 13, dark)
		for i := range 3 {
			z := 3.5 + float64(i)*4.5
			p.box(-7, -6, z, 14, 12, 3.8, body)
			p.box(-6.4, -6.2, z+.5, 12.8, .3, 2.7, dark)
			p.box(-5.6, -6.4, z+1, 1.6, .3, 1.6, solid(theme.P.Good))
			p.box(-3, -6.4, z+1, 1.6, .3, 1.6, solid(ink))
			p.box(.8, -6.4, z+1, 4.7, .3, 1.5, solid(tint(ink, 65)))
		}
		for i := range 4 {
			p.box(-4+float64(i)*2, 0, 16.3, .85, 4, .1, dark)
		}
	case service:
		// Shorter dark spacers separate the three cylindrical platters.
		for i := range 3 {
			z := 3.1 + float64(i)*4.7
			p.cylinder(6.6, z-.8, .9, dark)
			p.cylinder(7.5, z, 3.8, body)
			p.box(-2, -7.7, z+.9, 4, .5, 1.4, solid(theme.P.Canvas))
		}
	}
	return p.rows()
}

func colorModels() bool {
	profile := lipgloss.ColorProfile()
	return !theme.Plain() && profile.Color(string(theme.P.Accent)).Sequence(false) != ""
}

// Cache two cursor phases per machine on the UI thread. The cache holds
// only geometry and palette colors, never labels, addresses or traffic.
type modelKey struct {
	width, rows, angle, profile int
	color, canvas, light        lipgloss.Color
}

var models [machineCount][2]struct {
	key  modelKey
	rows []string
}

func device(node routeNode, width, rows, angle, frame int) []string {
	if !theme.Route3D {
		angle = 0
	}
	phase := 0
	if node.icon == workstation && frame >= 0 && frame%10 >= 6 {
		phase = 1
	}
	saved := &models[node.icon][phase]
	key := modelKey{
		width, rows, angle, int(lipgloss.ColorProfile()), node.color, theme.P.Canvas, theme.P.Good,
	}
	if saved.key != key {
		saved.key = key
		if theme.Route3D {
			saved.rows = drawDevice(node, width, rows, angle, phase == 0)
		} else {
			saved.rows = drawIcon(node, width, rows, phase == 0)
		}
	}
	return saved.rows
}
