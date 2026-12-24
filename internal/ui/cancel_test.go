package ui

import (
	"context"
	"errors"
	"io"
	"net"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
)

func TestFailedFileConnectionReturnsToHosts(t *testing.T) {
	m := inputFixture(t)
	m.state = StateSCPFileManager
	m.scpManager = components.NewSCPManager(config.SSHConnection{})
	msg := components.FileOpenResult{
		Owner:  m.scpManager,
		Result: components.SCPConnectionMsg{Err: errors.New("offline")},
	}
	m.Update(msg)
	if m.state != StateConnectionList || m.scpManager != nil || !msg.Owner.IsFinished() {
		t.Fatal("left disconnected file actions available")
	}
	m.Update(msg)
	if len(m.alerts.items) != 1 || !m.alerts.items[0].failed ||
		m.alerts.items[0].text != "Failed to connect: offline" {
		t.Fatalf("expected a single connection failure, got %+v", m.alerts.items)
	}
}

func TestCancelDuringHandshake(t *testing.T) {
	for _, mode := range []string{"shell", "files"} {
		t.Run(mode, func(t *testing.T) {
			h := t.TempDir()
			t.Setenv("HOME", h)
			t.Setenv("USERPROFILE", h)
			l, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
			if err != nil {
				t.Fatal(err)
			}
			defer l.Close()
			l.SetDeadline(time.Now().Add(3 * time.Second))
			c := config.SSHConnection{
				ID:          "test",
				Name:        "fixture",
				Host:        "127.0.0.1",
				Port:        l.Addr().(*net.TCPAddr).Port,
				Username:    "test",
				UsePassword: true,
			}
			m := NewModel()
			defer m.Close()
			var cmd tea.Cmd
			if mode == "shell" {
				cmd = m.addShell(c)
			} else {
				m.scpManager = components.NewSCPManager(c)
				m.state = StateSCPFileManager
				cmd = m.scpManager.Init()().(tea.BatchMsg)[0]
			}
			late := make(chan tea.Msg, 1)
			go func() { late <- cmd() }()
			raw, err := l.Accept()
			if err != nil {
				t.Fatal(err)
			}
			defer raw.Close()
			raw.SetDeadline(time.Now().Add(2 * time.Second))
			if _, err := io.ReadFull(raw, make([]byte, 4)); err != nil {
				t.Fatal(err)
			}
			m.Update(tea.KeyMsg{Type: tea.KeyEsc})
			if m.state != StateConnectionList || len(m.desk.tabs) != 0 {
				t.Fatal("cancel did not return to Hosts")
			}
			if _, err := io.Copy(io.Discard, raw); err != nil {
				t.Fatal("client kept the handshake open", err)
			}
			select {
			case msg := <-late:
				m.Update(msg)
			case <-time.After(time.Second):
				t.Fatal("handshake abandoned without cleanup")
			}
			if m.state != StateConnectionList || m.sshPassphraseForm != nil {
				t.Fatal("late connection result took focus")
			}
		})
	}
}

func TestCancelVaultIgnoresLateReply(t *testing.T) {
	m := inputFixture(t)
	m.openVault()
	old := m.bitwardenManager
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m.Update(vaultReply{old, BitwardenStatusMsg{LoggedIn: true}})
	if m.loading || m.state != StateConnectionList || m.bitwardenManager != nil || m.vaultPending {
		t.Fatal("canceled vault reopened")
	}
}

func TestPausedQueuedJobWaitsForResume(t *testing.T) {
	m := NewModel()
	run := func(context.Context, func(int64)) error { return nil }
	cmd := m.enqueue(components.FileJob{Name: "a", Run: run})
	m.enqueue(components.FileJob{Name: "b", Run: run})
	m.queueKey(runeKey("p"))
	result := cmd().(tea.BatchMsg)[1]().(transferDone)
	if next := m.transferFinished(result); next != nil || m.queue.running != nil {
		t.Fatal("paused queue entry started")
	}
	cmd = m.queueKey(runeKey("p"))
	if cmd == nil || m.queue.running == nil || m.queue.running.job.Name != "b" {
		t.Fatal("resume did not schedule queued job")
	}
	m.transferFinished(cmd().(tea.BatchMsg)[1]().(transferDone))
}

func TestForcedExitCancelsQueue(t *testing.T) {
	m := NewModel()
	started := make(chan struct{})
	job := components.FileJob{Name: "fixture", Run: func(ctx context.Context, _ func(int64)) error {
		close(started)
		<-ctx.Done()
		return ctx.Err()
	}}
	worker := m.enqueue(job)().(tea.BatchMsg)[1]
	m.enqueue(job)
	done := make(chan tea.Msg, 1)
	go func() { done <- worker() }()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("transfer never started")
	}
	m.Close()
	if m.queue.active() != 0 || m.queue.running != nil {
		t.Fatal("work survived shutdown")
	}
	select {
	case result := <-done:
		if m.transferFinished(result.(transferDone)) != nil {
			t.Fatal("late callback scheduled work")
		}
	case <-time.After(time.Second):
		t.Fatal("canceled transfer did not return")
	}
	m.Close()
}
