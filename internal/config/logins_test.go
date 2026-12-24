package config

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"
)

func TestAlternateLoginsAreExplicitAndBoundToDestination(t *testing.T) {
	const source = `Host app
 HostName example.test
 User standard
 IdentityFile ~/.ssh/%r
Match originalhost app user reader
 Port 2222
`
	m := nativeFixture(t, source)
	if err := m.Load(); err != nil {
		t.Fatal(err)
	}
	id := m.ListConnections()[0].ID
	if err := keyring.Set(keyringService, id, "standard-test"); err != nil {
		t.Fatal(err)
	}
	for _, user := range []string{"reader", "operator"} {
		if err := m.SaveLogin(id, user, user+"-test"); err != nil {
			t.Fatal(err)
		}
	}
	if err := m.SetFavorite(id, true); err != nil {
		t.Fatal(err)
	}
	if err := m.Load(); err != nil {
		t.Fatal(err)
	}
	if len(m.Logins(id)) != 2 {
		t.Fatal("login metadata lost")
	}
	c, err := m.ConnectAs(id, "reader", true)
	if err != nil || c.Port != 2222 || !strings.HasSuffix(c.KeyFile, "/reader") || !c.OneTime ||
		len(c.Tunnels) != 0 {
		t.Fatal("incorrect alternate resolution", err)
	}
	if key, err := keyring.Get(keyringService, c.LoginKey()); err != nil || key != "reader-test" {
		t.Fatal("wrong password mapping")
	}
	typed, err := m.ConnectAs(id, "reader", false)
	if err != nil || typed.LoginKey() != "" || typed.Password != "" {
		t.Fatal("one-time user inherited credential")
	}
	other, err := m.ConnectAs(id, "operator", true)
	if err != nil || other.LoginKey() == c.LoginKey() {
		t.Fatal("shared keyring identity")
	}
	data, err := os.ReadFile(m.statePath)
	if err != nil || bytes.Contains(data, []byte("-test")) {
		t.Fatal("password in local state")
	}
	before, err := os.ReadFile(m.ConfigPath)
	if err != nil || string(before) != source {
		t.Fatal("source changed")
	}
	changed := strings.Replace(source, "example.test", "moved.test", 1)
	if err := os.WriteFile(m.ConfigPath, []byte(changed), 0600); err != nil {
		t.Fatal(err)
	}
	if err := m.Load(); err != nil {
		t.Fatal(err)
	}
	if _, err := m.ConnectAs(id, "reader", true); err == nil {
		t.Fatal("login followed changed destination")
	}
	if err := m.ForgetLogin(id, "reader"); err != nil {
		t.Fatal(err)
	}
	if err := m.DeleteConnection(id); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{c.LoginKey(), other.LoginKey()} {
		if _, err := keyring.Get(keyringService, key); !errors.Is(err, keyring.ErrNotFound) {
			t.Fatal("orphaned keyring entry")
		}
	}
	if key, err := keyring.Get(keyringService, id); err != nil || key != "standard-test" {
		t.Fatal("default changed")
	}
}

func TestLoginRejectsStaleWriteAndDisabledMethod(t *testing.T) {
	m := nativeFixture(t, "Host app\n  PasswordAuthentication no\n")
	if err := m.Load(); err != nil {
		t.Fatal(err)
	}
	id := m.ListConnections()[0].ID
	if err := m.SaveLogin(id, "reader", "test"); err == nil {
		t.Fatal("saved disabled password")
	}
	other, err := NewSSHConfigManager()
	if err != nil {
		t.Fatal(err)
	}
	if err := other.Load(); err != nil {
		t.Fatal(err)
	}
	if err := m.SaveLogin(id, "reader", ""); err != nil {
		t.Fatal(err)
	}
	if err := other.SaveLogin(id, "other", ""); err == nil {
		t.Fatal("stale edit accepted")
	}
}
