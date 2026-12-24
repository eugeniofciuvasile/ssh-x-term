package components

func (vt *VTerminal) eraseDisplay(mode int) {
	switch mode {
	case 0:
		vt.eraseLine(0)
		for _, line := range vt.buffer[vt.cursorY+1:] {
			vt.blank(line)
		}
	case 1:
		for _, line := range vt.buffer[:vt.cursorY] {
			vt.blank(line)
		}
		vt.eraseLine(1)
	case 2:
		for _, line := range vt.buffer {
			vt.blank(line)
		}
	case 3:
		clear(vt.scrollback)
		vt.scrollback = vt.scrollback[:0]
		vt.scrollOffset = 0
	}
}

func (vt *VTerminal) eraseLine(mode int) {
	line := vt.buffer[vt.cursorY]
	switch mode {
	case 0:
		vt.blank(line[vt.cursorX:])
	case 1:
		vt.blank(line[:vt.cursorX+1])
	case 2:
		vt.blank(line)
	}
}
