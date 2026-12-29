package ui

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ssh"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// One reply channel belongs to exactly one challenge on one transport.
// Only the UI goroutine reads or modifies the input and accumulated answers.
type authRequest struct {
	ssh.Challenge
	ctx   context.Context
	owner any
	reply chan []string
}

type challengeForm struct {
	*authRequest
	input   textinput.Model
	answers []string
}

func (m *Model) promptFor(owner any) ssh.Prompt {
	inbox := m.authInbox
	return func(ctx context.Context, question ssh.Challenge) ([]string, error) {
		ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		defer cancel()
		req := &authRequest{
			Challenge: question,
			ctx:       ctx,
			owner:     owner,
			reply:     make(chan []string, 1),
		}
		select {
		case inbox <- req:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		select {
		case values := <-req.reply:
			if values == nil {
				return nil, context.Canceled
			}
			return values, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

func (m *Model) waitForChallenge() tea.Msg {
	select {
	case req := <-m.authInbox:
		return req
	case <-m.lifetime.Done():
		return nil
	}
}

// A restored tab can request input before the user visits it. Keep the
// challenge attached to that terminal even when the panes are rearranged.
func (m *Model) showChallenge() {
	if m.challenge != nil || len(m.pendingAuth) == 0 {
		return
	}
	m.pendingAuth = slices.DeleteFunc(m.pendingAuth, func(r *authRequest) bool {
		if owner, ok := r.owner.(*components.TerminalComponent); ok {
			if p := m.desk.find(owner); p != nil {
				p.auth = nil
			}
		}
		if r.ctx.Err() != nil {
			return true
		}
		ready := false
		switch owner := r.owner.(type) {
		case *ssh.Diagnostic:
			ready = m.connectionTest != nil && m.connectionTest.run == owner
		case *components.TerminalComponent:
			p := m.desk.find(owner)
			if p == nil {
				break
			}
			if m.state != StateSSHTerminal || p != m.desk.focused() || m.desk.managing() {
				p.unread = true
				p.auth = r
				return false
			}
			ready = true
		case *components.SCPManager:
			ready = m.state == StateSCPFileManager && m.scpManager == owner
		case *components.TunnelOverview:
			ready = m.state == StateTunnelOverview && owner == m.dashboard
		case *components.TunnelManager:
			ready = m.state == StateTunnelManager && owner == m.tunnelManager
		case *components.TunnelGraphView:
			ready = m.state == StateTunnelGraph && owner == m.tunnelGraph
		}
		if !ready {
			r.reply <- nil
			return true
		}
		if m.challenge != nil || m.alerts.open || m.queue.visible || m.layouts != nil ||
			m.listenerPrompt != nil ||
			m.confirmQuit {
			return false
		}
		input := textinput.New()
		input.EchoMode = textinput.EchoPassword
		input.CharLimit = 4096
		input.Focus()
		m.challenge = &challengeForm{authRequest: r, input: input, answers: []string{}}
		return true
	})
}

func (m *Model) cancelChallenge() {
	if f := m.challenge; f != nil {
		f.input.Reset()
		clear(f.answers)
		f.reply <- nil
		m.challenge = nil
	}
}

func (m *Model) challengeKey(key tea.KeyMsg) tea.Cmd {
	f := m.challenge
	switch key.Type {
	case tea.KeyEsc, tea.KeyCtrlC:
		m.cancelChallenge()
		switch f.owner.(type) {
		case *ssh.Diagnostic:
			m.cancelTest()
		case *components.TerminalComponent:
			return m.closePane()
		case *components.SCPManager:
			_, cmd := m.forward(tea.KeyMsg{Type: tea.KeyEsc})
			return cmd
		}
	case tea.KeyEnter:
		if key.Paste || !f.fits(m.width, m.height-2) || f.ctx.Err() != nil {
			return nil
		}
		if len(f.Questions) > 0 {
			f.answers = append(f.answers, f.input.Value())
			f.input.Reset()
		}
		if len(f.answers) == len(f.Questions) {
			f.reply <- f.answers
			m.challenge = nil
		}
	default:
		if f.ctx.Err() == nil && len(f.Questions) > 0 && f.fits(m.width, m.height-2) {
			f.input, _ = f.input.Update(key)
		}
	}
	return nil
}

func (f *challengeForm) body(w int) string {
	width := min(64, max(1, w-6))
	wrap := func(s string) string { return ansi.Wrap(theme.Label(s), width, "") }
	rows := []string{theme.Accent(wrap(f.Endpoint))}
	if f.ServerPrompt {
		rows = append(rows, theme.Muted("Server challenge"))
	}
	if f.Instruction != "" {
		rows = append(rows, wrap(f.Instruction))
	}
	if len(f.Questions) > 0 {
		i := len(f.answers)
		caption := fmt.Sprintf("%d/%d  %s", i+1, len(f.Questions), f.Questions[i])
		input := f.input
		input.Width = max(1, width-3)
		rows = append(rows, "", wrap(caption), input.View())
	} else {
		rows = append(rows, "", "Press Enter to continue.")
	}
	return strings.Join(rows, "\n")
}

func (f *challengeForm) fits(w, h int) bool {
	return w >= 32 && lipgloss.Height(f.body(w))+4 <= h
}

func (f *challengeForm) view(w, h int) string {
	title := "SSH · Destination"
	if f.Jump {
		title = "SSH · Jump host"
	}
	body := f.body(w)
	if f.ctx.Err() != nil {
		body = "Request expired. Esc to dismiss."
	} else if !f.fits(w, h) {
		body = "Enlarge the terminal to review. Esc cancels."
	}
	return theme.Card(w, h, title, body)
}
