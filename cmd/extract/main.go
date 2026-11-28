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
	"jumpman/internal/rom"
	"jumpman/internal/sound"
	"jumpman/internal/sym"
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
		"tables.go":      writeTables,
		"sounds.go":      writeSounds,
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
	fmt.Fprintf(w, "\n// GetReadyColours are, per player, the GET READY screen's colours, as\n")
	fmt.Fprintf(w, "// the backdrop register takes them: text colour, then backdrop\n")
	fmt.Fprintf(w, "// (GET_READY_COLOURS).\n")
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
		if l.LadderColumns != nil {
			fmt.Fprintf(w, "\t\tLadderColumns: []byte{%s},\n", decBytes(l.LadderColumns))
		}
		if l.WavyColumns != nil {
			fmt.Fprintf(w, "\t\tWavyColumns:   []byte{%s},\n", decBytes(l.WavyColumns))
		}
		if h := l.HitSprites; h != nil {
			fmt.Fprintf(w, "\t\tHitSprites: &HitSprites{Sprites: SpriteRange{First: %d, Count: %d}, Hitbox: %s},\n",
				h.Sprites.First, h.Sprites.Count, hitbox(h.Hitbox))
		}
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

func writeTables(w *bytes.Buffer) {
	v := func(doc, name, typ, value string) {
		fmt.Fprintf(w, "\n// %s\nvar %s = %s{%s}\n", doc, name, typ, value)
	}
	fmt.Fprintln(w, "// The player's animation frames: sprite patterns.")
	for _, f := range []struct{ name, label string }{
		{"WalkRightFrames", "WALK_RIGHT_FRAMES"}, {"WalkLeftFrames", "WALK_LEFT_FRAMES"},
		{"ClimbFrames", "CLIMB_FRAMES"}, {"TumbleFrames", "TUMBLE_FRAMES"}, {"LineFrames", "LINE_FRAMES"},
	} {
		fmt.Fprintf(w, "var %s = [4]byte{%s} // %s\n", f.name, hexBytes(romdata.Frames(f.label)), f.label)
	}
	v("JumpArc is a jump's Y steps (JUMP_ARC, without its $FF end): it rises 12\n// pixels, then drops 26.", "JumpArc", "[]int8", int8s(romdata.Arc(sym.JumpArc)))
	v("FallArc is a bounce's Y steps (FALL_ARC, without its $FF end).", "FallArc", "[]int8", int8s(romdata.Arc(sym.FallArc)))
	fmt.Fprintf(w, "\n// BulletHitbox is the bullets' hitbox (BULLET_HITBOX). It overlaps the\n// end of level 2's hazards' entry.\nvar BulletHitbox = %s\n", hitbox(romdata.Hitbox(sym.BulletHitbox)))

	spots := romdata.YXs(sym.L2HazardSpots, 32)
	fmt.Fprintln(w, "\n// L2HazardSpots are, per bomb, where level 2's two fires move to when it's")
	fmt.Fprintln(w, "// taken (L2_HAZARD_SPOTS). A Y of 223, below the screen, hides one.")
	fmt.Fprintln(w, "var L2HazardSpots = [16][2]YX{")
	for i := range 16 {
		fmt.Fprintf(w, "\t{%s, %s}, // %d\n", yx(spots[i*2]), yx(spots[i*2+1]), i)
	}
	fmt.Fprintln(w, "}")
	v("L3LadderYs are the starting Y of level 3's ladder sprites, 12-17\n// (L3_LADDER_YS).", "L3LadderYs", "[6]byte", decBytes(rom.Bytes(sym.L3LadderYs, 6)))
	v("L4DropYs are, per object (sprites 4-7), the Y above the screen it's\n// dropped from (L4_DROP_YS, which lists them from the last).", "L4DropYs", "[4]byte", decBytes(romdata.L4DropYs()))
	v("WeaveTable is one weave of level 7's bullets: 16 offsets across their\n// path (WEAVE_TABLE). They sum to 0.", "WeaveTable", "[16]int8", int8s(romdata.Signed(sym.WeaveTable, 16)))
	fmt.Fprintf(w, "\n// L8Letters are the letters of level 8's 12 bombs (L8_LETTERS).\nconst L8Letters = %q\n", string(rom.Bytes(sym.L8Letters, 12)))
	v("L10MarkerSpots are the 8 places of level 10's marker (L10_MARKER_SPOTS).", "L10MarkerSpots", "[8]YX", yxs(romdata.YXs(sym.L10MarkerSpots, 8)))
	var gusts []string
	for _, g := range romdata.Gusts() {
		gusts = append(gusts, fmt.Sprintf("{DX: %d, DY: %d}", g.DX, g.DY))
	}
	v("L12Gusts are level 12's four winds (L12_GUSTS): always right and down.", "L12Gusts", "[4]Gust", strings.Join(gusts, ", "))
	v("L12Flap are the birds' patterns through one flap (L12_FLAP).", "L12Flap", "[8]byte", hexBytes(rom.Bytes(sym.L12Flap, 8)))
	v("EndingBirds are where the three birds start in the ending (ENDING_BIRDS).", "EndingBirds", "[3]YX", yxs(romdata.YXs(sym.EndingBirds, 3)))
	v("EndingFires are where the towers' two fires are in the ending\n// (ENDING_FIRES).", "EndingFires", "[2]YX", yxs(romdata.YXs(sym.EndingFires, 2)))

	fmt.Fprintln(w, "\n// EndingMoves is the player's dance in the ending (ENDING_MOVES).")
	fmt.Fprintln(w, "var EndingMoves = []DanceStep{")
	for _, d := range romdata.EndingMoves() {
		fmt.Fprintf(w, "\t{First: %s, Ticks: %d, Then: %s},\n", danceNames[d.First], d.Ticks, danceNames[d.Then])
	}
	fmt.Fprintln(w, "}")
}

