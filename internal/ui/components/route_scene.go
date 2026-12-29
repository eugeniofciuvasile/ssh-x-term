package components

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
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
	loopback := strings.HasPrefix(target, "127.0.0.1:") || strings.HasPrefix(target, "[::1]:")
	if kind == config.TunnelTypeRemote {
		label := "Service"
		if loopback {
			label = "Local service"
		}
		return [3]routeNode{
			{"SERVICE", label, target, theme.P.Gold, service},
			{"VIA", "This computer", "SSH client", theme.P.Link, workstation},
			{"REMOTE LISTENER", gateway.name, bind, theme.P.Accent, serverRack},
		}, [2]string{"TCP", "SSH"}
	}

	server := address(gateway.host, gateway.port)
	nodes := [3]routeNode{
		{"LOCAL LISTENER", "This computer", bind, theme.P.Accent, workstation},
		{"SSH GATEWAY", gateway.name, server, theme.P.Link, serverRack},
		{"SERVICE", "Service", target, theme.P.Gold, service},
	}
	if kind == config.TunnelTypeDynamic {
		nodes[0].name = "SOCKS5 listener"
		nodes[2].name, nodes[2].endpoint = "Destination", "Chosen by client"
	} else if loopback {
		nodes[2].name = "Gateway service"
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

// renderRoute draws the planner without suggesting that a listener is active.
func renderRoute(nodes [3]routeNode, links [2]string, w, h, frame, selected int) string {
	return renderScene(nodes, links, w, h, frame, selected, tunnel.RateSample{})
}

func renderScene(
	nodes [3]routeNode, links [2]string, w, h, frame, selected int, rate tunnel.RateSample,
) string {
	if w < 84 || h < 9 {
		var rows []string
		for i, n := range nodes {
			role := strings.TrimPrefix(strings.TrimPrefix(n.role, "LOCAL "), "REMOTE ")
			role = strings.TrimPrefix(role, "SSH ")
			name := theme.Label(n.name)
			endpoint := theme.Label(n.endpoint)
			line := " " + theme.Fit(role, 9) + theme.Between(name, endpoint+" ", w-10)
			if i == selected {
				line = theme.Selection(line, w)
			} else {
				line = theme.Ink(n.color).Render(line)
			}
			rows = append(rows, line)
		}
		return theme.Frame(strings.Join(rows, "\n"), w, h)
	}
	return routeCity(nodes, links, w, h, frame, selected, rate)
}
