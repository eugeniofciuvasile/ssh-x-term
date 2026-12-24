package config

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestLayeredSSHConfig(t *testing.T) {
	m := nativeFixture(t, `Host app
 Port 2200
 IdentityFile personal
 ProxyJump gateway
`)
	dir := t.TempDir()
	m.SystemConfigPath = filepath.Join(dir, "ssh_config")
	if err := m.Load(); err == nil {
		t.Fatal("missing explicit file accepted")
	}
	if _, err := m.Resolve("app", ""); err == nil {
		t.Fatal("missing direct policy accepted")
	}
	root := "Include nested/entry.conf\nHost *\n Port 2222\n"
	shared := `#sxt:id=unexpected
Host gateway
 HostName edge.example.invalid
 User edge
Host app
 User shared
 IdentityFile shared
 GlobalKnownHostsFile /etc/example/hosts /etc/example/hosts2
`
	if err := os.Mkdir(filepath.Join(dir, "nested"), 0700); err != nil {
		t.Fatal(err)
	}
	paths := map[string]string{
		filepath.Join(dir, "nested", "entry.conf"): "Include defaults.conf\n",
		m.SystemConfigPath:                         root,
		filepath.Join(dir, "defaults.conf"):        shared,
	}
	for path, data := range paths {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := m.Load(); err != nil {
		t.Fatal(err)
	}
	list := m.ListConnections()
	if len(list) != 1 || list[0].ID != aliasID("app") {
		t.Fatal("unexpected system inventory")
	}
	c := list[0]
	if c.Port != 2200 || c.Username != "shared" ||
		!slices.Equal(c.Options.IdentityFiles, []string{"personal", "shared"}) ||
		!slices.Equal(
			c.Options.GlobalKnownHosts,
			[]string{"/etc/example/hosts", "/etc/example/hosts2"},
		) {
		t.Fatal("wrong precedence", c.Options)
	}
	if len(c.Options.Jumps) != 1 {
		t.Fatal("lost jump")
	}
	hop := c.Options.Jumps[0]
	if hop.Port != 2222 || hop.Username != "edge" || hop.Host != "edge.example.invalid" ||
		hop.ID != aliasID("gateway") {
		t.Fatal("wrong gateway resolution")
	}
	alt, err := m.ConnectAs(c.ID, "reader", false)
	if err != nil || alt.Username != "reader" || alt.Options.Jumps[0].Username != "edge" {
		t.Fatal("user override changed jump", err)
	}
	for path, want := range paths {
		data, err := os.ReadFile(path)
		if err != nil || string(data) != want {
			t.Fatal("changed system input", path)
		}
	}
}

func TestSSHConfigTagMatching(t *testing.T) {
	m := nativeFixture(t, `Host app
 Tag deploy
 Tag ignored
Match tagged de* user reader
 IdentityFile reader
Match tagged ignored
 Port 3000
Match !tagged deploy
 Port 2300
Match tagged *
 IdentityFile tagged
`)
	c, err := m.Resolve("app", "reader")
	if err != nil || c.Options.Tag != "deploy" || c.Port != 22 || len(c.Options.Blocked) != 0 ||
		!slices.Equal(c.Options.IdentityFiles, []string{"reader", "tagged"}) {
		t.Fatal("tag did not match in order", err, c.Options)
	}
	c, err = m.Resolve("other", "reader")
	if err != nil || c.Port != 2300 || len(c.Options.IdentityFiles) > 0 {
		t.Fatal("unset tag matched wildcard")
	}
}
