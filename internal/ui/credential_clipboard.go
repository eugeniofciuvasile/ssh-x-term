package ui

import (
	"crypto/rand"
	"crypto/subtle"
	"sync"
	"time"

	"github.com/atotto/clipboard"
	tea "github.com/charmbracelet/bubbletea"
	"golang.org/x/crypto/argon2"
)

// credentialClipboard tracks only the latest expiring copy. A timer captures
// the generation number and never retains the plaintext credential.
type credentialClipboard struct {
	mu         sync.Mutex
	generation uint64
	salt       [16]byte
	verifier   []byte
	read       func() (string, error)
	write      func(string) error
}

func newCredentialClipboard() *credentialClipboard {
	return &credentialClipboard{read: clipboard.ReadAll, write: clipboard.WriteAll}
}

type clipboardExpiry struct{ failed bool }

// Use the same Argon2id parameters for writing and checking a temporary copy.
// The memory cost is in KiB. No verifier or salt is written to disk.
func clipboardVerifier(value string, salt []byte) []byte {
	data := []byte(value)
	defer clear(data)
	return argon2.IDKey(data, salt, 2, 19*1024, 1, 32)
}

// Call with the clipboard lock held.
func (c *credentialClipboard) forget() {
	clear(c.salt[:])
	clear(c.verifier)
	c.verifier = nil
}

func (c *credentialClipboard) copy(value string, ttl time.Duration) (tea.Cmd, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var salt [16]byte
	var verifier []byte
	if ttl > 0 {
		rand.Read(salt[:])
		verifier = clipboardVerifier(value, salt[:])
	}
	if err := c.write(value); err != nil {
		clear(verifier)
		return nil, err
	}
	c.forget()
	c.generation++
	if ttl <= 0 {
		return nil, nil
	}
	c.salt, c.verifier = salt, verifier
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
	if c.verifier == nil || id != 0 && c.generation != id {
		return nil
	}
	defer c.forget()
	current, err := c.read()
	if err != nil {
		return err
	}
	candidate := clipboardVerifier(current, c.salt[:])
	defer clear(candidate)
	if subtle.ConstantTimeCompare(candidate, c.verifier) != 1 {
		return nil
	}
	// Another application may have copied something during key derivation.
	latest, err := c.read()
	if err != nil {
		return err
	}
	if current != latest {
		return nil
	}
	return c.write("")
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
