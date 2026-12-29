package tunnel

import (
	"context"
	"errors"
	"testing"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

func TestListenerApproval(t *testing.T) {
	e := &Engine{tunnels: make(map[string]*activeTunnel)}
	host := config.SSHConnection{ID: "test", Host: "example.invalid", Port: 22}
	for _, name := range []string{
		"", "localhost", "LOCALHOST", "[::1]", "127.0.0.2", "::ffff:127.0.0.1",
	} {
		if ListenerFor(host.Host, config.TunnelConfig{BindHost: name}).RequiresApproval() {
			t.Fatalf("loopback %q should be available", name)
		}
	}
	for _, name := range []string{
		"0.0.0.0", "::", "*", "192.0.2.1", "host.example", "localhost.example",
	} {
		for _, kind := range []config.TunnelType{
			config.TunnelTypeLocal, config.TunnelTypeRemote, config.TunnelTypeDynamic,
		} {
			tun := config.TunnelConfig{
				ID: "a", Type: kind, BindHost: name, BindPort: 7000, Reconnect: true,
			}
			err := e.StartTunnel(t.Context(), host, tun, LoopbackOnly)
			if !errors.Is(err, ErrApprovalRequired) || len(e.tunnels) != 0 {
				t.Fatalf("unapproved bind %s reached startup: %v", name, err)
			}
		}
	}
}

func TestOverlapsAndReservations(t *testing.T) {
	local := config.TunnelConfig{
		Type:     config.TunnelTypeLocal,
		BindHost: "127.0.0.1",
		BindPort: 7000,
	}
	other := local
	other.Type = config.TunnelTypeDynamic
	other.BindHost = "0.0.0.0"
	first := ListenerFor("a.example", local)
	second := ListenerFor("b.example", other)
	if !first.Overlaps(second) || !second.Overlaps(first) {
		t.Fatal("missed wildcard")
	}
	remote := local
	remote.Type = config.TunnelTypeRemote
	a := ListenerFor("a.example", remote)
	if first.Overlaps(a) || a.Overlaps(ListenerFor("b.example", remote)) ||
		!a.Overlaps(ListenerFor("A.EXAMPLE.", remote)) {
		t.Fatal("incorrect remote scope")
	}
	e := &Engine{tunnels: make(map[string]*activeTunnel)}
	defer e.StopAll()
	ctx, cancel := context.WithCancel(t.Context())
	start, err := e.reserve(ctx, "one", first, local, LoopbackOnly)
	if err != nil || start == nil {
		t.Fatal(err)
	}
	if _, err := e.reserve(ctx, "two", second, other, ApprovedOnce); err == nil {
		t.Fatal("claimed overlapping pending listener")
	}
	e.StopTunnel("one")
	if start.ctx.Err() == nil {
		t.Fatal("pending start not canceled")
	}
	if _, err := e.reserve(ctx, "two", second, other, ApprovedOnce); err != nil {
		t.Fatal(err)
	}
	cancel()
	_, err = e.reserve(ctx, "late", first, local, LoopbackOnly)
	if !errors.Is(err, context.Canceled) {
		t.Fatal("start after shutdown", err)
	}
}
