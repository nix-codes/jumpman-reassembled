package modern

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// Level 9, BLACKOUT: the game shows only the tiles the player has been near.
// Here the power's cut: no light in the towers, Jupiter all but gone, and
// the player's lamp, in which the level comes out of the dark tile by tile.
// Nothing hints at what the game hasn't shown yet.

const (
	darkLevel = 9
	darkBombs = 8 // on its map; it says 16 until the first is touched
)

// revealTime is how many frames a tile takes to come out of the dark.
const revealTime = 28

var revealGlow = rgb{0.30, 0.80, 1.0}

// revealed is a tile that's coming out of the dark.
type revealed struct {
	Row, Col int
	Age      float64
}

// dark is how much of itself it still hides, 1 to 0.
func (r *revealed) dark() float64 {
	v := max(0, 1-r.Age/revealTime)
	return v * v
}

// showRevealed takes in the tiles that came out of the dark since was, and a
// bomb that was taken: just that one goes, or the screen's being cleared.
func (k *Look) showRevealed(was *playNames) {
	gone, bomb := 0, 0
	for i, now := range k.names {
		switch before := was[i]; {
		case before == now:
		case now <= ' ':
			gone++
			if before == tileBomb {
				bomb = i
			}
		case before <= ' ':
			k.revealed = append(k.revealed, revealed{Row: i / columns, Col: i % columns})
		}
	}
	if gone == 1 && bomb != 0 {
		k.bombAt = point{float64(bomb%columns*8 + 4), float64(bomb/columns*8 + 5)}
		k.fx.bombTaken(k.bombAt)
	}
}

func (k *Look) updateRevealed() {
	keep := k.revealed[:0]
	for _, r := range k.revealed {
		if r.Age++; r.Age < revealTime && k.names[r.Row*columns+r.Col] > ' ' {
			keep = append(keep, r)
			if between(0, 1) < 0.04 {
				at := point{float64(r.Col*8) + between(0, 8), float64(r.Row*8) + between(0, 8)}
				k.fx.add(particle{At: at, V: point{between(-0.06, 0.06), between(-0.2, -0.05)},
					Colour: revealGlow.mul(between(0.2, 0.5)), Size: between(0.2, 0.35), Life: between(14, 34)})
			}
		}
	}
	k.revealed = keep
}

// hideRevealed takes what's still dark out of front and shine.
func (k *Look) hideRevealed(front, shine canvas) {
	if len(k.revealed) == 0 {
		return
	}
	if k.white == nil {
		k.white = ebiten.NewImage(1, 1)
		k.white.Fill(rgb{1, 1, 1}.opaque())
	}
	for i := range k.revealed {
		r := &k.revealed[i]
		// To whole pixels, so that the tiles neither overlap nor leave gaps.
		at := func(row, col int) image.Point {
			return image.Pt(int(math.Round(float64(col*8)*front.scale)), int(math.Round(float64(row*8)*front.scale)))
		}
		a, b := at(r.Row, r.Col), at(r.Row+1, r.Col+1)
		o := &ebiten.DrawImageOptions{Blend: ebiten.BlendDestinationOut}
		o.GeoM.Scale(float64(b.X-a.X), float64(b.Y-a.Y))
		o.GeoM.Translate(float64(a.X), float64(a.Y))
		o.ColorScale.ScaleAlpha(float32(r.dark()))
		front.img.DrawImage(k.white, o)
		shine.img.DrawImage(k.white, o)
	}
}
