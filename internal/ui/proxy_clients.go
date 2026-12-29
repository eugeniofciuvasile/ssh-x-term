package ui

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

type proxyClients struct {
	listener       *tunnel.Proxy
	table          components.ProxyTable
	name, address  string
	policy         string
	paused, reveal bool
	disconnect     uint64
	stop           bool
}

type proxyTick struct{ owner *proxyClients }
type proxyStopped struct{ ok bool }

// selectedProxy resolves the same scoped route key from either entry point.
func (m *Model) selectedProxy() (key, name string) {
	switch m.state {
	case StateTunnelOverview:
		return m.dashboard.SelectedProxy()
	case StateTunnelManager:
		if t := m.tunnelManager.SelectedTunnel(); t != nil && t.Type == config.TunnelTypeDynamic {
			return m.tunnelManager.Connection.TunnelKey(t.ID), t.Name
		}
	}
	return "", ""
}

func (m *Model) openProxyClients() tea.Cmd {
	key, name := m.selectedProxy()
	engine := tunnel.GetEngine()
	if engine.GetRuntimeInfo(key).Recovering() {
		m.problem("Proxy", "Recovery in progress. Reopen Clients when the listener is ready.")
		return nil
	}
	p := engine.Proxy(key)
	if p == nil {
		m.problem("Proxy", "Select a running SOCKS5 listener. Space starts a saved route.")
		return nil
	}
	m.alerts.popup = nil
	m.proxyClients = &proxyClients{listener: p, name: name}
	return m.refreshProxyClients()
}

func (m *Model) refreshProxyClients() tea.Cmd {
	v := m.proxyClients
	s, ok := v.listener.Snapshot(v.reveal)
	if !ok {
		m.proxyClients = nil
		if key, _ := m.selectedProxy(); tunnel.GetEngine().GetRuntimeInfo(key).Recovering() {
			return nil
		}
		m.problem("Proxy", "Listener closed. Reopen Clients on the running proxy.")
		return nil
	}
	v.address, v.paused = s.Address, s.Paused
	v.policy = "No login"
	if s.PasswordRequired {
		v.policy = "Password required"
	}
	v.table.Limit = s.MaxClients
	v.table.Sample(time.Now(), s.Clients)
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return proxyTick{v} })
}

func (v *proxyClients) confirming() bool { return v.stop || v.disconnect != 0 }

func (v *proxyClients) hints() []string {
	if v.confirming() {
		return []string{"Esc", "Cancel", "y", "Confirm"}
	}
	admit, visibility := "Pause new", "Reveal"
	if v.paused {
		admit = "Resume"
	}
	if v.reveal {
		visibility = "Hide"
	}
	return []string{"Esc", "Back", "p", admit, "s", "Sort", "v", visibility, "x", "Disconnect",
		"Space", "Stop", "↑↓", "Select"}
}

func (m *Model) proxyKey(k tea.KeyMsg) tea.Cmd {
	v := m.proxyClients
	if k.Paste {
		return nil
	}
	if v.confirming() {
		switch k.String() {
		case "esc", "n", "ctrl+c":
			v.stop, v.disconnect = false, 0
		case "y":
			if !v.dialog(m.width, m.height-2).Fits() {
				return nil
			}
			if v.stop {
				m.proxyClients = nil
				p := v.listener
				return func() tea.Msg { return proxyStopped{tunnel.GetEngine().StopProxy(p)} }
			}
			if !v.listener.Disconnect(v.disconnect) {
				m.problem("Proxy", "That client has already disconnected.")
			}
			v.disconnect = 0
		}
		return nil
	}
	switch k.String() {
	case "esc", "q", "ctrl+l", "ctrl+c":
		m.proxyClients = nil
	case "up", "k":
		v.table.Move(-1)
	case "down", "j":
		v.table.Move(1)
	case "pgup":
		v.table.Move(-max(1, m.height-14))
	case "pgdown":
		v.table.Move(max(1, m.height-14))
	case "home":
		v.table.Move(-1 << 30)
	case "end":
		v.table.Move(1 << 30)
	case "s":
		v.table.CycleSort()
	case "p":
		if v.listener.SetPaused(!v.paused) {
			v.paused = !v.paused
		}
	case "v":
		v.reveal = !v.reveal
		if v.reveal {
			s, _ := v.listener.Snapshot(true)
			v.table.RevealDestinations(s.Clients)
		} else {
			v.table.HideDestinations()
		}
	case "x":
		v.disconnect = v.table.Selected()
	case " ":
		v.stop = true
	}
	return nil
}

func (v *proxyClients) dialog(w, h int) *theme.Dialog {
	title, action := "Stop SOCKS5 listener?", "Stop listener"
	message := "All clients will disconnect and the listening port will be released."
	if !v.stop {
		title = fmt.Sprintf("Disconnect client #%d?", v.disconnect)
		action = "Disconnect"
		message = "Only this connection will close. Other clients can continue."
	}
	d := theme.NewDialog(w, h, title, "SOCKS5")
	d.Paragraph(v.address+" · "+v.name, theme.Accent)
	d.Row(theme.Rule(d.Width))
	d.Paragraph(message, theme.Text)
	d.Row("")
	d.Buttons("Esc  Cancel", "y  "+action, "y", "esc")
	return d
}

func (v *proxyClients) view(w, h int) string {
	if v.confirming() {
		d := v.dialog(w, h)
		if !d.Fits() {
			return theme.ResizeDialog(w, h)
		}
		return d.View()
	}
	route := v.address
	if v.name != "" && v.name != "dynamicforward "+v.address {
		route += " · " + v.name
	}
	return v.table.View(w, h, v.policy+" · "+route, v.paused, v.reveal)
}
