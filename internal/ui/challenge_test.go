package ui

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"golang.org/x/crypto/ssh"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	transport "github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ssh"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
)

func challengeServer(t *testing.T) config.SSHConnection {
	t.Helper()
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(key)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &ssh.ServerConfig{
		KeyboardInteractiveCallback: func(
			_ ssh.ConnMetadata, ask ssh.KeyboardInteractiveChallenge,
		) (*ssh.Permissions, error) {
			answers, err := ask("Test", "Two factors", []string{"One", "Two"}, []bool{true, false})
			if err != nil || len(answers) != 2 || answers[0] != "first-test" ||
				answers[1] != "second-test" {
				return nil, fmt.Errorf("unexpected answers")
			}
			return nil, nil
		},
	}
	return authenticationServer(t, cfg, nil, signer)
}

func TestChallengeResumesOriginalTab(t *testing.T) {
	c := challengeServer(t)
	m := NewModel()
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 90, Height: 23})
	cmd := m.addShell(c)
	result := make(chan tea.Msg, 1)
	go func() { result <- cmd() }()
	owner := m.desk.focused()
	m.addShell(c)
	m.Update(runCommand(t, m.waitForChallenge))
	if m.challenge != nil || !owner.unread {
		t.Fatal("background prompt took focus")
	}
	m.showTab(0)
	m.Update(tea.WindowSizeMsg{Width: 26, Height: 9})
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m.Update(tea.WindowSizeMsg{Width: 90, Height: 23})
	if !strings.Contains(m.View(), "tester@127.0.0.1") {
		t.Fatal(m.View())
	}
	for _, answer := range []string{"first-test", "second-test"} {
		m.Update(runeKey(answer))
		m.Update(tea.KeyMsg{Type: tea.KeyF8})
		if m.alerts.open || strings.Contains(m.View(), answer) {
			t.Fatal("unexpected input disclosure")
		}
		m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	}
	select {
	case event := <-result:
		e := event.(shellEvent)
		if e.owner != owner.term || e.msg.(components.SSHSessionMsg).Error != nil {
			t.Fatalf("session failed %v", e.msg)
		}
		m.onShell(e)
	case <-time.After(3 * time.Second):
		t.Fatal("no session")
	}
	if m.challenge != nil || len(m.alerts.items) != 0 {
		t.Fatal("challenge retained")
	}
}

func TestChallengeCancellationAndBatch(t *testing.T) {
	c := challengeServer(t)
	m := NewModel()
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 90, Height: 23})
	cmd := m.addShell(c)
	result := make(chan tea.Msg, 1)
	go func() { result <- cmd() }()
	m.Update(runCommand(t, m.waitForChallenge))
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	select {
	case event := <-result:
		err := event.(shellEvent).msg.(components.SSHSessionMsg).Error
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("cancel returned %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("cancel blocked")
	}
	ctx := transport.WithPrompt(
		t.Context(),
		func(context.Context, transport.Challenge) ([]string, error) {
			t.Fatal("unexpected prompt")
			return nil, nil
		},
	)
	c.Options = &config.SSHOptions{
		Network:         "tcp",
		BatchMode:       true,
		PasswordAuth:    true,
		InteractiveAuth: true,
	}
	if client, err := transport.NewClientContext(ctx, c); err == nil {
		client.Close()
		t.Fatal("BatchMode succeeded")
	}
	c.Options.BatchMode = false
	c.Options.HostKeyAlias = "unknown.invalid"
	if client, err := transport.NewClientContext(ctx, c); err == nil {
		client.Close()
		t.Fatal("unknown host accepted")
	}
}

func testRequest(t *testing.T, p *pane) *authRequest {
	return &authRequest{ctx: t.Context(), owner: p.term, reply: make(chan []string, 1)}
}

func TestManualTunnelChallenge(t *testing.T) {
	host := challengeServer(t)
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()
	rule := config.TunnelConfig{ID: "prompt", Type: config.TunnelTypeDynamic, BindPort: port}
	host.Tunnels = []config.TunnelConfig{rule}
	m := NewModel()
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m.connectionList.SetConnections([]config.SSHConnection{host})
	m.openDashboard()
	auto := startRoute(m.lifetime, host, rule, tunnel.LoopbackOnly, nil)
	if runCommand(t, auto).(components.TunnelChange).Err == nil {
		t.Fatal("unattended route started")
	}
	cmd := m.requestToggle(host, rule)
	result := make(chan tea.Msg, 1)
	go func() { result <- cmd() }()
	m.Update(runCommand(t, m.waitForChallenge))
	if m.challenge == nil || !strings.Contains(m.View(), "Server challenge") {
		t.Fatal(m.View())
	}
	for _, answer := range []string{"first-test", "second-test"} {
		m.Update(runeKey(answer))
		m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	}
	select {
	case msg := <-result:
		if err := msg.(components.TunnelChange).Err; err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("manual route blocked")
	}
	if tunnel.GetEngine().GetRuntimeInfo(host.TunnelKey(rule.ID)).Status != tunnel.StatusActive {
		t.Fatal("listener did not start")
	}
}
