package components

import (
	"strconv"
	"strings"
)

func (vt *VTerminal) blankLine() []cell {
	row := make([]cell, vt.width)
	vt.blank(row)
	return row
}

func (vt *VTerminal) blank(cells []cell) {
	for i := range cells {
		cells[i] = cell{char: ' ', attrs: vt.defaultAttrs}
	}
}

// Move row headers, not individual cells. A displaced row may still be in
// scrollback, so newly exposed rows need their own backing arrays.
func (vt *VTerminal) shiftRows(top, count int, down bool) {
	rows := vt.buffer[top:]
	count = min(count, len(rows))
	blank := rows[len(rows)-count:]
	if down {
		copy(rows[count:], rows)
		blank = rows[:count]
	} else {
		copy(rows, rows[count:])
	}
	for i := range blank {
		blank[i] = vt.blankLine()
	}
}

func (vt *VTerminal) shiftChars(count int, insert bool) {
	tail := vt.buffer[vt.cursorY][vt.cursorX:]
	count = min(count, len(tail))
	if insert {
		copy(tail[count:], tail)
		vt.blank(tail[:count])
	} else {
		copy(tail, tail[count:])
		vt.blank(tail[len(tail)-count:])
	}
}

// Missing CSI fields default to zero. Commands that take counts use one
// instead, while erase and text attribute commands interpret zero directly.
func parseCSIParams(params string) []int {
	if params == "" {
		return nil
	}
	result := make([]int, 0, strings.Count(params, ";")+1)
	for part := range strings.SplitSeq(params, ";") {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			n = 0
		}
		result = append(result, n)
	}
	return result
}
