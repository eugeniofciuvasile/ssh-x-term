package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// Keep only display rows in the inspector. The selection and any search
// filter stay owned by the underlying host list.
type sshInspector struct {
	pages        [][]config.SSHSetting
	page, offset int
}

func (m *Model) inspectSSH(c config.SSHConnection) {
	if c.Options == nil {
		return
	}
	view := &sshInspector{}
	add := func(endpoint config.SSHConnection) {
		rows := endpoint.SSHSettings()
		if m.SystemConfigPath != "" {
			rows = append(rows, config.SSHSetting{Key: "system-config", Value: m.SystemConfigPath})
		}
		view.pages = append(view.pages, rows)
	}
	add(c)
	for _, hop := range c.Options.Jumps {
		add(hop)
	}
	m.inspector = view
}

func (v *sshInspector) lines(w int) []string {
	width := max(1, min(64, w-6))
	var out []string
	for _, row := range v.pages[v.page] {
		style := theme.Muted
		switch row.Key {
		case "blocked":
			style = func(s string) string { return theme.Ink(theme.P.Error).Render(s) }
		case "ignored", "via":
			style = theme.Accent
		}
		value := theme.Label(row.Value)
		col := min(29, width/2)
		if width < 46 || len(row.Key) >= col {
			out = append(out, style(theme.Clip(row.Key, width)))
			for _, part := range strings.Split(ansi.Wrap(value, max(1, width-2), ""), "\n") {
				out = append(out, "  "+theme.Text(part))
			}
			continue
		}
		label := style(theme.Fit(row.Key, col))
		for _, part := range strings.Split(ansi.Wrap(value, width-col, ""), "\n") {
			out = append(out, label+theme.Text(part))
			label = strings.Repeat(" ", col)
		}
	}
	return out
}

func (v *sshInspector) view(w, h int) string {
	rows := v.lines(w)
	n := max(1, h-4)
	start := min(v.offset, max(0, len(rows)-n))
	end := min(len(rows), start+n)
	label := "Destination"
	if v.page > 0 {
		label = fmt.Sprintf("Jump %d", v.page)
	}
	title := fmt.Sprintf("SSH · %s  %d–%d / %d", label, start+1, end, len(rows))
	return theme.Card(w, h, title, strings.Join(rows[start:end], "\n"))
}

func (m *Model) inspectKey(k tea.KeyMsg) {
	v := m.inspector
	step := max(1, m.height-6)
	limit := max(0, len(v.lines(m.width))-step)
	v.offset = min(v.offset, limit)
	switch k.String() {
	case "esc", "q", "ctrl+c", "I":
		m.inspector = nil
	case "down", "j":
		v.offset = min(v.offset+1, limit)
	case "up", "k":
		v.offset = max(v.offset-1, 0)
	case "pgdown":
		v.offset = min(v.offset+step, limit)
	case "pgup":
		v.offset = max(v.offset-step, 0)
	case "home", "g":
		v.offset = 0
	case "end", "G":
		v.offset = limit
	case "tab", "right", "shift+tab", "left":
		delta := 1
		if k.Type == tea.KeyShiftTab || k.Type == tea.KeyLeft {
			delta = -1
		}
		v.page = (v.page + delta + len(v.pages)) % len(v.pages)
		v.offset = 0
	}
}
