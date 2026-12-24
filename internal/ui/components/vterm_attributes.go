package components

func (vt *VTerminal) handleSGR(args []int) {
	if len(args) == 0 {
		args = []int{0}
	}

	i := 0
	for i < len(args) {
		arg := args[i]
		switch arg {
		case 0: // Reset
			vt.attrs = vt.defaultAttrs
		case 1: // Bold
			vt.attrs.bold = true
		case 2: // Dim/faint (treat as normal for now)
			// Not commonly supported
		case 3: // Italic (ignore for now)
			// Not commonly supported in terminals
		case 4: // Underline (ignore for now)
			// Would require additional attribute tracking
		case 5, 6: // Blink slow/rapid (ignore)
			// Not supported in TUI
		case 7: // Reverse
			vt.attrs.reverse = true
		case 8: // Conceal/hidden (ignore)
			// Not commonly used
		case 9: // Crossed out (ignore)
			// Not commonly supported
		case 21: // Double underline (ignore)
			// Not commonly supported
		case 22: // Not bold, not dim
			vt.attrs.bold = false
		case 23: // Not italic
			// Ignore
		case 24: // Not underlined
			// Ignore
		case 25: // Not blinking
			// Ignore
		case 27: // Not reverse
			vt.attrs.reverse = false
		case 28: // Not concealed
			// Ignore
		case 29: // Not crossed out
			// Ignore
		// Foreground colors 30-37 (standard colors)
		case 30, 31, 32, 33, 34, 35, 36, 37:
			vt.attrs.fgColor = arg - 30
		// Extended foreground color (256-color or RGB)
		case 38:
			if i+1 < len(args) {
				if args[i+1] == 5 && i+2 < len(args) {
					// 256-color: ESC[38;5;Nm
					vt.attrs.fgColor = args[i+2]
					i += 2
				} else if args[i+1] == 2 && i+4 < len(args) {
					// RGB color: ESC[38;2;R;G;Bm
					// For simplicity, map to closest standard color
					// In a full implementation, we'd track RGB values
					i += 4
				}
			}
		case 39: // Default foreground
			vt.attrs.fgColor = -1
		// Background colors 40-47 (standard colors)
		case 40, 41, 42, 43, 44, 45, 46, 47:
			vt.attrs.bgColor = arg - 40
		// Extended background color (256-color or RGB)
		case 48:
			if i+1 < len(args) {
				if args[i+1] == 5 && i+2 < len(args) {
					// 256-color: ESC[48;5;Nm
					vt.attrs.bgColor = args[i+2]
					i += 2
				} else if args[i+1] == 2 && i+4 < len(args) {
					// RGB color: ESC[48;2;R;G;Bm
					i += 4
				}
			}
		case 49: // Default background
			vt.attrs.bgColor = -1
		// Bright foreground colors 90-97
		case 90, 91, 92, 93, 94, 95, 96, 97:
			vt.attrs.fgColor = arg - 90 + 8
		// Bright background colors 100-107
		case 100, 101, 102, 103, 104, 105, 106, 107:
			vt.attrs.bgColor = arg - 100 + 8
		}
		i++
	}
}
