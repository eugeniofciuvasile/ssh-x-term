package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ssh"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// Destination formats the remote identity for the file browser header.
func (s *SCPManager) Destination() string {
	return theme.Label(
		fmt.Sprintf("%s@%s · %d", s.connection.Username, s.connection.Host, s.connection.Port),
	)
}

// HintPairs returns alternating key labels and actions for the current pane mode.
func (s *SCPManager) HintPairs() []string {
	hint := func(v ...string) []string { return v }
	if s.loading {
		return hint("Esc", "Cancel connection")
	}
	if s.cancelNavigation != nil {
		return hint("Esc", "Cancel directory change")
	}
	if s.operationInProgress {
		return hint("…", "Finishing operation")
	}
	if s.inputMode == ModeSearch {
		return hint("Enter", "Apply", "Ctrl+F", "Search tree", "↑↓", "Select", "Esc", "Cancel")
	}
	if s.inputMode == ModeConfirmDelete {
		return hint("y", "Delete", "n", "Cancel")
	}
	if s.inputMode != ModeNormal {
		return hint("Enter", "Confirm", "Esc", "Cancel")
	}
	action, verb := "u", "Upload →"
	if s.activePanel == 1 {
		action, verb = "g", "← Download"
	}
	return hint(
		"Tab", "Pane", action, verb, "Q", "Queue", "/", "Filter",
		"Esc", "Back", "Enter", "Open", "⌫", "Parent", "n", "New",
		"r", "Rename", "d", "Delete", "c", "Path", "Ctrl+L", "Reload",
	)
}

// View renders the current state within the assigned terminal cells.
func (s *SCPManager) View() string {
	if s.finished {
		return ""
	}
	w, h := s.width, s.height
	if s.loading {
		return theme.Card(w, h, "Connecting via SFTP", theme.Text(s.Destination()))
	}
	var panes string
	if w < 72 {
		panes = s.filePane(s.activePanel, w, h-1)
	} else {
		left := w / 2
		panes = lipgloss.JoinHorizontal(
			lipgloss.Top,
			s.filePane(0, left, h-1),
			s.filePane(1, w-left, h-1),
		)
	}
	status := theme.Muted(" " + theme.Label(s.status))
	p := s.getActivePanel()
	if s.inputMode == ModeConfirmDelete {
		return theme.Card(
			w,
			h,
			"Confirm deletion",
			errorStyle.Render(
				theme.Label(s.status),
			)+"\n\n"+theme.Muted(
				"y  Confirm     Esc  Cancel",
			),
		)
	}
	if s.error != "" {
		status = errorStyle.Render(" ! " + theme.Label(s.error))
	} else if s.inputMode != ModeNormal {
		status = theme.Accent(
			" "+theme.Label(s.status),
		) + theme.Text(
			theme.Label(s.inputBuffer)+"▏",
		)
	} else if !s.operationInProgress && p.SelectedIdx < len(p.Files) {
		f := p.Files[p.SelectedIdx]
		detail := strings.TrimSpace(f.Perm + "  " + f.Owner + ":" + f.Group)
		status = theme.Between(
			" "+theme.Text(theme.Label(f.Name))+"  "+theme.Muted(theme.Label(detail)),
			status+" ",
			w,
		)
	}
	return theme.Frame(strings.Join([]string{panes, status}, "\n"), w, h)
}

func (s *SCPManager) filePane(index, w, h int) string {
	p, label := &s.localPanel, "LOCAL"
	if index == 1 {
		p, label = &s.remotePanel, "REMOTE"
	}
	focus := index == s.activePanel
	count := len(p.Files)
	position := min(count, p.SelectedIdx+1)
	w -= 2
	path := theme.Label(p.Path)
	if lipgloss.Width(path) > w-2 {
		path = ansi.TruncateLeft(path, lipgloss.Width(path)-w+3, "…")
	}
	rows := []string{" " + theme.Text(path), fileRow(nil, w, false)}
	size := max(1, h-2-len(rows))
	start := min(max(0, p.SelectedIdx-size+1), max(0, count-size))
	for i := start; i < min(start+size, count); i++ {
		rows = append(rows, fileRow(&p.Files[i], w, focus && p.SelectedIdx == i))
	}
	if count == 0 {
		hint := "Empty directory"
		if s.filtered && focus {
			hint = "No matches"
		}
		rows = append(rows, "", theme.Muted("  "+hint))
	}
	return theme.Panel(
		w+2,
		h,
		label,
		fmt.Sprintf("%d / %d", position, count),
		strings.Join(rows, "\n"),
		focus,
	)
}

// Columns have exact cell budgets. Owner and permissions remain available in
// the selection detail line when the narrower pane only fits name and size.
func fileRow(f *ssh.FileInfo, w int, selected bool) string {
	name, size, date, mode, owner := "NAME", "SIZE", "MODIFIED", "MODE", "OWNER"
	marker := "    "
	if f != nil {
		name = theme.Label(f.Name)
		size = formatBytes(f.Size)
		date = f.ModTime.Format("Jan 02 15:04")
		mode = theme.Label(f.Perm)
		owner = theme.Label(f.Owner + ":" + f.Group)
		if f.IsDir {
			marker = "  / "
			size = "dir"
		}
		if selected {
			marker = "› " + marker[2:]
		}
	}
	meta := ""
	if w >= 26 {
		meta += " " + theme.Right(size, 9)
	}
	if w >= 54 {
		meta += "  " + theme.Fit(date, 12)
	}
	if w >= 73 {
		meta += "  " + theme.Fit(mode, 10)
	}
	if w >= 90 {
		meta += "  " + theme.Fit(owner, 10)
	}
	main := theme.Fit(marker+name, max(1, w-lipgloss.Width(meta)-1))
	if f == nil {
		return theme.Bar(main+meta, w)
	}
	if selected {
		return theme.Selection(main+meta, w)
	}
	if f.IsDir {
		main = theme.Ink(theme.P.Link).Render(main)
	} else {
		main = theme.Text(main)
	}
	return theme.Fit(main+theme.Muted(meta), w)
}
