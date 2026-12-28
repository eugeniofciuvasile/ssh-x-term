package components

import (
	"context"
	"fmt"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ssh"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// Panel represents either local or remote file panel.
type Panel struct {
	Path        string
	Files       []ssh.FileInfo
	SelectedIdx int
}

type (
	// SCPListFilesMsg carries a directory snapshot for one browser and navigation request.
	SCPListFilesMsg struct {
		navigationID uint64
		owner        *SCPManager
		navigate     bool
		IsLocal      bool
		Files        []ssh.FileInfo
		Path         string
		Err          error
	}

	// SCPOperationMsg reports the outcome of a create, rename or delete action.
	SCPOperationMsg struct {
		Operation string
		Success   bool
		Err       error
	}

	// SCPConnectionMsg hands an opened SFTP client or connection error to the browser.
	SCPConnectionMsg struct {
		Client     *ssh.SFTPClient
		WorkingDir string
		Err        error
	}
)

// InputMode represents the current input mode.
type InputMode int

// Input modes route keys to the file panes or a pending file operation.
const (
	ModeNormal InputMode = iota
	ModeSearch
	ModeCreateFile
	ModeRename
	ModeChangeDir
	ModeConfirmDelete
)

// SCPManager manages two file panes and the lifetime of their shared SFTP client.
type SCPManager struct {
	prompt                          ssh.Prompt
	cancelConnect, cancelNavigation context.CancelFunc
	navigationID                    uint64
	transfers                       int
	connection                      config.SSHConnection
	sftpClient                      *ssh.SFTPClient
	connectErr                      error
	localPanel                      Panel
	remotePanel                     Panel
	activePanel                     int // 0 = local, 1 = remote
	width                           int
	height                          int
	status                          string
	error                           string
	loading                         bool
	finished                        bool
	searchCancel                    context.CancelFunc
	searchID                        uint64
	searching                       bool
	filtered                        bool
	operationInProgress             bool
	inputMode                       InputMode
	inputBuffer                     string
	originalFiles                   []ssh.FileInfo // Original file list before search
	deleteTarget                    *ssh.FileInfo  // File to delete (pending confirmation)
}

// SetPrompt binds authentication to this component before its first connection.
func (s *SCPManager) SetPrompt(prompt ssh.Prompt) { s.prompt = prompt }

// NewSCPManager starts the local pane in the current working directory.
func NewSCPManager(conn config.SSHConnection) *SCPManager {
	workingDir, err := filepath.Abs(".")
	if err != nil {
		workingDir = "."
	}

	return &SCPManager{
		connection:  conn,
		localPanel:  Panel{Path: workingDir, Files: []ssh.FileInfo{}, SelectedIdx: 0},
		remotePanel: Panel{Path: ".", Files: []ssh.FileInfo{}, SelectedIdx: 0},
		activePanel: 0, // Start with local panel active
		status:      "Connecting...",
		loading:     true,

		inputMode:   ModeNormal,
		inputBuffer: "",
	}
}

// Init starts the SFTP connection and local directory listing concurrently.
func (s *SCPManager) Init() tea.Cmd {
	return tea.Batch(
		s.connectSFTP(),
		s.listLocalFiles(),
	)
}

// Update routes input and applies results that belong to this browser.
func (s *SCPManager) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case fileSearchResult:
		if msg.owner == s && msg.id == s.searchID && s.searching {
			s.cancelSearch()
			panel := s.getActivePanel()
			panel.Files = msg.files
			panel.SelectedIdx = 0
			s.status = theme.CountLabel(len(msg.files), "match", "matches") + " · Esc clears"
		}
		return s, nil
	case tea.WindowSizeMsg:
		s.width, s.height = msg.Width, msg.Height
		return s, nil
	case SCPConnectionMsg:
		s.loading = false
		if msg.Err != nil {
			s.connectErr = msg.Err
			s.Close()
			return s, nil
		}
		// Transfer leases only need the transport and display identity.
		c := s.connection
		s.connection = config.SSHConnection{
			Name: c.Name, Host: c.Host, Username: c.Username, Port: c.Port,
		}
		s.sftpClient = msg.Client
		s.status = "Connected"
		s.remotePanel.Path = msg.WorkingDir

		return s, s.listRemoteFiles()

	case SCPListFilesMsg:
		if msg.owner != nil && (msg.owner != s || msg.navigationID != s.navigationID) {
			return s, nil
		}
		if !msg.navigate && (s.operationInProgress || s.inputMode != ModeNormal) {
			return s, nil
		}
		if msg.navigate {
			s.stopNavigation()
			s.operationInProgress = false
			s.status = "Connected"
		}
		if msg.Err != nil {
			s.error = msg.Err.Error()
			return s, nil
		}
		panel := &s.remotePanel
		if msg.IsLocal {
			panel = &s.localPanel
		}
		if panel == s.getActivePanel() {
			s.clearFilter()
		}
		if panel.Path != msg.Path {
			panel.SelectedIdx = 0
		}
		panel.Path, panel.Files = msg.Path, msg.Files
		panel.SelectedIdx = min(panel.SelectedIdx, max(0, len(panel.Files)-1))
		return s, nil
	case SCPOperationMsg:
		s.operationInProgress = false
		if msg.Err != nil {
			s.error = fmt.Sprintf("%s failed: %s", msg.Operation, msg.Err.Error())
		} else {
			s.status = fmt.Sprintf("%s completed successfully", msg.Operation)
			// Refresh both panels after successful operation
			return s, tea.Batch(s.listLocalFiles(), s.listRemoteFiles())
		}
		return s, nil

	case tea.KeyMsg:
		if msg.Type == tea.KeyEsc || msg.Type == tea.KeyCtrlC {
			if s.loading {
				s.Close()
				return s, nil
			}
			if s.cancelNavigation != nil {
				s.stopNavigation()
				s.operationInProgress = false
				s.status = "Directory change canceled"
				return s, nil
			}
		}
		if s.operationInProgress || s.loading {
			return s, nil
		}
		s.error = ""
		return s.handleKey(msg)
	}

	return s, nil
}

// ConnectionError preserves the typed handshake error when opening Files fails.
func (s *SCPManager) ConnectionError() error { return s.connectErr }

// Connection returns the selected login for a retry after host key review.
func (s *SCPManager) Connection() config.SSHConnection { return s.connection }

// IsFinished returns whether the component is finished.
func (s *SCPManager) IsFinished() bool {
	return s.finished
}

// Busy reports whether the component is waiting for background work.
func (s *SCPManager) Busy() bool { return s.loading || s.searching || s.operationInProgress }

// TakeError returns and clears an error for the parent notification center.
func (s *SCPManager) TakeError() string {
	message := s.error
	s.error = ""
	return message
}

func (s *SCPManager) stopNavigation() {
	if s.cancelNavigation != nil {
		s.cancelNavigation()
		s.cancelNavigation = nil
		s.navigationID++
	}
}
