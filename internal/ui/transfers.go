package ui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ssh"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

type transfer struct {
	job                      components.FileJob
	status                   string
	message                  string
	bytes                    atomic.Int64
	started, ended, pausedAt time.Time
	pausedFor                time.Duration
	cancel                   context.CancelFunc
	done                     chan struct{}
	workerStarted            atomic.Bool
}

type transferQueue struct {
	detail bool
	cardScroll
	jobs    []*transfer
	running *transfer
	visible bool
	index   int
}

type transferDone struct {
	job *transfer
	err error
}

type transferTick struct{ job *transfer }

func (q *transferQueue) active() int {
	count := 0
	for _, j := range q.jobs {
		if j.ended.IsZero() {
			count++
		}
	}
	return count
}

func (q *transferQueue) tick(msg transferTick) tea.Cmd {
	if q.running == nil || msg.job != q.running {
		return nil
	}
	return tea.Tick(250*time.Millisecond, func(time.Time) tea.Msg { return msg })
}

func (m *Model) enqueue(job components.FileJob) tea.Cmd {
	q := &m.queue
	q.jobs = append(q.jobs, &transfer{job: job, status: "Queued"})
	q.index = len(q.jobs) - 1
	return q.start()
}

// One copy at a time bounds network and disk usage across all open hosts.
func (q *transferQueue) start() tea.Cmd {
	if q.running != nil {
		return nil
	}
	for _, j := range q.jobs {
		if !j.ended.IsZero() || j.status == "Paused" {
			continue
		}
		ctx, cancel := context.WithCancel(context.Background())
		j.started, j.status, j.cancel = time.Now(), "Running", cancel
		q.running = j
		run := j.job.Run
		j.done = make(chan struct{})
		return tea.Batch(q.tick(transferTick{j}), func() tea.Msg {
			j.workerStarted.Store(true)
			defer close(j.done)
			err := run(ctx, func(n int64) { j.bytes.Add(n) })
			return transferDone{j, err}
		})
	}
	return nil
}

func (m *Model) transferFinished(msg transferDone) tea.Cmd {
	q := &m.queue
	j := msg.job
	if j == nil || q.running != j {
		return nil
	}
	j.cancel()
	j.ended = time.Now()
	j.resumeClock(j.ended)
	q.running = nil
	var review *ssh.TransferReviewError
	switch {
	case msg.err == nil:
		j.status = "Done"
	case errors.As(msg.err, &review):
		j.status = "Review"
		j.message = messageText(msg.err.Error())
	case errors.Is(msg.err, context.Canceled):
		j.status = "Canceled"
	case errors.Is(msg.err, os.ErrExist):
		j.status = "Conflict"
		j.message = "Destination exists. Rename it before queuing again."
	default:
		j.status = "Failed"
		j.message = messageText(msg.err.Error())
	}
	if j.status == "Done" || j.status == "Canceled" {
		m.success("Transfers", j.status+" · "+j.job.Name)
	} else {
		m.problem("Transfers", j.job.Name+" · "+j.message)
	}
	refresh := j.job.Release(msg.err == nil)
	return tea.Batch(refresh, q.start())
}

func (m *Model) queueKey(k tea.KeyMsg) tea.Cmd {
	q := &m.queue
	if q.detail {
		q.detailKey(k, m.width, m.listHeight())
		return nil
	}
	switch k.String() {
	case "enter":
		if len(q.jobs) > 0 {
			q.detail = true
			q.offset = 0
		}
	case "esc", "Q", "q":
		q.visible = false
	case "up", "k":
		q.index = max(0, q.index-1)
	case "down", "j":
		q.index = min(q.index+1, len(q.jobs)-1)
	case "p", " ":
		if len(q.jobs) == 0 {
			return nil
		}
		j := q.jobs[q.index]
		if !j.ended.IsZero() || j.status == "Canceling" {
			return nil
		}
		if j.status == "Paused" {
			j.job.SetPaused(false)
			if j == q.running {
				j.resumeClock(time.Now())
				j.status = "Running"
				return nil
			}
			j.status = "Queued"
			return q.start()
		}
		if j == q.running {
			j.pausedAt = time.Now()
			j.job.SetPaused(true)
		}
		j.status = "Paused"
	case "c", "ctrl+c":
		if len(q.jobs) == 0 {
			return nil
		}
		j := q.jobs[q.index]
		if j == q.running {
			j.status = "Canceling"
			j.cancel()
		} else if j.ended.IsZero() {
			j.status, j.ended = "Canceled", time.Now()
			m.success("Transfers", "Canceled · "+j.job.Name)
			return j.job.Release(false)
		}
	case "d":
		q.jobs = slices.DeleteFunc(q.jobs, func(j *transfer) bool { return !j.ended.IsZero() })
		q.index = 0
	}
	q.index = max(0, q.index)
	return nil
}

