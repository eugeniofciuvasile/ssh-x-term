package components

import (
	tea "github.com/charmbracelet/bubbletea"
)

// Utility: Handle key input
func (t *TerminalComponent) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if (t.sessionClosed || t.error != nil) && msg.Type == tea.KeyEsc {
		t.finish()
		return t, nil
	}
	if t.prefix {
		t.prefix = false
		switch msg.String() {
		case "x":
			t.finish()
		case "ctrl+]":
			t.forwardKeyToSession("ctrl+]")
		}
		return t, nil
	}
	if t.loading && msg.Type != tea.KeyCtrlCloseBracket {
		return t, nil
	}
	switch msg.String() {
	case "ctrl+]":
		t.prefix = true
		return t, nil
	case "esc":
		t.forwardKeyToSession("esc")
		return t, nil

	case "ctrl+shift+c":
		// Force copy selection to clipboard
		if t.vterm != nil && t.vterm.HasSelection() {
			t.vterm.CopySelection()
		}
		return t, nil

	case "ctrl+c":
		// Copy selected text if there is a selection, otherwise send SIGINT
		if t.vterm != nil && t.vterm.HasSelection() {
			t.vterm.CopySelection()
			return t, nil
		}
		// No selection, send interrupt signal to terminal
		t.forwardKeyToSession("ctrl+c")
		return t, nil

	case "pgup", "shift+up":
		if t.vterm != nil {
			t.vterm.ScrollUp(10)
		}
		return t, nil

	case "pgdown", "shift+down":
		if t.vterm != nil {
			t.vterm.ScrollDown(10)
		}
		return t, nil

	case "ctrl+home":
		// Scroll to top
		if t.vterm != nil {
			t.vterm.ScrollToTop()
		}
		return t, nil

	case "ctrl+end":
		// Scroll to bottom
		if t.vterm != nil {
			t.vterm.ScrollToBottom()
		}
		return t, nil

	default:
		// Clear selection when user starts typing
		if t.vterm != nil && t.vterm.HasSelection() {
			t.vterm.ClearSelection()
		}

		t.forwardKeyToSession(msg.String())
	}

	return t, nil
}

