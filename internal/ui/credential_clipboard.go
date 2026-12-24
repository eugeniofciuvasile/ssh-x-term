package ui

import (
	"crypto/sha256"
	"sync"
	"time"

	"github.com/atotto/clipboard"
	tea "github.com/charmbracelet/bubbletea"
)

// credentialClipboard remembers only a short-lived digest. The timer never
// captures the credential and cannot clear a later SXT credential copy.
type credentialClipboard struct {
	mu         sync.Mutex
	generation uint64
	tracked    bool
	digest     [sha256.Size]byte
	read       func() (string, error)
	write      func(string) error
}

func newCredentialClipboard() *credentialClipboard {
	return &credentialClipboard{read: clipboard.ReadAll, write: clipboard.WriteAll}
}

type clipboardExpiry struct{ failed bool }

func (c *credentialClipboard) copy(value string, ttl time.Duration) (tea.Cmd, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.write(value); err != nil {
		return nil, err
	}
	c.generation++
	c.tracked = ttl > 0
	c.digest = [sha256.Size]byte{}
	if !c.tracked {
		return nil, nil
	}
	c.digest = sha256.Sum256([]byte(value))
	id := c.generation
	return tea.Tick(ttl, func(time.Time) tea.Msg {
		return clipboardExpiry{failed: c.clear(id) != nil}
	}), nil
}

// clear compares immediately before writing. There is no cross-application
// atomic compare-and-clear operation on the supported clipboard providers.
// An ID of zero means release the current copy on lock or normal exit.
func (c *credentialClipboard) clear(id uint64) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.tracked || id != 0 && c.generation != id {
		return nil
	}
	current, err := c.read()
	if err != nil {
		return err
	}
	if sha256.Sum256([]byte(current)) == c.digest {
		if err := c.write(""); err != nil {
			return err
		}
	}
	c.tracked = false
	c.digest = [sha256.Size]byte{}
	return nil
}

func (m *Model) writeCredential(value string) (tea.Cmd, error) {
	ttl := time.Duration(m.settings.CredentialSeconds) * time.Second
	return m.credentialClipboard.copy(value, ttl)
}

func (m *Model) expiredClipboard(msg clipboardExpiry) {
	if msg.failed {
		m.problem("Clipboard", "Clear the clipboard manually. Automatic clearing failed.")
	}
}
