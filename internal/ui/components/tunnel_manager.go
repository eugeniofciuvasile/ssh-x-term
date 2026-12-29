package components

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// TunnelAddRequestMsg requests opening the tunnel creation form.
type TunnelAddRequestMsg struct {
	Plan       bool
	Proxy      bool
	Connection config.SSHConnection
}

// TunnelEditRequestMsg requests opening the tunnel edit form for an existing tunnel.
type TunnelEditRequestMsg struct {
	Connection config.SSHConnection
	Tunnel     config.TunnelConfig
}

// TunnelDeleteRequestMsg requests deleting a tunnel configuration.
type TunnelDeleteRequestMsg struct {
	Connection config.SSHConnection
	TunnelID   string
}

// TunnelToggleMsg requests activating or deactivating a tunnel.
type TunnelToggleMsg struct {
	Connection config.SSHConnection
	Tunnel     config.TunnelConfig
}

// TunnelOpenGraphMsg requests opening the interactive topology diagram view.
type TunnelOpenGraphMsg struct {
	Connection  config.SSHConnection
	SelectedIdx int
}

// TunnelManager provides a TUI view to manage and control tunnels for an SSH connection.
type TunnelManager struct {
	Connection    config.SSHConnection
	Tunnels       []config.TunnelConfig
	selectedIndex int
	frame         int
	width         int
	height        int
	engine        *tunnel.Engine
	confirm       bool
}

// NewTunnelManager creates a new TunnelManager view for the given SSH connection.
func NewTunnelManager(conn config.SSHConnection) *TunnelManager {
	tm := &TunnelManager{
		Connection:    conn,
		Tunnels:       conn.Tunnels,
		selectedIndex: 0,
		width:         80,
		height:        20,
		engine:        tunnel.GetEngine(),
	}

	return tm
}

type managerTick struct{ owner *TunnelManager }

// Init returns the initial Bubble Tea command for this component.
func (tm *TunnelManager) Init() tea.Cmd {
	if len(tm.Tunnels) == 0 {
		return nil
	}
	period := time.Second
	if theme.Motion && tm.sceneHeight() > 0 {
		period = 160 * time.Millisecond
	}
	return tea.Tick(period, func(time.Time) tea.Msg { return managerTick{tm} })
}

// Confirming reports whether the manager is awaiting tunnel removal confirmation.
func (tm *TunnelManager) Confirming() bool { return tm.confirm }

// Select moves the tunnel cursor, clamping it to the available entries.
func (tm *TunnelManager) Select(
	index int,
) {
	tm.selectedIndex = max(0, min(index, len(tm.Tunnels)-1))
}

// SetSize updates the display dimensions and recalculates responsive table column widths.
func (tm *TunnelManager) SetSize(width, height int) {
	tm.width = width
	tm.height = height

}

// SelectedTunnel returns the currently highlighted tunnel configuration, or nil if none exist.
func (tm *TunnelManager) SelectedTunnel() *config.TunnelConfig {
	if len(tm.Tunnels) > 0 && tm.selectedIndex < len(tm.Tunnels) {
		return &tm.Tunnels[tm.selectedIndex]
	}
	return nil
}

// SelectedIndex returns the index of the currently highlighted tunnel.
func (tm *TunnelManager) SelectedIndex() int {
	return tm.selectedIndex
}

