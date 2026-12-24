package components

import (
	"errors"
	"path"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ssh"
)

// A file mutation captures the target and client before starting the worker.
// Only the UI thread changes focus, progress indicators and panel contents.
func (s *SCPManager) mutate(label string, operation func() error) (tea.Model, tea.Cmd) {
	s.inputMode = ModeNormal
	s.operationInProgress = true
	s.status = label + "…"
	return s, func() tea.Msg {
		err := operation()
		return SCPOperationMsg{Operation: label, Success: err == nil, Err: err}
	}
}

func (s *SCPManager) executeCreateFile() (tea.Model, tea.Cmd) {
	panel, name := s.getActivePanel(), s.inputBuffer
	if !filepath.IsLocal(name) || filepath.Clean(name) == "." {
		s.inputMode, s.error = ModeNormal, "Choose a file name inside the selected directory"
		return s, nil
	}
	if s.activePanel == 0 {
		dest := filepath.Join(panel.Path, name)
		return s.mutate("Create file", func() error {
			return ssh.CreateLocalDirAndFile(filepath.Dir(dest), dest)
		})
	}
	dest, client := path.Join(panel.Path, filepath.ToSlash(name)), s.sftpClient
	return s.mutate("Create file", func() error {
		if client == nil {
			return errors.New("SFTP not connected")
		}
		return client.CreateDirAndFile(path.Dir(dest), dest)
	})
}

func (s *SCPManager) executeRename() (tea.Model, tea.Cmd) {
	panel, name := s.getActivePanel(), s.inputBuffer
	if panel.SelectedIdx < 0 || panel.SelectedIdx >= len(panel.Files) {
		s.inputMode, s.error = ModeNormal, "No file selected"
		return s, nil
	}
	if !filepath.IsLocal(name) || filepath.Clean(name) == "." {
		s.inputMode, s.error = ModeNormal, "Choose a name inside the selected directory"
		return s, nil
	}
	previous := panel.Files[panel.SelectedIdx].Name
	if s.activePanel == 0 {
		old, dest := filepath.Join(panel.Path, previous), filepath.Join(panel.Path, name)
		return s.mutate("Rename", func() error { return ssh.RenameLocalFile(old, dest) })
	}
	old, dest := path.Join(
		panel.Path,
		filepath.ToSlash(previous),
	), path.Join(
		panel.Path,
		filepath.ToSlash(name),
	)
	client := s.sftpClient
	return s.mutate("Rename", func() error {
		if client == nil {
			return errors.New("SFTP not connected")
		}
		return client.RenameFile(old, dest)
	})
}

func (s *SCPManager) handleDeleteConfirmation(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "n", "N", "esc":
		s.inputMode, s.deleteTarget, s.status = ModeNormal, nil, "Delete canceled"
	case "y", "Y":
		file := s.deleteTarget
		s.inputMode, s.deleteTarget = ModeNormal, nil
		if file == nil || !filepath.IsLocal(file.Name) || filepath.Clean(file.Name) == "." {
			s.error = "Invalid selection"
			return s, nil
		}
		base := s.getActivePanel().Path
		if s.activePanel == 0 {
			selected := filepath.Join(base, file.Name)
			return s.mutate(
				"Delete",
				func() error { return ssh.DeleteLocalFile(selected, file.IsDir) },
			)
		}
		selected, client := path.Join(base, filepath.ToSlash(file.Name)), s.sftpClient
		return s.mutate("Delete", func() error {
			if client == nil {
				return errors.New("SFTP not connected")
			}
			return client.DeleteFile(selected, file.IsDir)
		})
	}
	return s, nil
}
