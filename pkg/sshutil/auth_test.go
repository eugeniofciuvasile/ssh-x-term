package sshutil_test

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"golang.org/x/crypto/ssh"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/pkg/sshutil"
)

func TestDiscoveredPathLoads(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	dir := filepath.Join(home, ".ssh")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	block, err := ssh.MarshalPrivateKey(key, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	names := []string{"known_hosts.sxt-backup-test", "id_ed25519.pub", "config", "id_ed25519"}
	data := pem.EncodeToMemory(block)
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	paths := sshutil.ScanSSHKeys()
	if !slices.Equal(paths, []string{"~/.ssh/id_ed25519"}) {
		t.Fatal(paths)
	}
	if _, err := sshutil.GetKeyAuthMethod(paths[0]); err != nil {
		t.Fatal(err)
	}
}
