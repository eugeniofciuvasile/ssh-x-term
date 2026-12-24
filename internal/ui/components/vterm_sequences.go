package components

func (vt *VTerminal) isEscapeComplete() bool {
	if len(vt.escapeSeq) < 2 {
		return false
	}

	// OSC sequences: ESC ] ... BEL or ESC \
	if len(vt.escapeSeq) >= 2 && vt.escapeSeq[1] == ']' {
		// OSC terminated by BEL (0x07)
		if vt.escapeSeq[len(vt.escapeSeq)-1] == 0x07 {
			return true
		}
		// OSC terminated by ST (ESC \)
		if len(vt.escapeSeq) >= 2 {
			if vt.escapeSeq[len(vt.escapeSeq)-2] == 0x1B &&
				vt.escapeSeq[len(vt.escapeSeq)-1] == '\\' {
				return true
			}
		}
		// Prevent infinite growth
		if len(vt.escapeSeq) > 1000 {
			return true
		}
		return false
	}

	// CSI sequences: ESC [ ... [a-zA-Z]
	if len(vt.escapeSeq) >= 2 && vt.escapeSeq[1] == '[' {
		lastByte := vt.escapeSeq[len(vt.escapeSeq)-1]
		// Check if it's a letter (terminator)
		if (lastByte >= 'A' && lastByte <= 'Z') || (lastByte >= 'a' && lastByte <= 'z') {
			return true
		}
		// Prevent infinite growth
		if len(vt.escapeSeq) > 100 {
			return true
		}
		return false
	}

	// Character set designation sequences: ESC ( <char>, ESC ) <char>, ESC * <char>, ESC + <char>
	if len(vt.escapeSeq) >= 2 {
		secondByte := vt.escapeSeq[1]
		if secondByte == '(' || secondByte == ')' || secondByte == '*' || secondByte == '+' {
			// Need 3 bytes for character set designation
			return len(vt.escapeSeq) >= 3
		}
	}

	// Other simple sequences: ESC <char>
	return len(vt.escapeSeq) >= 2
}

