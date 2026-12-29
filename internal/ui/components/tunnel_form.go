package components

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// TunnelForm is a form for adding or editing a tunnel configuration.
type TunnelForm struct {
	access       proxyDraft
	editor       *accessEditor
	removeAuth   bool
	hosts        []routeHost
	savedPorts   map[int][]tunnel.Binding
	gateway      routeHost
	picker       *routePicker
	customTarget bool
	Connection   config.SSHConnection
	editing      bool
	tunnel       config.TunnelConfig
	inputs       []textinput.Model
	focusIndex   int
	tunnelType   config.TunnelType
	autoStart    bool
	reconnect    bool
	submitted    bool
	canceled     bool
	errorMessage string
	portStatus   string
	width        int
	height       int
}

// NewTunnelForm initializes a new tunnel form.
func NewTunnelForm(conn config.SSHConnection, existing *config.TunnelConfig) *TunnelForm {
	editing := existing != nil
	var tun config.TunnelConfig
	if editing {
		tun = *existing
	} else {
		tun = config.TunnelConfig{
			BindHost:   "127.0.0.1",
			BindPort:   tunnel.FindNextAvailablePort("127.0.0.1", 8080),
			Type:       config.TunnelTypeLocal,
			TargetHost: "127.0.0.1",
			TargetPort: 8080,
			Enabled:    true,
			AutoStart:  false,
		}
	}

	f := newTunnelForm(conn, tun, editing)
	f.updatePortStatus()
	return f
}

// DuplicateTunnel prepares an independent, stopped loopback draft. A new
// listener must supply its own port and any required proxy password.
func DuplicateTunnel(c config.SSHConnection, t config.TunnelConfig) *TunnelForm {
	t.ID, t.ProxyRef, t.BindHost, t.BindPort = "", "", "127.0.0.1", 0
	t.AutoStart, t.Reconnect = false, false
	t.Name += " copy"
	f := newTunnelForm(c, t, false)
	if t.Type == config.TunnelTypeDynamic {
		f.access.limit = t.MaxClients
	}
	f.focusIndex = 2
	f.updateFocus()
	return f
}

func newTunnelForm(conn config.SSHConnection, tun config.TunnelConfig, editing bool) *TunnelForm {
	// 0: Name, 1: BindHost, 2: BindPort, 3: TargetHost, 4: TargetPort, 5: Notes
	inputs := make([]textinput.Model, 6)

	initInput := func(i int, placeholder string, width int) {
		inputs[i] = textinput.New()
		inputs[i].Placeholder = placeholder
		inputs[i].Width = width
		inputs[i].Prompt = "> "
		inputs[i].PromptStyle = blurredStyle
		inputs[i].TextStyle = blurredStyle
	}

	initInput(0, "Tunnel Name (e.g. Postgres DB)", 40)
	initInput(1, "Bind Host (default: 127.0.0.1)", 30)
	initInput(2, "Bind Port (e.g. 5432)", 20)
	initInput(3, "Target Host (e.g. 10.0.0.15 or localhost)", 40)
	initInput(4, "Target Port (e.g. 5432)", 20)
	initInput(5, "Optional Notes", 40)

	inputs[0].SetValue(tun.Name)
	inputs[1].SetValue(tun.BindHost)
	if tun.BindPort > 0 {
		inputs[2].SetValue(strconv.Itoa(tun.BindPort))
	}
	inputs[3].SetValue(tun.TargetHost)
	if tun.TargetPort > 0 {
		inputs[4].SetValue(strconv.Itoa(tun.TargetPort))
	}
	inputs[5].SetValue(tun.Notes)

	inputs[0].Focus()
	inputs[0].PromptStyle = focusedStyle
	inputs[0].TextStyle = focusedStyle

	limit := tun.MaxClients
	if !editing || tun.Type != config.TunnelTypeDynamic {
		limit = config.DefaultProxyLimit
	}
	return &TunnelForm{
		access:     proxyDraft{limit: limit, user: tun.ProxyUser},
		gateway:    routeProfile(conn, nil),
		Connection: conn,
		editing:    editing,
		tunnel:     tun,
		inputs:     inputs,
		focusIndex: 0,
		tunnelType: tun.Type,
		autoStart:  tun.AutoStart,
		reconnect:  tun.Reconnect,
		width:      80,
		height:     24,
	}
}

