// Command extract writes package data's Go source from the original
// cartridge (through package romdata). It was run once to move the data
// out of the ROM; run it again only to change how the data is written,
// and then check the diff. The data's tests check that package data
// matches the ROM, however it's written.
//
//	go run ./cmd/extract [-dir internal/data]
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/format"
	"log"
	"os"
	"path/filepath"
	"strings"

	"jumpman/internal/data"
	"jumpman/internal/data/romdata"
)

func main() {
	dir := flag.String("dir", "internal/data", "the data package's directory")
	flag.Parse()
	for name, src := range map[string]func(w *bytes.Buffer){
		"text.go":        writeText,
		"levels.go":      writeLevels,
		"tiles.go":       writeTiles,
		"sprites.go":     writeSprites,
		"title_tiles.go": writeTitleTiles,
		"drawings.go":    writeDrawings,
	} {
		var b bytes.Buffer
		b.WriteString("package data\n\n")
		src(&b)
		out, err := format.Source(b.Bytes())
		if err != nil {
			log.Fatalf("%s: %v\n%s", name, err, b.Bytes())
		}
		if err := os.WriteFile(filepath.Join(*dir, name), out, 0o644); err != nil {
			log.Fatal(err)
		}
	}
}

func writeText(w *bytes.Buffer) {
	fmt.Fprintln(w, "// The game's text. Characters that aren't text are written as \\x")
	fmt.Fprintln(w, "// escapes: the title's graphics, and on the play screen, the game's")
	fmt.Fprintln(w, "// tiles ($60-$7F).")
	for _, l := range romdata.TextLists {
		fmt.Fprintf(w, "\n// %s is %s.\nvar %s = []Text{\n", l.Name, l.Label, l.Name)
		for _, t := range l.Texts {
			fmt.Fprintf(w, "\t%s,\n", text(t, l.Play))
		}
		fmt.Fprintln(w, "}")
	}
	for _, s := range romdata.Strings {
		fmt.Fprintf(w, "\n// %s is %s.\nconst %s = %s\n", s.Name, s.Label, s.Name, chars(s.Chars, false))
	}
	c := romdata.GetReadyColours()
	fmt.Fprintf(w, "\n// GetReadyColours are, per player, the GET READY screen's colours: VDP\n")
	fmt.Fprintf(w, "// register 7, text colour then backdrop (GET_READY_COLOURS).\n")
	fmt.Fprintf(w, "var GetReadyColours = [4]byte{%s}\n", hexBytes(c[:]))
}

func writeLevels(w *bytes.Buffer) {
	fmt.Fprintln(w, "// Levels are levels 1-12.")
	fmt.Fprintln(w, "var Levels = [12]Level{")
	for i, l := range romdata.Levels() {
		fmt.Fprintf(w, "\t{ // %d\n", i+1)
		fmt.Fprintf(w, "\t\tName:     Text%s,\n", text(l.Name, true))
		fmt.Fprintf(w, "\t\tBonus:    %d,\n", l.Bonus)
		fmt.Fprintf(w, "\t\tBackdrop: 0x%02X,\n", l.Backdrop)
		fmt.Fprintf(w, "\t\tStartX:   %d, StartY: %d,\n", l.StartX, l.StartY)
		if l.Bullets != 0 {
			fmt.Fprintf(w, "\t\tBullets:  %d,\n", l.Bullets)
		}
		if l.Sprites != (data.SpriteRange{}) {
			fmt.Fprintf(w, "\t\tSprites:  SpriteRange{First: %d, Count: %d},\n", l.Sprites.First, l.Sprites.Count)
		}
		fmt.Fprintln(w, "\t\tMap: [MapRows]string{")
		for r, row := range l.Map {
			fmt.Fprintf(w, "\t\t\t%q, // %d\n", row, r)
		}
		fmt.Fprintln(w, "\t\t},")
		fmt.Fprintln(w, "\t\tBombs: []Bomb{")
		for _, b := range l.Bombs {
			if b.Event == nil {
				fmt.Fprintf(w, "\t\t\t{Row: %d, Col: %d},\n", b.Row, b.Col)
				continue
			}
			fmt.Fprintf(w, "\t\t\t{Row: %d, Col: %d, Event: %s},\n", b.Row, b.Col, drawing(b.Event, "\t\t\t"))
		}
		fmt.Fprintln(w, "\t\t},")
		fmt.Fprintln(w, "\t},")
	}
	fmt.Fprintln(w, "}")
}

func text(t data.Text, play bool) string {
	return fmt.Sprintf("{Row: %d, Col: %d, Chars: %s}", t.Row, t.Col, chars(t.Chars, play))
}

// chars quotes s as a Go string, with the characters that aren't text as
// \x escapes: those outside $20-$7E, and on the play screen (play), the
// game's tiles from $60.
func chars(s string, play bool) string {
	last := byte(0x7E)
	if play {
		last = 0x5F
	}
	var b strings.Builder
	b.WriteByte('"')
	for i := range len(s) {
		c := s[i]
		switch {
		case c == '"' || c == '\\':
			b.WriteByte('\\')
			b.WriteByte(c)
		case c >= 0x20 && c <= last:
			b.WriteByte(c)
		default:
			fmt.Fprintf(&b, "\\x%02X", c)
		}
	}
	b.WriteByte('"')
	return b.String()
}

