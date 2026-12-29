package components

import (
	"fmt"
	"strings"
	"time"

	"github.com/atotto/clipboard"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// GraphViewMode selects topology, hexadecimal inspection or text inspection.
type GraphViewMode int

// View modes select the route diagram or a packet inspection format.
const (
	ViewModeTopology GraphViewMode = iota
	ViewModeHexDump
	ViewModeASCII
)

type graphTick struct{ owner *TunnelGraphView }

type resetGraphCopiedMsg struct{}

// TunnelGraphView provides an interactive visual topology diagram and live packet inspector.
type TunnelGraphView struct {
	services     serviceNames
	Connection   config.SSHConnection
	Tunnels      []config.TunnelConfig
	selectedIdx  int
	mode         GraphViewMode
	viewport     viewport.Model
	width        int
	height       int
	finished     bool
	engine       *tunnel.Engine
	paused       bool
	reveal       bool
	captureStart time.Time
	lastPacket   time.Time
	frame        int
	angle        int
	traffic      trafficSeries
	copied       bool
}

// NewTunnelGraphView creates a new interactive topology and packet inspector view.
func NewTunnelGraphView(conn config.SSHConnection, selectedIdx int) *TunnelGraphView {
	if selectedIdx < 0 || selectedIdx >= len(conn.Tunnels) {
		selectedIdx = 0
	}
	vp := viewport.New(84, 12)
	return &TunnelGraphView{
		Connection:  conn,
		Tunnels:     conn.Tunnels,
		selectedIdx: selectedIdx,
		mode:        ViewModeTopology,
		viewport:    vp,
		width:       90,
		angle:       32,
		height:      22,
		engine:      tunnel.GetEngine(),
	}
}

// SetServiceNames supplies display labels without retaining service credentials.
func (tg *TunnelGraphView) SetServiceNames(hosts []config.SSHConnection) {
	tg.services = indexServiceNames(hosts)
}

// CanRotate reports whether the detailed view is showing interactive 3D models.
func (tg *TunnelGraphView) CanRotate() bool {
	return theme.Route3D && tg.mode == ViewModeTopology && colorModels() &&
		tg.width >= 72 && tg.height >= 18
}

// Init starts the live statistics polling ticker.
func (tg *TunnelGraphView) Init() tea.Cmd {
	period := time.Second
	if theme.Motion && !tg.paused {
		period = 120 * time.Millisecond
	}
	return tea.Tick(period, func(time.Time) tea.Msg { return graphTick{tg} })
}

// Update processes key events, live packet updates, and view mode switching.
func (tg *TunnelGraphView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case resetGraphCopiedMsg:
		tg.copied = false
		return tg, nil

	case graphTick:
		if msg.owner != tg {
			return tg, nil
		}
		if theme.Motion && !tg.paused {
			tg.frame++
		}
		if len(tg.Tunnels) == 0 {
			return tg, nil
		}
		id := tg.runtimeKey()
		rt := tg.engine.GetRuntimeInfo(id)
		if rt.Status != tunnel.StatusActive || rt.StartedAt != tg.traffic.start {
			tg.traffic = trafficSeries{}
		}
		if tg.mode != ViewModeTopology &&
			(rt.Status != tunnel.StatusActive || rt.StartedAt != tg.captureStart) {
			tg.StopInspection()
		}
		if tg.mode == ViewModeTopology && !tg.paused {
			tg.engine.MeasureGateway(id)
			tg.traffic.refresh(tg.engine, id, rt, chartWidth(tg.width))
		}
		if tg.mode != ViewModeTopology && !tg.paused {
			pkts := tg.engine.GetRecentPackets(tg.runtimeKey())
			var latest time.Time
			if len(pkts) > 0 {
				latest = pkts[len(pkts)-1].Timestamp
			}
			if !latest.Equal(tg.lastPacket) {
				tg.lastPacket = latest
				tg.updateViewportContent(pkts)
				tg.viewport.GotoBottom()
			}
		}
		return tg, tg.Init()

	case tea.WindowSizeMsg:
		tg.SetSize(msg.Width, msg.Height)
		return tg, nil

	case tea.KeyMsg:
		if msg.Paste {
			return tg, nil
		}
		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("esc", "q", "v", "g"))):
			tg.StopInspection()
			tg.finished = true
			return tg, nil

		case tg.CanRotate() && (msg.String() == "[" || msg.String() == "]"):
			step := 6
			if msg.String() == "[" {
				step = -step
			}
			tg.angle = max(14, min(68, tg.angle+step))
			return tg, nil
		case msg.String() == "V" && tg.mode == ViewModeTopology:
			tg.reveal = !tg.reveal
			return tg, nil

		case key.Matches(msg, key.NewBinding(key.WithKeys("x", "X", "d", "D"))):
			if tg.mode != ViewModeTopology {
				tg.StopInspection()
			} else if len(tg.Tunnels) > 0 {
				tg.captureStart = tg.engine.SetInspection(tg.runtimeKey(), true)
				if !tg.captureStart.IsZero() {
					tg.mode = ViewModeHexDump
					tg.updateViewportContent(nil)
					tg.viewport.GotoBottom()
				}
			}
			return tg, nil

		case key.Matches(msg, key.NewBinding(key.WithKeys("y", "Y", "ctrl+y"))):
			// Copy all raw captured packets (Hex or ASCII) to system clipboard
			if len(tg.Tunnels) > 0 {
				pkts := tg.engine.GetRecentPackets(tg.runtimeKey())
				if len(pkts) > 0 {
					var sb strings.Builder
					for _, p := range pkts {
						timeStr := p.Timestamp.Format("15:04:05.000")
						dirIcon := "──►"
						if p.Direction == tunnel.DirRemoteToLocal {
							dirIcon = "◄──"
						}
						fmt.Fprintf(
							&sb,
							"%s [%s] %s (%d bytes)\n",
							dirIcon,
							timeStr,
							p.Direction,
							p.Length,
						)
						if tg.mode == ViewModeASCII {
							sb.WriteString(formatASCIIStream(p.Data))
						} else {
							sb.WriteString(formatHexDump(p.Data))
						}
						sb.WriteString("\n")
					}
					if err := clipboard.WriteAll(sb.String()); err != nil {
						return tg, func() tea.Msg { return ClipboardErrorMsg{} }
					}
					tg.copied = true
					return tg, func() tea.Msg {
						time.Sleep(2 * time.Second)
						return resetGraphCopiedMsg{}
					}
				}
			}
			return tg, nil

		case key.Matches(msg, key.NewBinding(key.WithKeys("m", "M"))):
			// Cycle inspection mode (Hex Dump <-> ASCII Text)
			if tg.mode == ViewModeHexDump {
				tg.mode = ViewModeASCII
			} else if tg.mode == ViewModeASCII {
				tg.mode = ViewModeHexDump
			}
			if len(tg.Tunnels) > 0 {
				pkts := tg.engine.GetRecentPackets(tg.runtimeKey())
				tg.updateViewportContent(pkts)
			}
			return tg, nil

		case key.Matches(msg, key.NewBinding(key.WithKeys("c", "C"))):
			// Clear capture buffer
			if len(tg.Tunnels) > 0 {
				tg.engine.ClearPackets(tg.runtimeKey())
				tg.updateViewportContent(nil)
			}
			return tg, nil

		case key.Matches(msg, key.NewBinding(key.WithKeys("f", "F"))):
			// Toggle freeze / auto-scroll
			tg.paused = !tg.paused
			return tg, nil

		case key.Matches(msg, key.NewBinding(key.WithKeys("left", "h"))):
			if len(tg.Tunnels) > 0 {
				tg.StopInspection()
				tg.selectedIdx = (tg.selectedIdx - 1 + len(tg.Tunnels)) % len(tg.Tunnels)
				tg.traffic = trafficSeries{}
				tg.reveal = false
			}
			return tg, nil

		case key.Matches(msg, key.NewBinding(key.WithKeys("right", "l", "tab"))):
			if len(tg.Tunnels) > 0 {
				tg.StopInspection()
				tg.selectedIdx = (tg.selectedIdx + 1) % len(tg.Tunnels)
				tg.traffic = trafficSeries{}
				tg.reveal = false
			}
			return tg, nil

		case key.Matches(msg, key.NewBinding(key.WithKeys(" ", "enter"))):
			if len(tg.Tunnels) > 0 && tg.selectedIdx < len(tg.Tunnels) {
				tun := tg.Tunnels[tg.selectedIdx]
				connection := tg.Connection
				return tg, func() tea.Msg {
					return TunnelToggleMsg{Connection: connection, Tunnel: tun}
				}
			}
			return tg, nil
		}

		if tg.mode != ViewModeTopology {
			var cmd tea.Cmd
			tg.viewport, cmd = tg.viewport.Update(msg)
			return tg, cmd
		}
	}
	return tg, nil
}

