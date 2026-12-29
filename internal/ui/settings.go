package ui

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/tunnel"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/components"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

type settingsMenu struct {
	index              int
	shortcuts, capture bool
	keyIndex           int
	warning            string
	draft              config.Settings
}

func (m *Model) openSettings() {
	draft := m.current
	draft.Shortcuts = maps.Clone(draft.Shortcuts)
	if draft.Shortcuts == nil {
		draft.Shortcuts = make(map[string]string)
	}
	m.preferences = &settingsMenu{draft: draft}
}

func (m *Model) capturing() bool { return m.preferences != nil && m.preferences.capture }

const vaultOption = 8
const optionCount = vaultOption + 6

func appearance(settings config.Settings) config.Settings {
	if v := os.Getenv("SXT_THEME"); v != "" {
		settings.Theme = theme.At(theme.Lookup(v)).Name
	}
	if v := os.Getenv("SXT_GLYPHS"); v != "" {
		if mode := strings.ToLower(v); mode == "plain" || mode == "unicode" || mode == "safe" {
			settings.Glyphs = mode
		}
	}
	if v := os.Getenv("SXT_REDUCED_MOTION"); v != "" {
		settings.ReducedMotion = v == "1"
	}
	return settings
}

func (m *Model) preview(s config.Settings) {
	theme.Configure(s.Theme, s.Glyphs, s.ReducedMotion)
	theme.Route3D = s.Route3D
	components.ApplyTheme()
	m.spinner.Style = theme.Ink(theme.P.Accent)
}

func applyMetrics(s config.Settings) {
	window := time.Duration(s.RouteHistoryMinutes) * time.Minute
	tunnel.GetEngine().ConfigureMetrics(window, s.GatewayTiming)
}

func (m *Model) saveSettings(next config.Settings) bool {
	if err := m.settings.Save(next); err != nil {
		m.problem("Settings", err.Error())
		return false
	}

	return true
}

func (m *Model) settingsKey(k tea.KeyMsg) {
	menu := m.preferences
	s := &menu.draft
	menu.warning = ""
	if menu.capture {
		if k.Type == tea.KeyEsc {
			menu.capture = false
			return
		}
		b := bindings[menu.keyIndex]
		if b.id == alternatePrefixID && k.Type == tea.KeyDelete {
			s.Shortcuts[b.id] = "off"
			menu.capture = false
			return
		}
		if err := checkBinding(s.Shortcuts, b, k.String()); err != nil {
			menu.warning = err.Error()
			return
		}
		if k.String() == b.key {
			delete(s.Shortcuts, b.id)
		} else {
			s.Shortcuts[b.id] = k.String()
		}
		menu.capture = false
		return
	}
	choose := k.Type == tea.KeyEnter || k.Type == tea.KeySpace || k.Type == tea.KeyRight
	if !menu.shortcuts && (k.String() == "B" || menu.index == vaultOption && choose) {
		m.configureVault(false)
		return
	}
	switch k.String() {
	case "esc", "q":
		m.preview(m.current)
		m.preferences = nil
		return
	case "enter":
		if m.saveSettings(*s) {
			m.current = *s
			applyMetrics(*s)
			m.preferences = nil
			m.preview(*s)
			m.success("Settings", "Defaults saved")
		}
		return
	case "tab", "shift+tab":
		menu.shortcuts = !menu.shortcuts
		return
	}
	if menu.shortcuts {
		switch k.String() {
		case "up", "k":
			menu.keyIndex = max(0, menu.keyIndex-1)
		case "down", "j":
			menu.keyIndex = min(len(bindings)-1, menu.keyIndex+1)
		case "pgup":
			menu.keyIndex = max(0, menu.keyIndex-menu.visible(m.listHeight()))
		case "pgdown":
			menu.keyIndex = min(len(bindings)-1, menu.keyIndex+menu.visible(m.listHeight()))
		case "home":
			menu.keyIndex = 0
		case "end":
			menu.keyIndex = len(bindings) - 1
		case " ":
			menu.capture = true
		case "backspace":
			delete(s.Shortcuts, bindings[menu.keyIndex].id)
		case "r":
			s.Shortcuts = make(map[string]string)
		}
		return
	}
	switch k.String() {
	case "up", "k":
		menu.index = (menu.index + optionCount - 1) % optionCount
	case "down", "j":
		menu.index = (menu.index + 1) % optionCount
	case "left", "h", "right", "l", " ":
		delta := 1
		if k.String() == "left" || k.String() == "h" {
			delta = -1
		}
		switch menu.index {
		case 0:
			s.Theme = theme.At(theme.Lookup(s.Theme) + delta).Name
		case 1:
			s.NewWindow = !s.NewWindow
		case 2:
			if s.Startup == "local" {
				s.Startup = "bitwarden"
			} else {
				s.Startup = "local"
			}
		case 3:
			s.ReducedMotion = !s.ReducedMotion
		case 4:
			choices := []string{"safe", "unicode", "plain"}
			s.Glyphs = choices[(slices.Index(choices, s.Glyphs)+delta+len(choices))%len(choices)]
		case 5:
			s.Mouse = !s.Mouse
		case 6:
			choices := []string{"all", "errors", "history"}
			s.Popups = choices[(slices.Index(choices, s.Popups)+delta+len(choices))%len(choices)]
		case 7:
			choices := []int{3, 5, 8, 12}
			i := slices.Index(choices, s.PopupSeconds)
			s.PopupSeconds = choices[(i+delta+len(choices))%len(choices)]
		case 9:
			choices := []int{0, 1, 5, 15, 30, 60}
			s.VaultIdleMinutes = cycleDuration(s.VaultIdleMinutes, delta, choices)
		case 10:
			choices := []int{0, 15, 30, 60, 120}
			s.CredentialSeconds = cycleDuration(s.CredentialSeconds, delta, choices)
		case 11:
			choices := []int{0, 1, 5, 15, 30}
			s.RouteHistoryMinutes = cycleDuration(s.RouteHistoryMinutes, delta, choices)
		case 12:
			s.Route3D = !s.Route3D
		case 13:
			s.GatewayTiming = !s.GatewayTiming
		}
		m.preview(*s)
	case "r":
		keys := s.Shortcuts
		*s = config.DefaultSettings()
		s.Shortcuts = keys
		m.preview(*s)
	}
}

