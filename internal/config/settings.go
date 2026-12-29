package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Settings holds non-secret preferences only. The snapshot protects changes
// made by another running SXT instance.
type Settings struct {
	Route3D             bool              `json:"route_3d,omitempty"`
	RouteHistoryMinutes int               `json:"route_history_minutes"`
	GatewayTiming       bool              `json:"gateway_timing"`
	VaultIdleMinutes    int               `json:"vault_idle_minutes"`
	CredentialSeconds   int               `json:"credential_clipboard_seconds"`
	Mouse               bool              `json:"mouse"`
	Popups              string            `json:"notifications"`
	PopupSeconds        int               `json:"popup_seconds"`
	Shortcuts           map[string]string `json:"shortcuts,omitempty"`
	Version             int               `json:"version"`
	Theme               string            `json:"theme"`
	Startup             string            `json:"startup"`
	NewWindow           bool              `json:"new_window"`
	ReducedMotion       bool              `json:"reduced_motion"`
	Glyphs              string            `json:"glyphs"`
	path                string
	snapshot            []byte
}

// DefaultSettings returns the initial preferences for a new installation.
func DefaultSettings() Settings {
	return Settings{
		RouteHistoryMinutes: 5, GatewayTiming: true,
		VaultIdleMinutes: 15, CredentialSeconds: 30,
		Version:      1,
		Mouse:        true,
		Popups:       "all",
		PopupSeconds: 5,
		Theme:        "Lagoon",
		Startup:      "local",
		Glyphs:       "safe",
	}
}

// LoadSettings reads user preferences, filling absent fields from version-compatible defaults.
func LoadSettings() (Settings, error) {
	defaults := DefaultSettings()
	home, err := os.UserHomeDir()
	if err != nil {
		return defaults, err
	}
	path := filepath.Join(home, ".config", "ssh-x-term", "settings.json")
	snapshot, err := readOptional(path)
	if err != nil {
		return defaults, err
	}
	s := defaults
	if snapshot != nil {
		s.Version = 0
		if err := json.Unmarshal(snapshot, &s); err != nil {
			return defaults, fmt.Errorf("read settings: %w", err)
		}
		if !s.valid() {
			return defaults, errors.New("unsupported settings file, using defaults")
		}
	}
	s.path, s.snapshot = path, snapshot
	return s, nil
}

func (s Settings) valid() bool {
	return s.RouteHistoryMinutes >= 0 && s.RouteHistoryMinutes <= 30 &&
		s.VaultIdleMinutes >= 0 && s.VaultIdleMinutes <= 1440 &&
		s.CredentialSeconds >= 0 && s.CredentialSeconds <= 3600 &&
		s.PopupSeconds >= 1 && s.PopupSeconds <= 60 &&
		(s.Popups == "all" || s.Popups == "errors" || s.Popups == "history") &&
		s.Version == 1 && s.Theme != "" &&
		(s.Startup == "local" || s.Startup == "bitwarden") &&
		(s.Glyphs == "safe" || s.Glyphs == "plain" || s.Glyphs == "unicode")
}

// Save commits validated preferences and advances the snapshot on success.
func (s *Settings) Save(next Settings) error {
	if !next.valid() {
		return errors.New("invalid preference values")
	}
	if s.path == "" {
		return errors.New("settings unavailable; check settings.json before saving")
	}
	data, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return err
	}
	if err := writeState(s.path, s.snapshot, data, SSHConnection{}); err != nil {
		return err
	}
	next.path, next.snapshot = s.path, data
	*s = next
	return nil
}