// Init initializes the form inputs and cursor blinking.
func (tf *TunnelForm) Init() tea.Cmd {
	if tf.picker != nil {
		return tf.picker.tick()
	}
	return textinput.Blink
}

// SetSize updates the form display dimensions.
func (tf *TunnelForm) SetSize(width, height int) {
	tf.width = width
	tf.height = height
}

// IsSubmitted reports whether the form was submitted by the user.
func (tf *TunnelForm) IsSubmitted() bool { return tf.submitted }

// IsCanceled reports whether the form was dismissed by the user.
func (tf *TunnelForm) IsCanceled() bool { return tf.canceled }

// Tunnel returns the configured TunnelConfig constructed from form inputs.
func (tf *TunnelForm) Tunnel() config.TunnelConfig {
	bindPort, _ := strconv.Atoi(tf.inputs[2].Value())
	targetPort, _ := strconv.Atoi(tf.inputs[4].Value())
	bindHost := tf.inputs[1].Value()
	if bindHost == "" {
		bindHost = "127.0.0.1"
	}
	targetHost := tf.inputs[3].Value()
	if tf.tunnelType == config.TunnelTypeDynamic {
		targetHost, targetPort = "", 0
	} else if targetHost == "" {
		targetHost = "127.0.0.1"
	}

	id := tf.tunnel.ID
	if id == "" {
		id = fmt.Sprintf("tun_%d", time.Now().UnixNano())
	}

	rule := config.TunnelConfig{
		ID:         id,
		Name:       tf.inputs[0].Value(),
		Type:       tf.tunnelType,
		BindHost:   bindHost,
		BindPort:   bindPort,
		TargetHost: targetHost,
		TargetPort: targetPort,
		AutoStart:  tf.autoStart,
		Reconnect:  tf.reconnect,
		Enabled:    true,
		Notes:      tf.inputs[5].Value(),
	}
	if tf.tunnelType == config.TunnelTypeDynamic {
		rule.MaxClients, rule.ProxyUser = tf.access.limit, tf.access.user
		if rule.ProxyUser == tf.tunnel.ProxyUser {
			rule.ProxyRef = tf.tunnel.ProxyRef
		}
	}
	return rule
}

func (tf *TunnelForm) updatePortStatus() {
	portStr := tf.inputs[2].Value()
	port, err := strconv.Atoi(portStr)
	if err != nil || port <= 0 || port > 65535 {
		tf.portStatus = lipgloss.NewStyle().
			Foreground(colorSubText).
			Render("Enter a valid port (1-65535)")
		return
	}

	host := tf.inputs[1].Value()
	if host == "" || strings.EqualFold(host, "localhost") {
		host = "127.0.0.1"
	}
	binding := tunnel.ListenerFor("", config.TunnelConfig{BindHost: host, BindPort: port})
	if binding.RequiresApproval() {
		tf.portStatus = theme.Ink(theme.P.Gold).Render("Approval required · manual start only")
		return
	}
	if tf.tunnelType == config.TunnelTypeRemote {
		tf.portStatus = theme.Muted("Remote bind checked on activation")
		return
	}
	res := tunnel.CheckLocalPort(host, port)
	if res.Available && tf.tunnelType == config.TunnelTypeDynamic && tf.sharedPort(binding, port) {
		tf.portStatus = theme.Ink(theme.P.Gold).Render("Port shared · run one route at a time")
	} else if res.Available {
		tf.portStatus = lipgloss.NewStyle().
			Foreground(theme.P.Good).
			Render(fmt.Sprintf("✓ Port %d is available", port))
	} else if tf.tunnelType == config.TunnelTypeDynamic {
		tf.portStatus = errorStyle.Render("Port unavailable · choose another bind port")
	} else if isPortInUseError(res.Error) {
		next := tunnel.FindNextAvailablePort(host, port+1)
		tf.portStatus = lipgloss.NewStyle().
			Foreground(colorError).
			Render(fmt.Sprintf("⚠ Port %d is in use! Next free: %d", port, next))
	} else {
		tf.portStatus = lipgloss.NewStyle().
			Foreground(colorError).
			Render("Cannot bind to this host")
	}
}

func isPortInUseError(err error) bool {
	return err != nil && strings.Contains(strings.ToLower(err.Error()), "address already in use")
}