func (m *Model) settingsView() string {
	w, h := m.width, m.listHeight()
	menu := m.preferences
	if menu.shortcuts {
		return menu.shortcutView(w, h)
	}
	s := menu.draft
	i := theme.Lookup(s.Theme)
	target := "In-app tab"
	if s.NewWindow {
		target = "New window"
	}
	source := "Local"
	if s.Startup == "bitwarden" {
		source = "Bitwarden"
	}
	motion := "On"
	if s.ReducedMotion {
		motion = "Reduced"
	}
	width := w
	if w >= 94 {
		width = max(48, w/2)
	}
	mouse := "Off"
	if s.Mouse {
		mouse = "On"
	}
	routeStyle := "Icons"
	if s.Route3D {
		routeStyle = "3D"
	}
	timing := "Off"
	if s.GatewayTiming {
		timing = "On"
	}
	options := [optionCount]struct{ label, value, help string }{
		{
			"Theme", theme.P.Name,
			"Choose a palette. Changes preview immediately.",
		},
		{
			"Open connections", target,
			"Open local connections in a new window. Splits and vault sessions stay inside SXT.",
		},
		{
			"Start with", source,
			"Start with Bitwarden sign-in or unlock. Esc returns to local hosts.",
		},
		{
			"Motion", motion,
			"Reduce motion to stop animated route tracers and spinners.",
		},
		{
			"Glyphs", s.Glyphs,
			"Safe normalizes emoji widths. Plain uses ASCII borders. Unicode preserves icons.",
		},
		{
			"Mouse", mouse,
			"Enable mouse input. Turn it off to restore terminal selection and scrolling.",
		},
		{
			"Notifications",
			s.Popups,
			"Show all messages, errors only or history only. F8 opens history. " +
				"F9 copies the latest.",
		},
		{
			"Popup duration", fmt.Sprintf("%d seconds", s.PopupSeconds),
			"Choose how long the card stays visible. History lasts for this session.",
		},
		{
			"Bitwarden account", "Manage",
			"Enter changes account or restores the existing CLI. This saves separately.",
		},
		{
			"Vault idle lock", durationSetting(s.VaultIdleMinutes, "min"),
			"Lock Bitwarden in SXT after inactivity. Live SSH sessions stay connected.",
		},
		{
			"Credential clipboard", durationSetting(s.CredentialSeconds, "sec"),
			"Clear copied passwords if the clipboard is unchanged. History tools may keep copies.",
		},
		{
			"Route history", durationSetting(s.RouteHistoryMinutes, "min"),
			"Keep rates in memory per listener. Off clears route history on save.",
		},
		{
			"Route style", routeStyle,
			"Choose compact line icons or rotatable 3D models. Plain terminals use ASCII.",
		},
		{
			"Gateway timing", timing,
			"Time SSH keepalive replies on the selected dashboard or topology route.",
		},
	}
	rows := []string{menu.tabs(), ""}
	start, count := menu.options(h)
	for j := start; j < start+count; j++ {
		label := options[j].label
		line := theme.Between(label, "‹ "+options[j].value+" › ", width-6)
		if j == vaultOption {
			line = theme.Between(label, "Manage › ", width-6)
		}
		if j == menu.index {
			rows = append(rows, theme.Selection("› "+line, width-2))
		} else {
			rows = append(rows, theme.Text("  "+line))
		}
	}
	rows = append(rows, "", theme.Rule(width-2))
	for _, line := range wrapText(options[menu.index].help, width-6) {
		rows = append(rows, theme.Muted("  "+line))
	}
	if width == w {
		rows = append(
			rows,
			"",
			"  "+swatch(theme.P)+fmt.Sprintf("  %s  %d / %d", theme.P.Name, i+1, theme.Count()),
		)
	}
	aside := "Enter saves"
	if menu.index == vaultOption {
		aside = "Enter opens"
	}
	left := theme.Panel(width, h, "Settings", aside, strings.Join(rows, "\n"), true)
	if w == width {
		return left
	}
	visible := min(theme.Count(), max(1, h-2))
	start = min(max(0, i-visible/2), theme.Count()-visible)
	var choices []string
	for j := start; j < start+visible; j++ {
		p := theme.At(j)
		name := theme.Text("  " + p.Name)
		if j == i {
			name = theme.Accent("› " + p.Name)
		}
		choices = append(choices, theme.Between(name, swatch(p)+"  ", w-width-2))
	}
	right := theme.Panel(
		w-width,
		h,
		"Palettes",
		fmt.Sprintf("%d / %d", i+1, theme.Count()),
		strings.Join(choices, "\n"),
		false,
	)
	l, r := strings.Split(left, "\n"), strings.Split(right, "\n")
	for j := range l {
		l[j] += r[j]
	}
	return strings.Join(l, "\n")
}

