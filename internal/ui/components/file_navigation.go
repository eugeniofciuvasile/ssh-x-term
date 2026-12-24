package components

import (
	"context"
	"errors"
	"path"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ssh"
)

// executeChangeDir changes to the specified directory
func (s *SCPManager) executeChangeDir() (tea.Model, tea.Cmd) {
	if s.inputBuffer == "" {
		s.error = "Path cannot be empty"
		s.inputMode = ModeNormal
		return s, nil
	}

	panel := s.getActivePanel()
	newPath := s.inputBuffer

	// Clean up the path
	if s.activePanel == 1 {
		if !path.IsAbs(newPath) {
			newPath = path.Join(panel.Path, newPath)
		}
		newPath = path.Clean(newPath)
	} else {
		if !filepath.IsAbs(newPath) {
			newPath = filepath.Join(panel.Path, newPath)
		}
		newPath = filepath.Clean(newPath)
	}

	s.inputMode = ModeNormal
	s.inputBuffer = ""
	return s, s.changeDirectory(newPath)
}

// FileOpenResult identifies the browser that requested a connection. A
// replacement browser must never inherit late credentials or clients.
type FileOpenResult struct {
	Owner  *SCPManager
	Result tea.Msg
}

func (s *SCPManager) connectSFTP() tea.Cmd {
	ctx, cancel := context.WithCancel(context.Background())
	s.cancelConnect = cancel
	conn := s.connection
	return func() tea.Msg {
		defer cancel()
		return FileOpenResult{Owner: s, Result: openFiles(ctx, conn)}
	}
}

func openFiles(ctx context.Context, conn config.SSHConnection) tea.Msg {
	client, err := ssh.NewSFTPClientContext(ctx, conn)
	if err != nil {
		var key *ssh.PassphraseRequiredError
		if errors.As(err, &key) {
			return SSHPassphraseRequiredMsg{Connection: conn, KeyFile: key.KeyFile}
		}
		var password *ssh.PasswordRequiredError
		if errors.As(err, &password) {
			return SSHPasswordRequiredMsg{Connection: conn}
		}
		return SCPConnectionMsg{Err: err}
	}
	stop := context.AfterFunc(ctx, func() { client.Close() })
	wd, err := client.GetWorkingDir()
	if !stop() {
		return SCPConnectionMsg{Err: ctx.Err()}
	}
	if ctx.Err() != nil {
		client.Close()
		return SCPConnectionMsg{Err: ctx.Err()}
	}
	if err != nil {
		wd = "."
	}
	return SCPConnectionMsg{Client: client, WorkingDir: wd}
}

func (s *SCPManager) listLocalFiles() tea.Cmd {
	return s.readDirectory(s.localPanel.Path, true, false)
}

func (s *SCPManager) listRemoteFiles() tea.Cmd {
	return s.readDirectory(s.remotePanel.Path, false, false)
}

func (s *SCPManager) readDirectory(path string, local, navigate bool) tea.Cmd {
	client := s.sftpClient
	ctx := context.Background()
	if navigate {
		ctx, s.cancelNavigation = context.WithCancel(ctx)
		s.navigationID++
	}
	id := s.navigationID
	return func() tea.Msg {
		msg := SCPListFilesMsg{
			owner:        s,
			navigationID: id,
			Path:         path,
			IsLocal:      local,
			navigate:     navigate,
		}
		if local {
			msg.Files, msg.Err = ssh.ListLocalFiles(path)
		} else if client != nil {
			msg.Files, msg.Err = client.ListFilesContext(ctx, path)
		} else {
			msg.Err = errors.New("not connected")
		}
		return msg
	}
}

func (s *SCPManager) changeDirectory(path string) tea.Cmd {
	s.operationInProgress = true
	s.status = "Opening " + path
	return s.readDirectory(path, s.activePanel == 0, true)
}

func (s *SCPManager) enterDirectory() tea.Cmd {
	p := s.getActivePanel()
	if p.SelectedIdx >= len(p.Files) || !p.Files[p.SelectedIdx].IsDir {
		return nil
	}
	name := p.Files[p.SelectedIdx].Name
	if s.activePanel == 1 {
		return s.changeDirectory(path.Join(p.Path, filepath.ToSlash(name)))
	}
	return s.changeDirectory(filepath.Join(p.Path, name))
}

func (s *SCPManager) goUpDirectory() tea.Cmd {
	p := s.getActivePanel()
	parent := filepath.Dir(p.Path)
	if s.activePanel == 1 {
		parent = path.Dir(p.Path)
	}
	if parent == p.Path {
		s.error = "Already at root"
		return nil
	}
	return s.changeDirectory(parent)
}
