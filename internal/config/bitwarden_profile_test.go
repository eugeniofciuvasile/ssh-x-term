package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestBitwardenProfileSelection(t *testing.T) {
	isolatedHome(t, t.TempDir())
	first, err := LoadBitwardenProfile()
	if err != nil || !first.Account.External() {
		t.Fatal("default should preserve the existing CLI")
	}
	stale, err := LoadBitwardenProfile()
	if err != nil {
		t.Fatal(err)
	}
	for _, server := range []string{
		"http://example.test",
		"https://example.test:0",
		"https://example.test:65536",
		"https://example.test:",
		"https://user:pass@example.test",
		"https://example.test?q=test",
		"https://example.test/#secret",
		"file:///tmp/x",
		"--help",
	} {
		if _, err := BitwardenAccount(server, "user@example.test"); err == nil {
			t.Errorf("accepted %q", server)
		}
	}
	for _, email := range []string{"", "--bad@example.test", "a", "A <a@example.test>"} {
		if _, err := BitwardenAccount("", email); err == nil {
			t.Errorf("accepted %q", email)
		}
	}
	account, err := BitwardenAccount("https://Vault.Example.test:443/bw/", "user@example.test")
	if err != nil || account.ServerURL != "https://vault.example.test:443/bw" {
		t.Fatal(account, err)
	}
	if err := first.Save(account); err != nil {
		t.Fatal(err)
	}
	if err := stale.Save(BitwardenConfig{}); err == nil {
		t.Fatal("lost concurrent save")
	}
	loaded, err := LoadBitwardenProfile()
	if err != nil || loaded.Account != account {
		t.Fatal("selection did not survive reload", err)
	}
	if runtime.GOOS != "windows" {
		if info, err := os.Stat(loaded.path); err != nil || info.Mode().Perm() != 0600 {
			t.Fatal("profile is not private", err)
		}
	}
	if err := loaded.Save(BitwardenConfig{}); err != nil {
		t.Fatal(err)
	}
	reset, err := LoadBitwardenProfile()
	if err != nil || !reset.Account.External() {
		t.Fatal("could not restore external CLI")
	}
}

func TestBitwardenIsolatedStatus(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX fixture")
	}
	h := t.TempDir()
	isolatedHome(t, h)
	t.Setenv("BW_SESSION", "external-fixture")
	t.Setenv("BW_CLIENTSECRET", "external-fixture")
	t.Setenv("BITWARDENCLI_APPDATA_DIR", filepath.Join(h, "external"))
	t.Setenv("PATH", h)
	bin := `#!/bin/sh
set -eu
case "$1" in
 status)
   if [ "$BITWARDENCLI_APPDATA_DIR" = "$HOME/external" ]; then
     test "$BW_SESSION" = external-fixture
     echo '{"status":"unlocked","userEmail":"external@example.test"}'
   else
     test -z "${BW_SESSION-}"
     test -z "${BW_CLIENTSECRET-}"
     test -d "$BITWARDENCLI_APPDATA_DIR"
     echo '{"status":"locked","serverUrl":"https://vault.example.test",
      "userEmail":"one@example.test"}'
   fi ;;
 unlock) test "$SXT_BW_PASSWORD" = "test-only"; echo fixture-session ;;
 list) test "$BW_SESSION" = fixture-session
     echo '[{"type":1,"id":"same","login":{"uris":[{"uri":"ssh://test.example"}]}}]' ;;
 *) exit 4 ;;
esac
`
	if err := os.WriteFile(filepath.Join(h, "bw"), []byte(bin), 0700); err != nil {
		t.Fatal(err)
	}
	account := BitwardenConfig{ServerURL: "https://vault.example.test", Email: "one@example.test"}
	a, err := NewBitwardenManager(&account)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	if logged, unlocked, err := a.Status(); err != nil || !logged || unlocked {
		t.Fatal("unexpected state", err)
	}
	if err := a.Unlock("test-only"); err != nil {
		t.Fatal(err)
	}
	if err := a.Load(); err != nil {
		t.Fatal(err)
	}
	item := a.ListConnections()[0]
	if item.WorkspaceID() == item.ID {
		t.Fatal("workspace item not scoped")
	}
	account.Email = "other@example.test"
	b, err := NewBitwardenManager(&account)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	if a.dataDir == b.dataDir {
		t.Fatal("different accounts share state")
	}
	if _, _, err := b.Status(); err != ErrVaultIdentity {
		t.Fatal("accepted different identity", err)
	}
	defaultCLI, err := NewBitwardenManager(&BitwardenConfig{})
	if err != nil {
		t.Fatal(err)
	}
	defer defaultCLI.Close()
	if _, ok, err := defaultCLI.Status(); err != nil || !ok {
		t.Fatal("lost external CLI", err)
	}
}