func hexBytes(b []byte) string {
	s := make([]string, len(b))
	for i, x := range b {
		s[i] = fmt.Sprintf("0x%02X", x)
	}
	return strings.Join(s, ", ")
}

var colourNames = [16]string{
	"Transparent", "Black", "Green", "LightGreen", "DarkBlue", "LightBlue", "DarkRed", "Cyan",
	"Red", "LightRed", "DarkYellow", "LightYellow", "DarkGreen", "Magenta", "Grey", "White",
}

func writeTiles(w *bytes.Buffer) {
	fmt.Fprintln(w, "// Tiles are the game's tiles, $60-$7F (TILE_SHAPES, TILE_COLOURS): each")
	fmt.Fprintln(w, "// row's pixels, then its foreground and background colours.")
	fmt.Fprintln(w, "var Tiles = [32]Tile{")
	for i, t := range romdata.Tiles() {
		fmt.Fprintf(w, "\t{ // $%02X\n", data.FirstTile+i)
		for _, r := range t {
			fmt.Fprintf(w, "\t\t{%q, %s, %s},\n", r.Pixels, colourNames[r.Fg], colourNames[r.Bg])
		}
		fmt.Fprintln(w, "\t},")
	}
	fmt.Fprintln(w, "}")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "// TileOverrun are the 2 rows FIND_CONTACT reads past the last tile's, as")
	fmt.Fprintln(w, "// the original reads them: its patterns are TILE_COLOURS' first two bytes,")
	fmt.Fprintln(w, "// and its colours the first two bytes of SPRITE_LADDERS's code.")
	fmt.Fprint(w, "var TileOverrun = [2]RawRow{")
	for _, r := range romdata.TileOverrun() {
		fmt.Fprintf(w, "{Pattern: 0x%02X, Colour: 0x%02X}, ", r.Pattern, r.Colour)
	}
	fmt.Fprintln(w, "}")
}

func writeSprites(w *bytes.Buffer) {
	fmt.Fprintln(w, "// SpritePatterns are the 64 sprite patterns (SPRITE_PATTERNS). A sprite's")
	fmt.Fprintln(w, "// pattern number counts 8×8 blocks, so SpritePatterns[n] is pattern 4n.")
	fmt.Fprintln(w, "var SpritePatterns = [64]Sprite{")
	for i, sp := range romdata.SpritePatterns() {
		fmt.Fprintf(w, "\t{ // %d: pattern $%02X\n", i, i*4)
		for _, r := range sp {
			fmt.Fprintf(w, "\t\t%q,\n", r)
		}
		fmt.Fprintln(w, "\t},")
	}
	fmt.Fprintln(w, "}")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "// InitialSprites are the starting attributes of sprites 1-31")
	fmt.Fprintln(w, "// (INITIAL_SPRITES). The table has only 30 entries: sprite 31 gets the 4")
	fmt.Fprintln(w, "// bytes after it, the start of LOAD_SPRITE_PATTERNS's code.")
	fmt.Fprintln(w, "var InitialSprites = [31]SpriteAttr{")
	for i, a := range romdata.InitialSprites() {
		fmt.Fprintf(w, "\t{Y: %d, X: %d, Pattern: 0x%02X, Colour: 0x%02X}, // %d\n", a.Y, a.X, a.Pattern, a.Colour, i+1)
	}
	fmt.Fprintln(w, "}")
}

func writeTitleTiles(w *bytes.Buffer) {
	fmt.Fprintln(w, "// TitleTiles are the title screen's 64 tiles, $80-$BF (TITLE_TILES).")
	fmt.Fprintln(w, "var TitleTiles = [64]Pattern{")
	for i, t := range romdata.TitleTiles() {
		fmt.Fprintf(w, "\t{ // $%02X\n", 0x80+i)
		for _, r := range t {
			fmt.Fprintf(w, "\t\t%q,\n", r)
		}
		fmt.Fprintln(w, "\t},")
	}
	fmt.Fprintln(w, "}")
}

func writeDrawings(w *bytes.Buffer) {
	for _, d := range romdata.Drawings {
		fmt.Fprintf(w, "\n// %s is %s.\nvar %s = %s\n", d.Name, d.Label, d.Name, drawing(d.Drawing, ""))
	}
}

// drawing is d as a Go literal, its strokes indented by indent and a tab.
func drawing(d data.Drawing, indent string) string {
	var b strings.Builder
	b.WriteString("Drawing{\n")
	for _, s := range d {
		down := ""
		if s.Down {
			down = " Down: true,"
		}
		fmt.Fprintf(&b, "%s\t{Row: %d, Col: %d,%s Tiles: %q},\n", indent, s.Row, s.Col, down, s.Tiles)
	}
	b.WriteString(indent + "}")
	return b.String()
}
