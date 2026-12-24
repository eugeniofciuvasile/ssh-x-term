package config

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func nativeFixture(t *testing.T, data string) *SSHConfigManager {
	t.Helper()
	home := t.TempDir()
	isolatedHome(t, home)
	m, err := NewSSHConfigManager()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(m.ConfigPath), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(m.ConfigPath, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestNativeRules(t *testing.T) {
	m := nativeFixture(t, `Host app app2
  HostName %h.internal
  User ops
  ProxyJump relay,service@intermediate:2022
  IdentityFile "~/.ssh/%r primary"
  LocalForward 15432 db.internal:5432
  RemoteForward [::1]:8000 [::1]:8001
  DynamicForward 1080
Match originalhost app user reader
  Port 2222
Host app*
  User ignored
  IdentityFile ~/.ssh/%n-%p
Host * !relay
  ConnectTimeout 7
  ServerAliveInterval 30
  Port 2244
`)
	c, err := m.Resolve("app", "reader")
	if err != nil {
		t.Fatal(err)
	}
	o := c.Options
	if len(o.Blocked) > 0 || !c.OneTime || c.Username != "reader" || c.Host != "app.internal" ||
		c.Port != 2222 ||
		o.ServerAliveInterval != 30 {
		t.Fatalf("%+v %+v", c, o)
	}
	if !slices.Equal(o.IdentityFiles, []string{"~/.ssh/reader primary", "~/.ssh/app-2222"}) {
		t.Fatal(o.IdentityFiles)
	}
	if len(o.Jumps) != 2 || o.Jumps[0].Port != 22 || o.Jumps[1].Port != 2022 ||
		o.Jumps[1].Username != "service" {
		t.Fatal(o.Jumps)
	}
	if len(c.Tunnels) != 3 || c.Tunnels[1].BindHost != "::1" || c.Tunnels[2].AutoStart {
		t.Fatal(c.Tunnels)
	}
	c, err = m.Resolve("app", "")
	if err != nil || c.OneTime || c.Username != "ops" || c.Port != 2244 {
		t.Fatalf("override persisted %+v %v", c, err)
	}
	c, err = m.Resolve("app9", "")
	if err != nil || c.Username != "ignored" || c.Host != "app9" {
		t.Fatal("wildcard resolution", c, err)
	}
}

func TestUnsupportedRoutesBlocked(t *testing.T) {
	for _, tc := range []struct{ body, want string }{
		{"Host a\n ProxyJump b\nHost b\n ProxyJump a", "cycle"},
		{"Host a\n ProxyCommand false", "ProxyCommand"},
		{"Match exec false\n User never", "Match exec"},
		{"Host a\n Port invalid", "invalid port"},
		{"Host a\n KexAlgorithms custom", "unsupported kexalgorithms"},
	} {
		m := nativeFixture(t, tc.body)
		c, err := m.Resolve("a", "")
		if err != nil || !strings.Contains(strings.Join(c.Options.Blocked, " "), tc.want) {
			t.Fatalf("%s: %+v %v", tc.want, c.Options, err)
		}
	}
}

func TestInlineInclude(t *testing.T) {
	m := nativeFixture(t, "Host a\n Include settings.d/*\n Port 3333\nHost b\n User other\n")
	dir := filepath.Join(filepath.Dir(m.ConfigPath), "settings.d")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for k, v := range map[string]string{"20": "Port 2222", "10": "Port 1111\nUser first"} {
		if err := os.WriteFile(filepath.Join(dir, k), []byte(v), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := m.Load(); err != nil {
		t.Fatal(err)
	}
	c := m.ListConnections()
	if len(c) != 2 || c[0].Port != 1111 || c[0].Username != "first" || c[1].Port != 22 {
		t.Fatal(c)
	}
}

func TestLegacyDisplayNameIsOneConnection(t *testing.T) {
	m := nativeFixture(t, `#sxt:id=old-42
#sxt:name=🛒 [PROD] North Shop 12
#sxt:use_password=false
Host 🛒 [PROD] North Shop 12
    HostName app.example.invalid
    User ops
Host one two
    User deploy
`)
	if err := m.Load(); err != nil {
		t.Fatal(err)
	}
	got := m.ListConnections()
	if len(got) != 3 || got[0].ID != "old-42" || got[0].Host != "app.example.invalid" ||
		got[1].Name != "one" ||
		got[2].Name != "two" {
		t.Fatalf("bad host discovery %+v", got)
	}
	c, err := m.Resolve(got[0].HostPattern, "reader")
	if err != nil || c.Username != "reader" || len(c.Options.Blocked) > 0 {
		t.Fatal(c, err)
	}
	if err := m.SetFavorite(c.ID, true); err != nil {
		t.Fatal(err)
	}
	if err := m.Load(); err != nil || !m.ListConnections()[0].Favorite {
		t.Fatal("favorite lost", err)
	}
}

func TestCertificateFiles(t *testing.T) {
	m := nativeFixture(t, `Host app
  HostName app.example.invalid
  IdentityFile ~/.ssh/%r
  CertificateFile "~/.ssh/%r key-cert.pub"
  CertificateFile ~/.ssh/%n-%p-cert.pub
Host *
  CertificateFile ~/.ssh/%n-%p-cert.pub
`)
	c, err := m.Resolve("app", "ops")
	if err != nil || len(c.Options.Blocked) != 0 ||
		!slices.Equal(
			c.Options.CertificateFiles,
			[]string{"~/.ssh/ops key-cert.pub", "~/.ssh/app-22-cert.pub"},
		) {
		t.Fatalf("resolution failed: %v %+v", err, c.Options)
	}
}

func TestInteractiveAuthenticationRules(t *testing.T) {
	m := nativeFixture(t, `Host interactive
   ChallengeResponseAuthentication yes
   PreferredAuthentications keyboard-interactive
   ConnectionAttempts 3
Host invalid
   ConnectionAttempts 0
Host *
   PasswordAuthentication no
   PubkeyAuthentication no
   KbdInteractiveAuthentication no
`)
	c, err := m.Resolve("interactive", "")
	if err != nil || !c.Options.InteractiveAuth || len(c.Options.Blocked) > 0 ||
		len(c.Options.Ignored) > 0 ||
		c.Options.ConnectionAttempts != 3 {
		t.Fatalf("first setting or method ignored %v %v", c.Options, err)
	}
	for _, host := range []string{"invalid", "disabled"} {
		c, err = m.Resolve(host, "")
		if err != nil || len(c.Options.Blocked) == 0 {
			t.Fatal("expected blocked profile")
		}
	}
}
