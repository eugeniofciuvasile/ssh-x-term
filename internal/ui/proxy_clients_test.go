package ui

import (
	"io"
	"net"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
)

func TestProxyClientReview(t *testing.T) {
	host := workspaceEndpoint(t)
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := listener.Addr()
	listener.Close()
	rule := config.TunnelConfig{
		ID: "one", Name: "Lab", Type: config.TunnelTypeDynamic, BindPort: addr.(*net.TCPAddr).Port,
	}
	host.Tunnels = []config.TunnelConfig{rule}
	m := NewModel()
	defer m.Close()
	m.Init()
	size := func(w, h int) { m.Update(tea.WindowSizeMsg{Width: w, Height: h}) }
	size(96, 24)
	m.Update(LoadConnectionsFinishedMsg{Connections: []config.SSHConnection{host}})
	press := func(key string) tea.Cmd { _, cmd := m.Update(actionKey(key)); return cmd }
	press("t")
	result := runCommand(t, m.requestToggle(host, rule)).(components.TunnelChange)
	if result.Err != nil {
		t.Fatal(result.Err)
	}
	for range 2 {
		conn, err := net.DialTimeout("tcp", addr.String(), time.Second)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		conn.SetDeadline(time.Now().Add(4 * time.Second))
		if _, err := conn.Write([]byte{5, 1, 0}); err != nil {
			t.Fatal(err)
		}
		if _, err := io.ReadFull(conn, make([]byte, 2)); err != nil {
			t.Fatal(err)
		}
	}
	press("ctrl+l")
	v := m.proxyClients
	if v == nil || v.table.Selected() != 1 || !strings.Contains(m.View(), "Handshake") {
		t.Fatal(m.View())
	}
	press("down")
	press("x")
	if v.disconnect != 2 {
		t.Fatal("wrong client in confirmation")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y"), Paste: true})
	press("enter")
	size(35, 8)
	press("y")
	if !v.confirming() {
		t.Fatal("accepted clipped or pasted approval")
	}
	size(96, 24)
	press("esc")
	if !v.listener.Disconnect(1) {
		t.Fatal("lost unrelated client")
	}
	press("p")
	press("esc")
	if m.proxyClients != nil || !strings.Contains(m.View(), "Paused") {
		t.Fatal(m.View())
	}
	press("T")
	press("ctrl+l")
	if m.proxyClients == nil || !m.proxyClients.paused {
		t.Fatal("lost pause state")
	}
	if _, cmd := m.Update(proxyTick{v}); cmd != nil {
		t.Fatal("revived stale monitor")
	}
	press("p")
	press(" ")
	press("n")
	if m.proxyClients.confirming() {
		t.Fatal("stop remained armed")
	}
	press(" ")
	m.Update(runCommand(t, press("y")))
	if m.proxyClients != nil || m.state != StateTunnelOverview ||
		tunnel.GetEngine().Proxy(result.ID) != nil {
		t.Fatal("stop did not return to overview")
	}
}
