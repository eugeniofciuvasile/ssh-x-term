package theme

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/rivo/uniseg"
)

func TestPanelGlyphWidths(t *testing.T) {
	old := glyphs
	defer func() { glyphs = old }()
	for _, mode := range []string{"safe", "plain"} {
		glyphs = mode
		for _, label := range []string{
			"☁️  Cloud",
			"⚙️  Tool",
			"🛡️  Shield",
			"👨‍💻  App",
			"🇨🇭  Test",
			"👩🏿‍💻  Dev",
			"東京",
			"e\u0301",
			"\x1b[31mred\x1b[0m",
		} {
			s := Label(label)
			if strings.ContainsAny(s, "\ufe0f\u200d\x1b") {
				t.Fatalf("unsafe cluster %q", s)
			}
			if mode == "plain" && strings.IndexFunc(s, func(r rune) bool { return r > 127 }) >= 0 {
				t.Fatal("expected ASCII")
			}
			for _, width := range []int{8, 31, 53, 79, 118} {
				v := Panel(width, 5, label, "right", s, true)
				for _, row := range strings.Split(v, "\n") {
					text := ansi.Strip(row)
					if lipgloss.Width(row) != width || uniseg.StringWidth(text) != width {
						t.Fatalf("bad width: %d %q", width, text)
					}
				}
			}
		}
	}
	glyphs = "unicode"
	if Label("☁️") != "☁️" {
		t.Fatal("original presentation lost")
	}
}
