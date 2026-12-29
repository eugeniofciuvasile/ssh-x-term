package config

import (
	"context"
	"os"
	"testing"
)

func TestRecoverySource(t *testing.T) {
	m, c := editFixture(t, "Host app\n  HostName app.test\n  User ops\n")
	rule := TunnelConfig{
		ID: "proxy", Name: "proxy", Type: TunnelTypeDynamic, BindPort: 1080, Reconnect: true,
	}
	saved, err := SaveTunnel(m, c, rule, "", "")
	if err != nil {
		t.Fatal(err)
	}
	load := RecoverySource(m, saved, rule)
	if current, err := load(); err != nil || current.Host != "app.test" {
		t.Fatal("cannot reload unchanged local route", err)
	}
	changed := []byte("Host app\n  HostName changed.test\n  User ops\n")
	if err := os.WriteFile(m.ConfigPath, changed, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := load(); err == nil {
		t.Fatal("recovered a changed destination")
	}

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	saved.fromVault = true
	saved.Password = "old"
	b := &BitwardenManager{ctx: ctx, cancel: cancel, items: map[string]SSHConnection{c.ID: saved}}
	load = RecoverySource(b, saved, rule)
	saved.Password = "current"
	b.items[c.ID] = saved
	if current, err := load(); err != nil || current.Password != "current" {
		t.Fatal("did not use the current unlocked profile", err)
	}
	saved.Tunnels[0].Reconnect = false
	if _, err := load(); err == nil {
		t.Fatal("recovered a disabled route")
	}
	saved.Tunnels[0] = rule
	b.Close()
	if _, err := load(); err == nil {
		t.Fatal("recovered from a locked vault")
	}
	if RecoverySource(nil, saved, rule) != nil {
		t.Fatal("retained a vault credential without a source")
	}
	c.OneTime = true
	if RecoverySource(m, c, rule) != nil {
		t.Fatal("recovered a one-time profile")
	}
}
