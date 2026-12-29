package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ssh"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// Keep the local preview separate from the shareable report. Only the worker
// receives the complete host, which may contain a vault key or password.
type testPreview struct {
	id, name, endpoint, route, jumps string
}

type connectionTest struct {
	testPreview
	run      *ssh.Diagnostic
	cancel   context.CancelFunc
	report   ssh.DiagnosticReport
	feedback string
	cardScroll
}

type testUpdate struct {
	owner *ssh.Diagnostic
	done  bool
}

type testCopy struct {
	owner *connectionTest
	ok    bool
}

func (m *Model) previewTest() {
	c := m.connectionList.HighlightedConnection()
	if c == nil {
		return
	}
	m.alerts.popup = nil
	m.connectionTest = &connectionTest{testPreview: previewFor(*c)}
}

func previewFor(c config.SSHConnection) testPreview {
	v := testPreview{
		id: c.ID, name: c.Name, route: "Direct",
		endpoint: c.Username + "@" + c.HostPinTarget().Endpoint,
	}
	if c.Options != nil {
		var jumps []string
		for _, hop := range c.Options.Jumps {
			jumps = append(jumps, hop.HostPinTarget().Endpoint)
		}
		v.jumps = strings.Join(jumps, " → ")
	}
	if proxy, err := config.UpstreamFor(c); err != nil {
		v.route = "Blocked · check upstream preferences"
	} else if proxy != nil {
		v.route = proxy.Summary()
	}
	return v
}

func (m *Model) startTest() tea.Cmd {
	v := m.connectionTest
	selected := m.connectionList.HighlightedConnection()
	if selected == nil || selected.ID != v.id {
		m.connectionTest = nil
		m.problem("Test", "Host selection changed. Open the test again.")
		return nil
	}
	host := *selected
	if current := previewFor(host); current != v.testPreview {
		m.connectionTest = &connectionTest{
			testPreview: current, feedback: "Route changed. Review again.",
		}
		return nil
	}
	v.feedback = ""
	run := new(ssh.Diagnostic)
	ctx, cancel := context.WithCancel(m.lifetime)
	ctx = ssh.WithPrompt(ctx, m.promptFor(run))
	v.run, v.cancel = run, cancel
	v.report.Status = ssh.TestRunning
	return tea.Batch(func() tea.Msg {
		defer cancel()
		run.Run(ctx, host)
		return testUpdate{owner: run, done: true}
	}, testRefresh(run))
}

func testRefresh(run *ssh.Diagnostic) tea.Cmd {
	delay := 200 * time.Millisecond
	if !theme.Motion {
		delay = time.Second
	}
	return tea.Tick(delay, func(time.Time) tea.Msg { return testUpdate{owner: run} })
}

func (m *Model) onTestUpdate(msg testUpdate) tea.Cmd {
	v := m.connectionTest
	if v == nil || v.run == nil || v.run != msg.owner {
		return nil
	}
	previous := len(v.report.Steps)
	if report := v.run.Snapshot(); report.Status != "" {
		v.report = report
	}
	if msg.done || previous != len(v.report.Steps) {
		v.scroll("end", m.height-2, len(v.rows(m.width)))
	}
	if !msg.done {
		return testRefresh(v.run)
	}
	if m.challenge != nil && m.challenge.owner == v.run {
		m.cancelChallenge()
	}
	v.cancel()
	v.run, v.cancel = nil, nil
	return nil
}

func (m *Model) cancelTest() {
	v := m.connectionTest
	if v == nil || v.run == nil {
		return
	}
	v.cancel()
	v.report = v.run.Snapshot()
	if v.report.Status == ssh.TestRunning || v.report.Status == "" {
		v.report.Status = ssh.TestCanceled
	}
	v.run, v.cancel = nil, nil
}

