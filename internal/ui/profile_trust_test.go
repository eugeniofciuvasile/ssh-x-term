package ui

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	transport "github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ssh"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
)

func TestProfileTrustFromHosts(t *testing.T) {
	c, path, old, trusted := rotatedEndpoint(t)
	_, _, pub, _, _, err := ssh.ParseKnownHosts(trusted)
	if err != nil {
		t.Fatal(err)
	}
	fp := ssh.FingerprintSHA256(pub)
	m := NewModel()
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 25})
	m.Update(LoadConnectionsFinishedMsg{Connections: []config.SSHConnection{c}})
	key := func(k tea.KeyType) { m.Update(tea.KeyMsg{Type: k}) }
	m.Update(runeKey("H"))
	if m.trustEditor == nil || !strings.Contains(m.View(), "Known hosts") {
		t.Fatal(m.View())
	}
	key(tea.KeyRight)
	m.Update(runeKey("bad"))
	key(tea.KeyEnter)
	if m.trustEditor.confirm || m.trustEditor.warning == "" {
		t.Fatal("accepted invalid fingerprint")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Paste: true, Runes: []rune(fp)})
	key(tea.KeyEnter)
	if !m.trustEditor.confirm {
		t.Fatal("missing confirmation")
	}
	m.Update(runeKey("y"))
	if m.trustEditor != nil {
		t.Fatal(m.View())
	}
	if data, err := os.ReadFile(path); err != nil || !bytes.Equal(data, old) {
		t.Fatal("modified known_hosts")
	}
	client, err := transport.NewClient(c)
	if err != nil {
		t.Fatal(err)
	}
	client.Close()
	other := c
	other.ID = "another"
	if client, err := transport.NewClient(other); err == nil {
		client.Close()
		t.Fatal("other host trusted a profile-specific fingerprint")
	}
	if err := os.WriteFile(path, append([]byte("@revoked "), trusted...), 0600); err != nil {
		t.Fatal(err)
	}
	_, err = transport.NewClient(c)
	var revoked *knownhosts.RevokedError
	if !errors.As(err, &revoked) {
		t.Fatal("revocation not enforced", err)
	}
	if err := os.WriteFile(path, old, 0600); err != nil {
		t.Fatal(err)
	}
	m.Update(runeKey("H"))
	key(tea.KeyLeft)
	key(tea.KeyEnter)
	m.Update(runeKey("y"))
	if m.trustEditor != nil {
		t.Fatal(m.View())
	}
	result := runCommand(t, m.addShell(c)).(shellEvent).msg.(components.SSHSessionMsg)
	var change *transport.HostKeyChange
	if !errors.As(result.Error, &change) {
		t.Fatal("known_hosts verification was not restored", result.Error)
	}
}

func TestProfileFingerprintIsRequiredEvenIfKnownHostsMatches(t *testing.T) {
	c := workspaceEndpoint(t)
	s, err := config.LoadHostPins()
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Save(c, ssh.KeyAlgoED25519, "SHA256:"+strings.Repeat("A", 43)); err != nil {
		t.Fatal(err)
	}
	client, err := transport.NewClient(c)
	if err == nil {
		client.Close()
		t.Fatal("ignored fingerprint mismatch")
	}
	if !strings.Contains(err.Error(), "fingerprint mismatch") {
		t.Fatal(err)
	}
}
