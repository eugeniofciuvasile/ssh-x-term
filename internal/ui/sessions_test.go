package ui

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	transport "github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ssh"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
)

// Local test endpoint. Shell channels only echo bytes. All remote files
// belong to a disposable, in-memory SFTP filesystem.
func workspaceEndpoint(t *testing.T) config.SSHConnection {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	key, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	return workspaceWithKeys(t, key)
}

func workspaceWithKeys(t *testing.T, key ssh.Signer, extra ...ssh.Signer) config.SSHConnection {
	t.Helper()
	return workspaceServer(t, nil, key, extra...)
}

// workspaceServer optionally exposes the next loopback connection to a test
// that needs to simulate a transport interruption.
func workspaceServer(
	t *testing.T, accepted chan<- net.Conn, key ssh.Signer, extra ...ssh.Signer,
) config.SSHConnection {
	t.Helper()
	return authenticationServer(t, &ssh.ServerConfig{NoClientAuth: true}, accepted, key, extra...)
}

func authenticationServer(
	t *testing.T,
	cfg *ssh.ServerConfig,
	accepted chan<- net.Conn,
	key ssh.Signer,
	extra ...ssh.Signer,
) config.SSHConnection {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("SSH_AUTH_SOCK", "")
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })

	for _, signer := range extra {
		cfg.AddHostKey(signer)
	}
	cfg.AddHostKey(key)
	trust := knownhosts.Line([]string{l.Addr().String()}, key.PublicKey())
	if err := os.Mkdir(filepath.Join(home, ".ssh"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		filepath.Join(home, ".ssh", "known_hosts"),
		[]byte(trust+"\n"),
		0600,
	); err != nil {
		t.Fatal(err)
	}
	files := sftp.InMemHandler()
	go func() {
		for {
			raw, err := l.Accept()
			if err != nil {
				return
			}
			if accepted != nil {
				select {
				case accepted <- raw:
				case <-t.Context().Done():
					raw.Close()
					return
				}
			}
			go func() {
				defer raw.Close()
				raw.SetDeadline(time.Now().Add(10 * time.Second))
				_, channels, reqs, err := ssh.NewServerConn(raw, cfg)
				if err != nil {
					return
				}
				go ssh.DiscardRequests(reqs)
				for req := range channels {
					ch, requests, err := req.Accept()
					if err != nil {
						return
					}
					go func() {
						defer ch.Close()
						for r := range requests {
							switch r.Type {
							case "pty-req", "window-change":
								r.Reply(true, nil)
							case "shell":
								r.Reply(true, nil)
								go ssh.DiscardRequests(requests)
								io.Copy(ch, ch)
								return
							case "subsystem":
								r.Reply(true, nil)
								fs := sftp.NewRequestServer(ch, files)
								fs.Serve()
								fs.Close()
								return
							default:
								r.Reply(false, nil)
							}
						}
					}()
				}
			}()
		}
	}()
	return config.SSHConnection{
		ID:          "first",
		Name:        "App",
		Username:    "tester",
		Host:        "127.0.0.1",
		Port:        l.Addr().(*net.TCPAddr).Port,
		UsePassword: true,
	}
}

func runCommand(t *testing.T, cmd tea.Cmd) tea.Msg {
	t.Helper()
	if cmd == nil {
		t.Fatal("missing command")
	}
	ch := make(chan tea.Msg, 1)
	go func() { ch <- cmd() }()
	select {
	case msg := <-ch:
		return msg
	case <-time.After(5 * time.Second):
		t.Fatal("command timeout")
		return nil
	}
}

