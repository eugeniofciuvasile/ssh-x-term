package theme

import (
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Palette defines semantic foreground and background colors for the application.
type Palette struct {
	Name                              string
	Accent, Link, Gold, OnAccent      lipgloss.Color
	Text, Muted, Line, Surface, Focus lipgloss.Color
	Error, Good, Canvas               lipgloss.Color
}

func dark(
	name string,
	canvas, surface, focus, line, muted, text, accent, link, gold lipgloss.Color,
) Palette {
	return Palette{
		Name:     name,
		Canvas:   canvas,
		Surface:  surface,
		Focus:    focus,
		Line:     line,
		Muted:    muted,
		Text:     text,
		Accent:   accent,
		Link:     link,
		Gold:     gold,
		OnAccent: "#10131B",
		Error:    "#FF9099",
		Good:     "#80DFAC",
	}
}

func light(
	name string,
	canvas, surface, focus, line, muted, text, accent, link, gold lipgloss.Color,
) Palette {
	return Palette{
		Name:     name,
		Canvas:   canvas,
		Surface:  surface,
		Focus:    focus,
		Line:     line,
		Muted:    muted,
		Text:     text,
		Accent:   accent,
		Link:     link,
		Gold:     gold,
		OnAccent: "#FFFFFF",
		Error:    "#AF343C",
		Good:     "#12633F",
	}
}

var palettes = []Palette{
	dark("Lagoon",
		"#0E1822", "#192634", "#194A50", "#41566A",
		"#9CAFC3", "#E6EEF6", "#55E6C1", "#82B8FF", "#F9C779",
	),
	dark("Dusk",
		"#191624", "#292437", "#493867", "#554967",
		"#B5ABC8", "#F2ECFF", "#C3A6FF", "#78D7F5", "#F2BB82",
	),
	dark("Ember",
		"#201917", "#302622", "#593823", "#634E46",
		"#C4ADA1", "#FAF1E7", "#FFB66C", "#7AD8D0", "#F6D97B",
	),
	light("Paper",
		"#FAFCFE", "#E6EDF4", "#C4E9E3", "#A3B5C9",
		"#495D72", "#162B39", "#006B62", "#255998", "#854D00",
	),
	dark("Glacier",
		"#111B2A", "#1A2C44", "#233F64", "#456389",
		"#A2B8D7", "#EBF4FF", "#8DE3FF", "#B0B5FF", "#F8D181",
	),
	dark("Matcha",
		"#131E18", "#203228", "#304D35", "#49644F",
		"#A6BBA6", "#EAF5DC", "#AAE18A", "#81DCCA", "#F6C779",
	),
	dark("Orchid",
		"#1C1424", "#301C3A", "#542954", "#715077",
		"#C9A6CA", "#FDECF9", "#F19BE0", "#ABBCFF", "#FFD79C",
	),
	dark("Carbon",
		"#101113", "#202226", "#353A42", "#4F535A",
		"#B3B7BF", "#F3F4F6", "#EDF0F4", "#C2D3E5", "#E7D7B5",
	),
	dark("Cobalt",
		"#0B1020", "#162043", "#193E7C", "#344E83",
		"#9EB6E4", "#F1F6FF", "#78AAFF", "#5DE9DF", "#F7C969",
	),
	dark("Cherry",
		"#20131B", "#321E2B", "#5F243B", "#704257",
		"#C5A3B2", "#FFF0F4", "#FF849F", "#E5B9FD", "#FFC691",
	),
	dark("Amber",
		"#1C180E", "#302815", "#50401B", "#705E30",
		"#C9B384", "#FFF3D1", "#FFCD49", "#E5B980", "#FFE592",
	),
	dark("Abyss",
		"#000000", "#111B23", "#003548", "#355161",
		"#A3BBC6", "#E9FBFF", "#36EDFF", "#8CB4FF", "#FFE080",
	),
	dark("Terminal",
		"#081309", "#102613", "#1D4522", "#386440",
		"#93BC92", "#D8FFCD", "#68FC79", "#91D4AA", "#DCEB84",
	),
	dark("Tide",
		"#0F1D24", "#193540", "#244E66", "#426B7C",
		"#A2C2C8", "#E8FAFF", "#5ECAFF", "#6DE6BE", "#FFCA99",
	),
	light("Porcelain",
		"#FFFFFF", "#E9EDF7", "#D9E4FF", "#A6B6D7",
		"#4A5778", "#14234A", "#244CB8", "#006978", "#945600",
	),
	light("Sand",
		"#FFF7E9", "#F2E6CF", "#F6D9AD", "#CBB79B",
		"#695642", "#352918", "#954415", "#11636D", "#855B05",
	),
	light("Mint",
		"#F2FCF6", "#DFF0E5", "#BCE8D2", "#92BAA8",
		"#395D4C", "#102E26", "#006844", "#245D8D", "#835100",
	),
	light("Lilac",
		"#FAF6FF", "#EEE7FA", "#DFD3FC", "#B7A7CF",
		"#57496F", "#29203E", "#6235A6", "#235982", "#88541A",
	),
	light("Rose",
		"#FFF6F6", "#F5E5E7", "#F5CBD2", "#CBA6AA",
		"#714B54", "#401B27", "#A22A51", "#48538F", "#8C530D",
	),
	light("Daybreak",
		"#F7FAFF", "#DFEBF9", "#C1E5F8", "#98B5CC",
		"#3E586D", "#102E44", "#005F89", "#5049A5", "#8D4B03",
	),
}

// P holds the active palette used by the UI thread.
var P = palettes[0]

// Motion enables animation timers when reduced motion is off.
var Motion = true

// Route3D enables projected models in place of the default flat network icons.
var Route3D bool

func init() {
	Configure(
		os.Getenv("SXT_THEME"),
		os.Getenv("SXT_GLYPHS"),
		os.Getenv("SXT_REDUCED_MOTION") == "1",
	)
}

// Lookup returns the index of a named palette, falling back to Lagoon.
func Lookup(name string) int {
	for i, p := range palettes {
		if strings.EqualFold(name, p.Name) {
			return i
		}
	}
	return 0
}

// Count returns the number of built-in palettes.
func Count() int { return len(palettes) }

// At returns a palette by index with wraparound for next and previous navigation.
func At(index int) Palette { return palettes[(index+Count())%Count()] }

// Configure applies the palette, glyph policy and motion preference on the UI thread.
func Configure(name, mode string, reduced bool) {
	P = palettes[Lookup(name)]
	Motion = !reduced
	glyphs = strings.ToLower(mode)
}

// Paint supplies the palette's canvas even when the terminal has a different
// light/dark default. Reapply it after styled spans and reset each line so
// Bubble Tea can redraw individual lines. Shell contents bypass this step.
func Paint(s string) string {
	profile := lipgloss.ColorProfile()
	bg := profile.Color(string(P.Canvas)).Sequence(true)
	fg := profile.Color(string(P.Text)).Sequence(false)
	if bg == "" || fg == "" {
		return s
	}
	base := "\x1b[" + fg + ";" + bg + "m"
	const reset = "\x1b[0m"
	s = strings.ReplaceAll(s, reset, reset+base)
	return base + strings.ReplaceAll(s, "\n", reset+"\n"+base) + reset
}
