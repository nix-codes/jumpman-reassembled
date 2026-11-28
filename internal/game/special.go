package game

// The levels' own routines keep their state in 12 bytes of RAM they all
// share, SPECIAL_STATE, each level laying it out its own way. The port
// gives each level (and the ending) a type for its state, with named
// fields, and the layout in its pack and unpack methods.
//
// The original never clears those bytes: a level starts with what the
// one before left there, and some levels read it before writing it (level
// 2's fires start their animation from it, level 6's shove can read
// speeds no bar has set). So the port does the same: the first time a
// level's routines use their state, it's unpacked from the bytes the
// state in use until then packs into (specialState).

// specialSize is SPECIAL_STATE's size.
const specialSize = 12

// levelState is a level's state, laid out in SPECIAL_STATE. pack writes
// the bytes it owns and leaves the others; unpack reads them.
type levelState interface {
	pack(b *[specialSize]byte)
	unpack(b *[specialSize]byte)
}

// specialBytes is SPECIAL_STATE as the original holds it: the bytes left
// when the state in use took over, with its own packed in.
func (g *Game) specialBytes() [specialSize]byte {
	b := g.specialLeft
	if g.special != nil {
		g.special.pack(&b)
	}
	return b
}

// clearSpecial empties SPECIAL_STATE, as the original never does: what
// comes next starts clean, not from what the state in use leaves.
func (g *Game) clearSpecial() {
	g.special, g.specialLeft = nil, [specialSize]byte{}
}

// specialState is the state of type S, which takes over SPECIAL_STATE
// from whatever state was using it, as it was left.
func specialState[S any, P interface {
	*S
	levelState
}](g *Game) P {
	if s, ok := g.special.(P); ok {
		return s
	}
	g.specialLeft = g.specialBytes()
	s := P(new(S))
	s.unpack(&g.specialLeft)
	g.special = s
	return s
}

// animStep is an animation's step: the pattern offset of a sprite's
// frame, 0, 4, 8 or 12.
type animStep byte

// beforeFirst is the step NEXT_ANIM_STEP takes to the first frame.
const beforeFirst animStep = 0xFC

// NEXT_ANIM_STEP: steps through 0, 4, 8, 12, and returns the new step.
func (s *animStep) next() byte {
	*s += 4
	if *s >= 0x10 {
		*s = 0
	}
	return byte(*s)
}

// phase flips between 0 and $FF on alternate ticks.
type phase byte

// PHASE_RESET: the phase to 0.
func (p *phase) reset() { *p = 0 }

// PHASE_TOGGLE: flips the phase between 0 and $FF, and reports whether
// it is now $FF.
func (p *phase) toggle() bool {
	*p ^= 0xFF
	return *p != 0
}
