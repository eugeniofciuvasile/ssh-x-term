package ssh

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh/knownhosts"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

func TestFirstUseTrust(t *testing.T) {
	for _, missing := range []bool{false, true} {
		const addr = "[::1]:2201"
		key := testHostKey(t)
		o := &config.SSHOptions{}
		original := "# preserved\r\n# trailing"
		path := hostFile(t, original)
		if missing {
			if err := os.RemoveAll(filepath.Dir(path)); err != nil {
				t.Fatal(err)
			}
			o.HostKeyAlias = "service"
		}
		var change *HostKeyChange
		err := checkHost(t, o, addr, key)
		if !errors.As(err, &change) || !change.Unknown() || change.Saved() != "" ||
			change.AddsAlgorithm() {
			t.Fatal("missing first use review", err)
		}
		backup, err := change.Save()
		if err != nil {
			t.Fatal(err)
		}
		if missing {
			if backup != "" {
				t.Fatal("spurious backup")
			}
		} else {
			assertFile(t, backup, original)
		}
		got, err := os.ReadFile(path)
		if err != nil || !strings.Contains(string(got), "|1|") {
			t.Fatal("no hashed entry", err)
		}
		if err := checkHost(t, o, addr, key); err != nil {
			t.Fatal(err)
		}
		if err := checkHost(
			t,
			o,
			addr,
			testHostKey(t),
		); !errors.As(err, &change) ||
			change.Unknown() {
			t.Fatal("rotation treated as first use")
		}
	}
}

func TestRejectUnsafeFirstUse(t *testing.T) {
	key := testHostKey(t)
	path := hostFile(t, "")
	for _, o := range []*config.SSHOptions{
		{KnownHosts: []string{path}},
		{BatchMode: true},
		{StrictHostKeyChecking: true},
		{GlobalKnownHosts: []string{path + ".other"}},
	} {
		var change *HostKeyChange
		err := checkHost(t, o, "app:22", key)
		if err == nil || errors.As(err, &change) {
			t.Fatal("unexpected trust prompt", err)
		}
	}
	var change *HostKeyChange
	o := &config.SSHOptions{}
	if !errors.As(checkHost(t, o, "app:22", key), &change) {
		t.Fatal("no review")
	}
	revoked := "@revoked " + knownhosts.Line([]string{"app"}, key) + "\n"
	if err := os.WriteFile(path, []byte(revoked), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := change.Save(); !errors.Is(err, errHostFileChanged) {
		t.Fatal("accepted stale review")
	}
	if err := checkHost(t, o, "app:22", key); err == nil || errors.As(err, &change) {
		t.Fatal("offered revoked key")
	}
	assertFile(t, path, revoked)
}
