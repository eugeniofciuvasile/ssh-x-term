//go:build sxtpilot

package ui

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/atotto/clipboard"
	"github.com/zalando/go-keyring"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

// Run only via scripts/test-linux-desktop.sh. A dedicated test process keeps
// mock keyrings, inherited session buses and the user's clipboard out of this run.
func TestIsolatedLinuxDesktop(t *testing.T) {
	home := os.Getenv("SXT_TEST_DESKTOP")
	if !strings.HasPrefix(home, "/tmp/sxt-desktop.") || os.Getenv("HOME") != home ||
		os.Getenv("XDG_RUNTIME_DIR") != home+"/run" || os.Getenv("XDG_DATA_HOME") != home+"/data" ||
		!strings.HasPrefix(os.Getenv("XAUTHORITY"), home+"/") ||
		os.Getenv("DBUS_SESSION_BUS_ADDRESS") == "" || os.Getenv("DISPLAY") == "" {
		t.Fatal("run with scripts/test-linux-desktop.sh")
	}
	t.Run("Keyring", exerciseKeyring)
	t.Run("Clipboard", exerciseClipboard)
}

func exerciseKeyring(t *testing.T) {
	store, err := config.NewSSHConfigManager()
	if err != nil {
		t.Fatal(err)
	}
	c := config.SSHConnection{
		ID:          "desktop-test",
		Name:        "fixture",
		Host:        "fixture.invalid",
		Port:        22,
		Username:    "operator",
		UsePassword: true,
		Password:    "synthetic-default",
	}
	if err := store.AddConnection(c); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveLogin(c.ID, "reader", "synthetic-reader"); err != nil {
		t.Fatal(err)
	}
	if err := store.Load(); err != nil {
		t.Fatal(err)
	}
	current, ok := store.GetConnection(c.ID)
	if !ok || current.Password != c.Password {
		t.Fatal("default login round trip failed")
	}
	other, err := store.ConnectAs(c.ID, "reader", true)
	if err != nil {
		t.Fatal(err)
	}
	value, err := keyring.Get("ssh-x-term", other.LoginKey())
	if err != nil || value != "synthetic-reader" {
		t.Fatal("alternate login round trip failed")
	}
	if err := store.DeleteConnection(c.ID); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{c.ID, other.LoginKey()} {
		if _, err := keyring.Get("ssh-x-term", id); !errors.Is(err, keyring.ErrNotFound) {
			t.Fatal("keyring cleanup failed")
		}
	}
}

func exerciseClipboard(t *testing.T) {
	m := NewModel()
	defer m.Close()
	expect := func(want string) {
		t.Helper()
		got, err := clipboard.ReadAll()
		if err != nil || got != want {
			t.Fatalf("clipboard state did not match, read error %v", err)
		}
	}
	copyValue := func(value string) func() {
		t.Helper()
		alarm, err := m.credentialClipboard.copy(value, 150*time.Millisecond)
		if err != nil {
			t.Fatal(err)
		}
		expect(value)
		return func() {
			if runCommand(t, alarm).(clipboardExpiry).failed {
				t.Fatal("expiry failed")
			}
		}
	}
	expire := copyValue("test-copy")
	expire()
	expect("")
	expire = copyValue("test-copy-two")
	if err := clipboard.WriteAll("newer-copy"); err != nil {
		t.Fatal(err)
	}
	expire()
	expect("newer-copy")
	openFixtureVault(t, m)
	copyValue("test-on-lock")
	m.lockVault()
	expect("")
}
