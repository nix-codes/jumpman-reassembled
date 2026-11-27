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
		"text.go":   writeText,
		"levels.go": writeLevels,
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
