package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

func TestReconfigureFromSettingsAndHosts(t *testing.T) {
	m := inputFixture(t)
	defer m.Close()
	key := func(k string) { m.Update(actionKey(k)) }
	key(",")
	key("right")
	draft := m.preferences.draft.Theme
	if !strings.Contains(m.View(), "Bitwarden account") {
		t.Fatal("settings lacks setup")
	}
	m.Update(click(5, 12))
	if m.state != StateBitwardenConfig {
		t.Fatal("missing account form")
	}
	key("https://vault.example.test")
	key("tab")
	key("user@example.test")
	key("ctrl+s")
	if m.preferences == nil || m.preferences.draft.Theme != draft ||
		m.state != StateConnectionList {
		t.Fatal("lost draft")
	}
	key("esc")
	profile, err := config.LoadBitwardenProfile()
	if err != nil || profile.Account.Email != "user@example.test" {
		t.Fatal(profile, err)
	}
	header := ansi.Strip(m.header())
	before, _, ok := strings.Cut(header, "B Setup")
	if !ok {
		t.Fatal(header)
	}
	m.Update(click(lipgloss.Width(before)+1, 0))
	if m.state != StateBitwardenConfig || !strings.Contains(m.View(), "user@example.test") {
		t.Fatal("missing saved identity")
	}
	key("ctrl+u")
	key("esc")
	profile, err = config.LoadBitwardenProfile()
	if err != nil || profile.Account.ServerURL != "https://vault.example.test" {
		t.Fatal("cancel changed profile")
	}
	key("B")
	key("shift+tab")
	key("enter")
	profile, err = config.LoadBitwardenProfile()
	if err != nil || !profile.Account.External() {
		t.Fatal("default CLI not restored", err)
	}
}

func TestReconfigureWithVaultActive(t *testing.T) {
	m := inputFixture(t)
	defer m.Close()
	local := m.connectionList
	m.openVault()
	old := m.bitwardenManager
	m.storageBackend = old
	m.Update(
		vaultReply{
			old,
			BitwardenLoadConnectionsByCollectionMsg{
				Connections: []config.SSHConnection{{ID: "vault", Name: "Vault host"}},
			},
		},
	)
	m.Update(runeKey("B"))
	m.Update(actionKey("esc"))
	if !m.inVault() || m.connectionList == local {
		t.Fatal("cancel dropped the vault")
	}
	m.Update(runeKey("B"))
	m.Update(actionKey("tab"))
	m.Update(runeKey("new@example.test"))
	m.Update(actionKey("ctrl+s"))
	if m.inVault() || m.connectionList != local || m.bitwardenManager != nil {
		t.Fatal("old vault still visible")
	}
	m.Update(vaultReply{old, BitwardenStatusMsg{LoggedIn: true}})
	if m.state != StateConnectionList {
		t.Fatal("stale vault reply took focus")
	}
}

func TestChangeLockedVaultWithoutUnlock(t *testing.T) {
	m := inputFixture(t)
	defer m.Close()
	m.openVault()
	old := m.bitwardenManager
	m.Update(vaultReply{old, BitwardenStatusMsg{LoggedIn: true}})
	m.Update(actionKey("ctrl+r"))
	if m.state != StateBitwardenConfig || m.bitwardenUnlockForm != nil {
		t.Fatal("no reconfigure on unlock")
	}
	m.Update(actionKey("tab"))
	m.Update(runeKey("new@example.test"))
	_, cmd := m.Update(actionKey("ctrl+s"))
	if cmd == nil || m.bitwardenManager == old || !m.vaultPending {
		t.Fatal("missing new status request")
	}
	m.Update(vaultReply{m.bitwardenManager, BitwardenStatusMsg{}})
	if m.state != StateBitwardenLogin || !strings.Contains(m.View(), "new@example.test") {
		t.Fatal(m.View())
	}
	m.Update(actionKey("ctrl+r"))
	m.Update(actionKey("esc"))
	if m.state != StateConnectionList || m.bitwardenManager != nil {
		t.Fatal("cancel did not return to local hosts")
	}
}

func TestVaultSetupResizeAndClick(t *testing.T) {
	m := inputFixture(t)
	defer m.Close()
	m.Update(runeKey("B"))
	for _, w := range []int{38, 60, 92, 116} {
		m.Update(tea.WindowSizeMsg{Width: w, Height: 23})
		frame := m.View()
		if lipgloss.Width(frame) != w || lipgloss.Height(frame) != 23 {
			t.Fatal("misaligned setup", w)
		}
	}
	m.Update(actionKey("tab"))
	m.Update(runeKey("new@example.test"))
	for y, row := range strings.Split(ansi.Strip(m.View()), "\n") {
		if left, _, found := strings.Cut(row, "Save profile"); found {
			m.Update(click(lipgloss.Width(left)+1, y))
			break
		}
	}
	p, err := config.LoadBitwardenProfile()
	if err != nil || p.Account.Email != "new@example.test" ||
		p.Account.ServerURL != config.BitwardenCloud {
		t.Fatal("failed to click Save profile", err, m.View())
	}
}

func TestBrowserLoginCancellationAndUnlock(t *testing.T) {
	m := inputFixture(t)
	defer m.Close()
	account := config.BitwardenConfig{
		Email:     "reader@example.test",
		ServerURL: config.BitwardenCloud,
	}
	for _, cancel := range []bool{true, false} {
		bw, err := config.NewBitwardenManager(&account)
		if err != nil {
			t.Fatal(err)
		}
		m.bitwardenManager = bw
		m.promptVaultLogin()
		m.Update(tea.KeyMsg{Type: tea.KeyCtrlO})
		if !m.vaultPending || !strings.Contains(m.View(), "browser") ||
			m.bitwardenLoginForm != nil {
			t.Fatal("missing browser progress view")
		}
		if cancel {
			m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		}
		m.Update(vaultReply{bw, browserLoginResult{}})
		if cancel {
			if m.state != StateConnectionList || m.browserLogin || m.bitwardenManager != nil {
				t.Fatal("stale login restored")
			}
		} else if m.state != StateBitwardenUnlock || m.bitwardenUnlockForm == nil ||
			m.browserLogin {
			t.Fatal("expected unlock after SSO")
		}
	}
}
