package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

var (
	colorSecondary, colorSubText, colorError                   lipgloss.Color
	focusedStyle, blurredStyle, errorStyle, terminalErrorStyle lipgloss.Style
	focusedButton, blurredButton                               string
)

func init() { ApplyTheme() }

// ApplyTheme refreshes component styles on the UI thread after a palette change.
func ApplyTheme() {
	p := theme.P
	colorSecondary, colorSubText, colorError = p.Link, p.Muted, p.Error
	focusedStyle = theme.Ink(p.Accent).Bold(true)
	blurredStyle = theme.Ink(p.Text)
	focusedButton = theme.Chip("Save")
	blurredButton = theme.Muted("  Save")
	errorStyle = theme.Ink(p.Error)
	terminalErrorStyle = errorStyle.Padding(1, 1)
}

func vaultList(l list.Model, label string) string {
	items := l.VisibleItems()
	w, h := l.Width(), l.Height()
	header := theme.Between("  "+strings.ToUpper(label), fmt.Sprintf("%d  ", len(items)), w)
	if l.FilterState() != list.Unfiltered {
		header = "  Search  " + theme.Label(l.FilterValue()) + "▏"
	}
	lines := []string{theme.Bar(header, w)}
	if label == "organizations" {
		lines = append(lines, " "+theme.Accent("o")+"  Personal vault", theme.Rule(w))
	}
	start := max(0, l.Index()-max(1, h-len(lines))+1)
	for i := start; i < len(items) && len(lines) < h; i++ {
		value := theme.Label(items[i].FilterValue())
		if i == l.Index() {
			lines = append(lines, theme.Selection("› "+value, w))
		} else {
			lines = append(lines, theme.Text("  "+value))
		}
	}
	if len(items) == 0 {
		lines = append(lines, theme.Muted("  No "+label+" found."))
	}
	return strings.Join(lines, "\n")
}

func formField(width int, label string, in textinput.Model, active bool) string {
	labelW := min(15, max(7, width/3))
	prefix := "  "
	style := theme.Muted
	if active {
		prefix = "› "
		style = theme.Accent
	}
	in.Width = max(1, width-labelW-6)
	in.Prompt = ""
	return style(prefix+theme.Fit(label, labelW)) + " " + in.View()
}

func formCard(w, h int, title string, rows []string, message string) string {
	if message != "" {
		rows = append(rows, errorStyle.Render(theme.Label(message)))
	}
	return theme.Card(w, h, title, strings.Join(rows, "\n"))
}

func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
