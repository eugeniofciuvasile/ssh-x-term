package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"
)

func isolatedHome(t *testing.T, home string) {
	t.Helper()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	keyring.MockInit()
}

func TestSSHConfigParsing(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir := t.TempDir()
	sshDir := filepath.Join(tmpDir, ".ssh")
	if err := os.MkdirAll(sshDir, 0700); err != nil {
		t.Fatalf("Failed to create .ssh directory: %v", err)
	}

	// Create a test SSH config file
	configPath := filepath.Join(sshDir, "config")
	configContent := `#sxt:id=test-id-1
#sxt:name=Test Server 1
#sxt:notes=Test notes
#sxt:use_password=true
Host testserver1
    HostName 192.168.1.100
    Port 2222
    User testuser

#sxt:id=test-id-2
#sxt:name=Test Server 2
#sxt:use_password=false
Host testserver2
    HostName example.com
    User admin
    IdentityFile ~/.ssh/id_rsa

# Regular SSH config entry (not managed by sxt)
Host regularhost
    HostName regular.example.com
    User regularuser
`

	if err := os.WriteFile(configPath, []byte(configContent), 0600); err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}

	// Override home directory for testing
	isolatedHome(t, tmpDir)

	// Create SSH config manager
	scm, err := NewSSHConfigManager()
	if err != nil {
		t.Fatalf("Failed to create SSH config manager: %v", err)
	}

	// Load config
	if err := scm.Load(); err != nil {
		t.Fatalf("Failed to load SSH config: %v", err)
	}

	// Verify connections
	connections := scm.ListConnections()
	if len(connections) != 3 {
		t.Errorf("Expected 3 connections, got %d", len(connections))
	}

	// Check first connection
	var conn1 *SSHConnection
	for _, conn := range connections {
		if conn.ID == "test-id-1" {
			conn1 = &conn
			break
		}
	}

	if conn1 == nil {
		t.Fatal("Connection with ID test-id-1 not found")
	}

	if conn1.Name != "Test Server 1" {
		t.Errorf("Expected name 'Test Server 1', got '%s'", conn1.Name)
	}
	if conn1.Host != "192.168.1.100" {
		t.Errorf("Expected host '192.168.1.100', got '%s'", conn1.Host)
	}
	if conn1.Port != 2222 {
		t.Errorf("Expected port 2222, got %d", conn1.Port)
	}
	if conn1.Username != "testuser" {
		t.Errorf("Expected username 'testuser', got '%s'", conn1.Username)
	}
	if !conn1.UsePassword {
		t.Error("Expected UsePassword to be true")
	}
	if conn1.Notes != "Test notes" {
		t.Errorf("Expected notes 'Test notes', got '%s'", conn1.Notes)
	}

	// Check second connection
	var conn2 *SSHConnection
	for _, conn := range connections {
		if conn.ID == "test-id-2" {
			conn2 = &conn
			break
		}
	}

	if conn2 == nil {
		t.Fatal("Connection with ID test-id-2 not found")
	}

	if conn2.UsePassword {
		t.Error("Expected UsePassword to be false")
	}
	if conn2.KeyFile != "~/.ssh/id_rsa" {
		t.Errorf("Expected KeyFile '~/.ssh/id_rsa', got '%s'", conn2.KeyFile)
	}
}

func TestSSHConfigWriting(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir := t.TempDir()
	sshDir := filepath.Join(tmpDir, ".ssh")
	if err := os.MkdirAll(sshDir, 0700); err != nil {
		t.Fatalf("Failed to create .ssh directory: %v", err)
	}

	// Override home directory for testing
	isolatedHome(t, tmpDir)

	// Create SSH config manager
	scm, err := NewSSHConfigManager()
	if err != nil {
		t.Fatalf("Failed to create SSH config manager: %v", err)
	}

	// Add a connection
	conn := SSHConnection{
		ID:           "test-write-1",
		Name:         "Write Test",
		Host:         "writetest.example.com",
		Port:         22,
		Username:     "writeuser",
		UsePassword:  true,
		SudoPassword: "sudo-test-pass",
		Notes:        "Write test notes",
	}

	if err := scm.AddConnection(conn); err != nil {
		t.Fatalf("Failed to add connection: %v", err)
	}

	// Load and verify
	scm2, err := NewSSHConfigManager()
	if err != nil {
		t.Fatalf("Failed to create second SSH config manager: %v", err)
	}

	if err := scm2.Load(); err != nil {
		t.Fatalf("Failed to load SSH config: %v", err)
	}

	connections := scm2.ListConnections()
	if len(connections) != 1 {
		t.Errorf("Expected 1 connection, got %d", len(connections))
	}

	if connections[0].Name != "Write Test" {
		t.Errorf("Expected name 'Write Test', got '%s'", connections[0].Name)
	}

	// Verify sudo password was retrieved (via GetConnection as ListConnections doesn't include it for security in some managers, but SSHConfigManager.Load parses it from config if it was there? No, it's in keyring)
	fullConn, ok := scm2.GetConnection("test-write-1")
	if !ok {
		t.Fatal("Failed to get full connection")
	}
	if fullConn.SudoPassword != "sudo-test-pass" {
		t.Errorf("Expected sudo password 'sudo-test-pass', got '%s'", fullConn.SudoPassword)
	}
}

