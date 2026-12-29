package components

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

func TestProxyAccessDraft(t *testing.T) {
	f := NewProxyForm(routeFixture()[0], nil, nil)
	f.SetSize(88, 24)
	key := func(k tea.KeyType) { f.Update(tea.KeyMsg{Type: k}) }
	typeText := func(text string) {
		f.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(text)})
	}
	if f.Tunnel().MaxClients != config.DefaultProxyLimit {
		t.Fatal("missing default limit")
	}
	if f.PointField(12, (24-18)/2+3+7) != "ctrl+k" {
		t.Fatal("access row click missed")
	}
	key(tea.KeyCtrlK)
	key(tea.KeyCtrlU)
	typeText("70000")
	key(tea.KeyCtrlS)
	if !strings.Contains(f.View(), "65535") {
		t.Fatal("invalid limit accepted")
	}
	key(tea.KeyCtrlU)
	typeText("2")
	key(tea.KeyCtrlP)
	typeText("browser")
	key(tea.KeyTab)
	key(tea.KeyCtrlS)
	if !strings.Contains(f.View(), "255 bytes") {
		t.Fatal("empty password accepted")
	}
	typeText("desktop-fixture")
	if strings.Contains(f.View(), "desktop-fixture") {
		t.Fatal("secret visible")
	}
	key(tea.KeyCtrlS)
	rule := f.Tunnel()
	if rule.MaxClients != 2 || rule.ProxyUser != "browser" ||
		f.ProxyPassword() != "desktop-fixture" ||
		f.IsSubmitted() || f.ReviewingAccess() {
		t.Fatal("incomplete or prematurely submitted access draft")
	}
	key(tea.KeyCtrlK)
	key(tea.KeyCtrlP)
	key(tea.KeyEsc)
	if f.Tunnel().ProxyUser != "browser" || f.ProxyPassword() != "desktop-fixture" {
		t.Fatal("cancel lost draft")
	}
	key(tea.KeyCtrlT)
	if f.Tunnel().MaxClients != 0 || f.Tunnel().ProxyUser != "" || f.ProxyPassword() != "" {
		t.Fatal("proxy credentials leaked to a fixed forward")
	}
}

func TestProxyProtectionRemoval(t *testing.T) {
	rule := config.TunnelConfig{
		ID: "one", Name: "Test", Type: config.TunnelTypeDynamic, BindHost: "127.0.0.1",
		BindPort: 1080, AutoStart: true, ProxyUser: "user", ProxyRef: "ref",
	}
	f := NewTunnelForm(routeFixture()[0], &rule)
	key := func(k tea.KeyType) { f.Update(tea.KeyMsg{Type: k}) }
	key(tea.KeyCtrlK)
	key(tea.KeyCtrlS)
	if f.Tunnel().ProxyRef != rule.ProxyRef || f.ProxyPassword() != "" {
		t.Fatal("editor did not preserve the saved reference")
	}
	key(tea.KeyCtrlK)
	key(tea.KeyCtrlP)
	key(tea.KeyCtrlS)
	key(tea.KeyCtrlS)
	if !f.ReviewingAccess() || !strings.Contains(f.View(), "Remove client authentication") {
		t.Fatal("missing protection removal review")
	}
	key(tea.KeyEnter)
	f.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("Y"), Paste: true})
	f.SetSize(22, 9)
	f.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("Y")})
	if f.IsSubmitted() || !f.ReviewingAccess() {
		t.Fatal("unsafe approval")
	}
	key(tea.KeyEsc)
	f.SetSize(80, 24)
	key(tea.KeyCtrlS)
	f.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("Y")})
	if !f.IsSubmitted() || f.Tunnel().AutoStart || f.Tunnel().ProxyRef != "" {
		t.Fatal("invalid anonymous draft after confirmation")
	}
}