func (m *Model) testKey(k tea.KeyMsg) tea.Cmd {
	if k.Paste {
		return nil
	}
	v := m.connectionTest
	switch k.String() {
	case "esc", "q", "ctrl+c":
		if v.run != nil {
			m.cancelTest()
		} else {
			m.connectionTest = nil
		}
	case "enter":
		if v.report.Status == "" && v.preview(m.width, m.height-2).Fits() {
			return m.startTest()
		}
	case "r":
		if v.run == nil && v.report.Status != "" {
			m.previewTest()
		}
	case "y":
		if v.run == nil && v.report.Status != "" {
			text := v.report.String()
			return func() tea.Msg { return testCopy{v, components.CopyToClipboard(text) == nil} }
		}
	default:
		v.scroll(k.String(), m.height-2, len(v.rows(m.width)))
	}
	return nil
}

func (v *connectionTest) preview(w, h int) *theme.Dialog {
	d := theme.NewDialog(w, h, "Test SSH connection", theme.Label(v.name))
	d.Paragraph(v.endpoint, theme.Accent)
	d.Paragraph(fmt.Sprintf("Upstream   %s", v.route), theme.Text)
	if v.jumps != "" {
		d.Paragraph("Via   "+v.jumps, theme.Text)
	}
	if v.feedback != "" {
		d.Paragraph(v.feedback, theme.Accent)
	}
	d.Row(theme.Rule(d.Width))
	d.Paragraph("This real login attempt can trigger MFA or count toward a login limit.",
		theme.Text)
	d.Paragraph("Disconnect after authentication. No shell, tunnels or trust changes.", theme.Muted)
	d.Row("")
	d.Buttons("Esc  Back", "Enter  Test", "enter", "enter")
	return d
}

func (v *connectionTest) rows(w int) []string {
	width := max(1, min(64, w-6))
	r := v.report
	var lines []string
	var longest time.Duration
	for _, step := range r.Steps {
		longest = max(longest, step.Elapsed)
	}
	for i, step := range r.Steps {
		state := r.StepStatus(i)
		style, marker := theme.Accent, "✓"
		switch state {
		case ssh.TestRunning:
			marker = "…"
		case ssh.TestCanceled:
			marker = "×"
			style = theme.Muted
		case ssh.TestFailed:
			marker = "!"
			style = func(s string) string { return theme.Ink(theme.P.Error).Render(s) }
		}
		if i == 0 || step.Endpoint != r.Steps[i-1].Endpoint {
			if i > 0 {
				lines = append(lines, "")
			}
			lines = append(lines, theme.Muted(strings.ToUpper(step.Endpoint)))
		}
		label := style(marker + " " + step.Stage)
		elapsed := theme.Muted(step.Timing())
		if width >= 51 && longest > 0 {
			size := width - 40
			fill := int(float64(step.Elapsed)/float64(longest)*float64(size) + 0.5)
			block := "█"
			if theme.Plain() {
				block = "="
			}
			bar := style(strings.Repeat(block, fill)) + theme.Rule(size-fill)
			elapsed = bar + theme.Right(elapsed, 14)
		}
		lines = append(lines, theme.Between(label, elapsed, width))
	}
	if r.Status == ssh.TestRunning && len(lines) == 0 {
		lines = append(lines, "Starting…")
	}
	if r.Status != ssh.TestRunning {
		lines = append(lines, theme.Rule(width))
		if r.Advice != "" {
			lines = append(lines, strings.Split(ansi.Wrap(r.Advice, width, ""), "\n")...)
		}
		lines = append(lines, theme.Between(theme.Accent(string(r.Status)),
			theme.Text(r.Elapsed.Round(time.Microsecond).String()), width))
	}
	if v.feedback != "" {
		lines = append(lines, theme.Muted(v.feedback))
	}
	return lines
}

func (v *connectionTest) view(w, h int) string {
	if v.report.Status == "" {
		d := v.preview(w, h)
		if !d.Fits() {
			return theme.ResizeDialog(w, h)
		}
		return d.View()
	}
	label := "Connection test · " + string(v.report.Status)
	return v.render(w, h, label, v.rows(w))
}

func (v *connectionTest) hints() []string {
	if v.run != nil {
		return []string{"Esc", "Cancel", "↑↓", "Scroll"}
	}
	if v.report.Status == "" {
		return []string{"Enter", "Test login", "Esc", "Back"}
	}
	return []string{"Esc", "Back", "r", "Review again", "y", "Copy report", "↑↓", "Scroll"}
}
