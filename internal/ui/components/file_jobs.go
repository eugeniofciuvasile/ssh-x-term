package components

import (
	"context"
	"errors"
	"path"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ssh"
)

// FileJob owns a lease on the open SFTP client. Only the UI thread changes
// the lease count. The copy command never consults a live panel selection.
type FileJob struct {
	control                       *ssh.TransferControl
	Name, Endpoint, Local, Remote string
	Upload                        bool
	Size                          int64
	Run                           func(context.Context, func(int64)) error
	owner                         *SCPManager
}

// Browsing reports whether the active file pane can accept a new transfer.
func (s *SCPManager) Browsing() bool {
	return s.inputMode == ModeNormal && !s.Busy() && !s.finished
}

// PrepareTransfer captures the selected paths and leases the current SFTP client.
func (s *SCPManager) PrepareTransfer(upload bool) (FileJob, error) {
	if !s.Browsing() || s.sftpClient == nil {
		return FileJob{}, errors.New("SFTP is not ready")
	}
	if upload != (s.activePanel == 0) {
		return FileJob{}, errors.New("press Tab to select the source pane first")
	}
	p := s.getActivePanel()
	if p.SelectedIdx >= len(p.Files) {
		return FileJob{}, errors.New("select an item first")
	}
	f := p.Files[p.SelectedIdx]
	if !filepath.IsLocal(f.Name) || f.Name == "." {
		return FileJob{}, errors.New("invalid file path")
	}
	local := filepath.Join(s.localPanel.Path, f.Name)
	remote := path.Join(s.remotePanel.Path, filepath.ToSlash(f.Name))
	client := s.sftpClient
	s.transfers++
	s.status = "Queued · See Transfers for progress"
	size := f.Size
	if f.IsDir {
		size = -1
	}
	control := new(ssh.TransferControl)
	return FileJob{
		control:  control,
		Name:     f.Name,
		Endpoint: s.Destination(),
		Local:    local,
		Remote:   remote,
		Upload:   upload,
		Size:     size,
		owner:    s,
		Run: func(ctx context.Context, progress func(int64)) error {
			return client.TransferWithControl(ctx, upload, local, remote, progress, control)
		},
	}, nil
}

// Release releases a queued job exactly once and optionally refreshes its destination.
func (j *FileJob) Release(success bool) tea.Cmd {
	s := j.owner
	j.owner = nil
	j.Run = nil
	if s == nil {
		return nil
	}
	s.transfers--
	if s.finished {
		s.Close()
		return nil
	}
	if !s.Browsing() || s.filtered {
		return nil
	}
	if !success {
		s.status = "Transfer stopped · See Transfers for details"
		return nil
	}
	s.status = "Transfer complete"

	if j.Upload && path.Dir(j.Remote) == s.remotePanel.Path {
		return s.listRemoteFiles()
	}
	if !j.Upload && filepath.Dir(j.Local) == s.localPanel.Path {
		return s.listLocalFiles()
	}
	return nil
}

// Close detaches the browser, keeping the SFTP client alive until its last job finishes.
func (s *SCPManager) Close() {
	s.finished = true
	if s.cancelConnect != nil {
		s.cancelConnect()
	}
	s.stopNavigation()
	s.cancelSearch()
	if s.transfers == 0 && s.sftpClient != nil {
		s.sftpClient.Close()
		s.sftpClient = nil
	}
}

// SetPaused controls only this job. Other jobs can use the same SFTP connection.
func (j *FileJob) SetPaused(paused bool) {
	if j.control != nil {
		j.control.SetPaused(paused)
	}
}
