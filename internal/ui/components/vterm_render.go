package components

import (
	"bytes"
	"fmt"
	"strings"
)

// Render returns the visible terminal content as a string.
func (vt *VTerminal) Render() string {
	vt.mutex.RLock()
	defer vt.mutex.RUnlock()

	var buf bytes.Buffer
	linesRendered := 0

	startLine := 0
	endLine := vt.height

	// Determine if we should show the cursor (only when not scrolled back)
	showCursor := vt.scrollOffset == 0 && vt.cursorY >= 0 && vt.cursorY < vt.height &&
		vt.cursorX >= 0 &&
		vt.cursorX < vt.width

	// If scrolled back, show scrollback content
	if vt.scrollOffset > 0 {
		scrollbackLen := len(vt.scrollback)
		if vt.scrollOffset > scrollbackLen {
			vt.scrollOffset = scrollbackLen
		}

		// Show scrollback lines
		scrollbackStart := scrollbackLen - vt.scrollOffset
		for i := scrollbackStart; i < scrollbackLen && (i-scrollbackStart) < vt.height; i++ {
			lineY := i - scrollbackStart
			vt.renderLine(&buf, vt.scrollback[i], false, -1, lineY)
			buf.WriteRune('\n')
			linesRendered++
		}

		// Fill remaining lines with buffer if needed
		remainingLines := vt.height - (scrollbackLen - scrollbackStart)
		for i := 0; i < remainingLines && i < len(vt.buffer); i++ {
			lineY := (scrollbackLen - scrollbackStart) + i
			vt.renderLine(&buf, vt.buffer[i], false, -1, lineY)
			buf.WriteRune('\n')
			linesRendered++
		}
	} else {
		// Show current buffer with cursor
		for i := startLine; i < endLine && i < len(vt.buffer); i++ {
			line := vt.buffer[i]

			// Render line with visual cursor if this is the cursor line
			if showCursor && i == vt.cursorY {
				vt.renderLine(&buf, line, true, vt.cursorX, i)
			} else {
				vt.renderLine(&buf, line, false, -1, i)
			}

			buf.WriteRune('\n')
			linesRendered++
		}
	}

	// Fill any remaining lines with empty space to ensure we use the full height
	for linesRendered < vt.height {
		buf.WriteString(strings.Repeat(" ", vt.width))
		buf.WriteRune('\n')
		linesRendered++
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
	var currentAttrs cellAttrs
	currentAttrs.fgColor = -1
	currentAttrs.bgColor = -1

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

		// Apply attributes
		var attrs cellAttrs
		if isCursor {
			// Cursor always shows with inverse video
			attrs = c.attrs
			attrs.reverse = !attrs.reverse
		} else if isSelected {
			// Selected text shows with inverse video
			attrs = c.attrs
			attrs.reverse = !attrs.reverse
		} else {
			attrs = c.attrs
		}

		// Apply attributes if they changed
		if attrs.fgColor != currentAttrs.fgColor || attrs.bgColor != currentAttrs.bgColor ||
			attrs.bold != currentAttrs.bold || attrs.reverse != currentAttrs.reverse {

			// Reset to default if needed
			if attrs.fgColor == -1 && attrs.bgColor == -1 && !attrs.bold && !attrs.reverse {
				buf.WriteString("\x1B[0m")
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

				// Handle foreground color
				if attrs.fgColor != currentAttrs.fgColor {
					if attrs.fgColor == -1 {
						sgr = append(sgr, "39")
					} else if attrs.fgColor < 8 {
						sgr = append(sgr, fmt.Sprintf("%d", 30+attrs.fgColor))
					} else if attrs.fgColor < 16 {
						sgr = append(sgr, fmt.Sprintf("%d", 90+attrs.fgColor-8))
					} else {
						sgr = append(sgr, fmt.Sprintf("38;5;%d", attrs.fgColor))
					}
				}

				// Handle background color
				if attrs.bgColor != currentAttrs.bgColor {
					if attrs.bgColor == -1 {
						sgr = append(sgr, "49")
					} else if attrs.bgColor < 8 {
						sgr = append(sgr, fmt.Sprintf("%d", 40+attrs.bgColor))
					} else if attrs.bgColor < 16 {
						sgr = append(sgr, fmt.Sprintf("%d", 100+attrs.bgColor-8))
					} else {
						sgr = append(sgr, fmt.Sprintf("48;5;%d", attrs.bgColor))
					}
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
	if currentAttrs.fgColor != -1 || currentAttrs.bgColor != -1 || currentAttrs.bold ||
		currentAttrs.reverse {
		buf.WriteString("\x1B[0m")
	}
}