// Update handles user key events and window resize messages.
func (tm *TunnelManager) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case managerTick:
		if msg.owner == tm {
			if theme.Motion {
				tm.frame++
			}
			return tm, tm.Init()
		}
		return tm, nil
	case tea.WindowSizeMsg:
		tm.SetSize(msg.Width, msg.Height)
		return tm, nil

	case tea.KeyMsg:
		if tm.confirm {
			tm.confirm = false
			if msg.String() == "y" && tm.SelectedTunnel() != nil {
				request := TunnelDeleteRequestMsg{
					Connection: tm.Connection,
					TunnelID:   tm.SelectedTunnel().ID,
				}
				return tm, func() tea.Msg { return request }
			}
			return tm, nil
		}
		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("up", "k"))):
			if tm.selectedIndex > 0 {
				tm.selectedIndex--
			}
			return tm, nil

		case key.Matches(msg, key.NewBinding(key.WithKeys("down", "j"))):
			if tm.selectedIndex < len(tm.Tunnels)-1 {
				tm.selectedIndex++
			}
			return tm, nil

		case key.Matches(msg, key.NewBinding(key.WithKeys("a", "A", "r"))):
			return tm, func() tea.Msg {
				return TunnelAddRequestMsg{Connection: tm.Connection, Plan: msg.String() == "r"}
			}

		case key.Matches(msg, key.NewBinding(key.WithKeys("e", "E"))):
			if tun := tm.SelectedTunnel(); tun != nil {
				return tm, func() tea.Msg {
					return TunnelEditRequestMsg{Connection: tm.Connection, Tunnel: *tun}
				}
			}

		case key.Matches(msg, key.NewBinding(key.WithKeys("d", "D"))):
			tm.confirm = tm.SelectedTunnel() != nil
			return tm, nil
		case key.Matches(msg, key.NewBinding(key.WithKeys(" ", "enter"))):
			if tun := tm.SelectedTunnel(); tun != nil {
				tunCopy := *tun
				return tm, func() tea.Msg {
					return TunnelToggleMsg{Connection: tm.Connection, Tunnel: tunCopy}
				}
			}

		case key.Matches(msg, key.NewBinding(key.WithKeys("v", "g", "V", "G"))):
			if len(tm.Tunnels) > 0 {
				idx := tm.selectedIndex
				return tm, func() tea.Msg {
					return TunnelOpenGraphMsg{Connection: tm.Connection, SelectedIdx: idx}
				}
			}
		}
	}
	return tm, nil
}

// TunnelChange reports completion of a background tunnel operation.
type TunnelChange struct {
	ID  string
	Err error
}

func address(host string, port int) string {
	if host == "" {
		host = "127.0.0.1"
	}
	return net.JoinHostPort(strings.Trim(host, "[]"), strconv.Itoa(port))
}

func tunnelStatus(rt tunnel.RuntimeInfo) string {
	switch rt.Status {
	case tunnel.StatusRetrying:
		return theme.Ink(theme.P.Gold).Render(retryLabel(rt))
	case tunnel.StatusStarting:
		if rt.Attempt > 0 {
			return theme.Accent(retryLabel(rt))
		}
		return theme.Ink(theme.P.Gold).Render("◌ Starting")
	case tunnel.StatusActive:
		if rt.Paused {
			return theme.Ink(theme.P.Gold).Render("○ Paused")
		}
		return theme.Ink(theme.P.Good).Render("● Listening")
	case tunnel.StatusError:
		return errorStyle.Render("! Failed")
	default:
		return theme.Muted("○ Stopped")
	}
}

func route(t config.TunnelConfig) string {
	target := address(t.TargetHost, t.TargetPort)
	if t.Type == config.TunnelTypeDynamic {
		target = "SOCKS5 · Loopback only"
		if tunnel.ListenerFor("", t).RequiresApproval() {
			target = "SOCKS5 · Exposed bind"
		}
	}
	bind := address(t.BindHost, t.BindPort)
	if t.Type == config.TunnelTypeRemote {
		return theme.Label(target + " ← " + bind)
	}
	return theme.Label(bind + " → " + target)
}

