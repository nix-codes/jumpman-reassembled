package modern

import (
	"testing"

	"jumpman/internal/data"
	"jumpman/internal/input"
	"jumpman/internal/session"
)

// What each of level 5's bombs changes is shown: each piece of girder and
// ladder that comes is hot where it comes, and what goes breaks up. When all
// has cooled, nothing is left of it.
func TestChanges(t *testing.T) {
	level := data.Levels[4]
	var start playNames
	for row, tiles := range level.Map {
		for col := range len(tiles) {
			start[row*columns+col] = data.MapTile(tiles[col])
		}
	}
	for _, b := range level.Bombs {
		start[b.Row*columns+b.Col] = tileBomb
	}
	girders, ladders, lost := 0, 0, 0
	for i, b := range level.Bombs {
		var k Look
		k.readTiles(&start)
		k.shown, k.power = true, 1
		names := start
		names[b.Row*columns+b.Col] = 0
		type place struct {
			row, col int
			ladder   bool
		}
		want, goes := map[place]bool{}, false
		for _, run := range b.Event {
			for n := range len(run.Tiles) {
				row, col := run.Row, run.Col+n
				if run.Down {
					row, col = run.Row+n, run.Col
				}
				at := row*columns + col
				names[at] = data.MapTile(run.Tiles[n])
				was := start[at]
				switch run.Tiles[n] {
				case '[':
					want[place{row, col, true}] = true
				case '=', 'o':
					if was == 0 {
						want[place{row, col, false}] = true
					}
				case ' ', '_':
					goes = goes || was != 0
				}
			}
		}
		k.readTiles(&names)
		if (len(k.fx.chunks) > 0) != goes {
			t.Errorf("bomb %d: %d pieces fall, something goes: %v", i+1, len(k.fx.chunks), goes)
		}
		if goes {
			lost++
		}
		if len(k.built) != len(want) {
			t.Errorf("bomb %d: %d parts come, want %d", i+1, len(k.built), len(want))
		}
		for _, n := range k.built {
			if !want[place{n.Row, n.Col, n.Ladder}] {
				t.Errorf("bomb %d: a part comes at row %d, column %d, where there's none", i+1, n.Row, n.Col)
			}
			if n.heat() != 1 {
				t.Errorf("bomb %d: a new part's heat is %v, want 1", i+1, n.heat())
			}
			if n.Ladder {
				ladders++
			} else {
				girders++
			}
		}
		for range 150 {
			k.updateBuilt()
		}
		if len(k.built) != 0 {
			t.Errorf("bomb %d: %d parts never cool", i+1, len(k.built))
		}
	}
	if girders == 0 || ladders != 8 || lost == 0 {
		t.Errorf("%d girder tiles and %d of ladder came, and %d bombs took some away", girders, ladders, lost)
	}
}

// A bomb taken in play on level 5 builds what it does: a ladder and a piece
// of girder, on the frame they show. Dying doesn't build anything.
func TestBuilds(t *testing.T) {
	s, err := session.Parse(ladderRun)
	if err != nil {
		t.Fatal(err)
	}
	var in [2]input.Controller
	r := startLevel(t, nil, 5, &in)
	var k Look
	most := 0
	for f := range 1300 {
		in[0] = s.At(f)
		bombs := 0
		if k.level != nil {
			bombs = len(k.level.Bombs)
		}
		play(t, r, &k, 1)
		if !Shows(r.Game) {
			continue
		}
		if len(k.built) > most {
			if len(k.level.Bombs) != bombs-1 {
				t.Errorf("frame %d: parts come with no bomb taken", f)
			}
			most = len(k.built)
		}
	}
	if most != 10 {
		t.Errorf("%d parts came, want the ladder's 8 and the girder's 2", most)
	}
}

// ladderRun runs along level 5's floor, jumping the bombs and the bullets, to
// the last bomb.
const ladderRun = `560-593:right
594-611:fire
594-611:right
612-655:fire
612-655:right
656-682:fire
656-682:right
755-779:fire
755-779:right
786-849:right
850-902:right
903-914:fire
903-914:right
915-924:right
925-990:right
4000:none`

// A block that comes on a girder stands on it: the girder is as it was, and
// the block is one more, on top.
func TestBlock(t *testing.T) {
	var names playNames
	for col := range 10 {
		names[20*columns+4+col] = data.MapTile('=')
	}
	names[19*columns+8] = data.MapTile('o')
	l := readLevel(&names)
	if len(l.Girders) != 2 {
		t.Fatalf("%d girders, want the girder and the block: %v", len(l.Girders), l.Girders)
	}
	for _, g := range l.Girders {
		first, last := g.Top[0], g.Top[len(g.Top)-1]
		if first.Y == 160 && (first.X != 32 || last.X != 112) || first.Y == 154 && (first.X != 64 || last.X != 72) ||
			first.Y != 160 && first.Y != 154 || g.Thick != 6 {
			t.Errorf("a girder from %v to %v, %v thick", first, last, g.Thick)
		}
	}
}
