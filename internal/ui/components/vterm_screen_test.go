package components

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestTerminalScreenScroll(t *testing.T) {
	for _, test := range []struct {
		name, command, want string
	}{
		{"scroll up", "S", "BC "}, {"scroll down", "T", " AB"},
		{"two lines", "2T", "  A"}, {"whole screen", "9999S", "   "},
		{"insert at cursor", "L", "A B"}, {"delete at cursor", "M", "AC "},
	} {
		t.Run(test.name, func(t *testing.T) {
			vt := NewVTerminal(6, 3)
			vt.Write([]byte("A\r\nB\r\nC\x1b[2;3H\x1b[" + test.command))
			if x, y := vt.GetCursorPosition(); x != 2 || y != 1 {
				t.Fatal("cursor moved", x, y)
			}
			for i, row := range vt.buffer {
				if row[0].char != rune(test.want[i]) {
					t.Fatalf("row %d: %q", i, row[0].char)
				}
			}
		})
	}
}

func TestTerminalEditsAndHistory(t *testing.T) {
	vt := NewVTerminal(8, 2)
	vt.Write([]byte("first\r\nsecond\r\nABCD\x1b[2;2H\x1b[@X"))
	if !strings.Contains(ansi.Strip(vt.Render()), "AXBCD") {
		t.Fatal("insert failed")
	}
	vt.Write([]byte("\x1b[P\x1b[?25l"))
	if got := vt.Render(); !strings.Contains(ansi.Strip(got), "AXCD") ||
		strings.Contains(got, "\x1b[7m") {
		t.Fatal("delete or hide cursor failed", got)
	}
	vt.Write([]byte("\x1b[3J"))
	if len(vt.scrollback) != 0 || !strings.Contains(ansi.Strip(vt.Render()), "AXCD") {
		t.Fatal("history clear damaged screen")
	}
	vt.Write([]byte("\x1b[2JZ"))
	if x, y := vt.GetCursorPosition(); x != 3 || y != 1 {
		t.Fatal("clear moved cursor", x, y)
	}
	vt.Write([]byte("\x1b[Htest\x1b[H\x1bM"))
	if vt.buffer[0][0].char != ' ' || vt.buffer[1][0].char != 't' {
		t.Fatal("reverse index failed")
	}
}

func TestTerminalRGB(t *testing.T) {
	vt := NewVTerminal(32, 3)
	vt.Write([]byte("\x1b[38;2;85;230;193;48;2;0;0;0mAtlas\x1b[0m normal"))
	if got := vt.Render(); !strings.Contains(got, "\x1b[38;2;85;230;193;48;2;0;0;0mAtlas\x1b[0m") {
		t.Fatalf("lost RGB colors: %q", got)
	}
	vt.Write([]byte("\x1b[38;2;255;1mtest"))
	if vt.attrs != vt.defaultAttrs {
		t.Fatal("incomplete color changed the style")
	}
}
