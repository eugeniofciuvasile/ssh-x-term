package components

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

func formClick(t *testing.T, m *ConnectionForm, label string) string {
	t.Helper()
	for y, row := range strings.Split(ansi.Strip(m.View()), "\n") {
		if i := strings.Index(row, label); i >= 0 {
			return m.PointField(lipgloss.Width(row[:i])+1, y)
		}
	}
	t.Fatalf("missing %q in %s", label, m.View())
	return ""
}

func TestConnectionEditorNavigation(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	c := config.SSHConnection{
		ID: "sample", Name: "Sample", Host: "app", Username: "user", Port: 22,
		Imported: true, UsePassword: true, Password: "must-stay-hidden",
	}
	m := NewConnectionForm(&c)
	key := func(k tea.KeyType) { m.Update(tea.KeyMsg{Type: k}) }
	typeText := func(text string) { m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(text)}) }
	m.SetSize(89, 25)
	if m.Connection().Password != "" {
		t.Fatal("preloaded credential")
	}
	formClick(t, m, "Username")
	key(tea.KeyCtrlU)
	typeText("new-user")
	key(tea.KeyEnter)
	typeText("temporary-secret")
	if m.focus != fieldSecret || strings.Contains(m.View(), "temporary-secret") {
		t.Fatal("unsafe login")
	}
	if formClick(t, m, "Key file") != "ctrl+p" {
		t.Fatal("method click missed")
	}
	key(tea.KeyCtrlP)
	if m.focus != fieldIdentity || m.Connection().Password != "" {
		t.Fatal("secret crossed methods")
	}
	typeText("jkl-key")
	if m.Connection().KeyFile != "jkl-key" {
		t.Fatal("manual typing was intercepted")
	}
	if err := os.Mkdir(filepath.Join(home, ".ssh"), 0700); err != nil {
		t.Fatal(err)
	}
	files := []string{"test-key", "other-key", "test-key.pub", "config", "known_hosts"}
	for _, file := range files {
		if err := os.WriteFile(filepath.Join(home, ".ssh", file), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if formClick(t, m, "Browse") != "ctrl+k" {
		t.Fatal("missing browse action")
	}
	key(tea.KeyCtrlK)
	typeText("test")
	if len(m.picker.matches) != 1 {
		t.Fatal("picker included unrelated files")
	}
	key(tea.KeyEsc)
	if m.Connection().KeyFile != "jkl-key" || m.IsCanceled() {
		t.Fatal("cancel lost draft")
	}
	key(tea.KeyCtrlK)
	m.SetSize(68, 18)
	if formClick(t, m, "test-key") != "enter" {
		t.Fatal("key click missed")
	}
	key(tea.KeyEnter)
	if m.focus != fieldSecret || m.Connection().KeyFile != "~/.ssh/test-key" {
		t.Fatal("key selection did not advance to the passphrase")
	}
	if formClick(t, m, "Ctrl+S") != "ctrl+s" {
		t.Fatal("save click missed")
	}
	key(tea.KeyCtrlS)
	if !m.IsSubmitted() || m.Connection().Username != "new-user" {
		t.Fatal("draft lost")
	}
}

func TestConnectionEditorResize(t *testing.T) {
	m := NewConnectionForm(&config.SSHConnection{
		Name: "東京", Host: "app", Port: 22, Username: "reader", KeyFile: strings.Repeat("x", 130),
	})
	m.selectField(fieldIdentity)
	sizes := [][2]int{{120, 35}, {81, 23}, {59, 18}, {44, 14}, {26, 8}, {9, 4}, {100, 25}}
	for _, size := range sizes {
		w, h := size[0], size[1]
		m.SetSize(w, h)
		view := m.View()
		if lipgloss.Height(view) != h || lipgloss.Width(view) != w {
			t.Fatalf("editor exceeds %dx%d\n%s", w, h, view)
		}
		if w >= 44 && !strings.Contains(view, "Identity") {
			t.Fatal("active field missing", view)
		}
	}
	if len(m.Connection().KeyFile) != 130 {
		t.Fatal("resize truncated draft")
	}
	m.selectField(fieldPort)
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlU})
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("70000")})
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	if m.focus != fieldPort || m.IsSubmitted() || !strings.Contains(m.View(), "65535") {
		t.Fatal("validation did not focus the invalid port")
	}
}
