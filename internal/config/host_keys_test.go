package config

import (
	"os"
	"strings"
	"testing"
)

func TestProfileFingerprintScope(t *testing.T) {
	h := t.TempDir()
	t.Setenv("HOME", h)
	t.Setenv("USERPROFILE", h)
	cfg, err := LoadHostPins()
	if err != nil {
		t.Fatal(err)
	}
	stale, err := LoadHostPins()
	if err != nil {
		t.Fatal(err)
	}
	local := SSHConnection{ID: "shared", Host: "app.example", Port: 2222}
	fp := "SHA256:" + strings.Repeat("A", 43)
	if err := cfg.Save(local, "ssh-ed25519", "short"); err == nil {
		t.Fatal("partial fingerprint accepted")
	}
	if err := cfg.Save(local, "ssh-ed25519", fp); err != nil {
		t.Fatal(err)
	}
	if err := stale.Save(local, "", ""); err == nil {
		t.Fatal("concurrent edit lost")
	}
	s, err := LoadHostPins()
	if err != nil {
		t.Fatal(err)
	}
	if p, err := s.Get(local); err != nil || p.Fingerprint != fp {
		t.Fatal(p, err)
	}
	vault, err := parseVaultItems(
		[]byte(`[{"type":1,"id":"shared","login":{"uris":[{"uri":"ssh://app.example:2222"}]}}]`),
	)
	if err != nil {
		t.Fatal(err)
	}
	if p, err := s.Get(vault["shared"]); err != nil || p.Fingerprint != "" {
		t.Fatal("vault inherited a local fingerprint")
	}
	for _, change := range []func(*SSHConnection){
		func(c *SSHConnection) { c.Host = "elsewhere" },
		func(c *SSHConnection) { c.Port = 2200 },
		func(c *SSHConnection) { c.Options = &SSHOptions{HostKeyAlias: "changed"} },
		func(c *SSHConnection) { c.Options = &SSHOptions{KnownHosts: []string{"managed"}} },
	} {
		c := local
		change(&c)
		if _, err := s.Get(c); err == nil {
			t.Fatal("silently reused fingerprint for another destination or trust source")
		}
	}
	if err := s.Save(local, "", ""); err != nil {
		t.Fatal(err)
	}
	if p, err := s.Get(local); err != nil || p.Fingerprint != "" {
		t.Fatal("failed to restore default verification")
	}
	if err := os.WriteFile(s.path, []byte("null"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadHostPins(); err == nil {
		t.Fatal("invalid trust file accepted")
	}
}
