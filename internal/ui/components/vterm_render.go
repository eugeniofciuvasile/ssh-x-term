package components

import (
	"bytes"
	"fmt"
	"strings"
)

// Render snapshots the visible rows, including any scrollback and selection.
// Each row ends with a newline. A hidden or scrolled-off cursor is omitted.
func (vt *VTerminal) Render() string {
	vt.mutex.RLock()
	defer vt.mutex.RUnlock()

	var buf bytes.Buffer
	buf.Grow((vt.width + 1) * vt.height)
	offset := min(vt.scrollOffset, len(vt.scrollback))
	for y := range vt.height {
		row := y - offset
		var line []cell
		if row < 0 {
			line = vt.scrollback[len(vt.scrollback)+row]
		} else {
			line = vt.buffer[row]
		}
		cursor := vt.cursorVisible && offset == 0 && y == vt.cursorY
		vt.renderLine(&buf, line, cursor, vt.cursorX, y)
		buf.WriteByte('\n')
	}
	return buf.String()
}

// renderLine renders a single line with color attributes and selection highlighting
func (vt *VTerminal) renderLine(
	buf *bytes.Buffer,
	line []cell,
	showCursor bool,
	cursorX int,
	lineY int,
) {
	currentAttrs := vt.defaultAttrs
	// Calculate selection range for this line (if any)
	var hasSelection bool
	var selStartX, selEndX int

	if vt.selectionStart != nil && vt.selectionEnd != nil {
		startY, startX := vt.selectionStart.y, vt.selectionStart.x
		endY, endX := vt.selectionEnd.y, vt.selectionEnd.x

		// Normalize selection (ensure start is before end)
		if startY > endY || (startY == endY && startX > endX) {
			startY, endY = endY, startY
			startX, endX = endX, startX
		}

		// Check if this line has selection
		if lineY >= startY && lineY <= endY {
			hasSelection = true
			if lineY == startY && lineY == endY {
				// Single line selection
				selStartX = startX
				selEndX = endX
			} else if lineY == startY {
				// First line of multi-line selection
				selStartX = startX
				selEndX = vt.width - 1
			} else if lineY == endY {
				// Last line of multi-line selection
				selStartX = 0
				selEndX = endX
			} else {
				// Middle line of multi-line selection
				selStartX = 0
				selEndX = vt.width - 1
			}
		}
	}

	for j := 0; j < vt.width; j++ {
		var c cell
		if j < len(line) {
			c = line[j]
		} else {
			c = cell{char: ' ', attrs: vt.defaultAttrs}
		}

		// Check if this is the cursor position
		isCursor := showCursor && j == cursorX

		// Check if this character is selected
		isSelected := hasSelection && j >= selStartX && j <= selEndX

		attrs := c.attrs
		if isCursor || isSelected {
			attrs.reverse = !attrs.reverse
		}
		if attrs != currentAttrs {
			if attrs == vt.defaultAttrs {
				buf.WriteString("\x1b[0m")
			} else {
				// Build SGR sequence
				var sgr []string

				// Handle reverse video
				if attrs.reverse != currentAttrs.reverse {
					if attrs.reverse {
						sgr = append(sgr, "7")
					} else {
						sgr = append(sgr, "27")
					}
				}

				// Handle bold
				if attrs.bold != currentAttrs.bold {
					if attrs.bold {
						sgr = append(sgr, "1")
					} else {
						sgr = append(sgr, "22")
					}
				}

				if attrs.fgColor != currentAttrs.fgColor {
					sgr = append(sgr, colorCode(30, attrs.fgColor))
				}
				if attrs.bgColor != currentAttrs.bgColor {
					sgr = append(sgr, colorCode(40, attrs.bgColor))
				}
				if len(sgr) > 0 {
					fmt.Fprintf(buf, "\x1B[%sm", strings.Join(sgr, ";"))
				}
			}

			currentAttrs = attrs
		}

		// Write the character
		buf.WriteRune(c.char)
	}

	// Reset attributes at end of line
	if currentAttrs != vt.defaultAttrs {
		buf.WriteString("\x1B[0m")
	}
}
