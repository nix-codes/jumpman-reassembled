package modernsound

import (
	"math"

	"jumpman/internal/game"
)

// What's heard outside Jumpman's levels: on the title and its demo level, in the
// menu, and after a game.

// isScreen reports whether one of those shows, not a level.
func isScreen(g *game.Game) bool {
	p := g.Page()
	return g.Scene() != nil || g.Winning() != nil || g.Over() != nil ||
		p != nil && (p.Kind == game.GameMenuPage || p.Kind == game.PlayersPage)
}

// The areas of the melting's noise and of its rate.
const (
	jmMelt     = 8
	jmMeltRate = 9
)

// watchScreen is watch there: tunes, the demo's jumps, fall and shots, which
// sound as on the levels, and the melting. There's no drone.
func (w *jmWatcher) watchScreen(g *game.Game, now, was []playing) cue {
	c := cue{PlayerPan: pan(float64(g.Jumpman.X) + 5)}
	c.BulletPan = c.PlayerPan
	w.bombs, w.left, w.jumping, w.late, w.dot, w.dots = 0, 0, false, nil, nil, nil
	if o := g.Over(); o != nil && o.Melt != nil {
		if now[jmMelt].song != 0 && now[jmMeltRate].song != 0 {
			c.Melt = melt{frequency(now[jmMeltRate].tone & 0x3FF), math.Pow(10, -float64(now[jmMelt].tone>>12)/10)}
		}
		c.Covered = true
		w.setTune(&c, "", 0)
		return c
	}
	tune, at := "", 0
	for i, p := range now {
		if p.song == 0 {
			continue
		}
		song, ok := w.songs[p.song]
		switch {
		case !ok: // the original's, for as long as it lasts
			w.tune, w.chord = "", nil
			return cue{}
		case song.Hit == 0:
			tune, at = song.Name, max(at, p.frames(g.Sounds[p.song-1].Notes))
			c.play(song, p, was[i])
		case song.Hit == jmHum:
			c.Hum = true
		case song.Part == 0 && (p.song != was[i].song || p.next < was[i].next):
			c.Hits = append(c.Hits, hit{Kind: song.Hit, Pan: c.PlayerPan})
		}
	}
	c.Covered = true
	w.setTune(&c, tune, at)
	return c
}

// hum is what carries him in the demo: the original's low rush of noise, steady,
// and an engine's hum in it that beats slowly.
type hum struct {
	on              bool
	level           smooth
	rush, low, soft filter
	one, two, three osc
	beat            osc
}

func (h *hum) next(n noise) float64 {
	h.level.to, h.level.rate = 0, dt/0.1
	if h.on {
		h.level.to, h.level.rate = 1, dt/0.03
	}
	level := h.level.next()
	if level == 0 {
		return 0
	}
	v := n.next()
	x := h.rush.bandpass(v, 420+60*h.beat.sine(1.7), 0.8)*0.9 + h.low.lowpass(v, 200, 0.7)*0.7
	x += h.soft.lowpass(h.one.saw(65.4)+h.two.saw(65.9)+0.6*h.three.saw(98.2), 420, 1.1) * 0.22
	return x * level
}

// jmWarble is the original's eight notes, high and low by turns.
func (b *band) jmWarble(pan float64) {
	notes := []float64{5327, 888, 2868, 1026, 1998, 1229, 1512, 5327}
	pitch := glide{at: notes[0], k: over(0.0015)}
	var one, two osc
	var soft filter
	b.play(0.24, pan, 0.4, 33.0/60, func(t float64) float64 {
		pitch.to = stepped(t, 4, notes)
		f := pitch.next()
		into := math.Mod(t, 4.0/60)
		return soft.lowpass(one.saw(f)+0.7*two.saw(f*1.006), min(11000, 900+f*1.8), 1.0) * (0.7 + 0.3*math.Exp(-into/0.02)) *
			min(1, t/0.002) * max(0, min(1, (33-t*60)/2)) * 0.6
	})
}

// melt is the melting's noise on a frame, as the original's.
type melt struct{ Freq, Level float64 }

// melting is the screen melting: noise whose pitch and loudness are the
// original's, another each frame, with a rumble and a sizzle about it.
type melting struct {
	level, cut         glide
	rough, low, sizzle [2]filter
	deep               osc
}

// at takes in a frame: the noise's rate in Hz and its level, 0 for none.
func (m *melting) at(freq, level float64) {
	m.level.k, m.cut.k = over(0.004), over(0.002)
	if m.level.to = level; level > 0 {
		m.cut.to = min(9000, max(160, freq*0.5))
	}
}

func (m *melting) next(n noise) (left, right float64) {
	level := m.level.next()
	if m.level.to == 0 && level < 0.0005 {
		return 0, 0
	}
	cut := m.cut.next()
	deep := m.deep.saw(41) * 0.10
	side := func(i int) float64 {
		v := n.next()
		return math.Tanh(1.5*(m.rough[i].lowpass(v, cut, 1.6)*0.8+m.low[i].lowpass(v, 130, 0.8)*1.3))*0.7 + m.sizzle[i].highpass(v, 5000, 0.7)*0.10*level + deep
	}
	return side(0) * level, side(1) * level
}
