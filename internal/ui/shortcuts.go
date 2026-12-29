package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

// A binding maps a physical key to the existing action in one input context.
// The stable ID is persisted. Built-in action keys stay internal to the reducer.
type binding struct {
	scope, id, key, label string
}

const (
	hostKeys          = "Hosts"
	fileKeys          = "Files"
	tunnelKeys        = "Tunnels"
	graphKeys         = "Topology"
	shellKeys         = "Shell prefix"
	queueKeys         = "Transfers"
	alternatePrefixID = "terminal.prefix"
)

var bindings = []binding{
	{hostKeys, "hosts.actions", "ctrl+k", "Search actions"},
	{hostKeys, "hosts.search", "/", "Search hosts"},
	{hostKeys, "hosts.files", "s", "Browse files"},
	{hostKeys, "hosts.dashboard", "T", "System overview"},
	{hostKeys, "hosts.tunnels", "t", "Manage tunnels"},
	{hostKeys, "hosts.upstream", "ctrl+p", "Upstream proxy"},
	{hostKeys, "hosts.test", "ctrl+g", "Test SSH connection"},
	{hostKeys, "hosts.inspect", "I", "Inspect SSH settings"},
	{hostKeys, "hosts.user", "u", "Connect as"},
	{hostKeys, "hosts.add", "a", "Add host"},
	{hostKeys, "hosts.edit", "e", "Edit host"},
	{hostKeys, "hosts.rename", "r", "Rename"},
	{hostKeys, "hosts.remove", "d", "Remove or hide"},
	{hostKeys, "hosts.favorite", "*", "Toggle favorite"},
	{hostKeys, "hosts.pin", "f", "Toggle pin"},
	{hostKeys, "hosts.up", "K", "Move up"},
	{hostKeys, "hosts.down", "J", "Move down"},
	{hostKeys, "hosts.lock", "L", "Lock Bitwarden in SXT"},
	{hostKeys, "hosts.bitwarden", "B", "Reconfigure Bitwarden"},
	{hostKeys, "hosts.source", "b", "Switch storage"},
	{hostKeys, "hosts.theme", "ctrl+t", "Cycle palette"},
	{hostKeys, "hosts.window", "o", "Toggle new window"},
	{hostKeys, "hosts.layouts", "w", "Workspaces"},
	{hostKeys, "hosts.transfers", "Q", "Transfer queue"},
	{hostKeys, "hosts.split", "v", "Split side by side"},
	{hostKeys, "hosts.stack", "V", "Split stacked"},
	{hostKeys, "hosts.credentials", "p", "Credentials"},
	{hostKeys, "hosts.tags", "#", "Manage tags"},
	{hostKeys, "hosts.sort", "O", "Cycle tag sorting"},
	{hostKeys, "hosts.verification", "H", "Host key verification"},
	{fileKeys, "files.search", "/", "Filter files"},
	{fileKeys, "files.upload", "u", "Upload"},
	{fileKeys, "files.download", "g", "Download"},
	{fileKeys, "files.transfers", "Q", "Transfer queue"},
	{fileKeys, "files.new", "n", "Create file"},
	{fileKeys, "files.rename", "r", "Rename"},
	{fileKeys, "files.remove", "d", "Delete"},
	{fileKeys, "files.path", "c", "Change directory"},
	{tunnelKeys, "tunnels.dashboard", "T", "System overview"},
	{tunnelKeys, "tunnels.plan", "r", "Plan a route"},
	{tunnelKeys, "tunnels.proxy", "ctrl+p", "New SOCKS5 proxy"},
	{tunnelKeys, "tunnels.copy-proxy", "ctrl+y", "Copy proxy address"},
	{tunnelKeys, "tunnels.graph", "g", "Topology"},
	{tunnelKeys, "tunnels.add", "a", "New tunnel"},
	{tunnelKeys, "tunnels.edit", "e", "Edit tunnel"},
	{tunnelKeys, "tunnels.delete", "d", "Remove tunnel"},
	{graphKeys, "graph.inspect", "x", "Inspector"},
	{graphKeys, "graph.format", "m", "Switch format"},
	{graphKeys, "graph.freeze", "f", "Freeze"},
	{graphKeys, "graph.clear", "c", "Clear samples"},
	{shellKeys, "shell.list", "p", "List open panes"},
	{shellKeys, "shell.tiles", "m", "Tile mode"},
	{shellKeys, "shell.new", "t", "New tab"},
	{shellKeys, "shell.replace", "r", "Replace pane"},
	{shellKeys, "shell.detach", "d", "Detach pane"},
	{shellKeys, "shell.columns", "|", "Arrange columns"},
	{shellKeys, "shell.rows", "-", "Arrange rows"},
	{shellKeys, "shell.grid", "=", "Arrange grid"},
	{shellKeys, "shell.moveLeft", "<", "Move tab left"},
	{shellKeys, "shell.moveRight", ">", "Move tab right"},
	{shellKeys, "shell.command", ":", "Command line"},
	{shellKeys, "shell.help", "?", "Workspace help"},
	{shellKeys, "shell.hosts", "h", "Return to hosts"},
	{shellKeys, "shell.split", "v", "Split side by side"},
	{shellKeys, "shell.stack", "s", "Split stacked"},
	{shellKeys, "shell.zoom", "z", "Toggle zoom"},
	{shellKeys, "shell.layouts", "w", "Workspaces"},
	{shellKeys, "shell.queue", "q", "Transfer queue"},
	{shellKeys, "shell.history", "i", "Notifications"},
	{shellKeys, "shell.copy", "y", "Copy latest message"},
	{shellKeys, "shell.close", "x", "Close pane"},
	{queueKeys, "queue.pause", "p", "Pause or resume"},
	{queueKeys, "queue.cancel", "c", "Cancel transfer"},
	{queueKeys, "queue.clear", "d", "Clear finished"},
	{"Terminal", alternatePrefixID, "f12", "Alternate prefix"},
}

