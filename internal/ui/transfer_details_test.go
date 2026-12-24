package ui

import (
	"context"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ssh"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
)

func TestTransferReviewDetails(t *testing.T) {
	m := NewModel()
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 58, Height: 16})
	stage := "/remote/" + strings.Repeat("data/", 14) + ".sxt-sample.part"
	job := &transfer{
		cancel: func() {},
		job: components.FileJob{
			Name: "report", Local: "/local/report", Remote: "/remote/report", Upload: true,
			Endpoint: "demo@example.invalid",
		},
	}
	m.queue = transferQueue{jobs: []*transfer{job}, running: job, visible: true}
	m.Update(transferDone{job, &ssh.TransferReviewError{Stage: stage, Err: context.Canceled}})
	if job.status != "Review" || len(m.alerts.items) != 1 || !m.alerts.items[0].failed {
		t.Fatal("cleanup failure was hidden by cancellation")
	}
	m.Update(actionKey("enter"))
	if !m.queue.detail || m.popupRect().w != 0 {
		t.Fatal("missing or obscured detail")
	}
	m.Update(
		tea.MouseMsg{Button: tea.MouseButtonWheelDown, Action: tea.MouseActionPress, X: 5, Y: 5},
	)
	if m.queue.offset == 0 {
		t.Fatal("wheel did not scroll")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyHome})
	var rows strings.Builder
	for range 24 {
		view := m.View()
		if lipgloss.Width(view) != 58 || lipgloss.Height(view) != 16 {
			t.Fatal(view)
		}
		rows.WriteString(view)
		m.Update(actionKey("down"))
	}
	parts := []string{"Review", "sample.part", "/local/report", "/remote/report", "Transferred"}
	for _, part := range parts {
		if !strings.Contains(rows.String(), part) {
			t.Fatal("missing detail", part)
		}
	}
	m.Update(actionKey("esc"))
	if m.queue.detail || !m.queue.visible {
		t.Fatal("closed queue with report")
	}
	m.queue.jobs = append(m.queue.jobs, &transfer{status: "Done"})
	m.Update(click(5, 3))
	m.Update(click(5, 3))
	if m.queue.index != 1 || !m.queue.detail {
		t.Fatal("wrong transfer selected by double click")
	}
	m.Update(actionKey("esc"))
	m.Update(actionKey("esc"))
	if m.queue.visible {
		t.Fatal("cannot leave queue")
	}
}
