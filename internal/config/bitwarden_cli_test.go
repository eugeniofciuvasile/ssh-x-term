//go:build sxtpilot

package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestBitwardenCLIStatus exercises an installed CLI without signing in. Both
// the fallback and account-specific CLI directories belong to this test.
func TestBitwardenCLIStatus(t *testing.T) {
	home := t.TempDir()
	dirs := []string{"HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA", "XDG_CONFIG_HOME"}
	for _, name := range dirs {
		t.Setenv(name, home)
	}
	fallback := filepath.Join(home, "unused")
	t.Setenv("BITWARDENCLI_APPDATA_DIR", fallback)
	manager, err := NewBitwardenManager(
		&BitwardenConfig{Email: "reader@example.invalid", ServerURL: BitwardenCloud},
	)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()
	if manager.External() ||
		filepath.Dir(manager.dataDir) != filepath.Join(home, ".config", "ssh-x-term", "bw") {
		t.Fatal("missing disposable Bitwarden profile")
	}
	for range 2 {
		signedIn, unlocked, err := manager.Status()
		if err != nil || signedIn || unlocked {
			t.Fatalf("expected signed-out state, error %v", err)
		}
	}
	if _, err := os.Stat(fallback); !os.IsNotExist(err) {
		t.Fatal("used the fallback CLI directory")
	}
	for _, cmd := range []struct {
		name  string
		flags []string
	}{
		{"login", []string{"--sso", "--method", "--passwordenv"}},
		{"unlock", []string{"--passwordenv"}},
	} {
		help, err := manager.runBW(nil, nil, cmd.name, "--help")
		if err != nil {
			t.Fatal(err)
		}
		for _, flag := range cmd.flags {
			if !strings.Contains(string(help), flag) {
				t.Errorf("missing CLI option %s %s", cmd.name, flag)
			}
		}
	}
}