// View renders the current state within the assigned terminal cells.
func (tm *TunnelManager) View() string {
	w, h := tm.width, tm.height
	if len(tm.Tunnels) == 0 {
		return theme.Card(
			w,
			h,
			"Port forwarding",
			"\n"+theme.Muted(
				"No tunnels for this connection.",
			)+"\n\n"+theme.Accent(
				"r",
			)+"  Plan a route from saved hosts\n"+theme.Accent("a")+"  Configure manually",
		)
	}
	t := tm.SelectedTunnel()
	if tm.confirm {
		return theme.Card(
			w,
			h,
			"Remove tunnel?",
			theme.Text(
				theme.Label(t.Name),
			)+"\n"+route(
				*t,
			)+"\n\n"+errorStyle.Render(
				"y  Stop and remove",
			)+"   Esc  Keep",
		)
	}
	visible := max(1, h-6-tm.sceneHeight())
	start := min(max(0, tm.selectedIndex-visible/2), max(0, len(tm.Tunnels)-visible))
	nameW := min(36, max(10, (w-28)/3))
	routeW := max(0, w-nameW-26)
	header := "   " + theme.Fit(
		"TUNNEL",
		nameW,
	) + theme.Fit(
		"TYPE",
		10,
	) + theme.Fit(
		"REQUEST PATH",
		routeW,
	) + "STATE"
	rows := []string{}
	if height := tm.sceneHeight(); height > 0 {
		rows = append(rows, tm.preview(*t, height))
	}
	rows = append(rows,
		theme.Between(
			" "+theme.Accent("Port forwarding"),
			theme.Muted(fmt.Sprintf("%d / %d  ", tm.selectedIndex+1, len(tm.Tunnels))),
			w,
		),
		theme.Bar(header, w),
	)
	for i := start; i < min(start+visible, len(tm.Tunnels)); i++ {
		tun := tm.Tunnels[i]
		runtime := tm.engine.GetRuntimeInfo(tm.Connection.TunnelKey(tun.ID))
		line := theme.Fit(theme.Label(tun.Name), nameW-1) + " " + theme.Fit(string(tun.Type), 10)
		if routeW > 0 {
			line += theme.Fit(route(tun), routeW-1) + " "
		}
		if i == tm.selectedIndex {
			line = theme.Selection("›  "+line, w-13)
		} else {
			line = theme.Text("   " + line)
		}
		rows = append(rows, line+tunnelStatus(runtime))
	}
	rt := tm.engine.GetRuntimeInfo(tm.Connection.TunnelKey(t.ID))
	foot := theme.CountLabel(int(rt.ActiveConns), "client", "clients") +
		"    Forward " + formatBytes(rt.BytesIn) + "    Reply " + formatBytes(rt.BytesOut)
	if t.Type == config.TunnelTypeDynamic {
		foot += "    " + t.ClientLimitLabel()
		if t.ProxyRef != "" {
			foot += "    Password required"
		}
	}
	if t.Reconnect {
		foot += "    Reconnect"
	}
	if t.AutoStart {
		foot += "    Auto-start"
	}
	status := theme.Muted(" " + foot)
	if warning := sharedListener(tm.Tunnels, tm.selectedIndex); warning != "" {
		status = theme.Ink(theme.P.Gold).Render(" ! " + warning)
	}
	if rt.Recovering() {
		status = theme.Ink(theme.P.Gold).Render(" " + recoveryDetail(rt))
	}
	if rt.LastError != "" {
		status = errorStyle.Render(" " + theme.Label(rt.LastError))
	}
	body := theme.Frame(strings.Join(rows, "\n"), w, h-4)
	footer := []string{theme.Rule(w), " " + theme.Accent(route(*t)), status,
		theme.Muted(" g   View route and live counters")}
	return theme.Frame(body+"\n"+strings.Join(footer, "\n"), w, h)
}

func (tm *TunnelManager) sceneHeight() int {
	if tm.width < 74 || tm.height < 22 {
		return 0
	}
	if !modelView() {
		return min(iconSceneHeight+2, tm.height-11)
	}
	return min(21, tm.height-11)
}

func (tm *TunnelManager) preview(t config.TunnelConfig, height int) string {
	nodes, links := routeNodes(t.Type, routeProfile(tm.Connection, nil),
		address(t.BindHost, t.BindPort), address(t.TargetHost, t.TargetPort))
	rt := tm.engine.GetRuntimeInfo(tm.Connection.TunnelKey(t.ID))
	art := renderScene(nodes, links, tm.width-2, height-2, tm.frame, -1, rt.Rate)
	title := "Route preview"
	if rt.Status == tunnel.StatusActive {
		title = "Live route"
	}
	return theme.Panel(tm.width, height, title+" · "+theme.Label(t.Name),
		routeLegend(t.Type), art, false)
}

// retryLabel fits the status column even at the maximum backoff.
func retryLabel(rt tunnel.RuntimeInfo) string {
	if rt.Status == tunnel.StatusStarting {
		return fmt.Sprintf("Retry %d/%d", rt.Attempt, tunnel.RetryLimit)
	}
	seconds := max(0, int((time.Until(rt.RetryAt)+time.Second-1)/time.Second))
	return fmt.Sprintf("%d/%d in %ds", rt.Attempt, tunnel.RetryLimit, seconds)
}

func recoveryDetail(rt tunnel.RuntimeInfo) string {
	if rt.Status == tunnel.StatusStarting {
		return retryLabel(rt) + " · Connecting"
	}
	return "Retry " + retryLabel(rt) + " · Clients must reconnect"
}
