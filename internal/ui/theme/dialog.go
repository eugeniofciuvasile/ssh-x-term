package theme

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// Dialog lays out a centered panel. Its buttons and fields share the exact
// terminal cell coordinates used for drawing and mouse input.
type Dialog struct {
	Width         int
	width, height int
	title, aside  string
	lines         []string
	hits          []dialogHit
	offset        int
}

type dialogHit struct {
	row, start, end int
	key             string
}

// NewDialog reserves two cells of padding and a border on either side.
func NewDialog(w, h int, title, aside string) *Dialog {
	return &Dialog{width: w, height: h, title: title, aside: aside, Width: max(1, min(70, w-6))}
}

// Row adds a single styled line. Long values are clipped to whole graphemes.
func (d *Dialog) Row(line string) {
	d.lines = append(d.lines, Fit(line, d.Width))
}

// Paragraph wraps a plain message without truncating fingerprints or paths.
func (d *Dialog) Paragraph(message string, style func(string) string) {
	for _, line := range strings.Split(ansi.Wrap(Clean(message), d.Width, ""), "\n") {
		d.Row(style(line))
	}
}

// Bind makes a range of cells on the last row clickable.
func (d *Dialog) Bind(start, end int, key string) {
	d.hits = append(d.hits, dialogHit{len(d.lines) - 1, start, end, key})
}

// Buttons right-aligns a pair of actions and highlights the selected action.
func (d *Dialog) Buttons(back, action, key, focus string) {
	draw := func(label string, active bool) string {
		if active {
			return Chip("› " + label)
		}
		return Muted("[ " + label + " ]")
	}
	left, right := draw(back, focus == "esc"), draw(action, focus == key)
	gap := 2
	if lipgloss.Width(left+right)+gap > d.Width {
		gap = 1
		left = draw("Esc", focus == "esc")
	}
	end := d.Width - lipgloss.Width(right)
	start := end - gap - lipgloss.Width(left)
	d.Row(Right(left+strings.Repeat(" ", gap)+right, d.Width))
	d.Bind(start, end-gap, "esc")
	d.Bind(end, d.Width, key)
}

// Fits reports whether a decision can be made with every row visible.
func (d *Dialog) Fits() bool {
	return d.width >= 40 && len(d.lines)+2 <= d.height
}

// Follow keeps the most recently added row visible in short editor windows.
func (d *Dialog) Follow() {
	d.offset = max(0, len(d.lines)-max(1, d.height-3))
}

func (d *Dialog) size() (int, int) {
	return d.Width + 6, min(d.height, len(d.lines)+2)
}

// Hit returns the action under a pointer relative to the available viewport.
func (d *Dialog) Hit(x, y int) string {
	w, h := d.size()
	x -= (d.width-w)/2 + 3
	y -= (d.height-h)/2 + 1
	if x < 0 || y < 0 || x >= d.Width || y >= h-2 {
		return ""
	}
	for _, hit := range d.hits {
		if y+d.offset == hit.row && x >= hit.start && x < hit.end {
			return hit.key
		}
	}
	return ""
}

// View renders a bounded, centered panel with the same origin as Hit.
func (d *Dialog) View() string {
	w, h := d.size()
	if w > d.width || h < 3 {
		return Frame(strings.Join(d.lines, "\n"), d.width, d.height)
	}
	lines := make([]string, 0, h-2)
	for _, s := range d.lines[d.offset:min(len(d.lines), d.offset+h-2)] {
		lines = append(lines, "  "+s)
	}
	panel := Panel(w, h, d.title, d.aside, strings.Join(lines, "\n"), true)
	return lipgloss.Place(d.width, d.height, lipgloss.Center, lipgloss.Center, panel)
}

// ResizeDialog replaces a clipped confirmation and exposes only cancellation.
func ResizeDialog(w, h int) string {
	message := ansi.Wrap(
		"Enlarge the terminal to review all details. Esc goes back.",
		max(1, w-6),
		"",
	)
	return Card(w, h, "Review paused", message)
}
