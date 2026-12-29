package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"
)

func TestProxyPolicyStorage(t *testing.T) {
	const source = "Host edge\n  HostName edge.invalid\n  User ops\n"
	m, c := editFixture(t, source)
	const secret = "synthetic-proxy-secret"
	rule := TunnelConfig{
		ID: "one", Type: TunnelTypeDynamic, BindPort: 1080, MaxClients: 2, ProxyUser: "operator",
	}
	saved, err := SaveTunnel(m, c, rule, "", secret)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Tunnels) != 0 {
		t.Fatal("mutated caller's route list")
	}
	requireContents(t, m.ConfigPath, source)
	raw, err := os.ReadFile(m.statePath)
	if err != nil || bytes.Contains(raw, []byte(secret)) {
		t.Fatal("unsafe profile storage", err)
	}
	if err := m.Load(); err != nil {
		t.Fatal(err)
	}
	reloaded := m.ListConnections()[0]
	rule = reloaded.Tunnels[0]
	if rule != saved.Tunnels[0] || rule.ProxyRef == "" {
		t.Fatal("lost access policy")
	}
	if got, err := reloaded.ProxyPassword(rule); err != nil || got != secret {
		t.Fatal("wrong keyring entry")
	}
	for _, scope := range []string{"local", "vault", "account"} {
		other := reloaded
		switch scope {
		case "local":
			other.ID = "other"
		case "vault":
			other.fromVault = true
		case "account":
			other.fromVault = true
			other.vaultScope = "other-account"
		}
		if _, err := other.ProxyPassword(rule); !errors.Is(err, ErrProxyKeyring) {
			t.Fatal("proxy credential crossed profiles")
		}
	}
	other := rule
	other.ID = "two"
	if _, err := reloaded.ProxyPassword(other); !errors.Is(err, ErrProxyKeyring) {
		t.Fatal("proxy credential crossed tunnels")
	}
	rule.MaxClients = 4
	saved, err = SaveTunnel(m, reloaded, rule, "", "")
	if err != nil || saved.Tunnels[0].ProxyRef != rule.ProxyRef {
		t.Fatal("blank did not preserve password")
	}
	old := rule
	rule.Name = "rotated"
	saved, err = SaveTunnel(m, saved, rule, "", "replacement")
	if err != nil {
		t.Fatal(err)
	}
	rule = saved.Tunnels[0]
	if _, err := saved.ProxyPassword(old); !errors.Is(err, ErrProxyKeyring) {
		t.Fatal("old secret retained")
	}
	if got, err := saved.ProxyPassword(rule); err != nil || got != "replacement" {
		t.Fatal("rotation failed")
	}
	updated, err := SaveTunnel(m, saved, TunnelConfig{}, rule.ID, "")
	if err != nil || len(updated.Tunnels) != 0 {
		t.Fatal("removal failed", err)
	}
	if _, err := saved.ProxyPassword(rule); !errors.Is(err, ErrProxyKeyring) {
		t.Fatal("orphaned secret")
	}
}

func TestProxyCredentialRollback(t *testing.T) {
	m, c := editFixture(t, "Host lab\n")
	rule := TunnelConfig{ID: "one", Type: TunnelTypeDynamic, ProxyUser: "alice", BindPort: 1080}
	saved, err := SaveTunnel(m, c, rule, "", "original")
	if err != nil {
		t.Fatal(err)
	}
	rule = saved.Tunnels[0]
	if err := os.WriteFile(m.statePath, []byte("external edit"), 0600); err != nil {
		t.Fatal(err)
	}
	rule.MaxClients = 3
	failed, err := SaveTunnel(m, saved, rule, "", "new password")
	if err == nil {
		t.Fatal("overwrote a concurrent edit")
	}
	if _, err := saved.ProxyPassword(failed.Tunnels[0]); !errors.Is(err, ErrProxyKeyring) {
		t.Fatal("stale write kept a staged password")
	}
	if got, err := saved.ProxyPassword(rule); err != nil || got != "original" {
		t.Fatal("lost previous secret")
	}
	keyring.MockInitWithError(errors.New("sensitive provider output"))
	defer keyring.MockInit()
	if _, err := SaveTunnel(m, saved, rule, "", "replacement"); !errors.Is(err, ErrProxyKeyring) ||
		strings.Contains(err.Error(), "sensitive") {
		t.Fatal("unsafe keyring error")
	}
	requireContents(t, m.statePath, "external edit")
}

