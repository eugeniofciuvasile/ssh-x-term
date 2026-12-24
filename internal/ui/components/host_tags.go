package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/config"
	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

func (cl *ConnectionList) tagLabel(tags []string) string {
	if len(tags) == 0 {
		return ""
	}
	label := fmt.Sprintf("#%d %s", cl.tagNumbers[tags[0]], theme.Label(tags[0]))
	if len(tags) > 1 {
		label += fmt.Sprintf(" +%d", len(tags)-1)
	}
	return label
}

// toolbar derives the hit regions from the rendered cells, including rebound keys.
func (cl *ConnectionList) toolbar(hit int) (string, string) {
	tabs := cl.scopeTabs()
	left := " " + strings.Join(tabs, "   ")
	x := 1
	for i, tab := range tabs {
		end := x + lipgloss.Width(tab)
		if hit >= x && hit < end {
			cl.CycleScope(i - cl.scope)
			return "", ""
		}
		x = end + 3
	}
	order := "Manual"
	if cl.Tags != nil {
		switch cl.Tags.Order {
		case config.TagNameOrder:
			order = "Tag A–Z"
		case config.TagNumberOrder:
			order = "Tag #"
		}
	}
	tagsKey, sortKey := cl.TagsKey, cl.SortKey
	if tagsKey == "" {
		tagsKey = "#"
	}
	if sortKey == "" {
		sortKey = "O"
	}
	if cl.width >= 87 {
		order = "Sort " + order
	}
	buttons := []string{tagsKey, "Tags", sortKey, order, cl.searchKey(), "Search", "Tab", "Switch"}
	available := max(0, cl.width-lipgloss.Width(left)-1)
	bar, _ := theme.HintBar(available, buttons, -1, -1)
	bar = strings.TrimRight(bar, " ")
	start := cl.width - lipgloss.Width(bar) - 1
	if hit >= start {
		_, i := theme.HintBar(available, buttons, -1, hit-start)
		if i >= 0 {
			return "", []string{"#", "O", "/", "tab"}[i/2]
		}
	}
	return theme.Fit(left, start) + bar + " ", ""
}