// Update handles user key input, cycling options, and form submission.
func (tf *TunnelForm) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, resize := msg.(tea.WindowSizeMsg); !resize {
		if tf.editor != nil {
			return tf, tf.updateAccess(msg)
		}
		if tf.removeAuth {
			if k, ok := msg.(tea.KeyMsg); ok && !k.Paste {
				switch k.String() {
				case "esc", "ctrl+c", "n":
					tf.removeAuth = false
				case "Y":
					if tf.accessDialog().Fits() {
						tf.removeAuth = false
						tf.submitted = true
					}
				}
			}
			return tf, nil
		}
	}
	switch msg := msg.(type) {
	case routePulse:
		if tf.picker != nil && tf.picker == msg.owner {
			tf.picker.frame++
			return tf, tf.picker.tick()
		}
		return tf, nil
	case tea.WindowSizeMsg:
		tf.SetSize(msg.Width, msg.Height)
		return tf, nil

	case tea.KeyMsg:
		if tf.picker != nil {
			tf.routeKey(msg)
			return tf, nil
		}
		switch msg.String() {
		case "ctrl+r":
			tf.OpenRoutePicker()
			return tf, tf.picker.tick()
		case "ctrl+k":
			if tf.tunnelType == config.TunnelTypeDynamic {
				tf.editor = newAccessEditor(tf.access)
				return tf, textinput.Blink
			}
			return tf, nil
		case "ctrl+s":
			tf.submitTunnel()
			return tf, nil
		case "esc":
			tf.canceled = true
			return tf, nil

		case "ctrl+t":
			tf.autoStart, tf.reconnect = false, false
			tf.inputs[1].SetValue("127.0.0.1")
			// Cycle tunnel type: Local -> Remote -> Dynamic -> Local
			switch tf.tunnelType {
			case config.TunnelTypeLocal:
				tf.tunnelType = config.TunnelTypeRemote
			case config.TunnelTypeRemote:
				tf.tunnelType = config.TunnelTypeDynamic
				if tf.focusIndex == 3 || tf.focusIndex == 4 {
					tf.focusIndex = 5
					tf.updateFocus()
				}
			case config.TunnelTypeDynamic:
				tf.tunnelType = config.TunnelTypeLocal
			}
			tf.updatePortStatus()
			return tf, nil

		case "ctrl+e":
			tf.reconnect = !tf.reconnect
			tf.errorMessage = ""
			return tf, nil
		case "ctrl+a":
			// Toggle auto-start
			tf.autoStart = !tf.autoStart
			return tf, nil

		case "tab", "down", "shift+tab", "up":
			step := 1
			if msg.String() == "shift+tab" || msg.String() == "up" {
				step = -1
			}
			tf.focusIndex = (tf.focusIndex + step + len(tf.inputs) + 1) % (len(tf.inputs) + 1)
			if tf.tunnelType == config.TunnelTypeDynamic &&
				(tf.focusIndex == 3 || tf.focusIndex == 4) {
				tf.focusIndex += 2 * step
			}
			tf.updateFocus()
			return tf, nil
		case "enter":
			// Only the Save button submits on Enter. Ctrl+S works from any field.
			if tf.focusIndex == len(tf.inputs) {
				tf.submitTunnel()
				return tf, nil
			}
			// Move to next field
			return tf.Update(tea.KeyMsg{Type: tea.KeyTab})
		}
	}

	// Update the focused textinput
	if tf.focusIndex < len(tf.inputs) {
		var cmd tea.Cmd
		tf.inputs[tf.focusIndex], cmd = tf.inputs[tf.focusIndex].Update(msg)
		if tf.focusIndex == 1 || tf.focusIndex == 2 {
			tf.updatePortStatus()
		}
		return tf, cmd
	}

	return tf, nil
}

func (tf *TunnelForm) updateFocus() {
	for i := range tf.inputs {
		if i == tf.focusIndex {
			tf.inputs[i].Focus()
			tf.inputs[i].PromptStyle = focusedStyle
			tf.inputs[i].TextStyle = focusedStyle
		} else {
			tf.inputs[i].Blur()
			tf.inputs[i].PromptStyle = blurredStyle
			tf.inputs[i].TextStyle = blurredStyle
		}
	}
}

