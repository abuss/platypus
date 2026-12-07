package media

import "image"

const (
	cellPixelWidth  = 8
	cellPixelHeight = 16
)

func fit(bounds image.Rectangle, maxCols, maxRows int) (cols, rows int) {
	w, h := bounds.Dx(), bounds.Dy()
	if w <= 0 || h <= 0 || maxCols <= 0 || maxRows <= 0 {
		return 0, 0
	}
	cols = min(maxCols, ceilDiv(w, cellPixelWidth))
	rows = max(1, ceilDiv(cols*h*cellPixelWidth, w*cellPixelHeight))
	if rows > maxRows {
		rows = maxRows
		cols = max(1, rows*w*cellPixelHeight/(h*cellPixelWidth))
	}
	return cols, rows
}

func ceilDiv(a, b int) int { return (a + b - 1) / b }
