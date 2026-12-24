package components

func (vt *VTerminal) eraseDisplay(mode int) {
	switch mode {
	case 0: // Erase from cursor to end of screen
		// Clear current line from cursor to end
		if vt.cursorY < len(vt.buffer) {
			for x := vt.cursorX; x < vt.width; x++ {
				if x < len(vt.buffer[vt.cursorY]) {
					vt.buffer[vt.cursorY][x] = cell{char: ' ', attrs: vt.defaultAttrs}
				}
			}
			// Clear all lines below
			for y := vt.cursorY + 1; y < vt.height; y++ {
				for x := 0; x < vt.width; x++ {
					if y < len(vt.buffer) && x < len(vt.buffer[y]) {
						vt.buffer[y][x] = cell{char: ' ', attrs: vt.defaultAttrs}
					}
				}
			}
		}
	case 1: // Erase from start of screen to cursor
		// Clear all lines above
		for y := 0; y < vt.cursorY; y++ {
			for x := 0; x < vt.width; x++ {
				if y < len(vt.buffer) && x < len(vt.buffer[y]) {
					vt.buffer[y][x] = cell{char: ' ', attrs: vt.defaultAttrs}
				}
			}
		}
		// Clear current line from start to cursor
		if vt.cursorY < len(vt.buffer) {
			for x := 0; x <= vt.cursorX; x++ {
				if x < len(vt.buffer[vt.cursorY]) {
					vt.buffer[vt.cursorY][x] = cell{char: ' ', attrs: vt.defaultAttrs}
				}
			}
		}
	case 2, 3: // Erase entire screen
		for y := 0; y < vt.height; y++ {
			for x := 0; x < vt.width; x++ {
				if y < len(vt.buffer) && x < len(vt.buffer[y]) {
					vt.buffer[y][x] = cell{char: ' ', attrs: vt.defaultAttrs}
				}
			}
		}
		if mode == 2 {
			vt.cursorX = 0
			vt.cursorY = 0
		}
	}
}

func (vt *VTerminal) eraseLine(mode int) {
	if vt.cursorY >= len(vt.buffer) {
		return
	}

	switch mode {
	case 0: // Erase from cursor to end of line
		for x := vt.cursorX; x < vt.width; x++ {
			if x < len(vt.buffer[vt.cursorY]) {
				vt.buffer[vt.cursorY][x] = cell{char: ' ', attrs: vt.defaultAttrs}
			}
		}
	case 1: // Erase from start of line to cursor
		for x := 0; x <= vt.cursorX; x++ {
			if x < len(vt.buffer[vt.cursorY]) {
				vt.buffer[vt.cursorY][x] = cell{char: ' ', attrs: vt.defaultAttrs}
			}
		}
	case 2: // Erase entire line
		for x := 0; x < vt.width; x++ {
			if x < len(vt.buffer[vt.cursorY]) {
				vt.buffer[vt.cursorY][x] = cell{char: ' ', attrs: vt.defaultAttrs}
			}
		}
	}
}
