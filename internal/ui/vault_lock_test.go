package ui

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
)

func openFixtureVault(t *testing.T, m *Model) *config.BitwardenManager {
	t.Helper()
	m.openVault()
	b := m.bitwardenManager
	m.storageBackend = b
	c := config.SSHConnection{
		ID: "v", Name: "Vault host", Password: "test-only", Host: "test.invalid",
	}
	msg := BitwardenLoadConnectionsByCollectionMsg{Connections: []config.SSHConnection{c}}
	m.Update(vaultReply{b, msg})
	return b
}

func TestVaultIdleAndManualLock(t *testing.T) {
	m := inputFixture(t)
	defer m.Close()
	local := m.connectionList
	old := openFixtureVault(t, m)
	clock := m.vaultClock
	if clock == nil || clock.timeout != 15*time.Minute {
		t.Fatal("missing default idle timeout")
	}
	now := clock.lastInput
	m.Update(tea.MouseMsg{Action: tea.MouseActionMotion, X: 5, Y: 5})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 21})
	if clock.lastInput != now {
		t.Fatal("passive events extended the session")
	}
	if cmd := m.onVaultTimeout(vaultTimeout{clock}, now.Add(time.Minute)); cmd == nil {
		t.Fatal("early tick lost the alarm")
	}
	m.connectionList.ShowPassword(config.SSHConnection{Password: "sample"}, m.writeCredential)
	m.Update(runeKey("v"))
	if !strings.Contains(m.View(), "sample") {
		t.Fatal("fixture not revealed")
	}
	clock.lastInput = time.Now().Add(-16 * time.Minute)
	m.Update(vaultTimeout{clock})
	if m.connectionList != local || m.inVault() || !m.requireVaultUnlock || m.vaultClock != nil ||
		strings.Contains(m.View(), "sample") {
		t.Fatal("lock retained vault or credentials")
	}
	openFixtureVault(t, m)
	m.Update(vaultTimeout{clock})
	m.Update(vaultReply{old, BitwardenStatusMsg{LoggedIn: true}})
	if !m.inVault() {
		t.Fatal("old result changed a new vault")
	}
	m.Update(runeKey("L"))
	if m.inVault() || m.connectionList != local {
		t.Fatal("manual lock failed")
	}
}

func TestVaultLockPreservesLiveShellAndCancelsPending(t *testing.T) {
	m := inputFixture(t)
	defer m.Close()
	c := workspaceEndpoint(t)
	openFixtureVault(t, m)
	live := runCommand(t, m.addShell(c)).(shellEvent)
	read := m.onShell(live)
	p := m.desk.focused()
	m.addShell(c)
	pending := m.desk.focused()
	m.vaultClock.lastInput = time.Now().Add(-time.Hour)
	m.Update(actionKey("enter"))
	if m.state != StateConnectionList || len(m.desk.tabs) != 1 || m.desk.focused() != p ||
		!pending.term.IsFinished() {
		t.Fatal("wrong shell ownership after idle lock")
	}
	m.Update(shellEvent{pending.term, components.SSHPasswordRequiredMsg{Connection: c}})
	if m.sshPassphraseForm != nil {
		t.Fatal("late prompt reopened")
	}
	m.showTab(0)
	m.Update(runeKey("live"))
	echo := runCommand(t, read).(shellEvent)
	if string(echo.msg.(components.SSHOutputMsg).Data) != "live" {
		t.Fatal("lost live shell")
	}
}

func TestCredentialExpiryPreservesNewClipboard(t *testing.T) {
	var value string
	c := &credentialClipboard{
		read:  func() (string, error) { return value, nil },
		write: func(s string) error { value = s; return nil },
	}
	c.copy("first", time.Minute)
	old := c.generation
	c.copy("second", time.Minute)
	if err := c.clear(old); err != nil || value != "second" {
		t.Fatal("old timer cleared new copy")
	}
	value = "ordinary clipboard"
	if err := c.clear(0); err != nil || value != "ordinary clipboard" {
		t.Fatal("unrelated copy cleared")
	}
	alarm, err := c.copy("temporary", time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	result := runCommand(t, alarm).(clipboardExpiry)
	if result.failed || value != "" || c.tracked {
		t.Fatal("credential was not cleared")
	}
	if cmd, err := c.copy("off", 0); err != nil || cmd != nil || c.tracked {
		t.Fatal("timer still enabled")
	}
	c.copy("keep", time.Minute)
	c.read = func() (string, error) { return "", errors.New("unavailable") }
	if c.clear(0) == nil || value != "keep" {
		t.Fatal("failed read must not trigger a write")
	}
}

func TestLockClearsCopiedPassword(t *testing.T) {
	m := inputFixture(t)
	defer m.Close()
	openFixtureVault(t, m)
	var clipboard string
	m.credentialClipboard.read = func() (string, error) { return clipboard, nil }
	m.credentialClipboard.write = func(text string) error { clipboard = text; return nil }
	m.connectionList.ShowPassword(config.SSHConnection{Password: "temp-value"}, m.writeCredential)
	m.Update(runeKey("c"))
	if clipboard != "temp-value" {
		t.Fatal("credential dialog skipped clipboard policy")
	}
	m.lockVault()
	if clipboard != "" {
		t.Fatal("lock left the copied password on the clipboard")
	}
}

func TestVaultAndClipboardTimeoutPreferences(t *testing.T) {
	m := inputFixture(t)
	defer m.Close()
	m.openSettings()
	m.preferences.index = 9
	m.Update(actionKey("left"))
	m.Update(actionKey("down"))
	m.Update(actionKey("right"))
	m.Update(actionKey("enter"))
	settings, err := config.LoadSettings()
	if err != nil || settings.VaultIdleMinutes != 5 || settings.CredentialSeconds != 60 {
		t.Fatalf("settings did not persist: %+v %v", settings, err)
	}
	m.settings.VaultIdleMinutes = 0
	openFixtureVault(t, m)
	if m.vaultClock != nil {
		t.Fatal("disabled timeout scheduled")
	}
}
