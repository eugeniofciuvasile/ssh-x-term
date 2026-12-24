package ui

import (
	"fmt"
	"strings"

	"github.com/eugeniofciuvasile/ssh-x-term/v3/internal/ui/theme"
)

// cardScroll counts wrapped terminal rows. The title, rule and borders use
// four cells of height in both the transfer and SSH settings reports.
type cardScroll struct{ offset int }

func (c cardScroll) render(w, h int, title string, rows []string) string {
	size := max(1, h-4)
	start := min(c.offset, max(0, len(rows)-size))
	end := min(len(rows), start+size)
	caption := fmt.Sprintf("%s  %d–%d / %d", title, start+1, end, len(rows))
	return theme.Card(w, h, caption, strings.Join(rows[start:end], "\n"))
}

func (c *cardScroll) scroll(key string, h, total int) {
	page := max(1, h-4)
	limit := max(0, total-page)
	c.offset = min(c.offset, limit)
	switch key {
	case "down", "j":
		c.offset = min(c.offset+1, limit)
	case "up", "k":
		c.offset = max(c.offset-1, 0)
	case "pgdown":
		c.offset = min(c.offset+page, limit)
	case "pgup":
		c.offset = max(c.offset-page, 0)
	case "home", "g":
		c.offset = 0
	case "end", "G":
		c.offset = limit
	}
}