func TestProxyWireCompatibility(t *testing.T) {
	for _, tc := range []struct {
		rule TunnelConfig
		kind TunnelType
	}{
		{TunnelConfig{Type: TunnelTypeDynamic}, TunnelTypeDynamic},
		{TunnelConfig{Type: TunnelTypeDynamic, MaxClients: 32}, limitedProxy},
		{TunnelConfig{
			ID: "abc", Type: TunnelTypeDynamic, ProxyUser: "user", ProxyRef: "ref",
		}, protectedProxy},
		{TunnelConfig{Type: TunnelTypeLocal}, TunnelTypeLocal},
	} {
		raw, err := json.Marshal(tc.rule)
		if err != nil {
			t.Fatal(err)
		}
		var legacy struct{ Type TunnelType }
		if err := json.Unmarshal(raw, &legacy); err != nil || legacy.Type != tc.kind {
			t.Fatal("unsafe legacy type", err)
		}
		var reloaded TunnelConfig
		if err := json.Unmarshal(raw, &reloaded); err != nil || reloaded != tc.rule {
			t.Fatal("round trip", err)
		}
	}
	for _, s := range []string{
		`{"type":"socks5-auth"}`, `{"type":"socks5-limited"}`,
		`{"type":"dynamic","proxy_user":"ops"}`, `{"type":"dynamic","max_clients":-1}`,
		`{"type":"local","max_clients":2}`,
	} {
		var rule TunnelConfig
		if json.Unmarshal([]byte(s), &rule) == nil {
			t.Fatal("accepted incomplete policy", s)
		}
	}
}

func TestDeviceOnlyProxyPassword(t *testing.T) {
	m, c := editFixture(t, "Host lab\n")
	rule := TunnelConfig{
		ID: "one", Type: TunnelTypeDynamic, ProxyUser: "operator", BindPort: 1080, MaxClients: 5,
	}
	saved, err := SaveTunnel(m, c, rule, "", "fixture-original")
	if err != nil {
		t.Fatal(err)
	}
	rule = saved.Tunnels[0]
	// A vault user with the same profile ID gets a separate keyring entry.
	// Reprovisioning an existing reference needs no write to the shared item.
	vault := saved
	vault.fromVault = true
	vault.vaultScope = "test-account"
	const secret = "device-only-secret"
	if _, err := SaveTunnel(nil, vault, rule, "", secret); err != nil {
		t.Fatal(err)
	}
	got, err := vault.ProxyPassword(rule)
	if err != nil || got != secret {
		t.Fatal("device-only password failed")
	}
	got, err = saved.ProxyPassword(rule)
	if err != nil || got != "fixture-original" {
		t.Fatal("local proxy changed")
	}
	vault.UsePassword = true
	item := map[string]any{}
	if err := patchLogin(item, vault); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(item)
	if err != nil || bytes.Contains(data, []byte(secret)) ||
		!bytes.Contains(data, []byte("socks5-auth")) {
		t.Fatal("unsafe or missing vault route metadata")
	}
	rule.ProxyUser = "different"
	if _, err := SaveTunnel(m, saved, rule, "", ""); !errors.Is(err, ErrProxyKeyring) {
		t.Fatal("retained credential under a different username")
	}
	if err := m.DeleteConnection(c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := saved.ProxyPassword(saved.Tunnels[0]); err != nil ||
		m.state.Overrides[c.ID].Tunnels == nil {
		t.Fatal("hiding an imported profile discarded its proxy settings")
	}
}

func TestDeletingLocalProfileRemovesProxyCredential(t *testing.T) {
	m, _ := editFixture(t, "Host imported\n")
	c := SSHConnection{ID: "local", Name: "Local", Host: "loop.invalid", Port: 22, Username: "test"}
	if err := m.AddConnection(c); err != nil {
		t.Fatal(err)
	}
	rule := TunnelConfig{ID: "one", Type: TunnelTypeDynamic, ProxyUser: "operator", BindPort: 1080}
	saved, err := SaveTunnel(m, c, rule, "", "fixture-secret")
	if err != nil {
		t.Fatal(err)
	}
	if err := m.DeleteConnection(c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := saved.ProxyPassword(saved.Tunnels[0]); !errors.Is(err, ErrProxyKeyring) {
		t.Fatal("proxy credential retained after deleting profile")
	}
}
