package theme

import (
	"os"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/rivo/uniseg"
)

var glyphs = strings.ToLower(os.Getenv("SXT_GLYPHS"))

// Label normalizes display text before budgets are computed. Terminals
// disagree on both emoji presentation selectors and joined sequences.
// Keep multilingual text, input buffers and underlying identifiers intact.
func Label(v string) string {
	v = Clean(v)
	if glyphs == "unicode" ||
		(glyphs != "plain" && !strings.ContainsAny(v, "\ufe0e\ufe0f\u200d\u20e3🏻🏼🏽🏾🏿")) {
		return v
	}
	var out strings.Builder
	g := uniseg.NewGraphemes(v)
	for g.Next() {
		cluster := g.Str()
		r := g.Runes()[0]
		switch {
		case glyphs == "plain" && len(cluster) > 1, strings.ContainsAny(cluster, "\u20e3🏻🏼🏽🏾🏿"):
			escaped := strconv.QuoteToASCII(cluster)
			out.WriteString(escaped[1 : len(escaped)-1])
		case r >= 0x1f000 || strings.ContainsAny(cluster, "\ufe0e\ufe0f"):
			for _, ch := range cluster {
				switch ch {
				case '\ufe0e', '\ufe0f':
				case '\u200d':
					out.WriteByte('+')
				default:
					out.WriteRune(ch)
				}
			}
		default:
			out.WriteString(cluster)
		}
	}
	return out.String()
}

var asciiChrome = strings.NewReplacer(
	"⇅", "%", "⚙", "*", "↔", "=", "▤", "#", "▦", "#", "×", "x",
	"│", "|", "─", "-", "╭", "+", "╮", "+", "╰", "+", "╯", "+", "›", ">", "‹", "<", "★", "*",
	"↑", "^", "↓", "v", "→", ">", "←", "<", "▶", ">", "◀", "<", "●", "*", "○", "o", "◆", "*",
	"·", ".", "◌", "o", "…", "~", "▏", "|", "—", "-", "⌫", "<", "✓", "+",
)

// Chrome is only for the application UI. Never rewrite a remote shell.
func Chrome(s string) string {
	if glyphs == "plain" {
		return asciiChrome.Replace(s)
	}
	return s
}

// Panel owns its entire rectangle, including its two border cells per axis.
// It accepts an already styled body and plain, independently clipped labels.
func Panel(w, h int, title, aside, body string, focus bool) string {
	if w < 8 || h < 3 {
		return Frame(body, w, h)
	}
	color := P.Line
	if focus {
		color = P.Accent
	}
	edge := func(v string) string { return Ink(color).Render(Chrome(v)) }
	titleColor := P.Muted
	if focus {
		titleColor = P.Accent
	}
	title = Label(title)
	if focus {
		title = "› " + title
	}
	aside = Label(aside)
	if lipgloss.Width(aside)+lipgloss.Width(title)+10 > w {
		aside = ""
	}
	left := " " + Clip(title, w-6) + " "
	right := ""
	if aside != "" {
		right = " " + aside + " "
	}
	gap := w - 4 - lipgloss.Width(left) - lipgloss.Width(right)
	lines := make([]string, 0, h)
	lines = append(
		lines,
		edge(
			"╭─",
		)+Ink(
			titleColor,
		).Bold(true).
			Render(Chrome(left))+
			edge(
				strings.Repeat("─", max(0, gap)),
			)+Muted(
			right,
		)+edge(
			"─╮",
		),
	)
	side := edge("│")
	for _, line := range strings.Split(Frame(body, w-2, h-2), "\n") {
		lines = append(lines, side+line+side)
	}
	lines = append(lines, edge("╰"+strings.Repeat("─", w-2)+"╯"))
	return strings.Join(lines, "\n")
}

// Plain reports whether line art and icons should use ASCII cells.
func Plain() bool { return glyphs == "plain" }