func TestSSHConfigPreservesNonManagedEntries(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir := t.TempDir()
	sshDir := filepath.Join(tmpDir, ".ssh")
	if err := os.MkdirAll(sshDir, 0700); err != nil {
		t.Fatalf("Failed to create .ssh directory: %v", err)
	}

	// Create a test SSH config with mixed entries
	configPath := filepath.Join(sshDir, "config")
	configContent := `# Regular SSH config entry
Host regular1
    HostName regular.example.com
    User regularuser

#sxt:id=managed-1
#sxt:name=Managed Entry
#sxt:use_password=false
Host managed1
    HostName managed.example.com
    User manageduser
`

	if err := os.WriteFile(configPath, []byte(configContent), 0600); err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}

	// Override home directory for testing
	isolatedHome(t, tmpDir)

	// An explicit application save must also leave the import unchanged.
	scm, err := NewSSHConfigManager()
	if err != nil {
		t.Fatalf("Failed to create SSH config manager: %v", err)
	}

	if err := scm.Load(); err != nil {
		t.Fatalf("Failed to load SSH config: %v", err)
	}

	if err := scm.Save(); err != nil {
		t.Fatalf("Failed to save SSH config: %v", err)
	}

	assertFile(t, configPath, configContent)
}

func assertFile(t *testing.T, path, want string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != want {
		t.Errorf("%s changed unexpectedly", path)
	}
}

