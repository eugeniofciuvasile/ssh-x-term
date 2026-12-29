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
	pages [][]config.SSHSetting
	page  int
	cardScroll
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
	if proxy, err := config.UpstreamFor(c); err != nil {
		view.pages[0] = append(view.pages[0], config.SSHSetting{Key: "blocked", Value: err.Error()})
	} else if proxy != nil {
		row := config.SSHSetting{Key: "upstream", Value: proxy.Summary()}
		view.pages[0] = append([]config.SSHSetting{row}, view.pages[0]...)
	}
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
	label := "Destination"
	if v.page > 0 {
		label = fmt.Sprintf("Jump %d", v.page)
	}
	return v.render(w, h, "SSH · "+label, v.lines(w))
}

func (m *Model) inspectKey(k tea.KeyMsg) {
	v := m.inspector
	switch k.String() {
	case "esc", "q", "ctrl+c", "I":
		m.inspector = nil
	case "tab", "right", "shift+tab", "left":
		delta := 1
		if k.Type == tea.KeyShiftTab || k.Type == tea.KeyLeft {
			delta = -1
		}
		v.page = (v.page + delta + len(v.pages)) % len(v.pages)
		v.offset = 0
	default:
		v.scroll(k.String(), m.height-2, len(v.lines(m.width)))
	}
}
