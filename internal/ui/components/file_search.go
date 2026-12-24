package components

import (
	"context"
	"path"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ssh"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

type fileSearchResult struct {
	owner *SCPManager
	id    uint64
	files []ssh.FileInfo
}

func (s *SCPManager) cancelSearch() {
	if s.searchCancel != nil {
		s.searchCancel()
		s.searchCancel = nil
	}
	s.searchID++
	s.searching = false
}

func (s *SCPManager) clearFilter() {
	s.cancelSearch()
	if s.filtered {
		p := s.getActivePanel()
		p.Files = s.originalFiles
		p.SelectedIdx = 0
		s.originalFiles = nil
		s.filtered = false
		s.status = "Connected"
	}
}

func (s *SCPManager) startRecursive() tea.Cmd {
	s.cancelSearch()
	ctx, cancel := context.WithCancel(context.Background())
	s.searchCancel = cancel
	s.searching = true
	s.status = "Searching tree  "
	id, query := s.searchID, s.inputBuffer
	base, local, client := s.getActivePanel().Path, s.activePanel == 0, s.sftpClient
	return func() tea.Msg {
		var found []ssh.FileInfo
		var visit func(string, int)
		visit = func(rel string, depth int) {
			if ctx.Err() != nil || depth >= 10 || len(found) >= 5000 {
				return
			}
			var files []ssh.FileInfo
			var err error
			dir := filepath.Join(base, rel)
			if local {
				files, err = ssh.ListLocalFiles(dir)
			} else if client != nil {
				files, err = client.ListFilesContext(ctx, path.Join(base, filepath.ToSlash(rel)))
			}
			if err != nil {
				return
			}
			for _, file := range files {
				if ctx.Err() != nil || len(found) >= 5000 {
					return
				}
				if file.Name == "." || file.Name == ".." {
					continue
				}
				full := filepath.Join(rel, file.Name)
				if fuzzyMatch(query, file.Name) {
					file.Name = full
					found = append(found, file)
				}
				if file.IsDir {
					visit(full, depth+1)
				}
			}
		}
		visit("", 0)
		return fileSearchResult{s, id, found}
	}
}

func fuzzyMatch(query, target string) bool {
	q := []rune(strings.ToLower(query))
	for _, r := range strings.ToLower(target) {
		if len(q) > 0 && r == q[0] {
			q = q[1:]
		}
	}
	return len(q) == 0
}

func (s *SCPManager) executeSearch() (tea.Model, tea.Cmd) {
	if s.searching {
		return s, nil
	}
	s.inputMode = ModeNormal
	s.status = theme.CountLabel(len(s.getActivePanel().Files), "match", "matches") + " · Esc clears"
	s.inputBuffer = ""
	return s, nil
}