func TestFirstLoadIsReadOnly(t *testing.T) {
	home := t.TempDir()
	isolatedHome(t, home)
	m, err := NewSSHConfigManager()
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Load(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(home, ".ssh")); !os.IsNotExist(err) {
		t.Fatal("read created .ssh")
	}
	dir := filepath.Join(home, ".ssh", "config.d")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "one.conf")
	const include = "Host extra\r\n HostName extra.example.org\r\n"
	const src = `# owner notes
Include "config.d/*.conf"
Host app second
  HostName app.example.org
  User ops
  ProxyJump relay
  ServerAliveInterval 60
  IdentityFile "~/.ssh/a key"
  IdentityFile ~/.ssh/other
Match exec "exit 1"
  User other
Host * !second
  Port 2222
Host app
  User later
Host relay
  HostName relay.example.org
  User ops
`
	for p, data := range map[string]string{path: include, m.ConfigPath: src} {
		if err := os.WriteFile(p, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := m.Load(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Dir(m.statePath)); !os.IsNotExist(err) {
		t.Fatal("read created SXT files")
	}
	got := m.ListConnections()
	if len(got) != 4 {
		t.Fatalf("unexpected hosts: %+v", got)
	}
	for i, want := range []string{"extra", "app", "second", "relay"} {
		if got[i].HostPattern != want || got[i].Options == nil {
			t.Errorf("host %d = %+v", i, got[i])
		}
	}
	app := got[1]
	if app.Username != "ops" || app.KeyFile != "~/.ssh/a key" {
		t.Fatalf("unexpected hints: %+v", app)
	}
	app.Name = "Pinned app"
	if err := m.EditConnection(app); err != nil {
		t.Fatal(err)
	}
	if err := m.SetPinned(app.ID, true); err != nil {
		t.Fatal(err)
	}
	if err := m.DeleteConnection(got[2].ID); err != nil {
		t.Fatal(err)
	}
	if err := m.Load(); err != nil {
		t.Fatal(err)
	}
	visible := m.ListConnections()
	if len(visible) != 3 || !visible[1].Pinned || visible[1].ID != app.ID || visible[1].Name != app.Name {
		t.Fatalf("reloaded: %+v", visible)
	}
	assertFile(t, m.ConfigPath, src)
	assertFile(t, path, include)
	entries, err := os.ReadDir(filepath.Dir(m.ConfigPath))
	if err != nil || len(entries) != 2 {
		t.Fatalf("unexpected SSH writes %v %v", entries, err)
	}
}

func TestLocalSecretsAndStaleWrites(t *testing.T) {
	isolatedHome(t, t.TempDir())
	m, _ := NewSSHConfigManager()
	other, _ := NewSSHConfigManager()
	if err := other.Load(); err != nil {
		t.Fatal(err)
	}
	c := SSHConnection{ID: "one", Name: "first", Password: "test-passphrase", SudoPassword: "test-sudo", Tunnels: []TunnelConfig{{Name: "t"}}}
	if err := m.AddConnection(c); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(m.statePath)
	if err != nil || strings.Contains(string(data), "test-") {
		t.Fatal("missing or unsafe profile file")
	}
	got, ok := m.GetConnection(c.ID)
	if !ok || got.Password != c.Password || got.SudoPassword != c.SudoPassword {
		t.Fatal("keyring roundtrip failed")
	}
	got.Tunnels[0].Name = "mutated"
	if m.ListConnections()[0].Tunnels[0].Name != "t" {
		t.Fatal("shared mutable state")
	}
	if err := other.AddConnection(SSHConnection{ID: "other"}); err == nil {
		t.Fatal("stale writer succeeded")
	}
	assertFile(t, m.statePath, string(data))
	if err := m.DeleteConnection(c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := keyring.Get(keyringService, "passphrase:one"); err != keyring.ErrNotFound {
		t.Fatal("passphrase not removed")
	}
}

func TestVaultLayoutDoesNotEditItems(t *testing.T) {
	isolatedHome(t, t.TempDir())
	b, _ := NewBitwardenManager(&BitwardenConfig{})
	b.items = map[string]SSHConnection{"a": {ID: "a", Password: "secret"}, "b": {ID: "b"}}
	if err := b.SetPinned("b", true); err != nil {
		t.Fatal(err)
	}
	if err := b.SaveOrder([]SSHConnection{b.items["b"], b.items["a"]}); err != nil {
		t.Fatal(err)
	}
	b.items["b"] = SSHConnection{ID: "b"}
	if err := b.loadPreferences(); err != nil {
		t.Fatal(err)
	}
	if !b.items["b"].Pinned || b.items["a"].Order != 1 {
		t.Fatal("lost vault layout")
	}
}

func TestSSHTunnelsConfig(t *testing.T) {
	tmpDir := t.TempDir()
	sshDir := filepath.Join(tmpDir, ".ssh")
	if err := os.MkdirAll(sshDir, 0700); err != nil {
		t.Fatalf("Failed to create .ssh directory: %v", err)
	}

	isolatedHome(t, tmpDir)

	scm, err := NewSSHConfigManager()
	if err != nil {
		t.Fatalf("Failed to create SSH config manager: %v", err)
	}

	testConn := SSHConnection{
		ID:       "host-tunnel-test",
		Name:     "Bastion Host",
		Host:     "bastion.example.com",
		Port:     22,
		Username: "admin",
		Tunnels: []TunnelConfig{
			{
				ID:         "tun-1",
				Name:       "Postgres Tunnel",
				Type:       TunnelTypeLocal,
				BindHost:   "127.0.0.1",
				BindPort:   5432,
				TargetHost: "10.0.0.15",
				TargetPort: 5432,
				AutoStart:  true,
				Enabled:    true,
			},
			{
				ID:        "tun-2",
				Name:      "SOCKS5 Proxy",
				Type:      TunnelTypeDynamic,
				BindHost:  "127.0.0.1",
				BindPort:  1080,
				AutoStart: false,
				Enabled:   true,
			},
			{
				ID:         "tun-3",
				Name:       "Remote Webhook",
				Type:       TunnelTypeRemote,
				BindHost:   "0.0.0.0",
				BindPort:   8080,
				TargetHost: "127.0.0.1",
				TargetPort: 3000,
				AutoStart:  false,
				Enabled:    false,
			},
		},
	}

	if err := scm.AddConnection(testConn); err != nil {
		t.Fatalf("Failed to add connection with tunnels: %v", err)
	}

	// Reload from disk
	scm2, err := NewSSHConfigManager()
	if err != nil {
		t.Fatalf("Failed to create second manager: %v", err)
	}
	if err := scm2.Load(); err != nil {
		t.Fatalf("Failed to load SSH config: %v", err)
	}

	loaded, found := scm2.GetConnection("host-tunnel-test")
	if !found {
		t.Fatalf("Connection not found")
	}

	if len(loaded.Tunnels) != 3 {
		t.Fatalf("Expected 3 tunnels, got %d", len(loaded.Tunnels))
	}

	if loaded.Tunnels[0].Name != "Postgres Tunnel" || loaded.Tunnels[0].Type != TunnelTypeLocal || loaded.Tunnels[0].BindPort != 5432 {
		t.Errorf("Unexpected tunnel 0: %+v", loaded.Tunnels[0])
	}
	if loaded.Tunnels[1].Name != "SOCKS5 Proxy" || loaded.Tunnels[1].Type != TunnelTypeDynamic || loaded.Tunnels[1].BindPort != 1080 {
		t.Errorf("Unexpected tunnel 1: %+v", loaded.Tunnels[1])
	}
	if loaded.Tunnels[2].Name != "Remote Webhook" || loaded.Tunnels[2].Type != TunnelTypeRemote || loaded.Tunnels[2].TargetPort != 3000 {
		t.Errorf("Unexpected tunnel 2: %+v", loaded.Tunnels[2])
	}
}

func TestLegacySourcesStayReadOnly(t *testing.T) {
	home := t.TempDir()
	isolatedHome(t, home)
	m, _ := NewSSHConfigManager()
	legacy := filepath.Join(filepath.Dir(m.statePath), "ssh-x-term.json")
	const data = `{"connections":[{"id":"old","name":"legacy","host":"old.example","port":22,"use_password":true}]}`
	for path, body := range map[string]string{legacy: data, m.ConfigPath: "#sxt:id=tagged\nHost=work\n User admin\n HostName primary.example\n"} {
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := keyring.Set(keyringService, "old", "secret"); err != nil {
		t.Fatal(err)
	}
	if err := m.Load(); err != nil {
		t.Fatal(err)
	}
	if c, ok := m.GetConnection("old"); !ok || !c.Imported || c.Password != "secret" {
		t.Fatal("missing legacy credential")
	}
	if c, ok := m.GetConnection("tagged"); !ok || c.Options == nil || c.HostPattern != "work" {
		t.Fatal("missing simple tagged connection")
	}
	if err := m.DeleteConnection("old"); err != nil {
		t.Fatal(err)
	}
	if v, err := keyring.Get(keyringService, "old"); err != nil || v != "secret" {
		t.Fatal("hiding a source deleted its secret")
	}
	assertFile(t, legacy, data)
}

func TestRefuseDamagedState(t *testing.T) {
	isolatedHome(t, t.TempDir())
	m, _ := NewSSHConfigManager()
	if err := os.MkdirAll(filepath.Dir(m.statePath), 0700); err != nil {
		t.Fatal(err)
	}
	for _, data := range []string{"", `{"version":42}`, `{"version":1,"profiles":[{"id":"same"},{"id":"same"}]}`} {
		if err := os.WriteFile(m.statePath, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if err := m.Load(); err == nil {
			t.Fatal("loaded invalid state")
		}
		if err := m.Save(); err == nil {
			t.Fatal("replaced invalid state")
		}
		assertFile(t, m.statePath, data)
	}
}

func TestIncludeCycle(t *testing.T) {
	isolatedHome(t, t.TempDir())
	m, _ := NewSSHConfigManager()
	if err := os.MkdirAll(filepath.Dir(m.ConfigPath), 0700); err != nil {
		t.Fatal(err)
	}
	const data = "Include config\n"
	if err := os.WriteFile(m.ConfigPath, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	if err := m.Load(); err == nil {
		t.Fatal("expected include limit")
	}
	assertFile(t, m.ConfigPath, data)
}
