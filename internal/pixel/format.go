package pixel

import (
	"errors"
	"fmt"
	"strings"

	"jumpman/internal/screen"
)

// FileShape is a shape as the files have it: rows of hex digits, a pixel's
// colour, or '.', a pixel left as it is.
type FileShape struct {
	Column string   `json:"column,omitempty"`
	Pixels []string `json:"pixels"`
	Touch  []string `json:"touch,omitempty"`
}

// FileStamp is a stamp as the files have it.
type FileStamp struct {
	Shape string `json:"shape"`
	X     int    `json:"x"`
	Y     int    `json:"y"`
	Count int    `json:"count,omitempty"`
	DX    int    `json:"dx,omitempty"`
	DY    int    `json:"dy,omitempty"`
	Erase bool   `json:"erase,omitempty"`
}

const (
	maxShape = 256 // pixels across or down
	maxCount = 255
)

var columnNames = map[string]Column{"": NoColumn, "ladder": Ladder, "wavy": Wavy}

// Shape checks a shape's pixel art.
func (f FileShape) Shape(name string) (*Shape, error) {
	col, ok := columnNames[f.Column]
	if !ok {
		return nil, fmt.Errorf(`"column" is %q: it should be "ladder" or "wavy", or left out`, f.Column)
	}
	if len(f.Pixels) == 0 || len(f.Pixels[0]) == 0 {
		return nil, errors.New(`"pixels" is empty`)
	}
	sh := &Shape{Name: name, Column: col}
	var err error
	if sh.Rows, err = pixelRows(f.Pixels); err != nil {
		return nil, err
	}
	if sh.Touch, err = pixelRows(f.Touch); err != nil {
		return nil, fmt.Errorf(`"touch": %w`, err)
	}
	return sh, nil
}

// pixelRows checks rows of pixels and converts them.
func pixelRows(rows []string) (out [][]byte, err error) {
	if len(rows) > maxShape || len(rows) > 0 && len(rows[0]) > maxShape {
		return nil, fmt.Errorf("it's %d by %d pixels: the most is %d by %d", len(rows[0]), len(rows), maxShape, maxShape)
	}
	for r, row := range rows {
		if len(row) != len(rows[0]) {
			return nil, fmt.Errorf("row %d is %d pixels wide, row 1 %d: they should all be the same", r+1, len(row), len(rows[0]))
		}
		pixels := make([]byte, len(row))
		for c := range len(row) {
			switch ch := row[c]; {
			case ch == '.':
				pixels[c] = Clear
			case ch >= '0' && ch <= '9':
				pixels[c] = ch - '0'
			case ch >= 'A' && ch <= 'F':
				pixels[c] = ch - 'A' + 10
			default:
				return nil, fmt.Errorf("row %d, pixel %d: %q isn't a colour (0-9, A-F) or '.'", r+1, c+1, ch)
			}
		}
		out = append(out, pixels)
	}
	return out, nil
}

// Stamp checks a stamp: its shape is in shapes, and each copy inside the
// play area.
func (f FileStamp) Stamp(shapes map[string]*Shape) (Stamp, error) {
	sh, ok := shapes[f.Shape]
	if !ok {
		return Stamp{}, fmt.Errorf("there's no shape %q in \"art\"", f.Shape)
	}
	count := f.Count
	if count == 0 {
		count = 1
	}
	if count < 0 || count > maxCount {
		return Stamp{}, fmt.Errorf(`"count" is %d: it should be 1-%d`, f.Count, maxCount)
	}
	s := Stamp{Shape: sh, X: f.X, Y: f.Y, Count: count, DX: f.DX, DY: f.DY, Erase: f.Erase}
	for i, p := range s.Places() {
		if !Inside(sh, p[0], p[1]) {
			return s, fmt.Errorf("copy %d of %q, at x %d, y %d, goes outside the play area", i+1, f.Shape, p[0], p[1])
		}
	}
	return s, nil
}

// Inside reports whether sh at x, y is inside the play area.
func Inside(sh *Shape, x, y int) bool {
	return x >= 0 && y >= 0 && x+sh.Width() <= screen.Width && y+sh.Height() <= screen.PlayHeight
}

// HexColour is the colour the hex digit s names, -1 if it isn't one.
func HexColour(s string) int {
	if len(s) != 1 {
		return -1
	}
	return strings.Index("0123456789ABCDEF", strings.ToUpper(s))
}

// encodeRows is rows of pixels as the file has them.
func encodeRows(rows [][]byte) (out []string) {
	for _, row := range rows {
		var b strings.Builder
		for _, c := range row {
			if c == Clear {
				b.WriteByte('.')
			} else {
				b.WriteByte("0123456789ABCDEF"[c])
			}
		}
		out = append(out, b.String())
	}
	return out
}

// EncodeShape is sh as the file has it.
func EncodeShape(sh *Shape) FileShape {
	f := FileShape{Pixels: encodeRows(sh.Rows), Touch: encodeRows(sh.Touch)}
	for name, c := range columnNames {
		if c == sh.Column {
			f.Column = name
		}
	}
	return f
}