func (j *transfer) resumeClock(now time.Time) {
	if !j.pausedAt.IsZero() {
		j.pausedFor += now.Sub(j.pausedAt)
		j.pausedAt = time.Time{}
	}
}

func byteLabel(n int64) string {
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}
	value := float64(n)
	for _, suffix := range []string{"KB", "MB", "GB", "TB", "PB"} {
		value /= 1024
		if value < 1024 {
			return fmt.Sprintf("%.1f %s", value, suffix)
		}
	}
	return fmt.Sprintf("%.1f PB", value)
}

func (m *Model) queueView() string {
	q := &m.queue
	w, h := m.width, m.listHeight()
	if len(q.jobs) == 0 {
		help := fmt.Sprintf(
			"\nNo jobs yet. In Files, use %s to upload or %s to download.\n",
			m.keyLabel(fileKeys, "u"),
			m.keyLabel(fileKeys, "g"),
		)
		return theme.Card(w, h, "Transfers", help)
	}
	if q.detail {
		return q.detailView(w, h)
	}
	size := max(1, h-10)
	start := min(max(0, q.index-size/2), max(0, len(q.jobs)-size))
	var rows []string
	for i := start; i < min(start+size, len(q.jobs)); i++ {
		j := q.jobs[i]
		direction := "↓"
		if j.job.Upload {
			direction = "↑"
		}
		right := theme.Right(j.status, 11) + "  "
		if w >= 50 {
			right = theme.Right(byteLabel(j.bytes.Load()), 11) + right
		}
		row := theme.Between(direction+" "+theme.Label(j.job.Name), right, w-4)
		if i == q.index {
			row = theme.Selection("› "+row, w-2)
		} else {
			row = theme.Text("  " + row)
		}
		rows = append(rows, row)
	}
	j := q.jobs[q.index]
	count := j.bytes.Load()
	progress := byteLabel(count)
	if j.job.Size > 0 {
		pct := min(100, int(100*float64(count)/float64(j.job.Size)))
		width := min(30, max(1, w-33))
		n := width * pct / 100
		progress = fmt.Sprintf(
			"%s%s %d%%  %s / %s",
			strings.Repeat("█", n),
			strings.Repeat("·", width-n),
			pct,
			progress,
			byteLabel(j.job.Size),
		)
	}
	if !j.started.IsZero() {
		end := j.ended
		if end.IsZero() {
			end = time.Now()
		}
		if !j.pausedAt.IsZero() {
			end = j.pausedAt
		}
		rate := int64(float64(count) / max(.1, (end.Sub(j.started)-j.pausedFor).Seconds()))
		progress += "  " + byteLabel(rate) + "/s"
	}
	rows = append(
		rows,
		theme.Rule(max(0, w-2)),
		theme.Accent(" "+theme.Label(j.job.Endpoint)),
		theme.Text(" Local   "+theme.Label(j.job.Local)),
		theme.Text(" Remote  "+theme.Label(j.job.Remote)),
		"",
		theme.Accent(" "+progress),
	)
	if j.message != "" {
		rows = append(rows, theme.Ink(theme.P.Error).Render(" "+theme.Label(j.message)))
	}
	return theme.Panel(
		w,
		h,
		"Transfers",
		fmt.Sprintf("%d pending", q.active()),
		strings.Join(rows, "\n"),
		true,
	)
}

func (m *Model) requestQuit() tea.Cmd {
	if m.queue.active() > 0 {
		m.queue.visible = true
		m.problem(
			"Transfers",
			"Wait for transfers to finish or press "+m.keyLabel(
				queueKeys,
				"c",
			)+" to cancel each job.",
		)
		return nil
	}
	if len(m.desk.tabs) > 0 {
		m.confirmQuit = true
		return nil
	}
	return tea.Quit
}

// Close cancels the active copy and releases file and shell clients on application exit.
func (m *Model) Close() {
	if m.shutdown != nil {
		m.shutdown()
	}
	tunnel.GetEngine().StopAll()
	if m.bitwardenManager != nil {
		m.bitwardenManager.Close()
	}
	if m.tunnelGraph != nil {
		m.tunnelGraph.StopInspection()
	}
	if m.scpManager != nil {
		m.scpManager.Close()
	}
	m.queue.close()
	m.desk.close()
	_ = m.credentialClipboard.clear(0)
}

// close handles a forced exit when no more UI messages will be processed.
// Give a running transfer time to remove its staged file before releasing
// the last SFTP lease. Never start a queued job during shutdown.
func (q *transferQueue) close() {
	running := q.running
	if running != nil {
		running.cancel()
		if running.workerStarted.Load() {
			select {
			case <-running.done:
			case <-time.After(time.Second):
			}
		}
	}
	q.running = nil
	for _, j := range q.jobs {
		if j.ended.IsZero() {
			j.ended, j.status = time.Now(), "Canceled"
			j.job.Release(false)
		}
	}
}
