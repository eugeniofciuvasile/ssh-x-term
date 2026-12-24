package components

import (
	"fmt"
	"strconv"
)

// Indexed colors occupy 0–255. The extra bit distinguishes RGB black from
// palette index zero without allocating an object for every terminal cell.
const rgbFlag = 1 << 24

func (vt *VTerminal) handleSGR(args []int) {
	if len(args) == 0 {
		vt.attrs = vt.defaultAttrs
	}
	for i := 0; i < len(args); i++ {
		code := args[i]
		switch {
		case code == 0:
			vt.attrs = vt.defaultAttrs
		case code == 1 || code == 22:
			vt.attrs.bold = code == 1
		case code == 7 || code == 27:
			vt.attrs.reverse = code == 7
		case code == 39:
			vt.attrs.fgColor = -1
		case code == 49:
			vt.attrs.bgColor = -1
		case code >= 30 && code <= 37:
			vt.attrs.fgColor = code - 30
		case code >= 40 && code <= 47:
			vt.attrs.bgColor = code - 40
		case code >= 90 && code <= 97:
			vt.attrs.fgColor = code - 90 + 8
		case code >= 100 && code <= 107:
			vt.attrs.bgColor = code - 100 + 8
		case code == 38 || code == 48:
			color, n := extendedColor(args[i+1:])
			i += n
			if color < 0 {
				continue
			}
			if code == 38 {
				vt.attrs.fgColor = color
			} else {
				vt.attrs.bgColor = color
			}
		}
	}
}

// extendedColor consumes one semicolon-separated SGR color. Invalid or
// incomplete components must not be interpreted as unrelated text styles.
func extendedColor(args []int) (int, int) {
	if len(args) == 0 {
		return -1, 0
	}
	switch args[0] {
	case 5:
		if len(args) < 2 || args[1] > 255 {
			return -1, min(2, len(args))
		}
		return args[1], 2
	case 2:
		if len(args) < 4 || max(args[1], args[2], args[3]) > 255 {
			return -1, min(4, len(args))
		}
		return rgbFlag | args[1]<<16 | args[2]<<8 | args[3], 4
	}
	return -1, 1
}

func colorCode(base, color int) string {
	switch {
	case color < 0:
		return strconv.Itoa(base + 9)
	case color < 8:
		return strconv.Itoa(base + color)
	case color < 16:
		return strconv.Itoa(base + 60 + color - 8)
	case color&rgbFlag != 0:
		return fmt.Sprintf("%d;2;%d;%d;%d", base+8, color>>16&255, color>>8&255, color&255)
	default:
		return fmt.Sprintf("%d;5;%d", base+8, color)
	}
}