func runeKey(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

func TestLiveTabsAndSplitRouting(t *testing.T) {
	c := workspaceEndpoint(t)
	m := NewModel()
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 118, Height: 30})
	start := func(name string) tea.Cmd {
		c.Name = name
		cmd := m.addShell(c)
		event := runCommand(t, cmd).(shellEvent)
		if result, ok := event.msg.(components.SSHSessionMsg); !ok || result.Error != nil {
			t.Fatalf("open %v", event.msg)
		}
		return m.onShell(event)
	}
	first := start("First")
	m.shellKey(runeKey("alpha"))
	second := start("Second")
	m.shellKey(runeKey("beta"))
	m.onShell(runCommand(t, first).(shellEvent))
	m.onShell(runCommand(t, second).(shellEvent))
	if !strings.Contains(m.View(), "beta") || strings.Contains(m.View(), "alpha") {
		t.Fatal("background data leaked to active pane", m.View())
	}
	prefix := func(k tea.KeyMsg) {
		m.Update(tea.KeyMsg{Type: tea.KeyCtrlCloseBracket})
		m.Update(k)
	}
	prefix(runeKey("1"))
	if !strings.Contains(m.View(), "alpha") || strings.Contains(m.View(), "beta") {
		t.Fatal("wrong tab")
	}
	prefix(runeKey("v"))
	third := start("Third")
	m.shellKey(runeKey("gamma"))
	m.onShell(runCommand(t, third).(shellEvent))
	for _, w := range []int{118, 60, 137} {
		m.Update(tea.WindowSizeMsg{Width: w, Height: 30})
		v := m.View()
		if !strings.Contains(v, "gamma") || !strings.Contains(v, "alpha") ||
			lipgloss.Width(v) != w ||
			lipgloss.Height(v) != 30 {
			t.Fatal(v)
		}
	}
	prefix(tea.KeyMsg{Type: tea.KeyTab})
	prefix(runeKey("z"))
	if strings.Contains(m.View(), "gamma") || !strings.Contains(m.View(), "alpha") {
		t.Fatal("zoom")
	}
	old := m.desk.focused().term
	prefix(runeKey("x"))
	m.onShell(shellEvent{old, components.SSHOutputMsg{Data: []byte("late")}})
	if len(m.desk.tabs) != 2 || !strings.Contains(m.View(), "gamma") ||
		strings.Contains(m.View(), "late") {
		t.Fatal("close affected another session")
	}
	prefix(runeKey("h"))
	if m.state != StateConnectionList {
		t.Fatal("no hosts")
	}
	m.Update(tea.KeyMsg{Type: tea.KeySpace})
	if m.state != StateSSHTerminal {
		t.Fatal("resume")
	}
}

