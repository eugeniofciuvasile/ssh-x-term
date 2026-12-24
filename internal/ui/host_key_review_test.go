package ui

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
)

func testServerKeys(t *testing.T) (ssh.Signer, ssh.Signer) {
	t.Helper()
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	ed, err := ssh.NewSignerFromKey(private)
	if err != nil {
		t.Fatal(err)
	}
	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	ec, err := ssh.NewSignerFromKey(ecKey)
	if err != nil {
		t.Fatal(err)
	}
	return ed, ec
}

func TestSavedEd25519PreferredOverUnfamiliarECDSA(t *testing.T) {
	ed, ec := testServerKeys(t)
	c := workspaceWithKeys(t, ed, ec)
	m := NewModel()
	defer m.Close()
	event := runCommand(t, m.addShell(c)).(shellEvent)
	if result := event.msg.(components.SSHSessionMsg); result.Error != nil {
		t.Fatalf("server offered the saved key but verification failed: %v", result.Error)
	}
	m.onShell(event)
}

func TestReviewNewAlgorithmForHashedHost(t *testing.T) {
	ed, ec := testServerKeys(t)
	c := workspaceWithKeys(t, ec)
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, ".ssh", "known_hosts")
	addr := net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
	token := knownhosts.HashHostname(knownhosts.Normalize(addr))
	old := knownhosts.Line([]string{token}, ed.PublicKey()) + "\r\n"
	if err := os.WriteFile(path, []byte(old), 0600); err != nil {
		t.Fatal(err)
	}
	m := NewModel()
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 118, Height: 30})
	m.Update(runCommand(t, m.addShell(c)))
	if !strings.Contains(m.View(), "Review host key") {
		t.Fatal(m.View())
	}
	m.Update(runeKey("r"))
	view := m.View()
	for _, label := range []string{
		"Add and retry",
		ed.PublicKey().Type(),
		ec.PublicKey().Type(),
		"keep the saved key",
	} {
		if !strings.Contains(view, label) {
			t.Fatalf("missing %s in %s", label, view)
		}
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if data, err := os.ReadFile(path); err != nil || string(data) != old {
		t.Fatal("cancel modified the saved key")
	}
	m.Update(runeKey("r"))
	fp := ssh.FingerprintSHA256(ec.PublicKey())
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Paste: true, Runes: []rune(fp)})
	_, save := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	result := runCommand(t, save).(keyReviewResult)
	if result.err != nil {
		t.Fatal(result.err)
	}
	event := runCommand(t, m.finishKeyReview(result)).(shellEvent)
	if err := event.msg.(components.SSHSessionMsg).Error; err != nil {
		t.Fatal(err)
	}
	m.onShell(event)
	want := old + knownhosts.Line([]string{token}, ec.PublicKey()) + "\r\n"
	if data, err := os.ReadFile(path); err != nil || string(data) != want {
		t.Fatal("expected both keys under the same hash", err)
	}
	if data, err := os.ReadFile(result.backup); err != nil || string(data) != old {
		t.Fatal("incorrect backup")
	}
}

func rotatedEndpoint(t *testing.T) (config.SSHConnection, string, []byte, []byte) {
	t.Helper()
	c := workspaceEndpoint(t)
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, ".ssh", "known_hosts")
	trusted, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	pub, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	key, err := ssh.NewPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	old := []byte(
		knownhosts.Line([]string{net.JoinHostPort(c.Host, strconv.Itoa(c.Port))}, key) + "\n",
	)
	if err := os.WriteFile(path, old, 0600); err != nil {
		t.Fatal(err)
	}
	return c, path, old, trusted
}

func TestReviewAndRetryChangedHostKey(t *testing.T) {
	c, path, old, trusted := rotatedEndpoint(t)
	m := NewModel()
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 90, Height: 24})
	m.Update(runCommand(t, m.addShell(c)))
	owner := m.desk.focused().term
	change := owner.HostKeyChange()
	if change == nil || !strings.Contains(m.View(), "Review host key") {
		t.Fatal(m.View())
	}
	m.Update(runeKey("r"))
	if !strings.Contains(m.View(), change.Saved()) ||
		!strings.Contains(m.View(), change.Presented()) {
		t.Fatal(m.View())
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m.Update(runeKey("incorrect"))
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if r := m.alerts.review; r == nil || r.saving || r.warning == "" {
		t.Fatal("missing confirmation guard")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.alerts.open || m.desk.focused().term != owner {
		t.Fatal("cancel lost original pane")
	}
	if data, err := os.ReadFile(path); err != nil || !bytes.Equal(data, old) {
		t.Fatal("cancel modified known_hosts")
	}
	m.Update(runeKey("r"))
	fp := change.Presented()
	m.Update(runeKey(fp[len(fp)-8:]))
	m.Update(tea.WindowSizeMsg{Width: 30, Height: 10})
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.alerts.review.saving {
		t.Fatal("confirmed when fingerprints not visible")
	}
	m.Update(tea.WindowSizeMsg{Width: 90, Height: 24})
	_, save := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	result := runCommand(t, save).(keyReviewResult)
	if result.err != nil {
		t.Fatal(result.err)
	}
	retry := m.finishKeyReview(result)
	if m.alerts.open || m.desk.focused().term == owner {
		t.Fatal("expected a fresh pane generation")
	}
	opened := runCommand(t, retry).(shellEvent)
	if msg := opened.msg.(components.SSHSessionMsg); msg.Error != nil || msg.Session == nil {
		t.Fatalf("retry failed: %v", msg.Error)
	}
	m.onShell(opened)
	if data, err := os.ReadFile(path); err != nil || !bytes.Equal(data, trusted) {
		t.Fatal("saved different key", err)
	}
	if data, err := os.ReadFile(result.backup); err != nil || !bytes.Equal(data, old) {
		t.Fatal("missing original backup", err)
	}
	m.Update(runeKey("r"))
	if m.alerts.open {
		t.Fatal("intercepted key in live shell")
	}
}

func TestReviewFileHostKeyFromInbox(t *testing.T) {
	c, path, _, trusted := rotatedEndpoint(t)
	m := NewModel()
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m.state = StateSCPFileManager
	m.scpManager = components.NewSCPManager(c)
	m.Update(runCommand(t, m.scpManager.Init()().(tea.BatchMsg)[0]))
	if m.state != StateConnectionList {
		t.Fatal("failed browser remained open")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyF8})
	m.Update(runeKey("r"))
	r := m.alerts.review
	if r == nil || r.owner != nil {
		t.Fatal("missing inbox review", m.View())
	}
	m.problem("Other", "background event")
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Paste: true, Runes: []rune(r.change.Presented())})
	_, save := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m.Update(runCommand(t, save))
	if m.alerts.open || m.state != StateConnectionList || m.scpManager != nil ||
		len(m.desk.tabs) != 0 {
		t.Fatal("inbox opened a connection")
	}
	if data, err := os.ReadFile(path); err != nil || !bytes.Equal(data, trusted) {
		t.Fatal("wrong inbox update", err)
	}
}
