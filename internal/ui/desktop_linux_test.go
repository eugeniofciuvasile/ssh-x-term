//go:build sxtpilot

package ui

import (
	"errors"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/atotto/clipboard"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/zalando/go-keyring"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
)

// Run only via scripts/test-linux-desktop.sh. A dedicated test process keeps
// mock keyrings, inherited session buses and the user's clipboard out of this run.
func TestIsolatedLinuxDesktop(t *testing.T) {
	home := os.Getenv("SXT_TEST_DESKTOP")
	if !strings.HasPrefix(home, "/tmp/sxt-desktop.") || os.Getenv("HOME") != home ||
		os.Getenv("XDG_RUNTIME_DIR") != home+"/run" || os.Getenv("XDG_DATA_HOME") != home+"/data" ||
		!strings.HasPrefix(os.Getenv("XAUTHORITY"), home+"/") ||
		os.Getenv("DBUS_SESSION_BUS_ADDRESS") == "" || os.Getenv("DISPLAY") == "" {
		t.Fatal("run with scripts/test-linux-desktop.sh")
	}
	t.Run("Keyring", exerciseKeyring)
	t.Run("Clipboard", exerciseClipboard)
	t.Run("ProxyAddress", exerciseProxyClipboard)
	t.Run("ProxyPassword", exerciseProxyPassword)
	t.Run("Upstream", exerciseUpstreamKeyring)
	t.Run("DiagnosticCopy", exerciseDiagnosticCopy)
}

func exerciseKeyring(t *testing.T) {
	store, err := config.NewSSHConfigManager()
	if err != nil {
		t.Fatal(err)
	}
	c := config.SSHConnection{
		ID:          "desktop-test",
		Name:        "fixture",
		Host:        "fixture.invalid",
		Port:        22,
		Username:    "operator",
		UsePassword: true,
		Password:    "synthetic-default",
	}
	if err := store.AddConnection(c); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveLogin(c.ID, "reader", "synthetic-reader"); err != nil {
		t.Fatal(err)
	}
	if err := store.Load(); err != nil {
		t.Fatal(err)
	}
	current, ok := store.GetConnection(c.ID)
	if !ok || current.Password != c.Password {
		t.Fatal("default login round trip failed")
	}
	other, err := store.ConnectAs(c.ID, "reader", true)
	if err != nil {
		t.Fatal(err)
	}
	value, err := keyring.Get("ssh-x-term", other.LoginKey())
	if err != nil || value != "synthetic-reader" {
		t.Fatal("alternate login round trip failed")
	}
	if err := store.DeleteConnection(c.ID); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{c.ID, other.LoginKey()} {
		if _, err := keyring.Get("ssh-x-term", id); !errors.Is(err, keyring.ErrNotFound) {
			t.Fatal("keyring cleanup failed")
		}
	}
}

func exerciseClipboard(t *testing.T) {
	m := NewModel()
	defer m.Close()
	expect := func(want string) {
		t.Helper()
		got, err := clipboard.ReadAll()
		if err != nil || got != want {
			t.Fatalf("clipboard state did not match, read error %v", err)
		}
	}
	copyValue := func(value string) func() {
		t.Helper()
		alarm, err := m.credentialClipboard.copy(value, 150*time.Millisecond)
		if err != nil {
			t.Fatal(err)
		}
		expect(value)
		return func() {
			if runCommand(t, alarm).(clipboardExpiry).failed {
				t.Fatal("expiry failed")
			}
		}
	}
	expire := copyValue("test-copy")
	expire()
	expect("")
	expire = copyValue("test-copy-two")
	if err := clipboard.WriteAll("newer-copy"); err != nil {
		t.Fatal(err)
	}
	expire()
	expect("newer-copy")
	openFixtureVault(t, m)
	copyValue("test-on-lock")
	m.lockVault()
	expect("")
}