// SetSize updates dimensions and scales the viewport for the active view mode.
func (tg *TunnelGraphView) SetSize(width, height int) {
	tg.width = width
	tg.height = height

	tg.viewport.Width = max(1, width-2)
	tg.viewport.Height = max(1, height-4)
}

// IsFinished reports whether the user exited the graph view.
func (tg *TunnelGraphView) IsFinished() bool {
	return tg.finished
}

// SelectedIndex returns the currently focused tunnel index.
func (tg *TunnelGraphView) SelectedIndex() int {
	return tg.selectedIdx
}

func (tg *TunnelGraphView) updateViewportContent(pkts []tunnel.TrafficPacket) {
	if len(pkts) == 0 {
		tg.viewport.SetContent(lipgloss.NewStyle().Foreground(colorSubText).Render(
			"\n  Waiting for traffic on this tunnel...\n  Connect your client " +
				"(e.g. VNC, DB, HTTP) to stream raw packets live.\n",
		),
		)
		return
	}

	var sb strings.Builder
	for _, p := range pkts {
		timeStr := p.Timestamp.Format("15:04:05.000")
		dirColor := colorSecondary
		dirIcon := "──►"
		if p.Direction == tunnel.DirRemoteToLocal {
			dirColor = theme.P.Good
			dirIcon = "◄──"
		}

		hdr := lipgloss.NewStyle().Foreground(dirColor).Bold(true).Render(
			fmt.Sprintf("%s [%s] %s (%d bytes)", dirIcon, timeStr, p.Direction, p.Length),
		)
		sb.WriteString(hdr + "\n")

		if tg.mode == ViewModeHexDump {
			sb.WriteString(formatHexDump(p.Data))
		} else {
			sb.WriteString(formatASCIIStream(p.Data))
		}
		sb.WriteString("\n")
	}

	tg.viewport.SetContent(sb.String())
}

