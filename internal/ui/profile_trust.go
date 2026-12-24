package ui

import (
	"fmt"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// The editor is local to the selected profile, including imported aliases.
// Its values never enter ssh_config or the shared Bitwarden item.
type profileTrust struct {
	profile        config.SSHConnection
	store          *config.HostPins
	saved          config.HostPin
	methods        []string
	index          int
	input, warning string
	confirm        bool
}

func (m *Model) openProfileTrust(c config.SSHConnection) {
	s, err := config.LoadHostPins()
	if err != nil {
		m.problem("Host key", err.Error())
		return
	}
	p, err := s.Get(c)
	methods := append([]string{""}, config.HostPinAlgorithms()...)
	editor := &profileTrust{
		profile: c,
		store:   s,
		saved:   p,
		methods: methods,
		index:   slices.Index(methods, p.Algorithm),
		input:   p.Fingerprint,
	}
	if err != nil {
		editor.index, editor.input = 0, ""
		editor.warning = err.Error()
	} else if c.Options != nil && len(c.Options.KnownHosts) > 0 {
		m.problem(
			"Host key",
			"This profile uses UserKnownHostsFile. Manage verification in that file.",
		)
		return
	}
	m.trustEditor = editor
}

func (e *profileTrust) body(w int) string {
	rows := []string{}
	add := func(s string, style func(string) string) {
		for _, line := range strings.Split(ansi.Wrap(theme.Clean(s), max(1, w-6), ""), "\n") {
			rows = append(rows, "  "+style(line))
		}
	}
	target := e.profile.HostPinTarget()
	add(e.profile.Name+"   ·   "+target.Endpoint, theme.Text)
	if target.Alias != "" {
		add("Host key alias   "+target.Alias, theme.Muted)
	}
	if e.saved.Fingerprint != "" {
		add("Current   "+e.saved.Algorithm+"   ·   "+e.saved.Endpoint, theme.Muted)
		add(e.saved.Fingerprint, theme.Text)
	}
	rows = append(rows, "")
	if e.index == 0 {
		add("‹  Known hosts  ›", theme.Accent)
		add("Use standard SSH host verification for this profile.", theme.Text)
	} else {
		add("‹  Verified fingerprint   ·   "+e.methods[e.index]+"  ›", theme.Accent)
		add(
			"Paste the full SHA256 fingerprint from a trusted server console or administrator.",
			theme.Text,
		)
		add(e.input+"_", theme.Accent)
	}
	add("Local to this profile. Revocations still apply.", theme.Muted)
	switch {
	case e.warning != "":
		add(e.warning, func(v string) string { return theme.Ink(theme.P.Error).Render(v) })
	case e.confirm && e.index == 0:
		add("Remove the saved fingerprint and use known_hosts?  y / Esc", theme.Accent)
	case e.confirm:
		add("Verified the full fingerprint independently?  y / Esc", theme.Accent)
	}
	return strings.Join(rows, "\n")
}

func (e *profileTrust) fits(w, h int) bool {
	return w >= 32 && lipgloss.Height(e.body(w)) <= h-2
}

func (e *profileTrust) view(w, h int) string {
	if !e.fits(w, h) {
		return theme.Card(w, h, "Host key verification", "Enlarge terminal or press Esc.")
	}
	return theme.Panel(
		w,
		h,
		"Host key verification",
		fmt.Sprintf("%d / %d", e.index+1, len(e.methods)),
		e.body(w),
		true,
	)
}

func (m *Model) profileTrustKey(k tea.KeyMsg) {
	e := m.trustEditor
	if k.Type == tea.KeyEsc || k.Type == tea.KeyCtrlC {
		m.trustEditor = nil
		return
	}
	if e.confirm {
		if k.Paste || k.String() != "y" || !e.fits(m.width, m.listHeight()) {
			return
		}
		if err := e.store.Save(e.profile, e.methods[e.index], e.input); err != nil {
			e.confirm, e.warning = false, err.Error()
			return
		}
		m.trustEditor = nil
		m.success(
			"Host key",
			"Verification saved for "+e.profile.Name+" · applies on next connection",
		)
		return
	}
	e.warning = ""
	target := e.profile.HostPinTarget()
	sameTarget := target.Endpoint == e.saved.Endpoint && target.Alias == e.saved.Alias
	switch k.Type {
	case tea.KeyLeft, tea.KeyRight, tea.KeyTab, tea.KeyShiftTab:
		step := 1
		if k.Type == tea.KeyLeft || k.Type == tea.KeyShiftTab {
			step = -1
		}
		e.index = (e.index + step + len(e.methods)) % len(e.methods)
		e.input = ""
		if e.methods[e.index] == e.saved.Algorithm && sameTarget {
			e.input = e.saved.Fingerprint
		}
	case tea.KeyEnter:
		if (sameTarget || e.saved.Fingerprint == "") && e.methods[e.index] == e.saved.Algorithm &&
			e.input == e.saved.Fingerprint {
			m.trustEditor = nil
			return
		}
		if e.index != 0 {
			if err := config.ValidateHostFingerprint(e.input); err != nil {
				e.warning = err.Error()
				return
			}
		}
		e.confirm = true
	case tea.KeyCtrlU:
		e.input = ""
	case tea.KeyBackspace:
		if len(e.input) > 0 {
			e.input = e.input[:len(e.input)-1]
		}
	case tea.KeyRunes:
		if e.index == 0 {
			return
		}
		value := string(k.Runes)
		if k.Paste {
			value = strings.TrimSpace(value)
			if err := config.ValidateHostFingerprint(value); err != nil {
				e.input = ""
				e.warning = err.Error()
				return
			}
			e.input = value
		} else if len(e.input)+len(value) <= 50 && printableFingerprintText(value) {
			e.input += value
		}
	}
}
