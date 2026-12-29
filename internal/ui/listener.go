package ui

import (
	"errors"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ssh"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// Keep only the reviewed definition and identity here. Fetch credentials
// from the current provider's snapshot only when the operator confirms.
type listenerPrompt struct {
	restart              time.Time
	key, gateway, server string
	rule                 config.TunnelConfig
}

func (m *Model) requestToggle(c config.SSHConnection, t config.TunnelConfig) tea.Cmd {
	key := c.TunnelKey(t.ID)
	engine := tunnel.GetEngine()
	state := engine.GetRuntimeInfo(key).Status
	if state.Busy() {
		// A stop must never turn into a start if the listener exits in between.
		return func() tea.Msg {
			return components.TunnelChange{ID: key, Err: engine.StopTunnel(key)}
		}
	}
	if tunnel.ListenerFor(c.Host, t).RequiresApproval() {
		m.alerts.popup = nil
		m.listenerPrompt = &listenerPrompt{key: key, server: c.Host, gateway: c.Name, rule: t}
		return nil
	}
	return m.startTunnel(c, t, tunnel.LoopbackOnly)
}

func (m *Model) startTunnel(
	c config.SSHConnection,
	t config.TunnelConfig,
	p tunnel.StartPolicy,
) tea.Cmd {
	var owner any
	switch m.state {
	case StateTunnelOverview:
		owner = m.dashboard
	case StateTunnelManager:
		owner = m.tunnelManager
	case StateTunnelGraph:
		owner = m.tunnelGraph
	default:
		return m.startRoute(c, t, p, nil)
	}
	return m.startRoute(c, t, p, m.promptFor(owner))
}

func (m *Model) startRoute(
	c config.SSHConnection,
	t config.TunnelConfig,
	p tunnel.StartPolicy,
	prompt ssh.Prompt,
) tea.Cmd {
	ctx := m.lifetime
	options := tunnel.StartOptions{
		Prompt: prompt, Store: m.storageBackend, Events: m.recoveryEvents,
	}
	return func() tea.Msg {
		err := tunnel.GetEngine().StartTunnelWithOptions(ctx, c, t, p, options)
		return components.TunnelChange{ID: c.TunnelKey(t.ID), Err: err}
	}
}

func (p *listenerPrompt) body(w int) string {
	side := "This computer"
	if p.rule.Type == config.TunnelTypeRemote {
		side = p.gateway + " (SSH server)"
	}
	endpoint := tunnel.ListenerFor(p.server, p.rule).Address()
	target := fmt.Sprintf("%s · port %d", p.rule.TargetHost, p.rule.TargetPort)
	if p.rule.TargetHost == "" {
		target = fmt.Sprintf("127.0.0.1 · port %d", p.rule.TargetPort)
	}
	warning := "Other devices may be able to connect. Start once?"
	if p.rule.Type == config.TunnelTypeDynamic {
		target = "SOCKS5 · clients select destinations · " + p.rule.ClientLimitLabel()
		if p.rule.ProxyRef != "" {
			warning = "Password required. SOCKS5 sends credentials in cleartext to this " +
				"listener. Use a trusted network only. Start once?"
		} else {
			warning = "No client authentication. Anyone who can reach this port can " +
				"request TCP connections through your gateway. Start once?"
		}
	}
	if !p.restart.IsZero() {
		target = "Configured service"
		if p.rule.Type == config.TunnelTypeDynamic {
			target = "SOCKS5"
		}
		warning = "Restart this listener? All connected clients will disconnect."
	}
	rows := []string{
		"Tunnel    " + p.rule.Name + " · " + string(p.rule.Type),
		"Listener  " + side,
		"Bind      " + endpoint,
		"Gateway   " + p.server,
		"Service   " + target,
		"",
		warning,
	}
	for i, row := range rows {
		rows[i] = ansi.Wrap(theme.Label(row), max(1, min(64, w-6)), "")
	}
	return strings.Join(rows, "\n")
}

func (p *listenerPrompt) fits(w, h int) bool {
	return w >= 32 && lipgloss.Height(p.body(w))+4 <= h
}

func (p *listenerPrompt) view(w, h int) string {
	body := p.body(w)
	if !p.fits(w, h) {
		body = "Enlarge the terminal to review. Esc cancels."
	}
	title := "Review network access"
	if !p.restart.IsZero() {
		title = "Restart listener?"
	}
	return theme.Card(w, h, title, body)
}

func (m *Model) listenerKey(k tea.KeyMsg) tea.Cmd {
	p := m.listenerPrompt
	switch k.String() {
	case "esc", "n", "ctrl+c":
		m.listenerPrompt = nil
	case "y":
		if k.Paste || !p.fits(m.width, m.height-2) {
			return nil
		}
		m.listenerPrompt = nil
		for _, c := range m.connectionList.Connections {
			if c.TunnelKey(p.rule.ID) != p.key || c.Host != p.server || c.Name != p.gateway {
				continue
			}
			for _, current := range c.Tunnels {
				if current == p.rule {
					if !p.restart.IsZero() {
						return m.restartListener(c, current, p)
					}
					return m.startTunnel(c, current, tunnel.ApprovedOnce)
				}
			}
		}
		m.problem("Tunnels", "The route changed. Review it again before starting.")
	}
	return nil
}

func (m *Model) selectedRecoveryKey() string {
	switch m.state {
	case StateTunnelOverview:
		if m.dashboard != nil {
			return m.dashboard.SelectedKey()
		}
	case StateTunnelManager:
		if m.tunnelManager != nil && !m.tunnelManager.Confirming() {
			if t := m.tunnelManager.SelectedTunnel(); t != nil {
				return m.tunnelManager.Connection.TunnelKey(t.ID)
			}
		}
	case StateTunnelGraph:
		if g := m.tunnelGraph; g != nil && len(g.Tunnels) > 0 {
			return g.Connection.TunnelKey(g.Tunnels[g.SelectedIndex()].ID)
		}
	}
	return ""
}

func (m *Model) recoveryHints() []string {
	key := m.selectedRecoveryKey()
	if key == "" {
		return nil
	}
	rt := tunnel.GetEngine().GetRuntimeInfo(key)
	switch {
	case rt.Status == tunnel.StatusRetrying:
		return []string{"Ctrl+R", "Retry now", "Space", "Cancel recovery", "Esc", "Back"}
	case rt.Status == tunnel.StatusStarting && rt.Attempt > 0:
		return []string{"Space", "Cancel recovery", "Esc", "Back"}
	}
	return nil
}

func (m *Model) reviewRestart(c config.SSHConnection, rule config.TunnelConfig) {
	key := c.TunnelKey(rule.ID)
	rt := tunnel.GetEngine().GetRuntimeInfo(key)
	switch {
	case rt.Status != tunnel.StatusActive || rt.Config != rule:
		m.problem("Network", "Select a running listener with unchanged settings.")
	case rt.Paused:
		m.problem("Network", "Resume admission before restarting this proxy.")
	case tunnel.ListenerFor(c.Host, rule).RequiresApproval():
		m.problem("Network", "Stop this shared listener, then start it with a fresh review.")
	default:
		m.alerts.popup = nil
		m.listenerPrompt = &listenerPrompt{
			restart: rt.StartedAt, key: key, rule: rule, server: c.Host, gateway: c.Name,
		}
	}
}

func (m *Model) restartListener(
	c config.SSHConnection, rule config.TunnelConfig, p *listenerPrompt,
) tea.Cmd {
	start := m.startTunnel(c, rule, tunnel.LoopbackOnly)
	return func() tea.Msg {
		if !tunnel.GetEngine().StopForRestart(p.key, p.restart) {
			err := errors.New("listener changed, review again")
			return components.TunnelChange{ID: p.key, Err: err}
		}
		return start()
	}
}
