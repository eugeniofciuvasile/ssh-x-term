package components

import (
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

const hostMarkerCells = 4 // cursor, favorite, pin, separator

func hostTableWidth(w, side int) int {
	if side == 0 {
		return w
	}
	return w - side - 1 // gutter between the list and details
}

// hostMeasurements is collected once per list refresh. Scrolling and moving
// the selection never change alignment or scan the full list.
type hostMeasurements struct{ tag, name, host, user int }

func (d *hostMeasurements) include(c config.SSHConnection, tag string) {
	d.tag = max(d.tag, lipgloss.Width(tag))
	d.name = max(d.name, lipgloss.Width(theme.Label(c.Name)))
	d.host = max(d.host, lipgloss.Width(theme.Label(c.Host)))
	d.user = max(d.user, lipgloss.Width(theme.Label(c.Username)))
}

// hostColumns includes trailing separators. The same plan renders both
// the header and every body row, regardless of highlight or wide characters.
type hostColumns struct {
	width, tag, last int
	cols             [5]int
}

func (d hostMeasurements) layout(w int) hostColumns {
	l := hostColumns{width: w}
	if d.tag > 0 && w >= 30 {
		l.tag = min(d.tag+2, 17, w/5)
	}
	free := max(0, w-hostMarkerCells-l.tag)
	if free < 33 {
		l.cols[0] = free
		return l
	}
	l.last = 1
	if free >= 92 {
		l.cols[4], l.last = 11, 4
	}
	if free >= 80 {
		l.cols[3], l.last = 7, max(3, l.last)
	}
	if free >= 49 {
		padding := 1
		if l.last > 2 {
			padding = 2
		}
		l.cols[2] = min(max(9, d.user+padding), free/3, 23)
		l.last = max(2, l.last)
	}
	free -= l.cols[2] + l.cols[3] + l.cols[4]
	// Give surplus cells to the longer field before truncating either one.
	name, host := max(12, d.name+2), max(14, d.host+2)
	if name+host <= free {
		l.cols[1] = host + (free-name-host)/2
	} else {
		l.cols[1] = min(host, max(free-name, free/2))
	}
	l.cols[0] = free - l.cols[1]
	return l
}

func (cl *ConnectionList) hostLine(
	c *config.SSHConnection,
	layout hostColumns,
	selected bool,
) string {
	values := []string{"NAME", "HOST", "USER", "PORT", "AUTH"}
	prefix := " ★↑ "
	if c != nil {
		values = []string{c.Name, c.Host, c.Username, strconv.Itoa(c.Port), authLabel(*c)}
		star, pin := " ", " "
		if c.Favorite {
			star = "★"
		}
		if c.Pinned {
			pin = "↑"
		}
		flags := star + pin
		prefix = " " + flags + " "
		if selected {
			prefix = "›" + flags + " "
		} else {
			prefix = theme.Ink(theme.P.Gold).Render(prefix)
		}
	}
	var b strings.Builder
	b.WriteString(prefix)
	if tagWidth := layout.tag; tagWidth > 0 {
		label := "TAG"
		number := 0
		if c != nil {
			tags := cl.Tags.For(*c)
			label = cl.tagLabel(tags)
			if len(tags) > 0 {
				number = cl.tagNumbers[tags[0]]
			}
		}
		cell := theme.Fit(label, tagWidth-1) + " "
		if !selected && number > 0 {
			colors := [...]lipgloss.Color{theme.P.Accent, theme.P.Link, theme.P.Gold, theme.P.Good}
			cell = theme.Ink(colors[(number-1)%len(colors)]).Bold(true).Render(cell)
		}
		b.WriteString(cell)
	}
	for i, n := range layout.cols {
		if n == 0 {
			continue
		}
		gap := 2
		if i == layout.last {
			gap = 1
		}
		v := theme.Fit(theme.Label(values[i]), n-gap) + strings.Repeat(" ", gap)
		if c != nil && !selected {
			if i == 0 {
				v = theme.Text(v)
			} else if i == 1 {
				v = theme.Ink(theme.P.Link).Render(v)
			} else {
				v = theme.Muted(v)
			}
		}
		b.WriteString(v)
	}
	w := layout.width
	if selected {
		return theme.Selection(b.String(), w)
	}
	if c == nil {
		return theme.Bar(b.String(), w)
	}
	return theme.Fit(b.String(), w)
}