func (menu *settingsMenu) tabs() string {
	if menu.shortcuts {
		return " " + theme.Muted(
			"General",
		) + "   " + theme.Chip(
			"Shortcuts",
		) + "  " + theme.Muted(
			"Tab",
		)
	}
	return " " + theme.Chip("General") + "   " + theme.Muted("Shortcuts  Tab")
}

func (menu *settingsMenu) options(h int) (int, int) {
	count := max(1, min(optionCount, h-4))
	return max(0, menu.index-count+1), count
}

func (menu *settingsMenu) visible(h int) int { return max(1, h-8) }

func (menu *settingsMenu) start(h int) int {
	size := menu.visible(h)
	return min(max(0, menu.keyIndex-size/2), max(0, len(bindings)-size))
}

func (menu *settingsMenu) shortcutView(w, h int) string {
	rows := []string{menu.tabs(), ""}
	start := menu.start(h)
	for i := start; i < min(start+menu.visible(h), len(bindings)); i++ {
		b := bindings[i]
		label := b.scope + "  /  " + b.label
		value := b.physical(menu.draft.Shortcuts)
		if i == menu.keyIndex && menu.capture {
			value = "Press key…"
		}
		line := theme.Between(label, value+"  ", w-5)
		if i == menu.keyIndex {
			line = theme.Selection("› "+line, w-2)
		} else {
			line = theme.Text("  " + line)
		}
		rows = append(rows, line)
	}
	hint := theme.Muted("  Space rebinds · Backspace restores · r resets all")
	if menu.capture {
		hint = theme.Accent("  Press a new key or Esc to cancel")
	}
	if menu.warning != "" {
		hint = theme.Ink(theme.P.Error).Render("  " + menu.warning)
	}
	note := "  Shell actions follow Ctrl+] or the alternate prefix."
	if bindings[menu.keyIndex].id == alternatePrefixID {
		note = "  Space then F1–F7 / F10–F12 to set, or Space then Delete to disable."
	}
	rows = append(rows, theme.Rule(w-2), hint, theme.Muted(note))
	return theme.Panel(
		w,
		h,
		"Settings",
		fmt.Sprintf("%d / %d", menu.keyIndex+1, len(bindings)),
		strings.Join(rows, "\n"),
		true,
	)
}

func swatch(p theme.Palette) string {
	var out strings.Builder
	for _, color := range []lipgloss.Color{p.Canvas, p.Surface, p.Accent, p.Link, p.Gold} {
		out.WriteString(theme.Ink(color).Background(color).Render("   "))
	}
	return out.String()
}

func wrapText(s string, w int) []string {
	var lines []string
	for _, word := range strings.Fields(s) {
		i := len(lines) - 1
		if i < 0 || len(lines[i])+1+len(word) > w {
			lines = append(lines, word)
		} else {
			lines[i] += " " + word
		}
	}
	return lines
}

func cycleDuration(value, delta int, choices []int) int {
	i := slices.Index(choices, value)
	if i < 0 {
		i = 0
	}
	return choices[(i+delta+len(choices))%len(choices)]
}

func durationSetting(n int, unit string) string {
	if n == 0 {
		return "Off"
	}
	return fmt.Sprintf("%d %s", n, unit)
}
