package components

import (
	"fmt"
	"strings"

	"github.com/atotto/clipboard"
)

// GetCursorPosition returns the zero-based column and row on the live screen.
func (vt *VTerminal) GetCursorPosition() (int, int) {
	vt.mutex.RLock()
	defer vt.mutex.RUnlock()
	return vt.cursorX, vt.cursorY
}

// ScrollUp scrolls the view up by n lines.
func (vt *VTerminal) ScrollUp(n int) {
	vt.mutex.Lock()
	defer vt.mutex.Unlock()

	vt.scrollOffset += min(max(0, n), len(vt.scrollback)-vt.scrollOffset)
}

// ScrollDown scrolls the view down by n lines.
func (vt *VTerminal) ScrollDown(n int) {
	vt.mutex.Lock()
	defer vt.mutex.Unlock()

	vt.scrollOffset = max(0, vt.scrollOffset-max(0, n))
}

// IsScrolledBack returns true if the terminal is scrolled back.
func (vt *VTerminal) IsScrolledBack() bool {
	vt.mutex.RLock()
	defer vt.mutex.RUnlock()
	return vt.scrollOffset > 0
}

// ScrollToBottom scrolls to the bottom of the buffer.
func (vt *VTerminal) ScrollToBottom() {
	vt.mutex.Lock()
	defer vt.mutex.Unlock()
	vt.scrollOffset = 0
}

// ScrollToTop scrolls to the top of the scrollback buffer.
func (vt *VTerminal) ScrollToTop() {
	vt.mutex.Lock()
	defer vt.mutex.Unlock()
	vt.scrollOffset = len(vt.scrollback)
}

// Clear resets the screen, history, selection, cursor and pending input.
func (vt *VTerminal) Clear() {
	vt.mutex.Lock()
	defer vt.mutex.Unlock()
	vt.clearInternal()
}

// clearInternal clears the terminal buffer without locking (for internal use)
func (vt *VTerminal) clearInternal() {
	vt.initBuffer()
	vt.cursorX, vt.cursorY, vt.scrollOffset = 0, 0, 0
	vt.savedCursorX, vt.savedCursorY = 0, 0
	vt.attrs = vt.defaultAttrs
	vt.cursorVisible, vt.autoWrap, vt.pendingWrap = true, true, false
	vt.selectionStart, vt.selectionEnd = nil, nil
	vt.inEscapeSeq, vt.escapeSeq, vt.utf8BufSize = false, nil, 0
}

// StartSelection begins a text selection at the given position.
func (vt *VTerminal) StartSelection(x, y int) {
	vt.mutex.Lock()
	defer vt.mutex.Unlock()
	vt.selectionStart = &position{x: x, y: y}
	vt.selectionEnd = nil
}

// UpdateSelection updates the selection end position.
func (vt *VTerminal) UpdateSelection(x, y int) {
	vt.mutex.Lock()
	defer vt.mutex.Unlock()
	if vt.selectionStart != nil {
		vt.selectionEnd = &position{x: x, y: y}
	}
}

// ClearSelection clears the current selection.
func (vt *VTerminal) ClearSelection() {
	vt.mutex.Lock()
	defer vt.mutex.Unlock()
	vt.selectionStart = nil
	vt.selectionEnd = nil
}

// CopySelection copies the selected text to the clipboard.
func (vt *VTerminal) CopySelection() error {
	vt.mutex.RLock()
	defer vt.mutex.RUnlock()

	if vt.selectionStart == nil || vt.selectionEnd == nil {
		return fmt.Errorf("no selection")
	}

	// Normalize selection (ensure start is before end)
	startY, startX := vt.selectionStart.y, vt.selectionStart.x
	endY, endX := vt.selectionEnd.y, vt.selectionEnd.x

	if startY > endY || (startY == endY && startX > endX) {
		startY, endY = endY, startY
		startX, endX = endX, startX
	}

	var text strings.Builder

	// Single line selection
	if startY == endY {
		if startY < len(vt.buffer) {
			for x := startX; x <= endX && x < len(vt.buffer[startY]); x++ {
				text.WriteRune(vt.buffer[startY][x].char)
			}
		}
	} else {
		// Multi-line selection
		// First line
		if startY < len(vt.buffer) {
			for x := startX; x < len(vt.buffer[startY]); x++ {
				text.WriteRune(vt.buffer[startY][x].char)
			}
			text.WriteRune('\n')
		}

		// Middle lines
		for y := startY + 1; y < endY && y < len(vt.buffer); y++ {
			for x := 0; x < len(vt.buffer[y]); x++ {
				text.WriteRune(vt.buffer[y][x].char)
			}
			text.WriteRune('\n')
		}

		// Last line
		if endY < len(vt.buffer) {
			for x := 0; x <= endX && x < len(vt.buffer[endY]); x++ {
				text.WriteRune(vt.buffer[endY][x].char)
			}
		}
	}

	selectedText := strings.TrimRight(text.String(), " \n")
	return clipboard.WriteAll(selectedText)
}

// HasSelection returns true if there is an active selection.
func (vt *VTerminal) HasSelection() bool {
	vt.mutex.RLock()
	defer vt.mutex.RUnlock()
	return vt.selectionStart != nil && vt.selectionEnd != nil
}
