package components

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
)

func TestHostColumnAlignment(t *testing.T) {
	hosts := []config.SSHConnection{
		{
			ID:       "a",
			Name:     "東京 Central Warehouse",
			Host:     "db.example.internal.net",
			Username: "service-operator",
			Port:     22222,
			Favorite: true,
			Pinned:   true,
		},
		{ID: "b", Name: "Web", Host: "192.0.2.4", Username: "ops", Port: 22},
	}
	cl := NewConnectionList(nil)
	cl.Tags = &config.HostTags{
		Labels:      []string{"North", "West"},
		Assignments: map[string][]string{},
	}
	cl.Tags.Set(hosts[0], []string{"North"})
	cl.Tags.Set(hosts[1], []string{"West"})
	cl.SetConnections(hosts)
	column := func(row, value string) int {
		t.Helper()
		before, _, ok := strings.Cut(row, value)
		if !ok {
			t.Fatalf("missing %q in %q", value, row)
		}
		return lipgloss.Width(before)
	}
	for _, width := range []int{118, 119, 150, 185} {
		cl.SetSize(width, 68)
		view := cl.View()
		checkFrame(t, view, width, 68)
		lines := strings.Split(ansi.Strip(view), "\n")
		header := lines[2]
		for i, c := range hosts {
			row := lines[i+3]
			for key, val := range map[string]string{
				"TAG":  "#",
				"NAME": c.Name,
				"HOST": c.Host,
				"USER": c.Username,
			} {
				if column(header, key) != column(row, val) {
					t.Fatalf("misaligned %s at width %d\n%s\n%s", key, width, header, row)
				}
			}
		}
		detailStart := column(lines[1], "Details")
		if !strings.HasPrefix(ansi.Cut(header, detailStart, width), hosts[0].Name) {
			t.Fatalf("details title and body are not aligned at width %d", width)
		}
		side, _, _, _, _ := cl.tableBounds()
		if cl.HostAt(width-side-1, 3) != -1 {
			t.Fatal("card gutter selected a host")
		}
	}
}
