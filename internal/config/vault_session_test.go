package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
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
