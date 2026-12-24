package ssh

import (
	"crypto/ed25519"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

func TestNativeAliasResolution(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
	if err := os.Mkdir(filepath.Join(dir, ".ssh"), 0700); err != nil {
		t.Fatal(err)
	}
	profiles, err := config.NewSSHConfigManager()
	if err != nil {
		t.Fatal(err)
	}
	const fixture = `Host app
  HostName app.example.org
  User ops
  ProxyJump relay
  IdentityFile ~/.ssh/one
  IdentityFile ~/.ssh/two
Host * !relay
  Port 2222
`
	if err := os.WriteFile(profiles.ConfigPath, []byte(fixture), 0600); err != nil {
		t.Fatal(err)
	}
	if err := profiles.Load(); err != nil {
		t.Fatal(err)
	}
	c, err := profiles.Resolve("app", "reader")
	if err != nil {
		t.Fatal(err)
	}
	if c.Host != "app.example.org" || c.Username != "reader" || c.Port != 2222 || !c.OneTime ||
		len(c.Options.Jumps) != 1 ||
		c.Options.Jumps[0].Host != "relay" ||
		c.Options.Jumps[0].Port != 22 ||
		!slices.Equal(c.Options.IdentityFiles, []string{"~/.ssh/one", "~/.ssh/two"}) {
		t.Fatalf("incorrect native resolution %+v %+v", c, c.Options)
	}
}

func TestInvalidAlias(t *testing.T) {
	for _, alias := range []string{
		"",
		"-v",
		"*",
		"!internal",
		"app other",
		"ops@server",
		"app\nother",
	} {
		if config.ValidAlias(alias) {
			t.Errorf("accepted %q", alias)
		}
	}
}

func TestNativeHostTrust(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	path := filepath.Join(home, ".ssh", "known_hosts")
	host := "app.example.org:2222"
	remote := &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 2222}
	makeKey := func() ssh.PublicKey {
		pub, _, err := ed25519.GenerateKey(nil)
		if err != nil {
			t.Fatal(err)
		}
		key, err := ssh.NewPublicKey(pub)
		if err != nil {
			t.Fatal(err)
		}
		return key
	}
	key := makeKey()
	check, err := hostVerifier(&config.SSHOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if err := check.verify(
		host,
		remote,
		key,
	); err == nil ||
		!strings.Contains(err.Error(), ssh.FingerprintSHA256(key)) {
		t.Fatalf("missing first use diagnostic: %v", err)
	}
	if err := os.Mkdir(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	line := knownhosts.Line([]string{host}, key) + "\n"
	if err := os.WriteFile(path, []byte(line), 0600); err != nil {
		t.Fatal(err)
	}
	check, err = hostVerifier(&config.SSHOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if err := check.verify(host, remote, key); err != nil {
		t.Fatal(err)
	}
	if err := check.verify(
		host,
		remote,
		makeKey(),
	); err == nil ||
		!strings.Contains(err.Error(), "changed") {
		t.Fatalf("mismatch: %v", err)
	}
	if err := os.WriteFile(path, []byte("@revoked "+line), 0600); err != nil {
		t.Fatal(err)
	}
	check, err = hostVerifier(&config.SSHOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if err := check.verify(host, remote, key); err == nil {
		t.Fatal("revoked key accepted")
	}
}