// shellPrefixLabel shows the function key for layouts where Ctrl+] is awkward.
// The original prefix always works, including when the alternate is disabled.
func (m *Model) shellPrefixLabel() string {
	switch key := m.settings.Shortcuts[alternatePrefixID]; key {
	case "off":
		return "Ctrl+]"
	case "":
		return "F12"
	default:
		return strings.ToUpper(key)
	}
}

func (m *Model) keyScope() string {
	if m.connectionTest != nil || m.upstreamMenu != nil || m.proxyClients != nil ||
		m.inspector != nil ||
		m.challenge != nil || m.listenerPrompt != nil ||
		m.tagMenu != nil || m.preferences != nil ||
		m.trustEditor != nil ||
		m.alerts.open ||
		m.loading ||
		m.layouts != nil ||
		m.palette != nil ||
		m.loginPicker != nil ||
		m.confirmQuit {
		return ""
	}
	if m.queue.visible {
		return queueKeys
	}
	switch m.state {
	case StateConnectionList:
		c := m.connectionList
		if !c.IsShowingDeleteConfirm() && !c.IsShowingPasswordModal() &&
			!c.IsShowingRenameModal() &&
			c.List().FilterState() != list.Filtering {
			return hostKeys
		}
	case StateSCPFileManager:
		if m.scpManager.Browsing() {
			return fileKeys
		}
	case StateTunnelManager:
		if !m.tunnelManager.Confirming() {
			return tunnelKeys
		}
	case StateTunnelGraph:
		return graphKeys
	case StateSSHTerminal:
		if m.desk.focused().term.PrefixActive() {
			return shellKeys
		}
	}
	return ""
}

func (b binding) physical(keys map[string]string) string {
	if v := keys[b.id]; v != "" {
		return v
	}
	return b.key
}

func (m *Model) keyLabel(scope, key string) string {
	for _, b := range bindings {
		if b.scope == scope && b.key == key {
			return b.physical(m.settings.Shortcuts)
		}
	}
	return key
}

