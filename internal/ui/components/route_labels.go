package components

import (
	"fmt"
	"net/netip"
	"strings"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// A service is saved by address, without a profile ID or SSH port. Only use
// a display name when the address identifies exactly one loaded profile.
type serviceNames map[string]string

func serviceAddress(host string) string {
	host = strings.Trim(host, "[]")
	if ip, err := netip.ParseAddr(host); err == nil {
		ip = ip.Unmap()
		if ip.IsLoopback() || ip.IsUnspecified() {
			return ""
		}
		return ip.String()
	}
	host = strings.TrimSuffix(strings.ToLower(host), ".")
	if host == "localhost" {
		return ""
	}
	return host
}

func indexServiceNames(hosts []config.SSHConnection) serviceNames {
	names := make(serviceNames)
	for _, c := range hosts {
		host := serviceAddress(c.Host)
		if host == "" {
			continue
		}
		if _, exists := names[host]; exists {
			names[host] = ""
		} else {
			names[host] = theme.Label(c.Name)
		}
	}
	return names
}

// The machine running SXT stays in the middle on remote forwards. Traffic
// enters the remote listener on the right, and replies travel back to it.
func serviceSlot(kind config.TunnelType) int {
	if kind == config.TunnelTypeRemote {
		return 0
	}
	return 2
}

func (names serviceNames) scene(
	gateway routeHost,
	t config.TunnelConfig,
) ([3]routeNode, [2]string) {
	nodes, links := routeNodes(t.Type, gateway, address(t.BindHost, t.BindPort),
		address(t.TargetHost, t.TargetPort))
	name := names[serviceAddress(t.TargetHost)]
	if name != "" && t.Type != config.TunnelTypeDynamic {
		nodes[serviceSlot(t.Type)].name = name
	}
	return nodes, links
}

// monitorScene hides both an inferred service name and its address until
// the operator reveals this route. The planner still shows the full draft.
func (names serviceNames) monitorScene(
	gateway routeHost, t config.TunnelConfig, reveal bool,
) ([3]routeNode, [2]string) {
	nodes, links := names.scene(gateway, t)
	if !reveal && t.Type != config.TunnelTypeDynamic {
		node := &nodes[serviceSlot(t.Type)]
		node.name, node.endpoint = "Hidden", "V to reveal"
	}
	return nodes, links
}

func routeDirections(kind config.TunnelType) (string, string) {
	if kind == config.TunnelTypeRemote {
		return "Requests ←", "Replies →"
	}
	return "Requests →", "Replies ←"
}

func routeLegend(kind config.TunnelType) string {
	requests, replies := routeDirections(kind)
	return requests + "   " + replies
}

// sharedListener warns about duplicate definitions on this SSH profile.
// A saved duplicate alone is not proof of a running listener or a bind error.
func sharedListener(tunnels []config.TunnelConfig, index int) string {
	bind := tunnel.ListenerFor("current", tunnels[index])
	for i, other := range tunnels {
		if i != index && bind.Overlaps(tunnel.ListenerFor("current", other)) {
			return sharedWarning(bind, other.Name)
		}
	}
	return ""
}

func sharedWarning(bind tunnel.Binding, other string) string {
	return fmt.Sprintf("Shared listener %s with %s · run one at a time",
		theme.Label(bind.Address()), theme.Label(other))
}
