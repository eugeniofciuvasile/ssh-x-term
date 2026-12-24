package components

import (
	"sync"
	"unicode/utf8"
)

// VTerminal represents a virtual terminal emulator that can render ANSI/VT100 sequences
type VTerminal struct {
	width         int
	height        int
	buffer        [][]cell // Terminal buffer [row][col]
	scrollback    [][]cell // Scrollback buffer for scrolling
	cursorX       int
	cursorY       int
	scrollOffset  int // How many lines scrolled back
	maxScrollback int
	mutex         sync.RWMutex
	savedCursorX  int
	savedCursorY  int
	inEscapeSeq   bool
	escapeSeq     []byte
	attrs         cellAttrs
	defaultAttrs  cellAttrs
	// UTF-8 decoding state
	utf8Buf     []byte // Buffer for incomplete UTF-8 sequences
	utf8BufSize int    // Current size of UTF-8 buffer
	// Mouse selection support
	selectionStart *position
	selectionEnd   *position
	// Terminal modes
	autoWrap      bool // Auto-wrap mode (DECAWM)
	cursorVisible bool // Cursor visibility
	pendingWrap   bool // Pending wrap state - cursor is past last column, wrap on next char
}

type position struct {
	x int
	y int
}

type cellAttrs struct {
	fgColor int
	bgColor int
	bold    bool
	reverse bool
}

// cell represents a single terminal cell with character and attributes
type cell struct {
	char  rune
	attrs cellAttrs
}

// NewVTerminal creates a new virtual terminal with specified dimensions
func NewVTerminal(width, height int) *VTerminal {
	// Ensure minimum dimensions
	if width < 1 {
		width = 80
	}
	if height < 1 {
		height = 24
	}

	vt := &VTerminal{
		width:         width,
		height:        height,
		maxScrollback: 10000,
		utf8Buf:       make([]byte, 4), // UTF-8 characters can be up to 4 bytes
		defaultAttrs: cellAttrs{
			fgColor: -1,
			bgColor: -1,
		},
		autoWrap:      true, // Enable auto-wrap by default
		cursorVisible: true, // Cursor visible by default
	}
	vt.attrs = vt.defaultAttrs
	vt.initBuffer()
	return vt
}

func (vt *VTerminal) initBuffer() {
	vt.buffer = make([][]cell, vt.height)
	for i := range vt.buffer {
		vt.buffer[i] = make([]cell, vt.width)
		for j := range vt.buffer[i] {
			vt.buffer[i][j] = cell{char: ' ', attrs: vt.defaultAttrs}
		}
	}
	vt.scrollback = make([][]cell, 0, vt.maxScrollback)
}

// Resize changes the terminal dimensions
func (vt *VTerminal) Resize(width, height int) {
	vt.mutex.Lock()
	defer vt.mutex.Unlock()

	if width < 1 || height < 1 || width == vt.width && height == vt.height {
		return
	}
	// Keep the cursor visible and move displaced rows into the history.
	// History rows retain their original widths and renderLine clips them.
	skip := min(len(vt.buffer), max(0, vt.cursorY-height+1))
	vt.scrollback = append(vt.scrollback, vt.buffer[:skip]...)
	if len(vt.scrollback) > vt.maxScrollback {
		vt.scrollback = vt.scrollback[len(vt.scrollback)-vt.maxScrollback:]
	}
	old := vt.buffer[skip:]
	vt.width, vt.height = width, height
	vt.buffer = make([][]cell, height)
	for y := range vt.buffer {
		row := make([]cell, width)
		n := 0
		if y < len(old) {
			n = copy(row, old[y])
		}
		for x := n; x < width; x++ {
			row[x] = cell{char: ' ', attrs: vt.defaultAttrs}
		}
		vt.buffer[y] = row
	}
	vt.cursorX = min(vt.cursorX, width-1)
	vt.cursorY = max(0, min(vt.cursorY-skip, height-1))
	vt.savedCursorX = min(vt.savedCursorX, width-1)
	vt.savedCursorY = max(0, min(vt.savedCursorY-skip, height-1))
	vt.selectionStart, vt.selectionEnd = nil, nil
	vt.pendingWrap = false
}

// Write processes incoming data and updates the terminal buffer
func (vt *VTerminal) Write(data []byte) (int, error) {
	vt.mutex.Lock()
	defer vt.mutex.Unlock()

	for _, b := range data {
		vt.processByte(b)
	}
	return len(data), nil
}

