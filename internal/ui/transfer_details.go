package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

func (q *transferQueue) detailLines(w int) []string {
	j := q.jobs[q.index]
	width := max(1, min(64, w-6))
	var rows []string
	add := func(label, value string) {
		rows = append(rows, theme.Accent(label))
		for _, line := range strings.Split(ansi.Wrap(theme.Label(value), width, ""), "\n") {
			rows = append(rows, theme.Text(line))
		}
	}
	direction := "Download"
	if j.job.Upload {
		direction = "Upload"
	}
	add(direction, j.job.Name)
	if j.message != "" {
		add(j.status, j.message)
	}
	add("SSH", j.job.Endpoint)
	add("Local", j.job.Local)
	add("Remote", j.job.Remote)
	add("Transferred", byteLabel(j.bytes.Load()))
	return rows
}

func (q *transferQueue) detailView(w, h int) string {
	return q.render(w, h, "Transfer · "+q.jobs[q.index].status, q.detailLines(w))
}

func (q *transferQueue) detailKey(k tea.KeyMsg, w, h int) {
	switch k.String() {
	case "esc", "enter", "q", "Q":
		q.detail = false
	default:
		q.scroll(k.String(), h, len(q.detailLines(w)))
	}
}