func actionKey(s string) tea.KeyMsg {
	switch s {
	case "up":
		return tea.KeyMsg{Type: tea.KeyUp}
	case "down":
		return tea.KeyMsg{Type: tea.KeyDown}
	case "left":
		return tea.KeyMsg{Type: tea.KeyLeft}
	case "right":
		return tea.KeyMsg{Type: tea.KeyRight}
	case "ctrl+e":
		return tea.KeyMsg{Type: tea.KeyCtrlE}
	case "ctrl+g":
		return tea.KeyMsg{Type: tea.KeyCtrlG}
	case "ctrl+d":
		return tea.KeyMsg{Type: tea.KeyCtrlD}
	case "ctrl+k":
		return tea.KeyMsg{Type: tea.KeyCtrlK}
	case "ctrl+u":
		return tea.KeyMsg{Type: tea.KeyCtrlU}
	case "ctrl+r":
		return tea.KeyMsg{Type: tea.KeyCtrlR}
	case "ctrl+s":
		return tea.KeyMsg{Type: tea.KeyCtrlS}
	case "ctrl+t":
		return tea.KeyMsg{Type: tea.KeyCtrlT}
	case "ctrl+p":
		return tea.KeyMsg{Type: tea.KeyCtrlP}
	case "ctrl+y":
		return tea.KeyMsg{Type: tea.KeyCtrlY}
	case "ctrl+a":
		return tea.KeyMsg{Type: tea.KeyCtrlA}
	case "ctrl+f":
		return tea.KeyMsg{Type: tea.KeyCtrlF}
	case "ctrl+l":
		return tea.KeyMsg{Type: tea.KeyCtrlL}
	case "ctrl+c":
		return tea.KeyMsg{Type: tea.KeyCtrlC}
	case "tab":
		return tea.KeyMsg{Type: tea.KeyTab}
	case "shift+tab":
		return tea.KeyMsg{Type: tea.KeyShiftTab}
	case " ":
		return tea.KeyMsg{Type: tea.KeySpace}
	case "esc":
		return tea.KeyMsg{Type: tea.KeyEsc}
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case "backspace":
		return tea.KeyMsg{Type: tea.KeyBackspace}
	case "f8":
		return tea.KeyMsg{Type: tea.KeyF8}
	case "f9":
		return tea.KeyMsg{Type: tea.KeyF9}
	default:
		return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
	}
}

func (m *Model) translateShortcut(k tea.KeyMsg) (tea.KeyMsg, bool) {
	if len(m.settings.Shortcuts) == 0 || k.Paste {
		return k, true
	}
	scope := m.keyScope()
	if scope == "" {
		return k, true
	}
	physical := k.String()
	available := true
	for _, b := range bindings {
		if b.scope != scope {
			continue
		}
		if b.physical(m.settings.Shortcuts) == physical {
			return actionKey(b.key), true
		}
		if b.key == physical {
			available = false
		}
	}
	return k, available
}

// Keep navigation, clipboard actions, confirmations and recovery keys fixed.
// An invalid hand-edited mapping cannot take over a protected key.
func checkBinding(keys map[string]string, b binding, key string) error {
	if key == b.key {
		return nil
	}
	functionKey := false
	for i := 1; i <= 12; i++ {
		if key == fmt.Sprintf("f%d", i) && i != 8 && i != 9 {
			functionKey = true
		}
	}
	if b.id == alternatePrefixID {
		if functionKey || key == "off" {
			return nil
		}
		return fmt.Errorf("choose F1–F7 or F10–F12, or Delete to disable the alternate prefix")
	}
	allowed := functionKey || len(key) == 1 && key[0] > 32 && key[0] < 127
	reserved := map[string]string{
		hostKeys:   ",?qjkhglGCcPDT",
		fileKeys:   "jkxh",
		tunnelKeys: "jkAEvVGD",
		graphKeys:  "qvgXDhldMYycF",
		shellKeys:  "n[]123456789",
		queueKeys:  "jkqQ",
	}
	if !allowed || len(key) == 1 && strings.Contains(reserved[b.scope], key) {
		return fmt.Errorf("reserved key, choose a printable key or F1–F7 / F10–F12")
	}
	for _, other := range bindings {
		if b.scope == other.scope && b.id != other.id &&
			(other.key == key || other.physical(keys) == key) {
			return fmt.Errorf("%s is already assigned to %s", key, other.label)
		}
	}
	return nil
}

func validateBindings(keys map[string]string) error {
	for _, b := range bindings {
		if key := keys[b.id]; key != "" {
			if err := checkBinding(keys, b, key); err != nil {
				return err
			}
		}
	}
	return nil
}
