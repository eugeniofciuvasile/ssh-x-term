package ui

import (
	"slices"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// One timer belongs to one open vault and timeout setting. Only the UI
// goroutine touches lastInput. Animated frames never prolong the session.
type vaultClock struct {
	lastInput time.Time
	timeout   time.Duration
}

type vaultTimeout struct{ clock *vaultClock }

func (c *vaultClock) alarm(delay time.Duration) tea.Cmd {
	return tea.Tick(delay, func(time.Time) tea.Msg { return vaultTimeout{c} })
}

func userInput(msg tea.Msg) bool {
	switch message := msg.(type) {
	case tea.KeyMsg:
		return true
	case tea.MouseMsg:
		return message.Action == tea.MouseActionPress && message.Button != tea.MouseButtonNone
	}
	return false
}

func (m *Model) trackVault(msg tea.Msg, now time.Time) tea.Cmd {
	if m.bitwardenManager == nil || m.settings.VaultIdleMinutes == 0 {
		m.vaultClock = nil
		return nil
	}
	delay := time.Duration(m.settings.VaultIdleMinutes) * time.Minute
	if m.vaultClock == nil || m.vaultClock.timeout != delay {
		m.vaultClock = &vaultClock{lastInput: now, timeout: delay}
		return m.vaultClock.alarm(delay)
	}
	if userInput(msg) {
		m.vaultClock.lastInput = now
	}
	return nil
}

func (m *Model) vaultExpired(now time.Time) bool {
	c := m.vaultClock
	return c != nil && !now.Before(c.lastInput.Add(c.timeout))
}

func (m *Model) onVaultTimeout(msg vaultTimeout, now time.Time) tea.Cmd {
	if msg.clock == nil || msg.clock != m.vaultClock {
		return nil
	}
	if remaining := msg.clock.lastInput.Add(msg.clock.timeout).Sub(now); remaining > 0 {
		return msg.clock.alarm(remaining)
	}
	// A submitted write may already have reached the server. Let it return
	// before dropping its UI owner. Read requests can be canceled immediately.
	if m.loading && !m.vaultPending {
		return msg.clock.alarm(time.Second)
	}
	return m.lockVault()
}

// lockVault drops access in this process only. Do not invalidate an external
// CLI user's session or terminate authenticated SSH sessions and transfers.
func (m *Model) lockVault() tea.Cmd {
	if m.bitwardenManager == nil {
		return nil
	}
	m.cancelTest()
	m.connectionTest = nil
	m.cancelChallenge()
	m.requireVaultUnlock = true
	m.vaultClock = nil
	m.loading = false
	if m.tunnelGraph != nil {
		m.tunnelGraph.StopInspection()
	}
	if m.scpManager != nil {
		m.scpManager.Close()
	}
	if m.preferences != nil {
		m.preview(m.current)
	}
	m.scpManager = nil
	m.proxyClients = nil
	m.upstreamMenu = nil
	m.tunnelManager, m.tunnelGraph, m.tunnelForm = nil, nil, nil
	m.listenerPrompt, m.currentTunnelConn, m.dashboard = nil, nil, nil
	m.connectionForm = nil
	m.vaultProfile, m.connectAfterSetup = nil, false
	m.preferences, m.layouts, m.tagMenu, m.palette, m.trustEditor = nil, nil, nil, nil, nil
	m.inspector = nil
	m.loginPicker = nil
	m.alerts.open, m.alerts.detail, m.alerts.review = false, false, nil
	m.alerts.index, m.alerts.offset = 0, 0
	m.queue.visible, m.queue.detail, m.confirmQuit = false, false, false
	m.desk.discardPendingVaultPanes()
	m.returnLocal()
	m.success("Bitwarden", "Vault locked in SXT. Open Bitwarden to unlock.")
	m.expiredClipboard(clipboardExpiry{failed: m.credentialClipboard.clear(0) != nil})
	return nil
}

// An in-flight login or failed handshake can still own credentials for retry.
// Live terminals have already discarded those credentials.
func (s *sessions) discardPendingVaultPanes() {
	s.exitMode()
	s.picker = ""
	current := s.current()
	for _, tab := range s.tabs {
		focus := tab.panes[tab.active]
		tab.panes = slices.DeleteFunc(tab.panes, func(p *pane) bool {
			p.term.ClearPrefix()
			pending := p.auth != nil || p.term.Busy() || p.term.IsSessionClosed()
			if p.ref.Source != "vault" || !pending {
				return false
			}
			p.term.Close()
			return true
		})
		tab.active = max(0, slices.Index(tab.panes, focus))
		if len(tab.panes) < 2 {
			tab.zoom = false
		}
	}
	s.tabs = slices.DeleteFunc(s.tabs, func(t *shellTab) bool { return len(t.panes) == 0 })
	s.active = max(0, slices.Index(s.tabs, current))
}