// Utility: Forward keys to SSH session
func (t *TerminalComponent) forwardKeyToSession(key string) {
	var data []byte
	switch key {
	case "esc":
		data = []byte{27}
	// Basic keys
	case "tab":
		data = []byte{'\t'}
	case "enter":
		data = []byte{'\r'}
	case "backspace", "delete":
		data = []byte{127}

	// Arrow keys (ANSI escape sequences)
	case "up":
		data = []byte{27, '[', 'A'}
	case "down":
		data = []byte{27, '[', 'B'}
	case "right":
		data = []byte{27, '[', 'C'}
	case "left":
		data = []byte{27, '[', 'D'}

	// Home/End keys
	case "home":
		data = []byte{27, '[', 'H'}
	case "end":
		data = []byte{27, '[', 'F'}

	// Page Up/Page Down (when not used for scrolling)
	case "pgup":
		data = []byte{27, '[', '5', '~'}
	case "pgdown":
		data = []byte{27, '[', '6', '~'}

	// Function keys
	case "f1":
		data = []byte{27, 'O', 'P'}
	case "f2":
		data = []byte{27, 'O', 'Q'}
	case "f3":
		data = []byte{27, 'O', 'R'}
	case "f4":
		data = []byte{27, 'O', 'S'}
	case "f5":
		data = []byte{27, '[', '1', '5', '~'}
	case "f6":
		data = []byte{27, '[', '1', '7', '~'}
	case "f7":
		data = []byte{27, '[', '1', '8', '~'}
	case "f8":
		data = []byte{27, '[', '1', '9', '~'}
	case "f9":
		data = []byte{27, '[', '2', '0', '~'}
	case "f10":
		data = []byte{27, '[', '2', '1', '~'}
	case "f11":
		data = []byte{27, '[', '2', '3', '~'}
	case "f12":
		data = []byte{27, '[', '2', '4', '~'}

	// Control keys - the most important additions for proper terminal interaction
	case "ctrl+@", "ctrl+space":
		data = []byte{0x00} // NUL
	case "ctrl+a":
		data = []byte{0x01} // Start of line (common in shells)
	case "ctrl+b":
		data = []byte{0x02} // Move back one character
	case "ctrl+c":
		data = []byte{0x03} // SIGINT (interrupt signal)
	case "ctrl+d":
		data = []byte{0x04} // EOF (end of file / logout)
	case "ctrl+e":
		data = []byte{0x05} // End of line
	case "ctrl+f":
		data = []byte{0x06} // Move forward one character
	case "ctrl+g":
		data = []byte{0x07} // Bell
	case "ctrl+h":
		data = []byte{0x08} // Backspace
	case "ctrl+i":
		data = []byte{0x09} // Tab
	case "ctrl+j":
		data = []byte{0x0A} // Line feed
	case "ctrl+k":
		data = []byte{0x0B} // Kill line from cursor
	case "ctrl+l":
		data = []byte{0x0C} // Clear screen
	case "ctrl+m":
		data = []byte{0x0D} // Carriage return
	case "ctrl+n":
		data = []byte{0x0E} // Next line in history
	case "ctrl+o":
		data = []byte{0x0F} // Execute command
	case "ctrl+p":
		data = []byte{0x10} // Previous line in history
	case "ctrl+q":
		data = []byte{0x11} // XON (resume transmission)
	case "ctrl+r":
		data = []byte{0x12} // Reverse search
	case "ctrl+s":
		data = []byte{0x13} // XOFF (stop transmission) or forward search
	case "ctrl+t":
		data = []byte{0x14} // Transpose characters
	case "ctrl+u":
		data = []byte{0x15} // Kill line before cursor
	case "ctrl+v":
		data = []byte{0x16} // Literal next character
	case "ctrl+w":
		data = []byte{0x17} // Delete word backwards
	case "ctrl+x":
		data = []byte{0x18} // Various editor commands
	case "ctrl+y":
		data = []byte{0x19} // Yank (paste)
	case "ctrl+z":
		data = []byte{0x1A} // SIGTSTP (suspend)
	case "ctrl+[":
		data = []byte{0x1B} // ESC
	case "ctrl+\\":
		data = []byte{0x1C} // SIGQUIT (quit with core dump)
	case "ctrl+]":
		data = []byte{0x1D} // Telnet escape character
	case "ctrl+^", "ctrl+shift+6":
		data = []byte{0x1E} // Record separator
	case "ctrl+_", "ctrl+/":
		data = []byte{0x1F} // Undo

	// Alt/Meta key combinations (send ESC prefix)
	case "alt+b", "meta+b":
		data = []byte{27, 'b'} // Back one word
	case "alt+f", "meta+f":
		data = []byte{27, 'f'} // Forward one word
	case "alt+d", "meta+d":
		data = []byte{27, 'd'} // Delete word forward
	case "alt+backspace", "meta+backspace":
		data = []byte{27, 0x7F} // Delete word backward

	default:
		// For regular characters, just send them as-is
		data = []byte(key)
	}
	if t.session != nil {
		t.session.Write(data)
	}
}

// Utility: Handle mouse events
func (t *TerminalComponent) handleMouse(msg tea.MouseMsg) {
	if t.vterm == nil {
		return
	}
	// Handle mouse wheel scrolling
	if msg.Button == tea.MouseButtonWheelUp {
		t.vterm.ScrollUp(3)
		return
	}
	if msg.Button == tea.MouseButtonWheelDown {
		t.vterm.ScrollDown(3)
		return
	}

	// Handle text selection with mouse
	// Adjust mouse position to account for workspace and terminal headers
	adjustedY := msg.Y - 2

	// Only handle selection within the terminal content area
	if adjustedY < 0 || adjustedY >= t.contentHeight() {
		return
	}

	switch msg.Action {
	case tea.MouseActionPress:
		if msg.Button == tea.MouseButtonLeft {
			// Start selection
			t.vterm.StartSelection(msg.X, adjustedY)
		}
	case tea.MouseActionMotion:
		if msg.Button == tea.MouseButtonLeft {
			// Update selection while dragging
			t.vterm.UpdateSelection(msg.X, adjustedY)
		}
	case tea.MouseActionRelease:
		if msg.Button == tea.MouseButtonLeft {
			// Finalize selection and copy to clipboard
			t.vterm.UpdateSelection(msg.X, adjustedY)
			if t.vterm.HasSelection() {
				if err := t.vterm.CopySelection(); err == nil {
					// Successfully copied to clipboard
				}
			}
		}
	}
}