func TestBackgroundTransferKeepsLease(t *testing.T) {
	c := workspaceEndpoint(t)
	client, err := transport.NewSFTPClient(c)
	if err != nil {
		t.Fatal(err)
	}
	m := NewModel()
	s := components.NewSCPManager(c)
	m.state = StateSCPFileManager
	m.scpManager = s
	path := t.TempDir()
	s.Update(components.SCPConnectionMsg{Client: client, WorkingDir: "/"})
	data := bytes.Repeat([]byte("transfer"), 40000)
	if err := os.WriteFile(filepath.Join(path, "fixture"), data, 0600); err != nil {
		t.Fatal(err)
	}
	s.Update(
		components.SCPListFilesMsg{
			IsLocal: true,
			Path:    path,
			Files:   []transport.FileInfo{{Name: "fixture", Size: int64(len(data))}},
		},
	)
	_, cmd := m.Update(runeKey("u"))
	m.Update(runeKey("u"))
	if m.queue.active() != 2 {
		t.Fatal("queue count")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.state != StateConnectionList {
		t.Fatal("Files stayed open")
	}
	for i, want := range []string{"Done", "Conflict"} {
		batch := runCommand(t, cmd).(tea.BatchMsg)
		result := runCommand(t, batch[1]).(transferDone)
		cmd = m.transferFinished(result)
		if m.queue.jobs[i].status != want {
			t.Fatalf("job %d %v: %v", i, m.queue.jobs[i].status, result.err)
		}
	}
	if m.queue.active() != 0 || m.queue.jobs[0].bytes.Load() != int64(len(data)) {
		t.Fatal("completion count")
	}
	download, err := transport.NewSFTPClient(c)
	if err != nil {
		t.Fatal(err)
	}
	defer download.Close()
	out := filepath.Join(path, "copy")
	err = download.Transfer(context.Background(), false, out, "/fixture", func(int64) {})
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(out)
	if err != nil || !bytes.Equal(got, data) {
		t.Fatal("transfer mismatch", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	err = download.Transfer(
		ctx,
		false,
		filepath.Join(path, "cancel"),
		"/fixture",
		func(int64) { cancel() },
	)
	if !errors.Is(err, context.Canceled) {
		t.Fatal("expected cancellation", err)
	}
	files, _ := os.ReadDir(path)
	if len(files) != 2 {
		t.Fatal("cancellation left partial files")
	}
}

func TestWorkspaceRoundTrip(t *testing.T) {
	h := t.TempDir()
	t.Setenv("HOME", h)
	t.Setenv("USERPROFILE", h)
	m := NewModel()
	storage, _ := config.NewSSHConfigManager()
	m.sshConfigManager = storage
	c := config.SSHConnection{
		ID:       "a",
		Name:     "unique display",
		Host:     "unused.invalid",
		Username: "tester",
	}
	if err := storage.AddConnection(c); err != nil {
		t.Fatal(err)
	}
	c.Password = "secret"
	m.addShell(c)
	m.splitPicker("stacked")
	m.addShell(c)
	m.addShell(c)
	m.openWorkspaces()
	m.layoutKey(runeKey("n"))
	m.layoutKey(runeKey("review"))
	m.layoutKey(tea.KeyMsg{Type: tea.KeyEnter})
	save, err := os.ReadFile(filepath.Join(h, ".config", "ssh-x-term", "workspaces.json"))
	if err != nil || bytes.Contains(save, []byte("secret")) ||
		bytes.Contains(save, []byte("unused.invalid")) {
		t.Fatal("unsafe workspace", err)
	}
	store, err := config.LoadWorkspaces()
	if err != nil || len(store.Layouts) != 1 {
		t.Fatal("load", err)
	}
	l := store.Layouts[0]
	if l.Name != "review" || len(l.Tabs) != 2 || !l.Tabs[0].Stacked || l.Tabs[0].Active != 1 ||
		l.Active != 1 {
		t.Fatal(l)
	}
	m.restoreLayout(l)
	if len(m.desk.tabs) != 4 || m.desk.active != 3 {
		t.Fatal("restore lost original tabs")
	}
	l.Tabs[0].Panes[0].Source = "vault"
	if m.restoreLayout(l) != nil || len(m.desk.tabs) != 4 {
		t.Fatal("missing profile partially restored")
	}
	c.OneTime = true
	m.addShell(c)
	if m.desk.layout("unsafe").Validate() == nil {
		t.Fatal("transient credentials must not be persisted")
	}
}

func TestCancelQueuedAndRunningJobs(t *testing.T) {
	m := NewModel()
	runs := 0
	j := components.FileJob{Name: "fixture", Run: func(ctx context.Context, _ func(int64)) error {
		runs++
		return ctx.Err()
	}}
	cmd := m.enqueue(j)
	m.enqueue(j)
	m.queueKey(runeKey("c"))
	if m.queue.active() != 1 || m.queue.jobs[1].status != "Canceled" {
		t.Fatal("queued job was not canceled")
	}
	m.queueKey(tea.KeyMsg{Type: tea.KeyUp})
	m.queueKey(runeKey("c"))
	batch := cmd().(tea.BatchMsg)
	result := batch[1]().(transferDone)
	m.transferFinished(result)
	if m.queue.active() != 0 || m.queue.jobs[0].status != "Canceled" || runs != 1 {
		t.Fatal("running copy did not cancel")
	}
}

func TestPromptFromHiddenPane(t *testing.T) {
	m := NewModel()
	c := config.SSHConnection{Name: "App", ID: "test", UsePassword: true}
	m.addShell(c)
	first := m.desk.focused()
	m.addShell(c)
	m.Update(testRequest(t, first))
	if m.state != StateSSHTerminal || first.auth == nil {
		t.Fatal("background prompt stole focus")
	}
	m.showTab(0)
	if m.challenge == nil {
		t.Fatal("pending prompt was not restored")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if len(m.desk.tabs) != 1 || m.state != StateSSHTerminal {
		t.Fatal("canceled wrong pane")
	}
}
