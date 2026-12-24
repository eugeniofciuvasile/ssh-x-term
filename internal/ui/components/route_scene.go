package components

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

type machine int

const (
	workstation machine = iota
	serverRack
	service
)

type routeNode struct {
	role, name, endpoint string
	color                lipgloss.Color
	icon                 machine
}

// Each SSH forward has one SSH leg and one TCP leg. For reverse forwarding
// the SSH server listens and the workstation opens the target connection.
func routeNodes(
	kind config.TunnelType,
	gateway routeHost,
	bind, target string,
) ([3]routeNode, [2]string) {
	server := address(gateway.host, gateway.port)
	nodes := [3]routeNode{
		{"FROM", "This computer", bind, theme.P.Accent, workstation},
		{"VIA", gateway.name, server, theme.P.Link, serverRack},
		{"TO", "Service", target, theme.P.Gold, service},
	}
	switch kind {
	case config.TunnelTypeRemote:
		nodes[0].name, nodes[0].icon = gateway.name, serverRack
		nodes[1].name, nodes[1].icon = "This computer", workstation
		nodes[1].endpoint = "SSH client"
		if strings.HasPrefix(target, "127.0.0.1:") || strings.HasPrefix(target, "[::1]:") {
			nodes[2].name = "Local service"
		}
	case config.TunnelTypeDynamic:
		nodes[0].name = "SOCKS5 listener"
		nodes[2].name, nodes[2].endpoint = "Destination", "Chosen by client"
	default:
		if strings.HasPrefix(target, "127.0.0.1:") || strings.HasPrefix(target, "[::1]:") {
			nodes[2].name = "Gateway service"
		}
	}
	return nodes, [2]string{"SSH", "TCP"}
}

// The front, top and right faces use progressively denser terminal cells.
// Keep a seven-bit version for terminals with ambiguous block widths.
var sprites = [3][6]string{
	{
		"   ▄▄▄▄▄▄▄▄▄▄▄▄ ",
		"  ▐▛▀▀▀▀▀▀▀▀▀▜▌▓",
		"  ▐▌  >_     ▐▌▓",
		"  ▐███████████▌▓",
		"  ▄▄▄▄▄███▄▄▄▄  ",
		" ▀▀▀▀▀▀▀▀▀▀▀▀▀▀ ",
	},
	{
		"     ▄█████████▄",
		"   ▄██████████▓▓",
		"  █ ▪ ▪  ▀▀▀ █▓▓",
		"  █ ▪ ▪  ▀▀▀ █▓▓",
		"  █ ▪ ▪  ▀▀▀ █▓▀",
		"  ▀▀▀▀▀▀▀▀▀▀▀▀  ",
	},
	{
		"    ▄███████▄   ",
		"  ▐██▄▄▄▄▄▄▄██▌ ",
		"  ▐█▀▀▀▀▀▀▀▀▓█▌ ",
		"  ▐█▄▄▄▄▄▄▄▄▓█▌ ",
		"  ▐█▄▄▄▄▄▄▄▄▓█▌ ",
		"    ▀▀▀▀▀▀▀▀▀   ",
	},
}

var asciiSprites = [3][6]string{
	{
		"  ___________  ",
		" |           |]",
		" |  >_       |]",
		" |___________|]",
		"     __|__     ",
		"  /________/   ",
	},
	{
		"    _________  ",
		"   /________/| ",
		"  | o o -- | | ",
		"  | o o -- | | ",
		"  | o o -- | / ",
		"  |________|/  ",
	},
	{
		"   .-------.   ",
		"  (_________)  ",
		"  |         |  ",
		"  |---------|  ",
		"  |---------|  ",
		"  (_________)  ",
	},
}

func centerCell(text string, width int) string {
	text = theme.Clip(theme.Label(text), width)
	left := max(0, (width-lipgloss.Width(text))/2)
	return theme.Fit(strings.Repeat(" ", left)+text, width)
}

// renderRoute draws the planner and live topology from the same three nodes.
// Animation illustrates direction. Only the traffic counters represent I/O.
func renderRoute(nodes [3]routeNode, links [2]string, w, h, frame, selected int) string {
	if w < 84 || h < 9 {
		var rows []string
		for i, n := range nodes {
			line := " " + theme.Fit(n.role, 6) + theme.Label(n.name) + "  " +
				theme.Label(n.endpoint)
			if i == selected {
				line = theme.Selection(line, w)
			} else {
				line = theme.Ink(n.color).Render(line)
			}
			rows = append(rows, line)
		}
		return theme.Frame(strings.Join(rows, "\n"), w, h)
	}
	return routeCity(nodes, links, w, h, frame, selected)
}
