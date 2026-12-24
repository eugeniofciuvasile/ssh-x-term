package components

func (vt *VTerminal) isEscapeComplete() bool {
	seq := vt.escapeSeq
	n := len(seq)
	if n < 2 {
		return false
	}
	last := seq[n-1]
	switch seq[1] {
	case ']': // Operating system commands end at BEL or ST.
		return last == 0x07 || (seq[n-2] == 0x1b && last == '\\') || n > 1000
	case '[': // A CSI final byte can be punctuation as well as a letter.
		return n > 2 && (last >= 0x40 && last <= 0x7e || n > 100)
	case '(', ')', '*', '+':
		return n >= 3
	default:
		return true
	}
}

// Consume OSC and character set designators locally. Never forward a
// remote terminal's window controls to the host terminal.
func (vt *VTerminal) handleEscapeSequence() {
	switch vt.escapeSeq[1] {
	case '[':
		vt.handleCSI()
	case 'M': // Reverse index (move up)
		if vt.cursorY > 0 {
			vt.cursorY--
		} else {
			vt.shiftRows(0, 1, true)
		}
		vt.pendingWrap = false
	case '7': // Save cursor position (DECSC)
		vt.savedCursorX = vt.cursorX
		vt.savedCursorY = vt.cursorY
	case '8': // Restore cursor position (DECRC)
		vt.cursorX = vt.savedCursorX
		vt.cursorY = vt.savedCursorY
		vt.pendingWrap = false
	case 'D': // Index (move down, scroll if at bottom) - IND
		vt.newLine()
		vt.pendingWrap = false
	case 'E': // Next line (CR + LF) - NEL
		vt.cursorX = 0
		vt.newLine()
		vt.pendingWrap = false
	case 'c': // Reset (RIS) - full reset
		vt.clearInternal()
	}
}

func (vt *VTerminal) handleCSI() {
	seq := vt.escapeSeq[2:]
	if len(seq) == 0 {
		return
	}
	cmd := seq[len(seq)-1]
	params := string(seq[:len(seq)-1])
	if len(params) > 0 && params[0] == '?' {
		if cmd == 'h' || cmd == 'l' {
			vt.privateModes(parseCSIParams(params[1:]), cmd == 'h')
		}
		return
	}
	args := parseCSIParams(params)
	first := 0
	if len(args) > 0 {
		first = args[0]
	}
	count := max(1, first)
	switch cmd {
	case 'H', 'f':
		col := 1
		if len(args) > 1 {
			col = max(1, args[1])
		}
		vt.cursorY = min(count, vt.height) - 1
		vt.cursorX = min(col, vt.width) - 1
	case 'A':
		vt.cursorY = max(0, vt.cursorY-count)
	case 'B':
		vt.cursorY += min(count, vt.height-1-vt.cursorY)
	case 'C':
		vt.cursorX += min(count, vt.width-1-vt.cursorX)
	case 'D':
		vt.cursorX = max(0, vt.cursorX-count)
	case 'd':
		vt.cursorY = min(count, vt.height) - 1
	case 'G', '`':
		vt.cursorX = min(count, vt.width) - 1
	case 'J':
		vt.eraseDisplay(first)
	case 'K':
		vt.eraseLine(first)
	case 'L', 'M': // Insert or delete rows starting at the cursor.
		vt.shiftRows(vt.cursorY, count, cmd == 'L')
	case 'S', 'T': // Scroll the entire screen without moving the cursor.
		vt.shiftRows(0, count, cmd == 'T')
	case 'P', '@':
		vt.shiftChars(count, cmd == '@')
	case 'X':
		tail := vt.buffer[vt.cursorY][vt.cursorX:]
		vt.blank(tail[:min(len(tail), count)])
	case 's':
		vt.savedCursorX, vt.savedCursorY = vt.cursorX, vt.cursorY
		return
	case 'u':
		vt.cursorX, vt.cursorY = vt.savedCursorX, vt.savedCursorY
	case 'm':
		vt.handleSGR(args)
		return
	default:
		return
	}
	vt.pendingWrap = false
}

func (vt *VTerminal) privateModes(modes []int, enabled bool) {
	for _, mode := range modes {
		switch mode {
		case 7:
			vt.autoWrap = enabled
		case 25:
			vt.cursorVisible = enabled
		}
	}
}