func formatHexDump(data []byte) string {
	var sb strings.Builder
	for i := 0; i < len(data); i += 16 {
		// Offset
		fmt.Fprintf(&sb, "  %08x  ", i)

		// Hex bytes
		for j := 0; j < 16; j++ {
			if i+j < len(data) {
				fmt.Fprintf(&sb, "%02x ", data[i+j])
			} else {
				sb.WriteString("   ")
			}
			if j == 7 {
				sb.WriteString(" ")
			}
		}

		// ASCII representation
		sb.WriteString(" |")
		for j := 0; j < 16 && i+j < len(data); j++ {
			b := data[i+j]
			if b >= 32 && b <= 126 {
				sb.WriteByte(b)
			} else {
				sb.WriteByte('.')
			}
		}
		sb.WriteString("|\n")
	}
	return sb.String()
}

func formatASCIIStream(data []byte) string {
	var sb strings.Builder
	sb.WriteString("  ")
	for _, b := range data {
		if b == '\n' {
			sb.WriteString("\n  ")
		} else if b == '\r' {
			continue
		} else if b >= 32 && b <= 126 {
			sb.WriteByte(b)
		} else {
			sb.WriteByte('.')
		}
	}
	sb.WriteString("\n")
	return sb.String()
}

// StopInspection clears both the live sample buffer and the local viewport.
func (tg *TunnelGraphView) StopInspection() {
	if tg.mode == ViewModeTopology || len(tg.Tunnels) == 0 {
		return
	}
	tg.engine.SetInspection(tg.runtimeKey(), false)
	tg.mode = ViewModeTopology
	tg.captureStart = time.Time{}
	tg.lastPacket = time.Time{}
	tg.viewport.SetContent("")
}

func (tg *TunnelGraphView) runtimeKey() string {
	return tg.Connection.TunnelKey(tg.Tunnels[tg.selectedIdx].ID)
}
