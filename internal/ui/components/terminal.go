package components

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/internal/ssh"
	"github.com/eugeniofciuvasile/ssh-x-term/internal/ui/theme"
)

// SSHOutputMsg contains output from the SSH session
type SSHOutputMsg struct {
	Data []byte
}

// SSHErrorMsg contains an error from the SSH session
type SSHErrorMsg struct {
	Err error
}

// SSHPassphraseRequiredMsg indicates that a passphrase is needed
type SSHPassphraseRequiredMsg struct {
	Connection config.SSHConnection
	KeyFile    string
}

// SSHPasswordRequiredMsg indicates that a password is needed (not found in keyring)
type SSHPasswordRequiredMsg struct {
	Connection config.SSHConnection
}

// SSHSessionMsg is a message containing an SSH session
type SSHSessionMsg struct {
	Session *ssh.BubbleTeaSession
	Error   error
}

// TerminalComponent represents a terminal component for SSH sessions
type TerminalComponent struct {
	cancelConnect  context.CancelFunc
	connection     config.SSHConnection
	session        *ssh.BubbleTeaSession
	vterm          *VTerminal
	status         string
	error          error
	loading        bool
	width          int
	height         int
	finished       bool
	mutex          sync.Mutex
	sessionClosed  bool
	sessionStarted bool // Track if session has been initiated
	prefix         bool
}

// NewTerminalComponent creates a new terminal component
func NewTerminalComponent(conn config.SSHConnection) *TerminalComponent {
	return &TerminalComponent{
		connection: conn,
		status:     "Connecting...",
		loading:    true,
	}
}

// Init initializes the component
func (t *TerminalComponent) Init() tea.Cmd {
	// Don't start session yet if we don't have dimensions
	// Wait for WindowSizeMsg to arrive first
	return nil
}

// Update handles component updates
func (t *TerminalComponent) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		t.width = msg.Width
		t.height = msg.Height

		// If session not started yet, start it now with proper dimensions
		if !t.sessionStarted && !t.finished && t.error == nil {
			t.sessionStarted = true
			return t, t.startSession(t.connection, t.width, t.height)
		}

		// Otherwise just resize
		t.resizeTerminal()
		return t, nil

	case SSHSessionMsg:
		t.loading = false
		if msg.Error != nil {
			t.error = msg.Error
			t.status = fmt.Sprintf("Error: %s", msg.Error)
			return t, nil
		}
		t.session = msg.Session
		t.status = "Connected"

		t.vterm = NewVTerminal(t.width, t.contentHeight())
		t.resizeTerminal()
		t.connection = config.SSHConnection{Name: t.connection.Name, Host: t.connection.Host, Port: t.connection.Port, Username: t.connection.Username}
		return t, t.listenForSSHOutput()

	case SSHPassphraseRequiredMsg:
		return t, func() tea.Msg {
			return msg
		}

	case SSHPasswordRequiredMsg:
		return t, func() tea.Msg {
			return msg
		}

	case SSHOutputMsg:
		if len(msg.Data) > 0 {
			t.writeToVTerminal(msg.Data)
		}
		return t, t.listenForSSHOutput() // Continue listening

	case SSHErrorMsg:
		t.handleSessionError(msg.Err)
		return t, nil

	case tea.KeyMsg:
		return t.handleKey(msg)

	case tea.MouseMsg:
		t.handleMouse(msg)
		return t, nil
	}

	return t, nil
}

// View renders the component.
func (t *TerminalComponent) View() string {
	if t.finished {
		return ""
	}
	endpoint := theme.Label(fmt.Sprintf("%s@%s · %d", t.connection.Username, t.connection.Host, t.connection.Port))
	if t.loading {
		return theme.Card(t.width, t.height, "Connecting", endpoint)
	}
	if t.error != nil {
		if change := t.HostKeyChange(); change != nil {
			return theme.Card(t.width, t.height, "SSH host key changed",
				theme.Text(theme.Label(change.Endpoint()))+"\n\n"+
					theme.Accent("r  Review host key")+"\n"+theme.Muted("Esc  Close pane"))
		}
		return theme.Card(t.width, t.height, "SSH   /   "+endpoint, terminalErrorStyle.Width(max(4, min(t.width-6, 64))).Render(theme.Label(t.error.Error())))
	}
	state := theme.Ink(theme.P.Good).Render("● Connected ")
	if t.sessionClosed {
		state = theme.Muted("Closed ")
	} else if t.IsScrolledBack() {
		state = theme.Accent("Scrollback ")
	}
	header := theme.Between(" "+theme.Text(endpoint), state, t.width)
	content := ""
	if t.vterm != nil {
		content = t.vterm.Render()
	}
	return theme.Paint(theme.Chrome(header)) + "\n" + content
}