func (vt *VTerminal) handleEscapeSequence() {
	if len(vt.escapeSeq) < 2 {
		return
	}

	// OSC sequences - just ignore them (e.g., window title changes)
	if vt.escapeSeq[1] == ']' {
		// Silently ignore OSC sequences
		return
	}

	// CSI sequences
	if vt.escapeSeq[1] == '[' {
		vt.handleCSI()
		return
	}

	// Character set designation sequences: ESC ( <char>, ESC ) <char>, ESC * <char>, ESC + <char>
	// These are used to switch between character sets (ASCII, line drawing, etc.)
	// For example: ESC(B = select ASCII for G0, ESC(0 = select line drawing for G0
	if len(vt.escapeSeq) >= 3 {
		secondByte := vt.escapeSeq[1]
		if secondByte == '(' || secondByte == ')' || secondByte == '*' || secondByte == '+' {
			// Character set designation - silently ignore for now
			// In a full implementation, we would track the character set and use it
			// for proper rendering of line drawing characters (box drawing, etc.)
			// Common values: 'B' = ASCII, '0' = DEC Special Graphics, 'A' = UK charset
			return
		}
	}

	// Simple escape sequences
	switch vt.escapeSeq[1] {
	case 'M': // Reverse index (move up)
		if vt.cursorY > 0 {
			vt.cursorY--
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
	case 'H': // Tab set - HTS (ignore for now)
		// Would set a tab stop at current cursor position
	case 'c': // Reset (RIS) - full reset
		vt.clearInternal() // Use internal version to avoid deadlock
	}
}

func (vt *VTerminal) handleCSI() {
	if len(vt.escapeSeq) < 3 {
		return
	}

	// Extract command and parameters
	seq := string(vt.escapeSeq[2:])
	if len(seq) == 0 {
		return
	}

	cmd := seq[len(seq)-1]
	params := seq[:len(seq)-1]

	// Parse numeric parameters
	args := parseCSIParams(params)

	switch cmd {
	case 'H', 'f': // Cursor position
		row, col := 1, 1
		if len(args) > 0 {
			row = args[0]
		}
		if len(args) > 1 {
			col = args[1]
		}
		vt.cursorY = row - 1
		vt.cursorX = col - 1
		if vt.cursorY < 0 {
			vt.cursorY = 0
		}
		if vt.cursorX < 0 {
			vt.cursorX = 0
		}
		if vt.cursorY >= vt.height {
			vt.cursorY = vt.height - 1
		}
		if vt.cursorX >= vt.width {
			vt.cursorX = vt.width - 1
		}
		vt.pendingWrap = false // Clear pending wrap on explicit positioning

	case 'A': // Cursor up
		n := 1
		if len(args) > 0 && args[0] > 0 {
			n = args[0]
		}
		vt.cursorY -= n
		if vt.cursorY < 0 {
			vt.cursorY = 0
		}
		vt.pendingWrap = false // Clear pending wrap on cursor movement

	case 'B': // Cursor down
		n := 1
		if len(args) > 0 && args[0] > 0 {
			n = args[0]
		}
		vt.cursorY += n
		if vt.cursorY >= vt.height {
			vt.cursorY = vt.height - 1
		}
		vt.pendingWrap = false // Clear pending wrap on cursor movement

	case 'C': // Cursor forward
		n := 1
		if len(args) > 0 && args[0] > 0 {
			n = args[0]
		}
		vt.cursorX += n
		if vt.cursorX >= vt.width {
			vt.cursorX = vt.width - 1
		}
		vt.pendingWrap = false // Clear pending wrap on cursor movement

	case 'D': // Cursor backward
		n := 1
		if len(args) > 0 && args[0] > 0 {
			n = args[0]
		}
		vt.cursorX -= n
		if vt.cursorX < 0 {
			vt.cursorX = 0
		}
		vt.pendingWrap = false // Clear pending wrap on cursor movement

	case 'J': // Erase display
		mode := 0
		if len(args) > 0 {
			mode = args[0]
		}
		vt.eraseDisplay(mode)

	case 'K': // Erase line
		mode := 0
		if len(args) > 0 {
			mode = args[0]
		}
		vt.eraseLine(mode)

	case 'L': // Insert lines
		n := 1
		if len(args) > 0 && args[0] > 0 {
			n = args[0]
		}
		vt.insertLines(n)

	case 'M': // Delete lines
		n := 1
		if len(args) > 0 && args[0] > 0 {
			n = args[0]
		}
		vt.deleteLines(n)

	case 'P': // Delete characters
		n := 1
		if len(args) > 0 && args[0] > 0 {
			n = args[0]
		}
		vt.deleteChars(n)

	case 'X': // Erase characters (without moving cursor)
		n := 1
		if len(args) > 0 && args[0] > 0 {
			n = args[0]
		}
		vt.eraseChars(n)

	case 'd': // Vertical position absolute
		row := 1
		if len(args) > 0 && args[0] > 0 {
			row = args[0]
		}
		vt.cursorY = max(row-1, 0)
		if vt.cursorY >= vt.height {
			vt.cursorY = vt.height - 1
		}
		vt.pendingWrap = false // Clear pending wrap on cursor movement

	case 'G', '`': // Horizontal position absolute
		col := 1
		if len(args) > 0 && args[0] > 0 {
			col = args[0]
		}
		vt.cursorX = max(col-1, 0)
		if vt.cursorX >= vt.width {
			vt.cursorX = vt.width - 1
		}
		vt.pendingWrap = false // Clear pending wrap on cursor movement

	case 's': // Save cursor position (ANSI.SYS)
		vt.savedCursorX = vt.cursorX
		vt.savedCursorY = vt.cursorY

	case 'u': // Restore cursor position (ANSI.SYS)
		vt.cursorX = vt.savedCursorX
		vt.cursorY = vt.savedCursorY
		vt.pendingWrap = false // Clear pending wrap on cursor movement

	case '@': // Insert blank characters (ICH)
		n := 1
		if len(args) > 0 && args[0] > 0 {
			n = args[0]
		}
		vt.insertChars(n)

	case 'S': // Scroll up (SU)
		n := 1
		if len(args) > 0 && args[0] > 0 {
			n = args[0]
		}
		// Scroll the screen up by n lines
		for i := 0; i < n; i++ {
			vt.newLine()
		}

	case 'T': // Scroll down (SD)
		// Scroll down is rarely used and complex to implement
		// Just ignore for now
		_ = args // Suppress unused variable warning

	case 'h': // Set mode
		// Handle various DEC private modes with '?' prefix
		if params != "" && params[0] == '?' {
			// DEC private modes - remove the '?' and parse
			modeParams := params[1:]
			modeArgs := parseCSIParams(modeParams)
			for _, arg := range modeArgs {
				switch arg {
				case 7: // DECAWM - Auto-wrap mode
					vt.autoWrap = true
				case 25: // DECTCEM - Cursor visible
					vt.cursorVisible = true
					// Other modes like ?1 (application cursor keys), ?1049 (alt screen)
					// are not fully implemented but won't cause errors
				}
			}
		}

	case 'l': // Reset mode
		// Handle various DEC private modes with '?' prefix
		if params != "" && params[0] == '?' {
			// DEC private modes - remove the '?' and parse
			modeParams := params[1:]
			modeArgs := parseCSIParams(modeParams)
			for _, arg := range modeArgs {
				switch arg {
				case 7: // DECAWM - Auto-wrap mode
					vt.autoWrap = false
				case 25: // DECTCEM - Cursor visible
					vt.cursorVisible = false
				}
			}
		}

	case 'm': // SGR - Select Graphic Rendition
		vt.handleSGR(args)
	}
}
