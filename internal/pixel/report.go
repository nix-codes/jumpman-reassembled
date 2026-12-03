package pixel

import (
	"fmt"
	"strings"

	"jumpman/internal/screen"
)

// The ColecoVision's limits that a level drawn in pixels can go past.
// The game doesn't keep them: Check reports them, for a port to the
// machine (its Graphics II used as a bitmap) to know what it would face.
const (
	// RowColours is the colours an 8-pixel row of a tile can have: its
	// foreground and background.
	RowColours = 2
	// ThirdTiles is the tiles each third of the screen (8 rows of tiles)
	// has.
	ThirdTiles = 256
	// PanelChars is what the status panel, in the bottom third, takes
	// of that third's tiles: the font's characters, $20-$5F. The play
	// area's 6 rows there (192 cells) always leave room for them.
	PanelChars = 0x40
	// LineSprites is the sprites the chip shows on one line: a fifth
	// isn't drawn there.
	LineSprites = 4
)

// Report is how a level drawn in pixels measures against the
// ColecoVision's limits. The playfield is measured as it starts, then
// after each bomb, taken in the level's order, has drawn its event: the
// worst of those is reported.
type Report struct {
	// Clash is the 8-pixel rows of tiles (on the 8-pixel grid) with
	// more than RowColours colours, and ClashAt where the first few are,
	// as screen pixels.
	Clash   int
	ClashAt [][2]int
	// Tiles is the distinct 8x8 tiles in each third of the play area.
	Tiles [3]int
	// Sprites is the most sprites that can be on one line: the player,
	// the bullets and the hazards' sprites, if they all lined up.
	Sprites int
}

// clashShown is how many clash places a report lists.
const clashShown = 4

// Check measures level l, with sprites sprites in play (the player and
// all the others).
func Check(l *Level, sprites int) Report {
	r := Report{Sprites: sprites}
	b := l.Build()
	r.measure(b)
	for i := range l.Bombs {
		l.PutBomb(b, i, true)
		l.DrawEvent(b, i)
		r.measure(b)
	}
	return r
}

// measure counts clashes and tiles in b, keeping the worst so far.
func (r *Report) measure(b *Bitmap) {
	clash := 0
	var at [][2]int
	var tiles [3]map[[64]byte]bool
	for third := range tiles {
		tiles[third] = map[[64]byte]bool{}
	}
	for ty := range screen.PlayHeight / 8 {
		for tx := range screen.Width / 8 {
			var tile [64]byte
			for y := range 8 {
				var seen [16]bool
				n := 0
				for x := range 8 {
					c := shown(b[ty*8+y][tx*8+x])
					tile[y*8+x] = c
					if !seen[c] {
						seen[c] = true
						n++
					}
				}
				if n > RowColours {
					clash++
					if len(at) < clashShown {
						at = append(at, [2]int{tx * 8, ty*8 + y})
					}
				}
			}
			tiles[ty/8][tile] = true
		}
	}
	if clash > r.Clash {
		r.Clash, r.ClashAt = clash, at
	}
	for third, t := range tiles {
		r.Tiles[third] = max(r.Tiles[third], len(t))
	}
}

// shown is the colour pixel colour c shows as: 0 shows the black tile
// beneath.
func shown(c byte) byte {
	if c == 0 {
		return 1
	}
	return c
}

// tileLimit is how many tiles third can have for the play area.
func tileLimit(third int) int {
	if third == 2 {
		return ThirdTiles - PanelChars
	}
	return ThirdTiles
}

// Warnings are the limits the level goes past, one line each; none if
// it fits.
func (r Report) Warnings() []string {
	var w []string
	if r.Clash > 0 {
		var places []string
		for _, p := range r.ClashAt {
			places = append(places, fmt.Sprintf("x %d, y %d", p[0], p[1]))
		}
		more := ""
		if r.Clash > len(r.ClashAt) {
			more = ", ..."
		}
		w = append(w, fmt.Sprintf("%d rows of tiles have more than %d colours (%s%s)", r.Clash, RowColours, strings.Join(places, "; "), more))
	}
	for third, n := range r.Tiles {
		if n > tileLimit(third) {
			w = append(w, fmt.Sprintf("the %s third has %d tiles: it has room for %d", thirds[third], n, tileLimit(third)))
		}
	}
	if r.Sprites > LineSprites {
		w = append(w, fmt.Sprintf("%d sprites could be on one line: the chip shows %d", r.Sprites, LineSprites))
	}
	return w
}

var thirds = [3]string{"top", "middle", "bottom"}

// String is the report in full, a line per limit.
func (r Report) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "colours: %d rows of tiles with more than %d\n", r.Clash, RowColours)
	for third, n := range r.Tiles {
		fmt.Fprintf(&b, "tiles, %s third: %d of %d\n", thirds[third], n, tileLimit(third))
	}
	fmt.Fprintf(&b, "sprites on a line: up to %d of %d\n", r.Sprites, LineSprites)
	for _, w := range r.Warnings() {
		fmt.Fprintf(&b, "warning: %s\n", w)
	}
	return b.String()
}
