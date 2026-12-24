package cli

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

func TestQuickPickerUsesTagsAndSort(t *testing.T) {
	h := t.TempDir()
	t.Setenv("HOME", h)
	t.Setenv("USERPROFILE", h)
	hosts := []config.SSHConnection{{ID: "a", Name: "Web"}, {ID: "b", Name: "Store", Order: 1}}
	tags, err := config.LoadHostTags()
	if err != nil {
		t.Fatal(err)
	}
	tags.Labels = []string{"Europe", "Staging"}
	tags.Set(hosts[1], tags.Labels)
	tags.Order = config.TagNumberOrder
	if err := tags.Save(); err != nil {
		t.Fatal(err)
	}
	m := NewSelector(hosts)
	if m.connections[0].ID != "b" || !strings.Contains(m.View(), "#1 Europe") {
		t.Fatal(m.View())
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("staging")})
	if len(m.filteredIndices) != 1 {
		t.Fatal("secondary tag search")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.Choice() == nil || m.Choice().Name != "Store" {
		t.Fatal("changed selected host")
	}
}
