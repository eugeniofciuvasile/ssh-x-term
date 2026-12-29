package ui

import (
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// Update handles updates to the UI model.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	now := time.Now()
	// A laptop may wake up with keyboard input already waiting in the queue.
	if userInput(msg) && m.vaultExpired(now) && (!m.loading || m.vaultPending) {
		m.lockVault()
		return m, m.popupTimer()
	}
	wasBusy := m.busy()
	previous := m.alerts.sequence
	mouse := m.settings.Mouse
	if k, ok := msg.(tea.KeyMsg); ok {
		m.pointer.hover = false
		if m.challenge == nil {
			k, ok = m.translateShortcut(k)
		}
		if !ok {
			return m, nil
		}
		msg = k
	}
	model, cmd := m.update(msg)
	if alarm := m.trackVault(msg, now); alarm != nil {
		cmd = tea.Batch(cmd, alarm)
	}
	if m.connectionList != nil {
		m.connectionList.Upstreams = m.upstreams
		m.connectionList.SearchKey = m.keyLabel(hostKeys, "/")
		m.connectionList.TagsKey = m.keyLabel(hostKeys, "#")
		m.connectionList.SortKey = m.keyLabel(hostKeys, "O")
	}
	if mouse != m.settings.Mouse {
		toggle := tea.DisableMouse
		if m.settings.Mouse {
			toggle = tea.EnableMouseAllMotion
		}
		cmd = tea.Batch(cmd, toggle)
	}
	if m.state == StateSCPFileManager && m.scpManager != nil {
		if text := m.scpManager.TakeError(); text != "" {
			m.problem("SFTP", text)
		}
	}
	if m.alerts.popup != nil && m.alerts.popup.id > previous {
		cmd = tea.Batch(cmd, m.popupTimer())
	}
	if !wasBusy && m.busy() && !m.loading && theme.Motion {
		cmd = tea.Batch(cmd, m.spinner.Tick)
	}
	m.showChallenge()
	return model, cmd
}

func (m *Model) busy() bool {
	return m.loading ||
		(m.state == StateSSHTerminal && m.desk.focused() != nil && m.desk.focused().term.Busy()) ||
		(m.state == StateSCPFileManager && m.scpManager != nil && m.scpManager.Busy())
}

func (m *Model) update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tunnel.RecoveryEvent:
		m.reportRecovery(msg)
		return m, m.waitForRecovery
	case *authRequest:
		m.pendingAuth = append(m.pendingAuth, msg)
		return m, m.waitForChallenge
	case clipboardExpiry:
		m.expiredClipboard(msg)
		return m, nil
	case vaultTimeout:
		return m, m.onVaultTimeout(msg, time.Now())
	case testUpdate:
		return m, m.onTestUpdate(msg)
	case testCopy:
		if m.connectionTest != nil && m.connectionTest == msg.owner {
			m.connectionTest.feedback = "Report copied"
			if !msg.ok {
				m.connectionTest.feedback = "Clipboard unavailable"
			}
			v := m.connectionTest
			v.scroll("end", m.height-2, len(v.rows(m.width)))
		}
		return m, nil
	case upstreamResult:
		m.finishUpstream(msg)
		return m, nil
	case proxyTick:
		if m.proxyClients != nil && msg.owner == m.proxyClients {
			return m, m.refreshProxyClients()
		}
		return m, nil
	case proxyStopped:
		if msg.ok {
			m.success("Proxy", "SOCKS5 listener stopped")
		} else {
			m.problem("Proxy", "The selected listener had already closed.")
		}
		return m, nil
	case dashboardTick:
		if m.state == StateTunnelOverview && msg.owner == m.dashboard && m.dashboard != nil {
			return m, m.sampleDashboard(msg.at)
		}
		return m, nil
	case keyReviewResult:
		return m, m.finishKeyReview(msg)
	case browserLoginResult:
		return m, m.finishBrowserLogin(msg)
	case vaultReply:
		if msg.owner != m.bitwardenManager {
			return m, nil
		}
		m.vaultPending = false
		return m.update(msg.msg)
	case shellEvent:
		return m, m.onShell(msg)
	case components.FileOpenResult:
		if msg.Owner != m.scpManager || m.state != StateSCPFileManager {
			if late, ok := msg.Result.(components.SCPConnectionMsg); ok && late.Client != nil {
				late.Client.Close()
			}
			return m, nil
		}
		return m.update(msg.Result)
	case components.SCPOperationMsg:
		if msg.Err == nil {
			m.success("SFTP", msg.Operation+" complete")
		}
		return m.forward(msg)
	case transferDone:
		return m, m.transferFinished(msg)
	case transferTick:
		return m, m.queue.tick(msg)
	case popupStep:
		return m, m.animatePopup(msg)
	case expirePopup:
		if p := m.alerts.popup; p != nil && p.id == uint64(msg) {
			m.alerts.popup = nil
		}
		return m, nil
	case components.ClipboardErrorMsg:
		m.problem("Clipboard", "Could not access the system clipboard.")
		return m, nil
	case copyResult:
		m.copied(msg)
		return m, nil
	case tea.MouseMsg:
		if m.challenge != nil {
			return m, nil
		}
		return m, m.mouse(msg)
	case spinner.TickMsg:
		if m.busy() && theme.Motion {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return m, cmd
		}
		return m, nil

	case BitwardenStatusMsg,
		BitwardenLoadOrganizationsMsg,
		BitwardenLoadCollectionsMsg,
		BitwardenLoadConnectionsByCollectionMsg,
		BitwardenLoginResultMsg,
		BitwardenUnlockResultMsg:
		return m.vaultEvent(msg)

	case SaveConnectionResultMsg,
		DeleteConnectionResultMsg,
		components.DeleteConnectionMsg,
		components.RenameConnectionMsg,
		components.TogglePinnedMsg,
		components.MoveConnectionUpMsg,
		components.MoveConnectionDownMsg,
		LoadConnectionsFinishedMsg:
		return m.hostEvent(msg)

	case tunnelSaved,
		components.TunnelAddRequestMsg,
		components.TunnelEditRequestMsg,
		components.TunnelDeleteRequestMsg,
		components.TunnelToggleMsg,
		components.TunnelChange,
		components.TunnelOpenGraphMsg:
		return m.tunnelEvent(msg)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		if m.connectionList != nil {
			m.connectionList.SetSize(m.width, m.listHeight())
		}
		if m.loading {
			return m, nil
		}
		if m.state == StateSSHTerminal {
			return m, m.resizeTab(m.desk.current())
		}
		if activeComponent := m.getActiveComponent(); activeComponent != nil {
			contentHeight := max(m.height-headerHeight-footerHeight, 3)

			adjustedMsg := tea.WindowSizeMsg{
				Width:  m.width,
				Height: contentHeight,
			}
			model, cmd := activeComponent.Update(adjustedMsg)
			return m, m.handleComponentResult(model, cmd)
		}

	case tea.KeyMsg:
		if m.challenge != nil {
			return m, m.challengeKey(msg)
		}
		return m.handleKey(msg)
	}

	return m.forward(msg)
}

func (m *Model) forward(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.loading {
		return m, nil
	}
	if activeComponent := m.getActiveComponent(); activeComponent != nil {
		model, cmd := activeComponent.Update(msg)
		return m, m.handleComponentResult(model, cmd)
	}
	return m, nil
}
