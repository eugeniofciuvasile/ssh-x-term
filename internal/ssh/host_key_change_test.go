package ssh

import (
	"crypto/ed25519"
	"errors"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

func testHostKey(t *testing.T) ssh.PublicKey {
	t.Helper()
	p, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	key, err := ssh.NewPublicKey(p)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func hostFile(t *testing.T, data string) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	path := filepath.Join(home, ".ssh", "known_hosts")
	if err := os.Mkdir(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func checkHost(t *testing.T, o *config.SSHOptions, addr string, key ssh.PublicKey) error {
	t.Helper()
	check, err := hostVerifier(o)
	if err != nil {
		t.Fatal(err)
	}
	return check.verify(addr, &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 22}, key)
}

func assertFile(t *testing.T, path, want string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil || string(b) != want {
		t.Fatalf("unexpected contents in %s, error %v", path, err)
	}
}

func TestReplaceOnlyReviewedHostKey(t *testing.T) {
	old, next := testHostKey(t), testHostKey(t)
	for _, tc := range []struct {
		address, alias string
		hashed         bool
	}{
		{"app.test:22", "", false},
		{"[::1]:2200", "", false},
		{"app.test:2200", "", true},
		{"app.test:2200", "host-alias", true},
	} {
		t.Run(tc.address+tc.alias, func(t *testing.T) {
			o := &config.SSHOptions{HostKeyAlias: tc.alias}
			record := knownhosts.Normalize(tc.address)
			if tc.alias != "" {
				record = tc.alias
			}
			name := record
			if tc.hashed {
				name = knownhosts.HashHostname(record)
			}
			before := "# generated\r\n" + knownhosts.Line(
				[]string{"other.test"},
				old,
			) + "\r\n  " + name + "\t" + old.Type() + "  "
			after := "  # " + string(encodedKey(old)) + "\r\n# no trailing newline"
			original := before + string(encodedKey(old)) + after
			path := hostFile(t, original)
			err := checkHost(t, o, tc.address, next)
			var change *HostKeyChange
			if !errors.As(err, &change) || change.Record() != record || change.Line() != 3 ||
				change.Endpoint() != tc.address {
				t.Fatalf("unexpected review %v", err)
			}
			assertFile(t, path, original)
			backup, err := change.Save()
			if err != nil {
				t.Fatal(err)
			}
			assertFile(t, backup, original)
			assertFile(t, path, before+string(encodedKey(next))+after)
			if err := checkHost(t, o, tc.address, next); err != nil {
				t.Fatal(err)
			}
			if checkHost(t, o, tc.address, old) == nil {
				t.Fatal("old key still accepted")
			}
			if _, err := change.Save(); !errors.Is(err, errHostFileChanged) {
				t.Fatal("replayed review", err)
			}
			if runtime.GOOS != "windows" {
				for _, file := range []string{backup, path} {
					info, err := os.Stat(file)
					if err != nil || info.Mode().Perm() != 0600 {
						t.Fatal("permissions", err)
					}
				}
			}
		})
	}
}

func TestNonEditableHostKeys(t *testing.T) {
	old, next := testHostKey(t), testHostKey(t)
	line := knownhosts.Line([]string{"app.test"}, old)
	for name, data := range map[string]string{
		"unknown":   "",
		"shared":    "other.test," + line,
		"wildcard":  strings.Replace(line, "app.", "*.", 1),
		"duplicate": line + "\n" + line,
		"revoked":   line + "\n@revoked " + knownhosts.Line([]string{"app.test"}, next),
		"authority": "@cert-authority " + line,
		"custom":    line,
	} {
		t.Run(name, func(t *testing.T) {
			path := hostFile(t, data)
			o := &config.SSHOptions{}
			if name == "custom" {
				custom := path + ".custom"
				if err := os.Rename(path, custom); err != nil {
					t.Fatal(err)
				}
				path = custom
				o.KnownHosts = []string{path}
			}
			err := checkHost(t, o, "app.test:22", next)
			var change *HostKeyChange
			if err == nil || errors.As(err, &change) {
				t.Fatalf("expected read-only failure, got %v", err)
			}
			assertFile(t, path, data)
		})
	}
}

func TestHostKeyChangeRejectsConcurrentEdit(t *testing.T) {
	data := knownhosts.Line([]string{"app.test"}, testHostKey(t))
	path := hostFile(t, data)
	var change *HostKeyChange
	if !errors.As(checkHost(t, &config.SSHOptions{}, "app.test:22", testHostKey(t)), &change) {
		t.Fatal("missing review")
	}
	edited := data + "\n# changed by another writer"
	if err := os.WriteFile(path, []byte(edited), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := change.Save(); !errors.Is(err, errHostFileChanged) {
		t.Fatalf("accepted stale review: %v", err)
	}
	assertFile(t, path, edited)
}

func TestGlobalHostTrust(t *testing.T) {
	personal, shared, next := testHostKey(t), testHostKey(t), testHostKey(t)
	record := knownhosts.Line([]string{"one.test"}, personal) + "\n"
	path := hostFile(t, record)
	global := filepath.Join(t.TempDir(), "global")
	data := knownhosts.Line([]string{"two.test"}, shared) + "\n"
	if err := os.WriteFile(global, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	o := &config.SSHOptions{GlobalKnownHosts: []string{global}}
	keys := map[string]ssh.PublicKey{"one.test:22": personal, "two.test:22": shared}
	for addr, key := range keys {
		if err := checkHost(t, o, addr, key); err != nil {
			t.Fatal(err)
		}
		var change *HostKeyChange
		if err := checkHost(t, o, addr, next); err == nil || errors.As(err, &change) {
			t.Fatal("mixed source editable", addr)
		}
	}
	assertFile(t, path, record)
	assertFile(t, global, data)
	data += "@revoked " + knownhosts.Line([]string{"one.test"}, personal) + "\n"
	if err := os.WriteFile(global, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	if err := checkHost(t, o, "one.test:22", personal); err == nil {
		t.Fatal("global revocation ignored")
	}
}