func exerciseProxyClipboard(t *testing.T) {
	host := workspaceEndpoint(t)
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	rule := config.TunnelConfig{
		ID: "proxy", Name: "SOCKS5", Type: config.TunnelTypeDynamic,
		BindPort: l.Addr().(*net.TCPAddr).Port,
	}
	l.Close()
	host.Tunnels = []config.TunnelConfig{rule}
	m := NewModel()
	defer m.Close()
	m.Init()
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 25})
	m.Update(LoadConnectionsFinishedMsg{Connections: []config.SSHConnection{host}})
	m.Update(actionKey("t"))
	result := runCommand(t, m.requestToggle(host, rule)).(components.TunnelChange)
	if result.Err != nil {
		t.Fatal(result.Err)
	}
	_, cmd := m.Update(actionKey("ctrl+y"))
	copied := runCommand(t, cmd).(copyResult)
	if copied.err != nil {
		t.Fatal(copied.err)
	}
	got, err := clipboard.ReadAll()
	if err != nil || got != addr {
		t.Fatal("clipboard did not match the live listener", err)
	}
	if err := tunnel.GetEngine().StopTunnel(result.ID); err != nil {
		t.Fatal(err)
	}
	if err := clipboard.WriteAll("leave intact"); err != nil {
		t.Fatal(err)
	}
	m.Update(actionKey("ctrl+y"))
	if got, err := clipboard.ReadAll(); err != nil || got != "leave intact" {
		t.Fatal("inactive proxy overwrote the clipboard", err)
	}
}

func exerciseProxyPassword(t *testing.T) {
	// Use a real system keyring on the temporary desktop. Only the fixture
	// password is entered through the form. Nothing is copied to the clipboard.
	m := inputFixture(t)
	defer m.Close()
	c := config.SSHConnection{ID: "gateway", Name: "Gateway", Host: "gateway.invalid", Port: 22}
	if err := m.sshConfigManager.AddConnection(c); err != nil {
		t.Fatal(err)
	}
	m.connectionList.SetConnections(m.storageBackend.ListConnections())
	press := func(key string) { m.Update(actionKey(key)) }
	keys := []string{"t", "ctrl+p", "ctrl+k", "ctrl+u", "3", "ctrl+p", "local-user", "tab"}
	for _, k := range keys {
		press(k)
	}
	const secret = "synthetic-listener-password"
	press(secret)
	if strings.Contains(m.View(), secret) {
		t.Fatal("password visible in editor")
	}
	press("ctrl+s")
	_, save := m.Update(actionKey("ctrl+s"))
	if save == nil || !m.loading {
		t.Fatal("save not submitted")
	}
	batch := save().(tea.BatchMsg)
	m.Update(batch[len(batch)-1]())
	if err := m.sshConfigManager.Load(); err != nil {
		t.Fatal(err)
	}
	saved := m.sshConfigManager.ListConnections()[0]
	if len(saved.Tunnels) != 1 {
		t.Fatal("missing proxy after save")
	}
	rule := saved.Tunnels[0]
	got, err := saved.ProxyPassword(rule)
	if err != nil || got != secret || rule.MaxClients != 3 {
		t.Fatal("wrong listener secret or limit", err)
	}
	_, err = config.SaveTunnel(m.storageBackend, saved, config.TunnelConfig{}, rule.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := saved.ProxyPassword(rule); !errors.Is(err, config.ErrProxyKeyring) {
		t.Fatal("keyring retained removed listener password")
	}
}

func exerciseUpstreamKeyring(t *testing.T) {
	s, err := config.LoadUpstreams()
	if err != nil {
		t.Fatal(err)
	}
	p := config.Upstream{
		Name: "Test", Kind: config.HTTPConnect, Host: "proxy.invalid",
		Port: 443, TLS: true, User: "example",
	}
	id, err := s.SaveProfile(p, "temporary-fixture")
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := config.LoadUpstreams()
	if err != nil || len(loaded.Profiles) != 1 {
		t.Fatal("upstream not saved", err)
	}
	proxy := loaded.Profiles[0]
	if got, err := proxy.Password(); err != nil || got != "temporary-fixture" {
		t.Fatal("keyring read failed")
	}
	if err := loaded.Remove(id); err != nil {
		t.Fatal(err)
	}
	if _, err := proxy.Password(); err == nil {
		t.Fatal("orphaned upstream password")
	}
}

func exerciseDiagnosticCopy(t *testing.T) {
	host := workspaceEndpoint(t)
	host.Name = "private-host-label"
	m := NewModel()
	defer m.Close()
	m.Init()
	m.Update(tea.WindowSizeMsg{Width: 90, Height: 25})
	m.Update(LoadConnectionsFinishedMsg{Connections: []config.SSHConnection{host}})
	m.Update(actionKey("ctrl+g"))
	_, start := m.Update(actionKey("enter"))
	m.Update(firstCommand(t, start))
	_, copyReport := m.Update(actionKey("y"))
	m.Update(runCommand(t, copyReport))
	text, err := clipboard.ReadAll()
	if err != nil || !strings.Contains(text, "Connection test Passed") ||
		strings.Contains(text, host.Name) || strings.Contains(text, host.Host) ||
		strings.Contains(text, host.Username) {
		t.Fatal("clipboard did not contain a redacted diagnostic", err)
	}
}