func (tf *TunnelForm) validate() error {
	if strings.TrimSpace(tf.inputs[0].Value()) == "" {
		return fmt.Errorf("tunnel name is required")
	}

	bindPort, err := strconv.Atoi(tf.inputs[2].Value())
	if err != nil || bindPort <= 0 || bindPort > 65535 {
		return fmt.Errorf("invalid bind port number (1-65535)")
	}

	bind := tunnel.ListenerFor("", config.TunnelConfig{BindHost: tf.inputs[1].Value()})
	if tf.reconnect && bind.RequiresApproval() {
		return fmt.Errorf("disable recovery with Ctrl+E or use a loopback listener")
	}
	if tf.autoStart && bind.RequiresApproval() {
		return fmt.Errorf("disable auto-start with Ctrl+A or use a loopback listener")
	}
	if tf.tunnelType == config.TunnelTypeDynamic && tf.access.user != "" &&
		tf.access.password == "" && tf.tunnel.ProxyRef == "" {
		return fmt.Errorf("set a new proxy password with Ctrl+K")
	}
	if tf.tunnelType != config.TunnelTypeDynamic {
		if tf.customTarget && strings.TrimSpace(tf.inputs[3].Value()) == "" {
			return fmt.Errorf("enter a target address")
		}
		targetPort, err := strconv.Atoi(tf.inputs[4].Value())
		if err != nil || targetPort <= 0 || targetPort > 65535 {
			return fmt.Errorf("invalid target port number (1-65535)")
		}
	}

	return nil
}

func (tf *TunnelForm) bindAddress() string {
	return tf.inputAddress(tf.inputs[1].Value(), 2)
}

func (tf *TunnelForm) targetAddress(host string) string {
	if host == "" {
		return "Custom address"
	}
	return tf.inputAddress(host, 4)
}

func (tf *TunnelForm) inputAddress(host string, index int) string {
	port, err := strconv.Atoi(tf.inputs[index].Value())
	if err != nil {
		return "Set port"
	}
	return address(host, port)
}

// View renders the route planner or the tunnel details awaiting confirmation.
func (tf *TunnelForm) View() string {
	if tf.editor != nil || tf.removeAuth {
		d := tf.accessDialog()
		if !d.Fits() {
			return theme.ResizeDialog(tf.width, tf.height)
		}
		return d.View()
	}
	if tf.picker != nil {
		return tf.routeView()
	}
	w := min(64, tf.width-6)
	title := "New tunnel"
	if tf.editing {
		title = "Edit tunnel"
	}
	field := func(i int, label string) string {
		return formField(w, label, tf.inputs[i], tf.focusIndex == i)
	}
	rows := []string{
		field(0, "Name"),
		"",
		theme.Chip(strings.ToUpper(string(tf.tunnelType))) + "  " +
			theme.Muted("Ctrl+T Type   Ctrl+R Plan route"),
		"",
		field(1, "Bind host"),
		field(2, "Bind port"),
		"  " + tf.portStatus,
	}
	if tf.tunnelType == config.TunnelTypeDynamic {
		scope := "Loopback only"
		binding := tunnel.ListenerFor("", config.TunnelConfig{BindHost: tf.inputs[1].Value()})
		if binding.RequiresApproval() {
			scope = "Exposed bind"
		}
		mode := "No client authentication"
		if tf.access.user != "" {
			mode = "Password required"
		}
		rows[3] = theme.Ink(theme.P.Gold).Render("SOCKS5 · " + mode + " · " + scope)
		limit := "Unlimited clients"
		if tf.access.limit > 0 {
			limit = fmt.Sprintf("Client limit %d", tf.access.limit)
		}
		rows = append(rows, theme.Accent("  Ctrl+K  Access")+"   "+theme.Muted(limit))
	} else {
		rows = append(rows, field(3, "Target host"), field(4, "Target port"))
	}
	rows = append(rows, field(5, "Notes"), "")
	auto := "[ ]"
	if tf.autoStart {
		auto = "[✓]"
	}
	button := blurredButton
	if tf.focusIndex == len(tf.inputs) {
		button = focusedButton
	}
	recoverMark := "[ ]"
	if tf.reconnect {
		recoverMark = "[✓]"
	}
	rows = append(rows, theme.Accent(auto)+" Auto-start   "+theme.Muted("Ctrl+A"),
		theme.Accent(recoverMark)+" Reconnect    "+theme.Muted("Ctrl+E · after SSH loss"),
		"", button)
	return formCard(
		tf.width,
		tf.height,
		title+"   /   "+theme.Label(tf.gateway.name),
		rows,
		tf.errorMessage,
	)
}
