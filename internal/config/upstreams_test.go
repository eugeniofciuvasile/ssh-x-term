package config

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"
)

func TestUpstreamProfiles(t *testing.T) {
	m := nativeFixture(t, "Host a b\n User ops\n")
	if err := m.Load(); err != nil {
		t.Fatal(err)
	}
	a, b := m.connections[0], m.connections[1]
	s, err := LoadUpstreams()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(s.path); !os.IsNotExist(err) {
		t.Fatal("discovery wrote proxy settings")
	}
	const secret = "synthetic-secret"
	p := Upstream{Name: "Office", Host: "proxy.invalid", Port: 1080, Kind: SOCKS5, User: "user"}
	if _, err := s.SaveProfile(p, secret); err == nil {
		t.Fatal("accepted remote cleartext credential")
	}
	p.TLS = true
	id, err := s.SaveProfile(p, secret)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []SSHConnection{a, b} {
		if err := s.Assign(c, id); err != nil {
			t.Fatal(err)
		}
	}
	before := s.Profiles[0]
	p = before
	p.Name = "Office renamed"
	if _, err := s.SaveProfile(p, ""); err != nil {
		t.Fatal(err)
	}
	if err := s.Remove(id); err == nil {
		t.Fatal("deleted referenced profile")
	}
	if s.Uses(id) != 2 {
		t.Fatal("lost assignment")
	}
	for _, c := range []SSHConnection{a, b} {
		route, err := UpstreamFor(c)
		if err != nil || route == nil || route.Name != p.Name {
			t.Fatal("missing route", err)
		}
		if got, err := route.Password(); err != nil || got != secret {
			t.Fatal("password lost")
		}
		if strings.Contains(route.Summary(), route.Reference) {
			t.Fatal("disclosed reference")
		}
	}
	vault := a
	vault.fromVault = true
	if r, err := s.Route(vault); r != nil || err != nil {
		t.Fatal("cross-provider assignment")
	}
	if err := s.Assign(vault, id); err != nil {
		t.Fatal(err)
	}
	other := vault
	other.vaultScope = "other"
	if s.Assigned(other) != "" {
		t.Fatal("cross-account assignment")
	}
	alt, err := m.ConnectAs(a.ID, "reader", false)
	if err != nil || s.Assigned(alt) != id {
		t.Fatal("lost assignment on alternate login")
	}
	if err := s.Assign(alt, ""); err == nil {
		t.Fatal("one-time login rewrote assignment")
	}
	p.Host = "different.invalid"
	if _, err := s.SaveProfile(p, ""); err == nil {
		t.Fatal("reused a password for a different endpoint")
	}
	if _, err := p.Password(); err == nil {
		t.Fatal("leaked old password to a different endpoint")
	}
	if _, err := s.SaveProfile(p, "rotated-secret"); err != nil {
		t.Fatal(err)
	}
	if _, err := before.Password(); err == nil {
		t.Fatal("old credential retained")
	}
	data, err := os.ReadFile(s.path)
	if err != nil || bytes.Contains(data, []byte("secret")) {
		t.Fatal("unsafe storage", err)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(s.path)
		if err != nil || info.Mode().Perm() != 0600 {
			t.Fatal("unsafe mode", err)
		}
	}
	for _, c := range []SSHConnection{a, b, vault} {
		if err := s.Assign(c, ""); err != nil {
			t.Fatal(err)
		}
	}
	last := s.Profiles[0]
	if err := s.Remove(id); err != nil {
		t.Fatal(err)
	}
	if _, err := last.Password(); err == nil {
		t.Fatal("keyring retained removed login")
	}
	if p, err := UpstreamFor(a); p != nil || err != nil {
		t.Fatal("direct did not clear route")
	}
	requireContents(t, m.ConfigPath, "Host a b\n User ops\n")
}

func TestUpstreamConflicts(t *testing.T) {
	isolatedHome(t, t.TempDir())
	s, err := LoadUpstreams()
	if err != nil {
		t.Fatal(err)
	}
	hop := SSHConnection{ID: "gateway"}
	host := SSHConnection{ID: "app", Options: &SSHOptions{Jumps: []SSHConnection{hop}}}
	for _, name := range []string{"a", "b"} {
		p := Upstream{Name: name, Kind: HTTPConnect, Host: "localhost", Port: 3128}
		if _, err := s.SaveProfile(p, ""); err != nil {
			t.Fatal(err)
		}
	}
	a, b := s.Profiles[0].ID, s.Profiles[1].ID
	if err := s.Assign(hop, a); err != nil {
		t.Fatal(err)
	}
	if err := s.Assign(host, b); err == nil {
		t.Fatal("accepted conflicting proxies")
	}
	if p, err := s.Route(host); err != nil || p.ID != a {
		t.Fatal("ignored jump assignment")
	}
	stale, err := LoadUpstreams()
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Assign(host, a); err != nil {
		t.Fatal(err)
	}
	p := stale.Profiles[0]
	p.User = "test"
	p.TLS = true
	_, err = stale.SaveProfile(p, "temporary-fixture")
	if err == nil || stale.Profiles[0].Reference != "" {
		t.Fatal("stale edit published new credentials")
	}
	if err := stale.Assign(host, ""); err == nil {
		t.Fatal("accepted stale write")
	}
	broken := []byte(`{"version":1,"assignments":{"local:app":"missing"}}`)
	if err := os.WriteFile(s.path, broken, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := UpstreamFor(host); err == nil {
		t.Fatal("missing proxy became direct")
	}
}

func TestUpstreamValidation(t *testing.T) {
	isolatedHome(t, t.TempDir())
	s, err := LoadUpstreams()
	if err != nil {
		t.Fatal(err)
	}
	p := Upstream{Name: "Test", Kind: SOCKS5, Port: 1080}
	invalid := []string{"", ":", "host:2", "host\r\nX:", "a b", "a/b",
		"user@host", "a..b", "::1%lo"}
	for _, host := range invalid {
		p.Host = host
		if _, err := s.SaveProfile(p, ""); err == nil {
			t.Fatalf("invalid host accepted %q", host)
		}
	}
	p.Host, p.User = "::1", "local"
	keyring.MockInitWithError(errors.New("sensitive provider message"))
	defer keyring.MockInit()
	_, err = s.SaveProfile(p, "dummy")
	if err == nil || strings.Contains(err.Error(), "sensitive") {
		t.Fatal("unsafe keyring error")
	}
	if len(s.Profiles) != 0 {
		t.Fatal("partial save")
	}
	if _, err := os.Stat(filepath.Clean(s.path)); !os.IsNotExist(err) {
		t.Fatal("published partial file")
	}
}
