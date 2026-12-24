package components

import (
	"fmt"
	"strings"
)

// insertLines inserts n blank lines at cursor position, scrolling down
func (vt *VTerminal) insertLines(n int) {
	if vt.cursorY >= vt.height || n <= 0 {
		return
	}

	// Limit n to available space
	if vt.cursorY+n > vt.height {
		n = vt.height - vt.cursorY
	}

	// Move existing lines down
	for i := vt.height - 1; i >= vt.cursorY+n; i-- {
		if i < len(vt.buffer) && i-n < len(vt.buffer) && i-n >= 0 {
			copy(vt.buffer[i], vt.buffer[i-n])
		}
	}

	// Clear the inserted lines
	for i := 0; i < n && vt.cursorY+i < vt.height; i++ {
		if vt.cursorY+i < len(vt.buffer) {
			for x := 0; x < vt.width; x++ {
				if x < len(vt.buffer[vt.cursorY+i]) {
					vt.buffer[vt.cursorY+i][x] = cell{char: ' ', attrs: vt.defaultAttrs}
				}
			}
		}
	}
}

// deleteLines deletes n lines at cursor position, scrolling up
func (vt *VTerminal) deleteLines(n int) {
	if vt.cursorY >= vt.height || n <= 0 {
		return
	}

	// Limit n to available lines
	if vt.cursorY+n > vt.height {
		n = vt.height - vt.cursorY
	}

	// Move lines up
	for i := vt.cursorY; i < vt.height-n; i++ {
		if i < len(vt.buffer) && i+n < len(vt.buffer) {
			copy(vt.buffer[i], vt.buffer[i+n])
		}
	}

	// Clear the bottom lines
	for i := vt.height - n; i < vt.height; i++ {
		if i >= 0 && i < len(vt.buffer) {
			for x := 0; x < vt.width; x++ {
				if x < len(vt.buffer[i]) {
					vt.buffer[i][x] = cell{char: ' ', attrs: vt.defaultAttrs}
				}
			}
		}
	}
}

// deleteChars deletes n characters at cursor position, shifting line left
func (vt *VTerminal) deleteChars(n int) {
	if vt.cursorY >= len(vt.buffer) || n <= 0 {
		return
	}

	line := vt.buffer[vt.cursorY]
	if vt.cursorX >= len(line) {
		return
	}

	// Limit n to remaining characters on line
	if vt.cursorX+n > len(line) {
		n = len(line) - vt.cursorX
	}

	// Shift characters left
	for i := vt.cursorX; i < len(line)-n; i++ {
		line[i] = line[i+n]
	}

	// Fill the end with spaces
	for i := len(line) - n; i < len(line); i++ {
		line[i] = cell{char: ' ', attrs: vt.defaultAttrs}
	}
}

// insertChars inserts n blank characters at cursor position, shifting line right
func (vt *VTerminal) insertChars(n int) {
	if vt.cursorY >= len(vt.buffer) || n <= 0 {
		return
	}

	line := vt.buffer[vt.cursorY]
	if vt.cursorX >= len(line) {
		return
	}

	// Limit n to remaining space on line
	if vt.cursorX+n > len(line) {
		n = len(line) - vt.cursorX
	}

	// Shift characters right
	for i := len(line) - 1; i >= vt.cursorX+n; i-- {
		line[i] = line[i-n]
	}

	// Fill the inserted positions with spaces
	for i := vt.cursorX; i < vt.cursorX+n && i < len(line); i++ {
		line[i] = cell{char: ' ', attrs: vt.defaultAttrs}
	}
}

// eraseChars erases n characters at cursor position (replaces with spaces)
func (vt *VTerminal) eraseChars(n int) {
	if vt.cursorY >= len(vt.buffer) || n <= 0 {
		return
	}

	line := vt.buffer[vt.cursorY]

	// Erase up to n characters or end of line
	for i := 0; i < n && vt.cursorX+i < len(line); i++ {
		line[vt.cursorX+i] = cell{char: ' ', attrs: vt.defaultAttrs}
	}
}

func parseCSIParams(params string) []int {
	if params == "" {
		return nil
	}

	parts := strings.Split(params, ";")
	result := make([]int, 0, len(parts))

	for _, part := range parts {
		var num int
		fmt.Sscanf(part, "%d", &num)
		result = append(result, num)
	}

	return result
}
