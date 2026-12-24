// Package theme provides the shared terminal palette and cell-based layout.
package theme

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// CountLabel formats a quantity with the appropriate singular or plural label.
func CountLabel(n int, singular, plural string) string {
	if n == 1 {
		return "1 " + singular
	}
	return strconv.Itoa(n) + " " + plural
}

// Ink creates a foreground style for a palette role.
func Ink(c lipgloss.Color) lipgloss.Style { return lipgloss.NewStyle().Foreground(c) }

// Accent emphasizes a label with the current accent color.
func Accent(v string) string { return Ink(P.Accent).Bold(true).Render(v) }

// Muted renders secondary text using the current palette.
func Muted(v string) string { return Ink(P.Muted).Render(v) }

// Text renders ordinary foreground text.
func Text(v string) string { return Ink(P.Text).Render(v) }

// Chip renders an active tab or compact status label.
func Chip(v string) string {
	return Ink(P.OnAccent).Background(P.Accent).Bold(true).Render(" " + v + " ")
}

// Rule renders a horizontal separator spanning w cells.
func Rule(w int) string { return Ink(P.Line).Render(strings.Repeat("─", max(0, w))) }

// Bar draws a single-row surface with clipping and padding.
func Bar(v string, w int) string { return Ink(P.Text).Background(P.Surface).Render(Fit(v, w)) }

// Selection draws a focused row spanning exactly w terminal cells.
func Selection(v string, w int) string {
	return Ink(P.Text).Background(P.Focus).Bold(true).Render(Fit(v, w))
}

// Clean turns an untrusted filename or display label into a single plain row.
func Clean(v string) string {
	if strings.ContainsRune(v, '\x1b') {
		v = ansi.Strip(v)
	}
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, v)
}

// Clip truncates styled text on grapheme boundaries with an ellipsis.
func Clip(v string, w int) string {
	if w <= 0 {
		return ""
	}
	if lipgloss.Width(v) <= w {
		return v
	}
	return ansi.Truncate(v, w, "…")
}

// Fit clips and left-aligns text in a fixed cell budget.
func Fit(v string, w int) string {
	if w <= 0 {
		return ""
	}
	v = Clip(v, w)
	return v + strings.Repeat(" ", max(0, w-lipgloss.Width(v)))
}

// Right clips and right-aligns text in a fixed cell budget.
func Right(v string, w int) string {
	v = Clip(v, w)
	return strings.Repeat(" ", max(0, w-lipgloss.Width(v))) + v
}

// Between aligns labels to opposite ends of a row and drops the right label if necessary.
func Between(left, right string, w int) string {
	if right == "" || lipgloss.Width(right)+4 > w {
		return Fit(left, w)
	}
	return Fit(left, w-lipgloss.Width(right)) + right
}

// Frame reserves exactly w by h cells without wrapping or splitting UTF-8.
func Frame(v string, w, h int) string {
	if h <= 0 || w <= 0 {
		return ""
	}
	lines := strings.Split(v, "\n")
	out := make([]string, h)
	blank := strings.Repeat(" ", w)
	for i := range out {
		if i >= len(lines) || lines[i] == "" {
			out[i] = blank
			continue
		}
		out[i] = Fit(lines[i], w)
	}
	return strings.Join(out, "\n")
}

// Hints drops whole shortcuts when a terminal is too narrow.
func Hints(w int, pairs ...string) string {
	row, _ := HintBar(w, pairs, -1, -1)
	return row
}

// HintBar returns the rendered hints and the index of the key under hit.
func HintBar(w int, pairs []string, hover, hit int) (string, int) {
	line := " "
	x, index := 1, -1
	for i := 0; i+1 < len(pairs); i += 2 {
		text := pairs[i] + " " + pairs[i+1]
		width := lipgloss.Width(text)
		if x+width > w {
			continue
		}
		if hit >= x && hit < x+width {
			index = i
		}
		if hover >= x && hover < x+width {
			line += Ink(P.OnAccent).Background(P.Accent).Render(text)
		} else {
			line += Accent(pairs[i]) + " " + Text(pairs[i+1])
		}
		line += "   "
		x += width + 3
	}
	return Fit(strings.TrimRight(line, " "), w), index
}

// Card centers a bordered dialog within the available cells.
func Card(w, h int, title, body string) string {
	if w < 10 || h < 5 {
		return Frame(body, w, h)
	}
	inner := min(64, w-6)
	content := Accent(Clip(title, inner)) + "\n" + Rule(inner) + "\n" + body
	lines := min(h-2, lipgloss.Height(content))
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(P.Line).
		Padding(0, 1).
		Render(Frame(content, inner, lines))
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, box)
}
