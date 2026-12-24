package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// Vault item IDs are stable across collections. Presentation changes are
// private to this local user and must never replace a shared login item.
type vaultPreference struct {
	Favorite bool  `json:"favorite,omitempty"`
	Pinned   *bool `json:"pinned,omitempty"`
	Order    *int  `json:"order,omitempty"`
}

func (b *BitwardenManager) loadPreferences() error {
	return b.preferences(nil)
}

// SetPinned changes the local pin without modifying a source file or shared vault item.
func (b *BitwardenManager) SetPinned(id string, pinned bool) error {
	b.vaultMutex.Lock()
	defer b.vaultMutex.Unlock()
	if _, ok := b.items[id]; !ok {
		return errors.New("unknown vault item")
	}
	return b.preferences(func(p map[string]vaultPreference) {
		v := p[id]
		v.Pinned = &pinned
		p[id] = v
	})
}

// SetFavorite changes membership in the local Favorites view.
func (b *BitwardenManager) SetFavorite(id string, favorite bool) error {
	b.vaultMutex.Lock()
	defer b.vaultMutex.Unlock()
	if _, ok := b.items[id]; !ok {
		return errors.New("unknown vault item")
	}
	return b.preferences(func(p map[string]vaultPreference) {
		v := p[id]
		v.Favorite = favorite
		p[id] = v
	})
}

// SaveOrder records a local ranking for the current vault items.
func (b *BitwardenManager) SaveOrder(ranked []SSHConnection) error {
	b.vaultMutex.Lock()
	defer b.vaultMutex.Unlock()
	return b.preferences(func(p map[string]vaultPreference) {
		for i, c := range ranked {
			v := p[c.ID]
			v.Order = &i
			p[c.ID] = v
		}
	})
}

// Caller holds vaultMutex.
func (b *BitwardenManager) preferences(change func(map[string]vaultPreference)) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	path := filepath.Join(home, ".config", "ssh-x-term", "vault-layout-v1.json")
	if b.dataDir != "" {
		path = filepath.Join(b.dataDir, "vault-layout-v1.json")
	}
	before, err := readOptional(path)
	if err != nil {
		return err
	}
	prefs := make(map[string]vaultPreference)
	if before != nil {
		if err := json.Unmarshal(before, &prefs); err != nil {
			return err
		}
		if prefs == nil {
			return errors.New("invalid vault layout")
		}
	}
	if change != nil {
		change(prefs)
		data, err := json.MarshalIndent(prefs, "", "  ")
		if err != nil {
			return err
		}
		if err := writeState(path, before, data, SSHConnection{}); err != nil {
			return err
		}
	}
	for id, c := range b.items {
		v := prefs[id]
		c.Favorite = v.Favorite
		if v.Pinned != nil {
			c.Pinned = *v.Pinned
		}
		if v.Order != nil {
			c.Order = *v.Order
		}
		b.items[id] = c
	}
	return nil
}
