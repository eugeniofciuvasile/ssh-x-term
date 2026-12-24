package config

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func inventoryManager(tb testing.TB, count int) *SSHConfigManager {
	tb.Helper()
	home := tb.TempDir()
	tb.Setenv("HOME", home)
	tb.Setenv("USERPROFILE", home)
	m, err := NewSSHConfigManager()
	if err != nil {
		tb.Fatal(err)
	}
	dir := filepath.Dir(m.ConfigPath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		tb.Fatal(err)
	}
	var hosts strings.Builder
	for i := range count {
		fmt.Fprintf(&hosts, "Host app-%05d\n  HostName app-%05d.example.invalid\n", i, i)
	}
	if err := os.WriteFile(filepath.Join(dir, "nodes"), []byte(hosts.String()), 0600); err != nil {
		tb.Fatal(err)
	}
	rules := "Include nodes\nHost app-*\n  User ops\n  Port 2222\n  IdentityFile ~/.ssh/%n\n"
	if err := os.WriteFile(m.ConfigPath, []byte(rules), 0600); err != nil {
		tb.Fatal(err)
	}
	return m
}

func TestLargeInventoryReadOnly(t *testing.T) {
	m := inventoryManager(t, 10000)
	include := filepath.Join(filepath.Dir(m.ConfigPath), "nodes")
	original, err := os.ReadFile(include)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Load(); err != nil {
		t.Fatal(err)
	}
	all := m.ListConnections()
	if len(all) != 10000 {
		t.Fatalf("expected 10000 entries, got %d", len(all))
	}
	seen := map[string]bool{}
	for i, c := range all {
		alias := fmt.Sprintf("app-%05d", i)
		if c.Name != alias || c.Host != alias+".example.invalid" || c.Port != 2222 ||
			c.Username != "ops" || c.KeyFile != "~/.ssh/"+alias || c.ID == "" || seen[c.ID] {
			t.Fatalf("incorrect resolution at index %d", i)
		}
		seen[c.ID] = true
	}
	if after, err := os.ReadFile(include); err != nil || !bytes.Equal(original, after) {
		t.Fatal("include changed", err)
	}
}

func BenchmarkInventoryLoad(b *testing.B) {
	for _, n := range []int{1000, 10000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			m := inventoryManager(b, n)
			b.ReportAllocs()
			for b.Loop() {
				if err := m.Load(); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func TestPathTokenExpansion(t *testing.T) {
	c := SSHConnection{Host: "host%p", Port: 2222, Username: "reader"}
	original := "~/%u/%r/%h/%n/%p/%%/%x/%%n/%"
	want := "~/local/reader/host%p/app/2222/%/%x/%n/%"
	if got := expandPathTokens(original, "app", "local", &c); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