// Utility: Calculate content height
func (t *TerminalComponent) contentHeight() int {
	// Terminal now receives the content area size directly from the main view
	// We only need to subtract the terminal's header (1 line)
	// Footer is now handled by the main view
	return t.height - 1
}

// Utility: Resize terminal components dynamically
func (t *TerminalComponent) resizeTerminal() {
	contentHeight := t.contentHeight()
	if t.vterm != nil {
		t.vterm.Resize(t.width, contentHeight)
	}
	if t.session != nil {
		t.session.Resize(t.width, contentHeight)
	}
}

// Utility: Handle session start
func (t *TerminalComponent) startSession(conn config.SSHConnection, width, height int) tea.Cmd {
	ctx, cancel := context.WithCancel(context.Background())
	t.cancelConnect = cancel
	return func() tea.Msg {
		defer cancel()
		if width <= 0 {
			width = 80
		}
		if height <= 0 {
			height = 24
		}
		// Only subtract 1 for the terminal header (footer is now in main view)
		session, err := ssh.OpenShellContext(ctx, conn, width, height-1)
		if err != nil {
			var passphraseErr *ssh.PassphraseRequiredError
			if errors.As(err, &passphraseErr) {
				return SSHPassphraseRequiredMsg{
					Connection: conn,
					KeyFile:    passphraseErr.KeyFile,
				}
			}
			var passwordErr *ssh.PasswordRequiredError
			if errors.As(err, &passwordErr) {
				return SSHPasswordRequiredMsg{
					Connection: conn,
				}
			}
			return SSHSessionMsg{nil, err}
		}
		return SSHSessionMsg{session, nil}
	}
}

// Utility: Continuously listen for SSH output
func (t *TerminalComponent) listenForSSHOutput() tea.Cmd {
	return func() tea.Msg {
		buf := make([]byte, 32*1024)
		n, err := t.session.Read(buf)
		if err != nil {
			if err == io.EOF {
				return SSHErrorMsg{fmt.Errorf("session closed")}
			}
			return SSHErrorMsg{err}
		}
		return SSHOutputMsg{Data: buf[:n]}
	}
}

// Utility: Write data to virtual terminal
func (t *TerminalComponent) writeToVTerminal(data []byte) {
	t.vterm.Write(data)
	if !t.vterm.IsScrolledBack() {
		t.vterm.ScrollToBottom()
	}
}

// Utility: Handle session errors
func (t *TerminalComponent) handleSessionError(err error) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.sessionClosed = true
	if err.Error() != "session closed" {
		t.error = err
		t.status = fmt.Sprintf("Error: %s", err)
	}
}

// IsFinished returns whether the terminal session is finished
func (t *TerminalComponent) IsFinished() bool {
	return t.finished
}

// HostKeyChange returns the reviewable mismatch from a failed handshake.
func (t *TerminalComponent) HostKeyChange() *ssh.HostKeyChange {
	var change *ssh.HostKeyChange
	errors.As(t.error, &change)
	return change
}

// ResolveHostKey retires the reviewed failure. A retry gets a new pane generation.
func (t *TerminalComponent) ResolveHostKey(change *ssh.HostKeyChange, retry bool) *TerminalComponent {
	if change == nil || t.HostKeyChange() != change || t.finished {
		return nil
	}
	if !retry {
		t.error = errors.New("Host key updated. Press Esc to close this pane and reconnect from Hosts.")
		return nil
	}
	t.Close()
	return NewTerminalComponent(t.connection)
}

// IsSessionClosed returns whether the SSH session is closed
func (t *TerminalComponent) IsSessionClosed() bool {
	return t.sessionClosed || t.error != nil
}

// IsScrolledBack returns whether the terminal is scrolled back in history
func (t *TerminalComponent) IsScrolledBack() bool {
	if t.vterm != nil {
		return t.vterm.IsScrolledBack()
	}
	return false
}

// GetWidth returns the terminal width
func (t *TerminalComponent) GetWidth() int {
	return t.width
}

func (t *TerminalComponent) finish() {
	t.finished = true
	if t.cancelConnect != nil {
		t.cancelConnect()
	}
	if t.session != nil {
		t.session.Close()
	}
}

// PrefixActive reports whether the next keystroke is a workspace command.
func (t *TerminalComponent) PrefixActive() bool { return t.prefix }

// Busy reports whether the component is waiting for background work.
func (t *TerminalComponent) Busy() bool { return t.loading }

// ClearPrefix returns keyboard ownership to the remote shell.
func (t *TerminalComponent) ClearPrefix() { t.prefix = false }

// Close closes the underlying shell once and marks the pane finished.
func (t *TerminalComponent) Close() {
	if !t.finished {
		t.finish()
	}
}
