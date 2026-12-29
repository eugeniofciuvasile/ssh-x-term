package components

import (
	"strings"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// Keep the icons on the same cell grid as the panel borders. Each device
// occupies 13 columns and five rows, with a one-cell gutter on either side.
const (
	iconWidth       = 15
	iconHeight      = 5
	iconSceneHeight = iconHeight + 5 // role, two spacer rows, name and endpoint
)

var lineIcons = [machineCount][iconHeight]string{
	workstation: {
		"╭───────────╮",
		"│           │",
		"│   >_      │",
		"╰─────┬─────╯",
		"   ───┴───   ",
	},
	serverRack: {
		"╭───────────╮",
		"│ ●   ───── │",
		"├───────────┤",
		"│ ●   ───── │",
		"╰───────────╯",
	},
	service: {
		"╭───────────╮",
		"│ • • •     │",
		"├───────────┤",
		"│    </>    │",
		"╰───────────╯",
	},
	proxyHub: {
		"       ╭───○ ",
		"╭───╮  │     ",
		"│ ● ├──┤     ",
		"╰───╯  │     ",
		"       ╰───○ ",
	},
}

var asciiIcon = strings.NewReplacer(
	"╭", "+", "╮", "+", "╰", "+", "╯", "+", "├", "+", "┤", "+", "┬", "+", "┴", "+",
	"─", "-", "│", "|", "●", "o", "○", "o", "•", ".",
)

func drawIcon(node routeNode, width, rows int, cursor bool) []string {
	lines := lineIcons[node.icon]
	if node.icon == workstation && !cursor {
		lines[2] = strings.Replace(lines[2], "_", " ", 1)
	}
	out := make([]string, rows)
	blank := strings.Repeat(" ", width)
	style := theme.Ink(node.color)
	ascii := !colorModels()
	for y := range out {
		i := y - rows/2 + iconHeight/2
		if i < 0 || i >= len(lines) {
			out[y] = blank
			continue
		}
		line := lines[i]
		if ascii {
			line = asciiIcon.Replace(line)
		}
		out[y] = style.Render(centerCell(line, width))
	}
	return out
}

// modelView reports whether the terminal can display the optional 3D style.
func modelView() bool { return theme.Route3D && colorModels() }
