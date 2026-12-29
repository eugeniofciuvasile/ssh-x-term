package components

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

func (cl *ConnectionList) searchKey() string {
	if cl.SearchKey != "" {
		return cl.SearchKey
	}
	return "/"
}

func (cl *ConnectionList) scopeTabs() []string {
	w := cl.width
	tabs := []string{
		fmt.Sprintf("All %d", len(cl.Connections)),
		fmt.Sprintf("★ Favorites %d", cl.favorites),
		fmt.Sprintf("↑ Pinned %d", cl.pinned),
	}
	if w < 78 {
		tabs = []string{"All", "★ Stars", "↑ Pins"}
	}
	if w < 48 {
		tabs = []string{"All", "★", "↑"}
	}
	for i, v := range tabs {
		if i == cl.scope {
			tabs[i] = theme.Chip("› " + v)
		} else {
			tabs[i] = theme.Muted(v)
		}
	}

	return tabs
}

func (cl *ConnectionList) tableBounds() (int, int, int, int, int) {
	w, h := cl.width, cl.height
	side := 0
	if w >= 106 && h >= 15 {
		side = min(45, max(32, w/3-4))
	}
	// Two bordered cards on wide terminals. Stack the summary under the
	// list on narrow screens, then collapse it to one line at low heights.
	summaryH := 1
	if side > 0 {
		summaryH = 0
	} else if h >= 18 {
		summaryH = 5
	}
	tableH := h - 1 - summaryH

	size := max(1, tableH-3)
	index := cl.list.Index()
	start := min(
		max(0, len(cl.list.VisibleItems())-size),
		max(0, min(index, max(cl.first, index-size+1))),
	)
	return side, summaryH, tableH, size, start
}

// View implements tea.Model.
func (cl *ConnectionList) View() string { return cl.WithActivity(nil) }

// WithActivity reserves space for the session summary only when both cards fit.
func (cl *ConnectionList) WithActivity(
	activity []string,
) string {
	return cl.RenderHosts(activity, -1)
}

// RenderHosts draws the list, preserving keyboard focus while the pointer hovers.
func (cl *ConnectionList) RenderHosts(activity []string, hover int) string {
	w := cl.width
	switch {
	case cl.showDeleteConfirm:
		return cl.deleteConfirm.View()
	case cl.showPasswordModal:
		return cl.passwordModal.View()
	case cl.showRenameModal:
		return cl.renameModal.View()
	}
	visible := cl.list.VisibleItems()
	toolbar, _ := cl.toolbar(-1)
	if cl.list.FilterState() != list.Unfiltered {
		search := theme.Label(cl.list.FilterValue())
		if cl.list.FilterState() == list.Filtering {
			search += "▏"
		}
		toolbar = theme.Between(
			" "+theme.Accent("Search  ")+theme.Text(search),
			theme.Muted(fmt.Sprintf("%d results  ", len(visible))),
			w,
		)
	}
	side, summaryH, tableH, size, start := cl.tableBounds()
	tableWidth := hostTableWidth(w, side)
	tw := tableWidth - 2
	layout := cl.measured.layout(tw)
	rows := []string{cl.hostLine(nil, layout, false)}
	for i := start; i < min(start+size, len(visible)); i++ {
		c := visible[i].(connectionItem).connection
		line := cl.hostLine(c, layout, i == cl.list.Index())
		if i == hover && i != cl.list.Index() {
			line = theme.Bar(ansi.Strip(line), tw)
		}
		rows = append(rows, line)
	}
	if len(visible) == 0 {
		hint := "No matches. Esc clears search."
		if cl.TagFilter != "" {
			hint = "No matches in this tag. Esc clears the filter."
		} else if cl.list.FilterValue() == "" {
			hint = []string{
				"No hosts yet. Press a to add one or b for Bitwarden.",
				"Star a host with * in All.",
				"Pin a host with f in All.",
			}[cl.scope]
		}
		rows = append(rows, "", "  "+theme.Muted(hint))
	}
	pos := min(cl.list.Index()+1, len(visible))
	title := "Connections"
	if cl.TagFilter != "" {
		title += " · " + cl.tagLabel([]string{cl.TagFilter}) + " · Esc clears"
	}
	table := theme.Panel(
		tableWidth,
		tableH,
		title,
		fmt.Sprintf("%d / %d", pos, len(visible)),
		strings.Join(rows, "\n"),
		true,
	)
	if side > 0 {
		right := cl.details(side, tableH)
		if len(activity) > 0 && tableH >= 23 {
			activityH := min(tableH-16, len(activity)+2)
			right = cl.details(
				side,
				tableH-activityH,
			) + "\n" + theme.Panel(
				side,
				activityH,
				"Workspace",
				"",
				strings.Join(activity, "\n"),
				false,
			)
		}
		return toolbar + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, table, " ", right)
	}
	return strings.Join([]string{toolbar, table, cl.details(w, summaryH)}, "\n")
}

func (cl *ConnectionList) details(w, h int) string {
	lines := []string{}
	if c := cl.highlightedConn; c != nil {
		dest := theme.Label(fmt.Sprintf("%s@%s · %d", c.Username, c.Host, c.Port))
		auth := authLabel(*c)
		if auth == "Auto" {
			auth = "SSH keys or password"
		}
		info := auth + "   ·   " + theme.CountLabel(len(c.Tunnels), "tunnel", "tunnels")
		upstream := ""
		if cl.Upstreams != nil {
			if p, err := cl.Upstreams.Route(*c); err != nil {
				upstream = "! " + err.Error()
			} else if p != nil {
				upstream = theme.Label(p.Name)
			}
		}
		if upstream != "" {
			info = "Proxy · " + upstream + "   " + info
		}
		if c.Options != nil && len(c.Options.Blocked) > 0 {
			info = "! " + theme.Label(c.Options.Blocked[0])
		}
		tags := cl.Tags.For(*c)
		tagText := strings.Join(tags, " · ")
		if h == 1 {
			if tagText != "" {
				dest = tagText + "  " + dest
			}
			return theme.Fit(" "+theme.Accent(dest)+"  "+theme.Muted(info), w)
		}
		name := theme.Label(c.Name)
		if h <= 5 && tagText != "" {
			name += "  ·  " + theme.Label(tagText)
		}
		lines = append(lines, "  "+theme.Accent(name))
		if h <= 5 {
			lines = append(lines, "  "+theme.Text(dest), "  "+theme.Muted(info))
		} else {
			field := func(label, v string) {
				lines = append(lines, "", "  "+theme.Muted(label))
				wrapped := ansi.Wrap(theme.Label(v), max(1, w-5), "")
				for _, part := range strings.Split(wrapped, "\n") {
					lines = append(lines, "  "+theme.Text(part))
				}
			}
			field("Destination", dest)
			if upstream != "" {
				field("Upstream proxy", upstream)
			}
			if tagText != "" {
				field("Tags", tagText)
			}
			field("Authentication", auth)
			if c.Options != nil {
				if !strings.Contains(c.HostPattern, " ") {
					field("SSH alias", c.HostPattern)
				}
				for _, hop := range c.Options.Jumps {
					field("Via", hop.HostPattern)
				}
				if len(c.Options.Blocked) > 0 {
					lines = append(lines, errorStyle.Render("  "+info))
				}
			}
			field("Tunnels", strconv.Itoa(len(c.Tunnels))+" configured")
			for _, t := range c.Tunnels {
				lines = append(lines, theme.Muted("    "+theme.Label(t.Name)))
			}
		}
	}
	return theme.Panel(w, h, "Details", "", strings.Join(lines, "\n"), false)
}
