package components

import (
	"strconv"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// NewProxyForm prepares a loopback SOCKS5 draft without starting a listener.
// Prefer the conventional port and limit probing to a small loopback range.
func NewProxyForm(
	conn config.SSHConnection,
	hosts []config.SSHConnection,
	tags *config.HostTags,
) *TunnelForm {
	f := newTunnelForm(conn, config.TunnelConfig{
		Type: config.TunnelTypeDynamic, Name: "SOCKS5", BindHost: "127.0.0.1", Enabled: true,
	}, false)
	f.SetRouteHosts(hosts, tags)
	for port := 1080; port < 1096; port++ {
		bind := tunnel.ListenerFor("", config.TunnelConfig{BindPort: port})
		if !f.sharedPort(bind, port) && tunnel.CheckLocalPort("127.0.0.1", port).Available {
			f.inputs[2].SetValue(strconv.Itoa(port))
			break
		}
	}
	f.inputs[2].CursorEnd()
	f.focusIndex = 2
	f.updateFocus()
	if f.inputs[2].Value() == "" {
		f.portStatus = theme.Ink(theme.P.Gold).Render("Ports 1080–1095 busy · enter another port")
	} else {
		f.updatePortStatus()
	}
	return f
}

func (f *TunnelForm) sharedPort(bind tunnel.Binding, port int) bool {
	for _, other := range f.savedPorts[port] {
		if bind.Overlaps(other) {
			return true
		}
	}
	return false
}

// ProxyAddress returns a usable local address only while the selected proxy
// is running with the same binding as the saved definition.
func (tm *TunnelManager) ProxyAddress() (string, bool) {
	rule := tm.SelectedTunnel()
	if rule == nil || rule.Type != config.TunnelTypeDynamic {
		return "", false
	}
	rt := tm.engine.GetRuntimeInfo(tm.Connection.TunnelKey(rule.ID))
	return proxyAddress(*rule, rt)
}

func proxyAddress(saved config.TunnelConfig, rt tunnel.RuntimeInfo) (string, bool) {
	if saved.Type != config.TunnelTypeDynamic || rt.Status != tunnel.StatusActive ||
		rt.Config.Type != config.TunnelTypeDynamic {
		return "", false
	}
	bind := tunnel.ListenerFor("", rt.Config)
	if bind.RequiresApproval() || bind != tunnel.ListenerFor("", saved) {
		return "", false
	}
	return bind.Address(), true
}
