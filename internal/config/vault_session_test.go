package config

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestVaultCredentialsStayOutOfArguments(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX test CLI")
	}
	h := t.TempDir()
	isolatedHome(t, h)
	t.Setenv("PATH", h)
	t.Setenv("BW_SESSION", "outside-session")
	// The fixture only accepts the authenticator code on its standard input.
	const cli = `#!/bin/sh
set -eu
case "$1" in
 config) test "$2" = server ;;
 login)
   test "$2" = "user@example.test"
   test "$3" = --method
   test "$4" = 0
   test "$SXT_BW_PASSWORD" = "test-only"
   test -z "${BW_SESSION-}"
   case "$*" in *--code*|*419283*|*test-only*) exit 32 ;; esac
   read -r code
   test "$code" = "419283"
   echo "sample-session" ;;
 status)
   test -z "${BW_SESSION-}"
   echo '{"status":"locked","userEmail":"user@example.test"}' ;;
 *) exit 5 ;;
esac
`
	if err := os.WriteFile(filepath.Join(h, "bw"), []byte(cli), 0700); err != nil {
		t.Fatal(err)
	}
	profile := &BitwardenConfig{Email: "user@example.test", ServerURL: BitwardenCloud}
	b, err := NewBitwardenManager(profile)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	for _, code := range []string{"12345", "abcdef", "123456\n", "4192834"} {
		if err := b.Login("test-only", code); err == nil || strings.Contains(err.Error(), code) {
			t.Fatal("invalid code accepted or exposed")
		}
	}
	if err := b.Login("test-only", "419283"); err != nil {
		t.Fatal(err)
	}
	if key, err := b.SessionKey(); key != "sample-session" || err != nil {
		t.Fatal("missing session")
	}
	b.items["sample"] = SSHConnection{ID: "sample", Password: "temporary"}
	b.Close()
	if _, err := b.SessionKey(); err == nil || len(b.ListConnections()) != 0 {
		t.Fatal("retained state after closing")
	}
	external, err := NewBitwardenManager(&BitwardenConfig{})
	if err != nil {
		t.Fatal(err)
	}
	defer external.Close()
	external.RequireUnlock()
	logged, unlocked, err := external.Status()
	if !logged || unlocked || err != nil {
		t.Fatal("resumed external session after lock", err)
	}
	if os.Getenv("BW_SESSION") != "outside-session" {
		t.Fatal("changed the parent environment")
	}
}

func TestBrowserLoginUsesIsolatedProfileAndVerifiesAccount(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX test CLI")
	}
	home := t.TempDir()
	isolatedHome(t, home)
	t.Setenv("PATH", home)
	t.Setenv("BW_SESSION", "external-test")
	t.Setenv("SXT_BW_PASSWORD", "unexpected-test")
	const cli = `#!/bin/sh
set -eu
test -n "$BITWARDENCLI_APPDATA_DIR"
test -z "${BW_SESSION-}"
test -z "${SXT_BW_PASSWORD-}"
case "$1" in
 config) test "$2" = server && test "$3" = https://vault.example.test ;;
 login)
  test "$#" -eq 2
  test "$2" = --sso
  echo "untrusted output" >&2
  echo "untrusted browser URL"
  case "$SXT_TEST" in
   fail) exit 7 ;;
   wait) echo ready > "$HOME/ready"; exec /bin/sleep 30 ;;
  esac ;;
 status)
  echo '{"status":"locked","serverUrl":"https://vault.example.test",'
  printf '"userEmail":"%s@example.test"}' "$SXT_TEST" ;;
 *) exit 5 ;;
esac
`
	if err := os.WriteFile(filepath.Join(home, "bw"), []byte(cli), 0700); err != nil {
		t.Fatal(err)
	}
	account := BitwardenConfig{
		ServerURL: "https://vault.example.test",
		Email:     "reader@example.test",
	}
	b, err := NewBitwardenManager(&account)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	t.Setenv("SXT_TEST", "reader")
	if err := b.LoginSSO(); err != nil {
		t.Fatal(err)
	}
	if _, err := b.SessionKey(); err == nil {
		t.Fatal("SSO skipped unlock")
	}
	t.Setenv("SXT_TEST", "other")
	if err := b.LoginSSO(); !errors.Is(err, ErrVaultIdentity) {
		t.Fatal("wrong account accepted", err)
	}
	t.Setenv("SXT_TEST", "fail")
	if err := b.LoginSSO(); err == nil || strings.Contains(err.Error(), "untrusted") {
		t.Fatal("CLI failure leaked", err)
	}
	t.Setenv("SXT_TEST", "wait")
	done := make(chan error, 1)
	go func() { done <- b.LoginSSO() }()
	deadline := time.Now().Add(3 * time.Second)
	for {
		if _, err := os.Stat(filepath.Join(home, "ready")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("no browser request")
		}
		time.Sleep(10 * time.Millisecond)
	}
	b.Close()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("browser login did not stop")
	}
}
