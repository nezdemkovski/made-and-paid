package documents

import (
	"fmt"
	"strconv"
	"strings"
)

func qrPath(modules [][]bool) string {
	var b strings.Builder
	size := len(modules)
	moveBy, length := 0, 0
	for row := range size {
		newRow := true
		for col := range size {
			if !modules[row][col] {
				moveBy++
				continue
			}
			length++
			if col == 0 || !modules[row][col-1] {
				if newRow {
					fmt.Fprintf(&b, "M%d %s", col, strconv.FormatFloat(float64(row)+0.5, 'f', -1, 64))
				} else {
					fmt.Fprintf(&b, "m%d 0", moveBy)
				}
				moveBy, newRow = 0, false
			}
			if col+1 >= size || !modules[row][col+1] {
				fmt.Fprintf(&b, "h%d", length)
				length = 0
			}
		}
	}
	return b.String()
}
