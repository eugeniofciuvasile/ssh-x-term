package config

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

func tagFixture(t *testing.T) *HostTags {
	t.Helper()
	h := t.TempDir()
	t.Setenv("HOME", h)
	t.Setenv("USERPROFILE", h)
	tags, err := LoadHostTags()
	if err != nil {
		t.Fatal(err)
	}
	return tags
}

func TestTagsArePrivateAndSeparateFromNames(t *testing.T) {
	store := tagFixture(t)
	stale := store.Draft()
	host := SSHConnection{ID: "first", Name: "[PROD] Example", Password: "never-save-this"}
	if len(store.For(host)) != 0 {
		t.Fatal("parsed a label out of the name")
	}
	for _, name := range []string{"Prod", "Finance"} {
		if err := store.Label("", name); err != nil {
			t.Fatal(err)
		}
	}
	store.Set(host, []string{"Finance", "Prod"})
	if err := store.Save(); err != nil {
		t.Fatal(err)
	}
	if err := stale.Save(); err == nil {
		t.Fatal("stale write accepted")
	}
	content, err := os.ReadFile(store.path)
	if err != nil || bytes.Contains(content, []byte(host.Name)) ||
		bytes.Contains(content, []byte(host.Password)) {
		t.Fatal("copied profile data", err)
	}
	if runtime.GOOS != "windows" {
		if info, err := os.Stat(store.path); err != nil || info.Mode().Perm() != 0600 {
			t.Fatal("permissions", err)
		}
	}
	loaded, err := LoadHostTags()
	if err != nil || !slices.Equal(loaded.For(host), []string{"Finance", "Prod"}) {
		t.Fatal("round trip", err)
	}
	vault := host
	vault.fromVault = true
	if len(loaded.For(vault)) != 0 {
		t.Fatal("assignment leaked across providers")
	}
	d := loaded.Draft()
	d.Set(vault, []string{"Finance"})
	if err := d.Label("Finance", "Sales"); err != nil {
		t.Fatal(err)
	}
	if d.For(vault)[0] != "Sales" || d.For(host)[0] != "Sales" || loaded.For(host)[0] != "Finance" {
		t.Fatal("draft rename escaped or missed a host")
	}
	if err := d.RemoveUnused(1); err == nil {
		t.Fatal("removed assigned label")
	}
	if err := d.Label("", "PROD"); err == nil {
		t.Fatal("case duplicate allowed")
	}
	if err := d.Label("", "a\nb"); err == nil {
		t.Fatal("control character accepted")
	}
	if _, err := os.Stat(
		filepath.Join(filepath.Dir(store.path), "profiles.json"),
	); !os.IsNotExist(
		err,
	) {
		t.Fatal("unexpected profile write")
	}
}

func TestTagOrderPreservesManualRanks(t *testing.T) {
	s := tagFixture(t)
	s.Labels = []string{"Zulu", "alpha"}
	hosts := []SSHConnection{
		{ID: "a", Order: 0},
		{ID: "b", Order: 1},
		{ID: "c", Order: 2},
		{ID: "d", Pinned: true, Order: 3},
	}
	s.Set(hosts[1], []string{"alpha", "Zulu"})
	s.Set(hosts[2], []string{"Zulu"})
	s.Set(hosts[3], []string{"Zulu"})
	for _, tc := range []struct {
		order TagOrder
		want  string
	}{{TagNumberOrder, "dcba"}, {TagNameOrder, "bdca"}, {ManualOrder, "dabc"}} {
		s.Order = tc.order
		ordered := SortedConnections(hosts)
		s.Group(ordered)
		var got string
		for _, c := range ordered {
			got += c.ID
		}
		if got != tc.want {
			t.Fatalf("%s got %s want %s", tc.order, got, tc.want)
		}
	}
}
