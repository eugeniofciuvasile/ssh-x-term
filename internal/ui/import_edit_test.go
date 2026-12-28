package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/zalando/go-keyring"
	"golang.org/x/crypto/ssh"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
)

func firstCommand(t *testing.T, cmd tea.Cmd) tea.Msg {
	t.Helper()
	msg := runCommand(t, cmd)
	for {
		batch, ok := msg.(tea.BatchMsg)
		if !ok {
			return msg
		}
		msg = runCommand(t, batch[0])
	}
}

func TestImportedEditForm(t *testing.T) {
	m := inputFixture(t)
	defer m.Close()
	keyring.MockInit()
	store := m.sshConfigManager
	const source = "Host app\n  User ops\n"
	if err := os.MkdirAll(filepath.Dir(store.ConfigPath), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(store.ConfigPath, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	if err := store.Load(); err != nil {
		t.Fatal(err)
	}
	m.Update(LoadConnectionsFinishedMsg{Connections: store.ListConnections()})
	if !slices.Contains(m.actions(), action{"e", "Edit connection"}) {
		t.Fatal("missing Edit action")
	}
	press := func(key string) tea.Cmd { _, cmd := m.Update(actionKey(key)); return cmd }
	submit := func(key string) {
		t.Helper()
		result := firstCommand(t, press(key)).(SaveConnectionResultMsg)
		if result.Err != nil {
			t.Fatal(result.Err)
		}
		m.Update(result)
	}
	press("e")
	if m.state != StateEditConnection {
		t.Fatal(m.View())
	}
	for range 4 {
		press("tab")
	}
	press("discard-me")
	press("ctrl+p")
	press("~/.ssh/sample")
	press("tab")
	press("test-passphrase")
	if strings.Contains(m.View(), "test-passphrase") {
		t.Fatal("unmasked form")
	}
	submit("ctrl+s")
	if view := m.View(); !strings.Contains(view, "Review SSH config") ||
		strings.Contains(view, "test-passphrase") {
		t.Fatal("missing or unsafe preview", view)
	}
	press("enter")
	if m.connectionForm.Review() != nil || m.loading {
		t.Fatal("default should return to draft")
	}
	submit("ctrl+s")
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("Y"), Paste: true})
	m.Update(tea.WindowSizeMsg{Width: 22, Height: 8})
	press("Y")
	if m.loading {
		t.Fatal("unintended confirmation")
	}
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 25})
	press("esc")
	if m.connectionForm.Review() != nil {
		t.Fatal("cancel failed")
	}
	data, err := os.ReadFile(store.ConfigPath)
	if err != nil || string(data) != source {
		t.Fatal("review modified file")
	}
	submit("ctrl+s")
	press("right")
	submit("enter")
	c, ok := store.GetConnection(store.ListConnections()[0].ID)
	if !ok || c.UsePassword || c.Password != "test-passphrase" || c.KeyFile != "~/.ssh/sample" {
		t.Fatal("wrong authentication after edit")
	}
}

func TestUnknownHostDialog(t *testing.T) {
	for _, files := range []bool{false, true} {
		t.Run(fmt.Sprintf("files=%v", files), func(t *testing.T) {
			key, _ := testServerKeys(t)
			c := workspaceWithKeys(t, key)
			home, err := os.UserHomeDir()
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(home, ".ssh", "known_hosts")
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			m := NewModel()
			defer m.Close()
			m.Init()
			m.Update(tea.WindowSizeMsg{Width: 85, Height: 24})
			m.Update(LoadConnectionsFinishedMsg{Connections: []config.SSHConnection{c}})
			open := func() {
				if files {
					m.Update(firstCommand(t, m.openFiles(c)))
				} else {
					m.Update(runCommand(t, m.addShell(c)))
				}
			}
			open()
			if view := m.View(); !strings.Contains(view, "Unknown SSH host") ||
				!strings.Contains(view, ssh.FingerprintSHA256(key.PublicKey())) ||
				!strings.Contains(view, "Trust and retry") {
				t.Fatal(view)
			}
			m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("Y"), Paste: true})
			m.Update(tea.WindowSizeMsg{Width: 24, Height: 9})
			m.Update(runeKey("Y"))
			if m.alerts.review.saving {
				t.Fatal("accepted without visible confirmation")
			}
			m.Update(actionKey("esc"))
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Fatal("cancel saved a host key")
			}
			m.Update(tea.WindowSizeMsg{Width: 85, Height: 24})
			if files {
				open()
			} else {
				m.Update(runeKey("r"))
			}
			var save tea.Cmd
			if files {
				m.Update(actionKey("tab"))
				_, save = m.Update(actionKey("enter"))
			} else {
				m.settings.Mouse = true
				for y, row := range strings.Split(ansi.Strip(m.View()), "\n") {
					if i := strings.Index(row, "Trust and retry"); i >= 0 && y < m.height-1 {
						_, save = m.Update(click(lipgloss.Width(row[:i])+1, y))
						break
					}
				}
			}
			result := runCommand(t, save).(keyReviewResult)
			if result.err != nil {
				t.Fatal(result.err)
			}
			retry := m.finishKeyReview(result)
			if files {
				event := firstCommand(t, retry).(components.FileOpenResult)
				if err := event.Result.(components.SCPConnectionMsg).Err; err != nil {
					t.Fatal(err)
				}
				m.Update(event)
				if !m.scpManager.Browsing() {
					t.Fatal("no SFTP browser")
				}
			} else {
				event := runCommand(t, retry).(shellEvent)
				if err := event.msg.(components.SSHSessionMsg).Error; err != nil {
					t.Fatal(err)
				}
				m.onShell(event)
			}
		})
	}
}