var danceNames = map[data.DanceMove]string{
	data.DanceJumpRight: "DanceJumpRight", data.DanceJumpLeft: "DanceJumpLeft", data.DanceJumpStep: "DanceJumpStep",
	data.DanceWalkRight: "DanceWalkRight", data.DanceWalkLeft: "DanceWalkLeft",
	data.DanceBounceRight: "DanceBounceRight", data.DanceBounceLeft: "DanceBounceLeft",
	data.DanceBounceDown: "DanceBounceDown", data.DanceBounceStep: "DanceBounceStep",
	data.DanceFaceLadder: "DanceFaceLadder", data.DanceHold: "DanceHold",
}

func hitbox(h data.Hitbox) string {
	return fmt.Sprintf("Hitbox{Below: %d, Above: %d, Right: %d, Left: %d}", h.Below, h.Above, h.Right, h.Left)
}

func yx(p data.YX) string { return fmt.Sprintf("{Y: %d, X: %d}", p.Y, p.X) }

func yxs(ps []data.YX) string {
	s := make([]string, len(ps))
	for i, p := range ps {
		s[i] = yx(p)
	}
	return strings.Join(s, ", ")
}

func decBytes(b []byte) string {
	s := make([]string, len(b))
	for i, x := range b {
		s[i] = fmt.Sprint(x)
	}
	return strings.Join(s, ", ")
}

func int8s(b []int8) string {
	s := make([]string, len(b))
	for i, x := range b {
		s[i] = fmt.Sprint(x)
	}
	return strings.Join(s, ", ")
}

func writeSounds(w *bytes.Buffer) {
	fmt.Fprintln(w, `import "jumpman/internal/sound"`)
	fmt.Fprintln(w)
	fmt.Fprintln(w, "// Sounds are the game's sounds for the BIOS's sound driver, numbered from 1")
	fmt.Fprintln(w, "// (SOUND_TABLE): each one's sound area and notes. A tone is 0xAPPP, A the")
	fmt.Fprintln(w, "// attenuation (F is silent) and PPP the period. Sound 32, FallSound, is")
	fmt.Fprintln(w, "// built by the game as the player falls, from FallNoteTemplate.")
	fmt.Fprintf(w, "var Sounds = [%d]sound.Song{\n", romdata.SoundCount)
	for i, s := range romdata.Sounds() {
		if s.Notes == nil {
			fmt.Fprintf(w, "\t{Area: %d}, // %d\n", s.Area, i+1)
			continue
		}
		fmt.Fprintf(w, "\t{ // %d\n\t\tArea: %d,\n\t\tNotes: []sound.Note{\n", i+1, s.Area)
		for _, n := range s.Notes {
			fmt.Fprintf(w, "\t\t\t%s,\n", note(n))
		}
		fmt.Fprintln(w, "\t\t},\n\t},")
	}
	fmt.Fprintln(w, "}")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "// FallSound is the falling whistle, which the game builds in RAM (FALL_NOTE).")
	fmt.Fprintln(w, "const FallSound = 32")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "// FallNoteTemplate is what START_FALL builds FallSound from")
	fmt.Fprintln(w, "// (FALL_NOTE_TEMPLATE): a note whose tone FALL_PITCH sets, repeated.")
	fmt.Fprintln(w, "var FallNoteTemplate = []sound.Note{")
	for _, n := range romdata.FallNoteTemplate() {
		fmt.Fprintf(w, "\t%s,\n", note(n))
	}
	fmt.Fprintln(w, "}")
}

var noteKinds = map[sound.NoteKind]string{
	sound.Plain: "Plain", sound.FreqSwept: "FreqSwept", sound.VolSwept: "VolSwept", sound.BothSwept: "BothSwept",
	sound.Rest: "Rest", sound.End: "End", sound.Repeat: "Repeat",
}

// note is n as a Go literal, without the fields its kind doesn't use.
func note(n sound.Note) string {
	f := []string{"Kind: sound." + noteKinds[n.Kind], fmt.Sprintf("Channel: %d", n.Channel)}
	switch n.Kind {
	case sound.End, sound.Repeat:
	case sound.Rest:
		f = append(f, fmt.Sprintf("Length: %d", n.Length))
	default:
		f = append(f, fmt.Sprintf("Tone: 0x%04X", n.Tone), fmt.Sprintf("Length: %d", n.Length))
		if n.Kind == sound.FreqSwept || n.Kind == sound.BothSwept {
			f = append(f, fmt.Sprintf("FreqSweep: 0x%02X", n.FreqSweep), fmt.Sprintf("FreqStep: %d", n.FreqStep))
		}
		if n.Kind == sound.VolSwept || n.Kind == sound.BothSwept {
			f = append(f, fmt.Sprintf("VolSweep: 0x%02X", n.VolSweep), fmt.Sprintf("VolTiming: 0x%02X", n.VolTiming))
		}
	}
	return "{" + strings.Join(f, ", ") + "}"
}
