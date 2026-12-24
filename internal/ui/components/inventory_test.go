package components

import (
	"fmt"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

func inventory(count int) *ConnectionList {
	hosts := make([]config.SSHConnection, count)
	for i := range hosts {
		alias := fmt.Sprintf("app-%05d", i)
		hosts[i] = config.SSHConnection{
			ID: alias, Name: alias, Host: alias + ".example.invalid", Username: "ops", Port: 2222,
		}
	}
	cl := NewConnectionList(hosts)
	cl.SetSize(118, 34)
	return cl
}

func TestSearchLargeInventory(t *testing.T) {
	cl := inventory(10000)
	for _, text := range []string{"/", "app-09999"} {
		cl.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(text)})
	}
	c := cl.HighlightedConnection()
	if c == nil || c.ID != "app-09999" {
		t.Fatal("wrong filtered selection")
	}
	checkFrame(t, cl.View(), 118, 34)
	cl.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cl.SelectedConnection() == nil || cl.SelectedConnection().ID != c.ID {
		t.Fatal("selected a different host")
	}
}

func BenchmarkHostWorkspace(b *testing.B) {
	for _, n := range []int{1000, 10000} {
		cl := inventory(n)
		b.Run(fmt.Sprintf("Search/%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				cl.list.SetFilterText("app-00999")
			}
		})
		cl.list.ResetFilter()
		b.Run(fmt.Sprintf("Navigate/%d", n), func(b *testing.B) {
			index := 0
			b.ReportAllocs()
			for b.Loop() {
				index = (index + 1) % n
				cl.SelectHost(index)
				cl.View()
			}
		})
	}
}
