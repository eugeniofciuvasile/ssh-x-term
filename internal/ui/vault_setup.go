package ui

import (
	"errors"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
)

// A setup opened from Settings or Hosts is independent of the authentication
// flow. Canceling it preserves both the active vault and the settings draft.
func (m *Model) configureVault(connect bool) {
	profile, err := config.LoadBitwardenProfile()
	if err != nil {
		if connect {
			m.returnLocal()
		}
		m.problem("Bitwarden", err.Error())
		return
	}
	account := profile.Account
	if account.External() && m.bitwardenManager != nil && m.bitwardenManager.External() {
		account = m.bitwardenManager.Account()
		if account.ServerURL == config.BitwardenCloud {
			account.ServerURL = ""
		}
	}
	m.vaultProfile = profile
	m.connectAfterSetup = connect
	m.bitwardenLoginForm = nil
	m.bitwardenUnlockForm = nil
	m.bitwardenForm = components.NewBitwardenConfigForm(
		account,
		profile.Account.External(),
		connect,
	)
	m.bitwardenForm.SetSize(m.width, m.listHeight())
	m.state = StateBitwardenConfig
}

func (m *Model) finishVaultSetup(cmd tea.Cmd) tea.Cmd {
	account, submitted, canceled := m.bitwardenForm.Result()
	if !submitted && !canceled {
		return cmd
	}
	connect := m.connectAfterSetup
	if submitted {
		if err := m.vaultProfile.Save(account); err != nil {
			m.bitwardenForm.Retry(err)
			return nil
		}
	}
	m.vaultProfile = nil
	m.connectAfterSetup = false
	m.bitwardenForm = nil
	m.state = StateConnectionList
	if connect || submitted && m.bitwardenManager != nil {
		m.returnLocal()
	}
	if canceled {
		return nil
	}
	if m.preferences != nil {
		m.preferences.index = 2
	}
	if connect {
		return m.openVault()
	}
	if account.External() {
		m.success("Bitwarden", "Using the existing CLI. Open Bitwarden from Hosts.")
	} else {
		m.success("Bitwarden", "Profile saved. Open Bitwarden from Hosts to connect.")
	}
	return nil
}

func (m *Model) promptVaultLogin() {
	m.state = StateBitwardenLogin
	m.bitwardenLoginForm = components.NewBitwardenLoginForm()
	m.bitwardenLoginForm.Account = m.bitwardenManager.Account()
	m.bitwardenLoginForm.SetSize(m.width, m.listHeight())
}

func (m *Model) promptVaultUnlock() {
	m.state = StateBitwardenUnlock
	m.bitwardenUnlockForm = components.NewBitwardenUnlockForm()
	m.bitwardenUnlockForm.Account = m.bitwardenManager.Account()
	m.bitwardenUnlockForm.SetSize(m.width, m.listHeight())
}

type browserLoginResult struct{ err error }

func (m *Model) startBrowserLogin() tea.Cmd {
	bw := m.bitwardenManager
	if bw == nil || bw.External() || m.vaultPending {
		return nil
	}
	m.browserLogin = true
	m.bitwardenLoginForm = nil
	m.alerts.popup = nil
	return m.vaultRequest(func() tea.Msg { return browserLoginResult{bw.LoginSSO()} })
}

func (m *Model) finishBrowserLogin(msg browserLoginResult) tea.Cmd {
	if !m.browserLogin {
		return nil
	}
	m.browserLogin, m.loading = false, false
	if msg.err != nil {
		m.returnLocal()
		if errors.Is(msg.err, config.ErrVaultIdentity) {
			m.vaultProblem(msg.err)
		} else {
			m.problem(
				"Bitwarden",
				"Browser sign-in failed. Check your CLI and browser, then reopen Bitwarden.",
			)
		}
		return nil
	}
	m.promptVaultUnlock()
	return nil
}
