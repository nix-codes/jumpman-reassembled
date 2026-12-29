package modernsound

import "math"

// The chip's effects. Their notes are the original's (data.Sounds), or what
// its sound chip's sweeps come to.

// notes is notes, each frames long.
func notes(w wave, frames int, vol float64, hz ...float64) []tick {
	var ts []tick
	for _, n := range hz {
		ts = append(ts, tick{Wave: w, Hz: n, Frames: frames, Vol: vol})
	}
	return ts
}

// sweep is a frame of each pitch from from to to, as loud as fade leaves it.
func sweep(w wave, frames int, from, to, vol, fade float64) []tick {
	var ts []tick
	for i := range frames {
		at := float64(i) / float64(max(1, frames-1))
		ts = append(ts, tick{Wave: w, Hz: from * math.Pow(to/from, at), Frames: 1, Vol: vol * (1 - fade*at)})
	}
	return ts
}

// periods is a sweep as the original's chip has them: its period goes from
// from to to in even steps.
func periods(w wave, frames int, from, to, vol float64) []tick {
	var ts []tick
	for i := range frames {
		at := float64(i) / float64(frames-1)
		ts = append(ts, tick{Wave: w, Hz: 1 / (1/from + (1/to-1/from)*at), Frames: 1, Vol: vol})
	}
	return ts
}

func join(parts ...[]tick) (all []tick) {
	for _, p := range parts {
		all = append(all, p...)
	}
	return all
}

// effect plays a score. The same effect still going on is let go.
func (c *chip) effect(kind int, level, pan float64, score []tick) *chipVoice {
	for _, s := range c.shots {
		if s.kind == kind && s.age > 0 { // not another voice of this one
			s.gate, s.ins.Release = false, 0.004
		}
	}
	v := &chipVoice{ins: c.style.Effect, kind: kind, score: score, home: pan, pan: glide{at: pan, to: pan, k: over(0.02)},
		vol: glide{at: score[0].Vol, k: over(0.002)}}
	v.ins.Level *= level * c.style.EffectVol
	v.strike()
	c.shots = append(c.shots, v)
	return v
}

// hit starts an effect.
func (c *chip) hit(h hit) {
	switch h.Kind {
	case songWalk: // a click, every other one a little lower
		c.foot = !c.foot
		hz := 436.0
		if c.foot {
			hz *= 0.84
		}
		c.effect(h.Kind, 0.16, h.Pan, join(notes(hiss, 1, 0.5, 900), notes(pulse, 1, 1, hz), notes(pulse, 1, 0.7, hz/2)))
	case songClimb:
		c.foot = !c.foot
		hz := 218.0
		if c.foot {
			hz *= 1.122
		}
		c.effect(h.Kind, 0.11, h.Pan, join(notes(saw, 1, 1, hz*4), notes(saw, 2, 0.8, hz)))
	case songJump:
		v := c.effect(h.Kind, 0.21, h.Pan, notes(saw, 4, 1, 440, 559, 665, 887, 665, 559, 440))
		v.ins.Sustain = 0.8
	case landing:
		c.effect(h.Kind, 0.32, h.Pan, join(notes(hiss, 1, 0.5, 500), sweep(triangle, 4, 190, 60, 1, 0.5)))
	case songBounce:
		v := c.effect(h.Kind, 0.28, h.Pan, notes(saw, 2, 1, 1775, 880, 1491, 261, 1256, 311, 1055, 370, 880, 440))
		v.ins.Sustain = 0.6
		c.effect(h.Kind, 0.36, h.Pan, join(notes(hiss, 2, 0.6, 700), sweep(triangle, 7, 180, 50, 1, 0.8)))
	case songDeath:
		c.effect(h.Kind, 0.42, h.Pan, sweep(hiss, 28, 1400, 90, 0.8, 0.95))
		c.effect(h.Kind, 0.40, h.Pan, sweep(saw, 22, 330, 36, 1, 0.8))
	case songBomb:
		// The trill, from an octave down up to where the original has it, as
		// the bombs are taken; and a drum.
		up := math.Exp2(float64(bellFor(h.Calm)-bells[0])/12 - 1)
		hi, lo := 1775*up, 1331*up
		v := c.effect(h.Kind, 0.30, h.Pan, join(notes(saw, 3, 1, hi, lo, hi, lo, hi, lo), notes(saw, 3, 0.7, hi, lo), notes(saw, 3, 0.4, hi, lo), notes(saw, 3, 0.2, hi, lo)))
		v.ins.Sustain = 0.8
		c.effect(h.Kind, 0.55, h.Pan*0.4, join(notes(hiss, 1, 0.8, 1500), sweep(triangle, 11, 260, 42, 1, 0.8)))
	case songBullet:
		v := c.effect(h.Kind, 0.44, h.Pan, join(notes(hiss, 1, 1, 3000), sweep(saw, 12, 2400, 90, 1, 0.6)))
		v.ins.Sustain = 0.8
		by := c.effect(h.Kind, 0.20, h.Pan, join(notes(hiss, 3, 0.2, 1700), sweep(hiss, 36, 1700, 350, 0.9, 1)))
		by.follow = true
		by.ins.Sustain = 1
	case songAppear: // an octave up in a second, two octaves at once
		ts := periods(saw, 60, 466, 932, 1)
		for i := range ts {
			if i/2%2 == 1 {
				ts[i].Hz /= 2
			}
			ts[i].Vol = 0.35 + 0.65*float64(i)/60
		}
		v := c.effect(h.Kind, 0.17, h.Pan, join(ts, notes(saw, 4, 1, 932), notes(saw, 4, 0.4, 932)))
		v.ins.Sustain = 0.9
	case songStone:
		c.effect(h.Kind, 0.18, h.Pan, join(notes(hiss, 1, 1, 2796), notes(pulse, 1, 0.8, 699), sweep(triangle, 3, 300, 150, 0.9, 0.5)))
	case songTeleport: // it crosses over as it rises
		ts := periods(saw, 30, 621, 1864, 1)
		for i := range ts {
			ts[i].Pan = (h.From - h.Pan) * (1 - float64(i)/29)
			if i%2 == 1 {
				ts[i].Hz /= 2
			}
		}
		v := c.effect(h.Kind, 0.27, h.Pan, join(ts, notes(saw, 3, 0.8, 1864, 932), notes(saw, 3, 0.3, 1864, 932)))
		v.pan.at, v.ins.Sustain = h.From, 0.9
	case songChaser: // a chirp, every other one lower
		c.claw = !c.claw
		up := 1.0
		if c.claw {
			up = 0.84
		}
		c.effect(h.Kind, 0.21, h.Pan, join(notes(hiss, 1, 0.4, 1200), periods(pulse, 8, 508*up, 930*up, 1)))
	case songBonusTick:
		c.effect(h.Kind, 0.10, 0, notes(pulse, 2, 1, 1331))
	case songLifeBonus:
		c.effect(h.Kind, 0.20, 0, notes(saw, 3, 1, 440, 880, 1775))
	case songExtraLife:
		v := c.effect(h.Kind, 0.26, 0, notes(saw, 4, 1, 3608, 1775, 880, 440, 220, 110, 220, 440, 880, 1775))
		v.ins.Sustain = 0.8
	}
}