func (vt *VTerminal) processByte(b byte) {
	// Handle escape sequences (these take priority over UTF-8 decoding)
	if vt.inEscapeSeq {
		vt.escapeSeq = append(vt.escapeSeq, b)
		if vt.isEscapeComplete() {
			vt.handleEscapeSequence()
			vt.inEscapeSeq = false
			vt.escapeSeq = nil
		}
		return
	}

	// Start of escape sequence
	if b == 0x1B { // ESC
		// Reset any incomplete UTF-8 sequence when starting escape sequence
		vt.utf8BufSize = 0
		vt.inEscapeSeq = true
		vt.escapeSeq = []byte{b}
		return
	}

	// Handle control characters (0x00-0x1F, 0x7F)
	if b < 0x20 || b == 0x7F {
		// Reset any incomplete UTF-8 sequence when receiving control character
		vt.utf8BufSize = 0

		switch b {
		case 0x00: // NUL - ignore
			// Do nothing
		case 0x0D: // Carriage return (CR, CTRL+M, '\r')
			vt.cursorX = 0
			vt.pendingWrap = false
		case 0x0A: // Line feed (LF, CTRL+J, '\n')
			vt.newLine()
			vt.pendingWrap = false
		case 0x08: // Backspace (BS, CTRL+H, '\b')
			if vt.cursorX > 0 {
				vt.cursorX--
			}
			vt.pendingWrap = false
		case 0x09: // Tab (HT, CTRL+I, '\t')
			vt.cursorX = (vt.cursorX + 8) & ^7
			if vt.cursorX >= vt.width {
				vt.cursorX = vt.width - 1
			}
			vt.pendingWrap = false
		case 0x07: // Bell (BEL, CTRL+G) - ignore
			// Do nothing - bell sound not supported in TUI
		case 0x0C: // Form feed (FF, CTRL+L) - typically used for clear screen
			// Some programs use FF as clear screen, we'll just move to new line
			vt.newLine()
			vt.pendingWrap = false
		case 0x0B: // Vertical tab (VT) - treat as line feed
			vt.newLine()
			vt.pendingWrap = false
		case 0x0E, 0x0F: // Shift Out/Shift In - character set switching, ignore for now
			// These are used for alternate character sets, not commonly used in modern terminals
		case 0x7F: // DEL - delete character (usually same as backspace)
			if vt.cursorX > 0 {
				vt.cursorX--
			}
			vt.pendingWrap = false
		}
		// Ignore other control characters (0x01-0x06, 0x10-0x1A, 0x1C-0x1F) that we don't explicitly handle
		return
	}

	// Handle printable characters and UTF-8 sequences
	// Check if this is a single-byte ASCII character (0x20-0x7E)
	if b < 0x80 {
		// Reset any incomplete UTF-8 sequence
		vt.utf8BufSize = 0
		vt.putChar(rune(b))
		return
	}

	// Multi-byte UTF-8 character handling
	// Add byte to UTF-8 buffer
	if vt.utf8BufSize < len(vt.utf8Buf) {
		vt.utf8Buf[vt.utf8BufSize] = b
		vt.utf8BufSize++
	} else {
		// Buffer overflow, reset and treat as invalid
		vt.utf8BufSize = 1
		vt.utf8Buf[0] = b
	}

	// Try to decode UTF-8 sequence
	r, size := utf8.DecodeRune(vt.utf8Buf[:vt.utf8BufSize])

	if r == utf8.RuneError {
		if vt.utf8BufSize >= 4 {
			// We have 4 bytes but still can't decode - invalid UTF-8
			// Reset buffer and skip this sequence
			vt.utf8BufSize = 0
		}
		// Otherwise, wait for more bytes
		return
	}

	// Successfully decoded a rune
	if size > 0 {
		vt.putChar(r)
		// Reset UTF-8 buffer
		vt.utf8BufSize = 0
	}
}

func (vt *VTerminal) putChar(r rune) {
	if vt.cursorY >= vt.height {
		vt.cursorY = vt.height - 1
	}

	// Handle pending wrap - if we're in pending wrap state, wrap now before writing
	if vt.pendingWrap && vt.autoWrap {
		vt.newLine()
		vt.cursorX = 0
		vt.pendingWrap = false
	}

	// Write character at current cursor position
	if vt.cursorY < len(vt.buffer) && vt.cursorX < len(vt.buffer[vt.cursorY]) {
		vt.buffer[vt.cursorY][vt.cursorX] = cell{char: r, attrs: vt.attrs}
	}

	// Move cursor forward
	vt.cursorX++

	// Handle cursor after write
	if vt.cursorX >= vt.width {
		if vt.autoWrap {
			// Set pending wrap - don't wrap until next character
			vt.pendingWrap = true
			vt.cursorX = vt.width - 1 // Visual cursor stays at last column
		} else {
			// Without auto-wrap, stay at the last column
			vt.cursorX = vt.width - 1
		}
	}
}

func (vt *VTerminal) newLine() {
	vt.cursorY++
	if vt.cursorY >= vt.height {
		// Scroll: move first line to scrollback
		if len(vt.scrollback) >= vt.maxScrollback {
			vt.scrollback = vt.scrollback[1:]
		}
		vt.scrollback = append(vt.scrollback, vt.buffer[0])

		// Shift buffer up
		copy(vt.buffer, vt.buffer[1:])
		vt.buffer[vt.height-1] = make([]cell, vt.width)
		for i := range vt.buffer[vt.height-1] {
			vt.buffer[vt.height-1][i] = cell{char: ' ', attrs: vt.defaultAttrs}
		}
		vt.cursorY = vt.height - 1
	}
}
