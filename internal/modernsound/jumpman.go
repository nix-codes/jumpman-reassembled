package modernsound

import (
	"math"
	"reflect"

	"jumpman/internal/cartridge"
	"jumpman/internal/game"
	"jumpman/internal/screen"
	"jumpman/internal/sound"
	"jumpman/internal/soundset"
)

// Jumpman's sounds (soundset.JM), on the ensemble, for the cartridges with
// cartridge.ModernJumpman: Jumpman. They keep the original's shapes, as Junior's do.
// Its songs are found by their notes in the game's table: which numbers they
// have there depends on the cartridge.

// isJumpman reports whether g's cartridge asks for them.
func isJumpman(g *game.Game) bool { return g.Cartridge.Modern == cartridge.ModernJumpman }

// The hits of Jumpman's own, after the numbers of Junior's songs.
const (
	jmWalk = 100 + iota
	jmClimb
	jmJump
	jmBomb
	jmTick
	jmExtraLife
	jmBullet
	jmThud
	jmFall
	jmAppear
	jmRobot   // level 2: robots set off
	jmExplode // level 3: a falling bomb explodes
	jmSqueak  // level 5: a vampire turns on him
	jmSaucer  // level 6: a saucer is hit
	jmRung    // level 7: a rung is put in its place
	jmGirder  // level 9: a piece of girder falls through another
	jmFlame   // level 10: a jump starts a fire
	jmScare   // level 11: a bomb takes fright and runs
	jmFork    // level 12: a robot takes a turning towards him
	jmHail    // level 13: a hailstone bounces
	jmSword   // level 14: he throws the sword
	jmDragon  // level 14: and it hits a dragon
	jmFlap    // level 17: birds rise
	jmSwoop   // level 17: one flies at him
	jmRoll    // level 18: a ball turns
	jmHome    // level 22: a flake homes in on him
	jmLeave   // level 22: one flies off
	jmFreeze  // level 22: one freezes him
	jmGunman  // level 26: a gunman is hit
	jmBleep   // level 27: a robot touches something: the first of its 8 bleeps
	jmDeath   = jmBleep + len(jmBleeps)
)

var jmHits = []struct {
	Name string
	Kind int
}{{"walk", jmWalk}, {"climb", jmClimb}, {"jump", jmJump}, {"bomb", jmBomb}, {"bonus-tick", jmTick}, {"extra-life", jmExtraLife},
	{"bullet", jmBullet}, {"thud", jmThud}, {"fall", jmFall},
	{"l02-robot", jmRobot}, {"l03-explode", jmExplode}, {"l05-turn", jmSqueak},
	{"l06-saucer-hit", jmSaucer}, {"l07-rung", jmRung}, {"l09-girder", jmGirder}, {"l10-flame", jmFlame}, {"l11-scare", jmScare},
	{"l12-branch", jmFork}, {"l13-bounce", jmHail}, {"l14-sword", jmSword}, // a dragon hit has the fall's
	{"l18-turn", jmRoll}, {"l22-homing", jmHome}, {"l22-fly-off", jmLeave}, {"l22-freeze", jmFreeze}, {"l26-hit", jmGunman},
	{"l27-bleep-1", jmBleep}, {"l27-bleep-2", jmBleep + 1}, {"l27-bleep-3", jmBleep + 2}, {"l27-bleep-4", jmBleep + 3},
	{"l27-bleep-5", jmBleep + 4}, {"l27-bleep-6", jmBleep + 5}, {"l27-bleep-7", jmBleep + 6}, {"l27-bleep-8", jmBleep + 7}}

// jmTune is one of its tunes: on the ensemble with chords, or on the analog
// synth, only its parts.
type jmTune struct {
	Chords []chord
	High   int     // which of its two parts is the melody
	Synth  []patch // if not nil, plays it, a patch for each part
	Beat   int     // and its beat in frames
}

// Chords in Jumpman's keys, voiced close to each other.
var (
	cMajor = []int{55, 60, 64, 67}
	cOpen  = []int{55, 60, 67}
	gMajor = []int{55, 59, 62, 67}
	gMinor = []int{55, 58, 62, 67}
	dMin   = []int{57, 62, 65, 69}
	fMaj   = []int{57, 60, 65, 69}
	fMin   = []int{56, 60, 65, 68}
	aFlat  = []int{56, 60, 63, 68}
	aFlatM = []int{56, 59, 63, 68}
	dFlat7 = []int{56, 59, 61, 65}
)

// heavy are the voices of the level's start and the death: dark and
// overdriven, the low one held.
var heavy = []patch{
	{Saws: []float64{1, 1.006, 0.5}, Levels: []float64{0.55, 0.45, 0.40}, Cut: 700, Key: 2.6, Env: 2.6, Decay: 0.13, Res: 1.7, Drive: 1.7,
		Sustain: 0.55, Fall: 0.12, Level: 0.26},
	{Saws: []float64{0.5, 0.5025, 1.003}, Levels: []float64{0.6, 0.55, 0.3}, Cut: 220, Key: 1.8, Env: 3.0, Decay: 0.16, Res: 2.0, Drive: 2.0,
		Sustain: 0.5, Fall: 0.15, Level: 0.33},
}

// wave are the title's: a bright, hard lead, a bass that hops in octaves, and
// the voice between them.
var wave = []patch{
	{Saws: []float64{1, 1.006, 2.004}, Levels: []float64{0.6, 0.5, 0.3}, Cut: 1900, Key: 3.2, Env: 1.8, Decay: 0.14, Res: 1.1, Drive: 1.6,
		Sustain: 0.6, Fall: 0.16, Level: 0.27},
	{Saws: []float64{0.5, 0.503, 1}, Levels: []float64{0.6, 0.5, 0.3}, Cut: 420, Key: 1.8, Env: 3.0, Decay: 0.055, Res: 1.9, Drive: 1.8,
		Sustain: 0.3, Fall: 0.07, Level: 0.40, Bounce: 8},
	{Saws: []float64{1, 1.008}, Levels: []float64{0.55, 0.5}, Cut: 900, Key: 2.2, Env: 2.2, Decay: 0.07, Res: 1.2, Drive: 1.3,
		Sustain: 0.35, Fall: 0.10, Level: 0.17},
}

// pluck is the menu's few short notes.
var pluck = []patch{{Saws: []float64{1, 1.005, 2}, Levels: []float64{0.6, 0.45, 0.2}, Cut: 1300, Key: 2.5, Env: 2.2, Decay: 0.05, Res: 1.2, Drive: 1.4,
	Sustain: 0.5, Fall: 0.05, Level: 0.4}}

var jmTunes = map[string]jmTune{
	"title":       {Synth: wave, Beat: 32},
	"menu":        {Synth: pluck, Beat: 32},
	"variant":     {Synth: pluck, Beat: 32},
	"level-start": {Synth: heavy, Beat: 24},
	"death":       {Synth: heavy, Beat: 32},
	"level-end-1": {Chords: []chord{
		{32, 36, cOpen, 1}, {72, 36, cOpen, 0.6}, {112, 36, cOpen, 0.7}, {152, 41, fMaj, 1}, {172, 0, nil, 0}}},
	"level-end-2": {High: 1, Chords: []chord{
		{32, 36, cOpen, 1}, {112, 36, cOpen, 0.6}, {192, 36, cOpen, 0.9}, {272, 36, cOpen, 0.7}, {332, 36, cMajor, 1}, {352, 0, nil, 0}}},
	"level-end-3": {Chords: []chord{
		{32, 36, cMajor, 1}, {82, 36, cMajor, 0.6}, {152, 41, fMaj, 0.8}, {232, 36, cMajor, 0.5}, {240, 43, gMajor, 0.6}, {260, 36, cMajor, 1}, {292, 0, nil, 0}}},
	"level-end-4": {High: 1, Chords: []chord{
		{32, 36, cMajor, 1}, {80, 36, cMajor, 0.6}, {144, 43, gMinor, 0.6}, {160, 43, gMajor, 0.7}, {208, 38, dMin, 0.7}, {240, 43, gMajor, 0.7}, {288, 36, cMajor, 1}, {400, 0, nil, 0}}},
	"level-end-5": {High: 1, Chords: []chord{
		{32, 36, cMajor, 1}, {96, 38, dMin, 0.7}, {160, 36, cMajor, 0.6}, {192, 43, gMajor, 0.6}, {224, 36, cMajor, 1}, {288, 0, nil, 0}}},
	"level-end-6": {Chords: []chord{
		{32, 41, fMin, 1}, {64, 41, fMin, 0.6}, {112, 44, aFlat, 0.7}, {185, 37, dFlat7, 0.8}, {233, 44, aFlatM, 0.6}, {292, 41, fMin, 1}, {364, 0, nil, 0}}},
}

// inTune is the note nearest to freq: the Atari's are up to a seventh of a
// semitone off, which against chords is sour.
func inTune(freq float64) float64 {
	return 440 * math.Exp2(math.Round(12*math.Log2(freq/440))/12)
}

// jmSong is which of its sounds a song is, and which part of it.
type jmSong struct {
	Name string
	Part int
	Hit  int // 0 for a tune
}

// jmWatcher finds what's to be heard in a game of Jumpman.
type jmWatcher struct {
	songs   map[int]jmSong // the game's, by their numbers
	was     []playing
	tune    string // the tune playing, "" for none
	chord   *chord // and its chord
	bombs   int    // the level's
	left    int    // and how many were left
	jumping bool
	bullet  int     // the last one fired, or level 4's block
	foes    []jmFoe // the level's hazards' sprites
	bombPan float64 // where the bomb is that whistles
	late    []hit   // those to be heard on the next frame, when the sprites show where
	dot     *dot    // the last one fired, on a level with the Atari's bullets
	dots    []dot   // where they all were the frame before
	over    bool    // the game is, or it's won: from the first sound of that until a level starts
}

func newJMWatcher(g *game.Game) *jmWatcher {
	w := &jmWatcher{songs: map[int]jmSong{}}
	find := func(name string, hit int) {
		for part, song := range soundset.JMSound(name) {
			for i, s := range g.Sounds { // the first not taken yet: some are alike, as the steps' and the climbing's, and are there in jmHits' order
				if _, taken := w.songs[i+1]; !taken && len(s.Notes) > 1 && reflect.DeepEqual(s.Notes, song.Notes) {
					w.songs[i+1] = jmSong{name, part, hit}
					break
				}
			}
		}
	}
	for name := range jmTunes { // no two are alike
		find(name, 0)
	}
	for _, h := range jmHits {
		find(h.Name, h.Kind)
	}
	w.findHiss(g)
	return w
}

// jmTone is the area of the tone at his height as he falls, and as he appears.
const jmTone = 11

func (w *jmWatcher) watch(g *game.Game) cue {
	var c cue
	now := areas(g)
	was := w.was
	w.was = now
	if len(was) != len(now) {
		was = make([]playing, len(now))
	}
	if isTitle(g) {
		return w.watchTitle(g, now, was)
	}
	s := &g.Screen
	c.Covered = g.Level >= 1 && int(g.Level) <= len(g.Cartridge.Levels) && s.On && s.Mode == screen.Play && !s.UseTextNames
	for i, p := range now {
		song, ok := w.songs[p.song]
		if p.song != 0 && i != jmTone && i != jmWhistle && !ok && !(i == jmDraws && isDrawn(g)) {
			w.over = true
		}
		if song.Name == "level-start" {
			w.over = false
		}
	}
	c.Covered = c.Covered && !w.over
	if !c.Covered {
		w.tune, w.chord, w.jumping, w.bombs, w.left = "", nil, false, 0, 0
		w.late, w.dot, w.dots = nil, nil, nil
		return c
	}
	if left := int(g.BombsLeft); left != w.left {
		if left > w.left {
			w.bombs = left
		}
		w.left = left
	}
	if w.bombs > 0 {
		c.Calm = 1 - float64(w.left)/float64(w.bombs)
	}
	c.Drone, c.Key = true, 3 // it's in C
	c.PlayerPan = pan(float64(g.Jumpman.X) + 5)
	w.watchFoes(g)
	for _, h := range w.late {
		h.Pan = w.place(g, h)
		c.Hits = append(c.Hits, h)
	}
	w.late = nil
	w.dot.follow(g)
	hit := func(kind int) { c.Hits = append(c.Hits, hit{Kind: kind, Pan: c.PlayerPan, Calm: c.Calm}) }

	tune, at := "", 0
	falls := now[jmTone].song != 0 && now[jmTone].song != was[jmTone].song // he starts to, if it's not the appearing's
	for i, p := range now {
		if p.song == 0 {
			continue
		}
		notes := g.Sounds[p.song-1].Notes
		started := p.song != was[i].song || p.next < was[i].next
		if i == jmTone {
			if notes[0].Kind != sound.FreqSwept {
				c.Fall = frequency(p.tone)
			} else if started {
				hit(jmAppear)
			}
			continue
		}
		if isDrawn(g) && (i == jmWhistle || i == jmDraws) { // its second screen is drawn
			c.Draw[min(1, i-jmDraws)] = frequency(p.tone)
			continue
		}
		if i == jmWhistle {
			c.BombSpins = has(g, saucers)
			if b := w.whistling(c.BombSpins); b >= 0 {
				w.bombPan = w.foePan(b)
			}
			c.Bomb, c.BombPan = frequency(p.tone), w.bombPan
			continue
		}
		song := w.songs[p.song]
		if song.Hit == 0 {
			tune, at = song.Name, max(at, p.frames(notes))
			c.play(song, p, was[i])
			if started && song.Name == "death" && song.Part == 0 {
				hit(jmDeath)
			}
		} else if started && song.Part == 0 {
			kind := song.Hit
			if kind == jmFall && has(g, dragons) && !falls {
				kind = jmDragon
			}
			hit(kind)
			if isLate(g, kind) {
				last := len(c.Hits) - 1
				w.late = append(w.late, c.Hits[last])
				c.Hits = c.Hits[:last]
				continue
			}
			where := &c.Hits[len(c.Hits)-1].Pan
			switch kind {
			case jmBleep, jmBleep + 1, jmBleep + 2, jmBleep + 3, jmBleep + 4, jmBleep + 5, jmBleep + 6, jmBleep + 7:
				*where = w.meeting(g)
			case jmBullet:
				if g.Bullets.Count() > 0 {
					w.bullet = firing(g)
				} else {
					w.bullet = w.facing(g)
				}
				*where = w.bulletPan(g)
			case jmRobot:
				*where = w.setOff()
			case jmExplode:
				*where = w.exploding()
			case jmSqueak:
				*where = w.foePan(w.facing(g))
			case jmGirder:
				*where = w.foePan(0)
			case jmSword:
				w.bullet = len(w.foes) - 1
			case jmDragon:
				*where = w.foePan(len(w.foes) - 1) // where the sword is
			}
		}
	}
	if c.Fall > 0 {
		c.Bomb = 0 // his own fall's is on the same channel, over it
	}
	c.BulletPan = w.bulletPan(g)
	w.dots = w.dots[:0]
	for _, d := range g.Screen.Dots {
		w.dots = append(w.dots, dot{d.X, d.Y})
	}
	w.setTune(&c, tune, at)
	jumping := g.Jumpman.Jump.Dir != 0
	if w.jumping && !jumping && !g.Jumpman.Fall.Falling && !g.Jumpman.Atari.Dead {
		hit(landing)
	}
	w.jumping = jumping
	return c
}

// play puts what p plays of a tune's song in its part.
func (c *cue) play(song jmSong, p, was playing) {
	if freq := frequency(p.tone); freq > 0 {
		c.Parts[song.Part^jmTunes[song.Name].High] = part{inTune(freq), p.song != was.song || p.next != was.next}
	}
}

// isTitle reports whether the title shows, its demo level included, or the
// menu: not what follows a game, whose sounds are the original's.
func isTitle(g *game.Game) bool {
	p := g.Page()
	return g.Scene() != nil || p != nil && (p.Kind == game.GameMenuPage || p.Kind == game.PlayersPage)
}

// watchTitle is watch on those screens: tunes, and the demo's jumps, fall and
// shots, which sound as on the levels. A sound that's none of those, the demo's
// hum and warble, is the original's, as all is for as long as it lasts.
func (w *jmWatcher) watchTitle(g *game.Game, now, was []playing) cue {
	c := cue{PlayerPan: pan(float64(g.Jumpman.X) + 5)}
	c.BulletPan = c.PlayerPan
	w.over = true // no level has started
	w.bombs, w.left, w.jumping, w.late, w.dot, w.dots = 0, 0, false, nil, nil, nil
	tune, at := "", 0
	for i, p := range now {
		if p.song == 0 {
			continue
		}
		song, ok := w.songs[p.song]
		switch {
		case !ok:
			w.tune, w.chord = "", nil
			return cue{}
		case song.Hit == 0:
			tune, at = song.Name, max(at, p.frames(g.Sounds[p.song-1].Notes))
			c.play(song, p, was[i])
		case song.Part == 0 && (p.song != was[i].song || p.next < was[i].next):
			c.Hits = append(c.Hits, hit{Kind: song.Hit, Pan: c.PlayerPan})
		}
	}
	c.Covered = true
	w.setTune(&c, tune, at)
	return c
}

// bulletPan is where the last one fired is heard: a bullet, or a block on a
// level that has those instead.
func (w *jmWatcher) bulletPan(g *game.Game) float64 {
	if g.Bullets.Count() > 0 {
		return bulletPan(g, w.bullet)
	}
	if w.dot != nil {
		return w.dot.pan()
	}
	return w.foePan(w.bullet)
}

// setTune puts what a tune needs besides its notes in c.
func (w *jmWatcher) setTune(c *cue, tune string, at int) {
	if tune != w.tune {
		w.tune, w.chord = tune, nil
	}
	if tune == "" {
		return
	}
	t := jmTunes[tune]
	if t.Synth != nil {
		c.Synth, c.At, c.Drone = t.Synth, at*32/t.Beat, false // the synth's beat is 32 frames
		return
	}
	var now *chord
	for i := range t.Chords {
		if t.Chords[i].At <= at {
			now = &t.Chords[i]
		}
	}
	if now != w.chord {
		w.chord, c.Chord = now, now
	}
}

// jumpman starts one of Jumpman's effects, if h is one.
func (b *band) jumpman(h hit) bool {
	switch h.Kind {
	case jmWalk, jmClimb: // the original's are the same faint tick
		b.step(h.Pan)
		s := b.shots[len(b.shots)-1]
		s.left, s.right = s.left*0.6, s.right*0.6
	case jmJump:
		b.jmJump(h.Pan)
	case jmBomb:
		b.jmBomb(h.Pan, h.Calm)
	case jmTick:
		b.bell(0.30, 0, midi(84), 0.05, 0.3)
	case jmExtraLife:
		b.jmExtraLife()
	case jmBullet:
		b.jmBullet(h.Pan)
	case jmThud: // a burst of noise, as loud as anything
		b.thud(0.50, h.Pan, 72, 0.09)
		b.clang(0.13, h.Pan, 0.8+0.1*b.noise.next())
	case jmFall:
		b.jmFall(h.Pan)
	case jmAppear:
		b.jmAppear(h.Pan)
	case jmRobot:
		b.jmRobot(h.Pan)
	case jmExplode:
		b.jmExplode(h.Pan)
	case jmSqueak:
		b.jmSqueak(h.Pan)
	case jmSaucer:
		b.jmSaucer(h.Pan)
	case jmRung:
		b.jmRung(h.Pan)
	case jmGirder:
		b.jmGirder(h.Pan)
	case jmFlame:
		b.jmFlame(h.Pan)
	case jmScare:
		b.jmScare(h.Pan)
	case jmFork:
		b.jmFork(h.Pan)
	case jmHail:
		b.jmHail(h.Pan)
	case jmSword:
		b.jmSword(h.Pan)
	case jmDragon:
		b.jmDragon(h.Pan)
	case jmFlap:
		b.jmFlap(h.Pan)
	case jmSwoop:
		b.jmSwoop(h.Pan)
	case jmRoll:
		b.jmRoll(h.Pan)
	case jmHome:
		b.jmHome(h.Pan)
	case jmLeave:
		b.jmLeave(h.Pan)
	case jmFreeze:
		b.jmFreeze(h.Pan)
	case jmGunman:
		b.jmGunman(h.Pan)
	case jmDeath:
		b.hit(hit{Kind: songDeath, Pan: h.Pan})
	default:
		if h.Kind < jmBleep || h.Kind >= jmDeath {
			return false
		}
		b.jmBleep(h.Pan, jmBleeps[h.Kind-jmBleep])
	}
	return true
}

// jmJump is the original's seven notes, up an octave and down, C to C, with
// the thrusters behind them.
func (b *band) jmJump(pan float64) {
	var air, soft, clear filter
	var a, c, one, two osc
	notes := []float64{midi(60), midi(64), midi(67), midi(72), midi(67), midi(64), midi(60)}
	pitch := glide{at: notes[0], k: over(0.002)}
	b.play(0.50, pan, 0.18, 0.55, func(t float64) float64 {
		arc := math.Sin(math.Pi * min(1, t/0.47))
		puff := air.bandpass(b.noise.next(), 420+1400*arc, 0.9) * strike(t, 0.015, 0.14)
		f := midi(48) * (1 + arc)
		v := puff*0.9 + soft.lowpass(a.saw(f)+c.saw(f*1.006), 450+800*arc, 0.8)*0.20*strike(t, 0.02, 0.20)
		pitch.to = stepped(t, 4, notes)
		n := pitch.next()
		into := math.Mod(t, 4.0/60)
		return v*0.6 + clear.lowpass(0.5*one.saw(n)+0.4*two.saw(n*1.005), 700+n*2.4+1500*math.Exp(-into/0.02), 0.9)*
			(0.75+0.25*math.Exp(-into/0.03))*min(1, t/0.002)*max(0, min(1, (28.0/60-t)/0.01))*0.55
	})
}

// jmBomb is a bomb taken: a deep pulse, the original's trill, and a bell
// higher up for each.
func (b *band) jmBomb(pan, calm float64) {
	b.duck(0.35)
	var low, one, two osc
	var air, soft filter
	b.play(0.55, pan*0.4, 0.10, 1.1, func(t float64) float64 {
		return math.Tanh(1.6*low.sine(44+80*math.Exp(-t/0.045))) * strike(t, 0.003, 0.22) * 0.8
	})
	b.play(0.22, pan, 0.4, 0.5, func(t float64) float64 {
		return air.bandpass(b.noise.next(), 3200*math.Exp(-t/0.16)+250, 1.4) * strike(t, 0.004, 0.10)
	})
	trill := []float64{midi(84), midi(79), midi(84), midi(79), midi(84), midi(79), midi(84), midi(79)}
	b.play(0.36, pan, 0.35, 24.5/60, func(t float64) float64 {
		f := stepped(t, 3, trill)
		return soft.lowpass(one.saw(f)+0.7*two.saw(f*1.006), 3000, 0.9) * min(1, t/0.002) * (1 - 1.2*t) * 0.6
	})
	scale := []int{67, 72, 74, 76, 79, 84}
	n := scale[min(int(calm*float64(len(scale))), len(scale)-1)]
	b.bell(0.17, pan, midi(n), 0.55, 0.8)
	b.later(0.07, func() { b.bell(0.13, -pan*0.6, midi(n+7), 0.7, 0.9) })
	b.later(0.14, func() { b.bell(0.09, pan*0.3, midi(n+12), 0.9, 1.0) })
}

// jmExtraLife tumbles down from very high, two steps down and one up.
func (b *band) jmExtraLife() {
	notes := []float64{5327, 1998, 2868, 1512, 1998, 1229, 1512, 1026}
	for i, hz := range notes {
		b.later(float64(i)*2/60, func() {
			side, ring := float64(i%2)-0.5, 0.22
			if i == len(notes)-1 {
				hz, ring = midi(84), 0.8
			}
			if hz < 2000 {
				b.bell(0.18, side, hz, ring, 0.7)
			}
			var one, two osc
			var soft filter
			b.play(0.32, side*0.5, 0.35, ring, func(t float64) float64 {
				return soft.lowpass(one.saw(hz)+0.7*two.saw(hz*1.006), min(9000, 600+hz*2.4), 0.9) * strike(t, 0.002, ring/4) * 0.6
			})
		})
	}
}

// jmBullet is a shot: loudest as it starts, and dying down for half a second
// as it goes by.
func (b *band) jmBullet(pan float64) {
	b.duck(0.5)
	var crack, zapped, roar, body, by filter
	var zap osc
	b.play(0.62, pan, 0.35, 0.4, func(t float64) float64 {
		return crack.highpass(b.noise.next(), 900, 0.7)*strike(t, 0.0003, 0.014)*0.9 +
			zapped.lowpass(zap.saw(100+1400*math.Exp(-t/0.030)), 2600, 0.9)*strike(t, 0.001, 0.055)*0.65
	})
	s := b.play(1.1, pan, 0.28, 34.0/60, func(t float64) float64 {
		n := b.noise.next()
		return (roar.bandpass(n, 900-700*t, 0.8)*0.8 + body.lowpass(n, 260, 0.7)*0.8 + by.bandpass(n, 2600-2400*t, 2)*0.35) *
			min(1, t/0.004) * math.Exp(-t/0.20) * max(0, min(1, (34-t*60)/6))
	})
	s.follow = true
}

// jmFall is him losing his footing: a loud rattle, from one pitch to another
// and back every two frames, for as long as the original's.
func (b *band) jmFall(pan float64) {
	b.duck(0.4)
	var rough, body filter
	var low osc
	b.play(0.95, pan, 0.22, 24.0/60, func(t float64) float64 {
		n, cut, hz := b.noise.next(), 1700.0, 98.0
		if int(t*60)/2%2 == 1 {
			cut, hz = 750, 65.4
		}
		return (rough.bandpass(n, cut, 1.1)*0.75 + body.lowpass(low.saw(hz), 520, 1)*0.42) *
			min(1, t/0.002) * (1 - 0.9*t) * max(0, min(1, (24-t*60)/3))
	})
}

// jmAppear is him set down: the original's tone, from as high as can be heard
// down to his feet, a shimmer going down with it, and his boots on the girder.
func (b *band) jmAppear(pan float64) {
	const frames = 43
	var one, two, wobble osc
	var o [3]osc
	var soft, air filter
	b.play(0.40, pan, 0.45, (frames+2.0)/60, func(t float64) float64 {
		// The period grows evenly.
		f := min(9000, 3579545.0/32/(7+21*min(frames, t*60)))
		v := soft.lowpass(one.saw(f)+0.8*two.saw(f*1.006), 900+f*1.8, 1.0) * 0.36
		for i, m := range [3]float64{2, 3, 4} {
			v += o[i].sine(min(10000, f*m*(1+0.004*wobble.sine(9)))) * 0.13
		}
		v += air.bandpass(b.noise.next(), min(9000, 500+f*2), 2.5) * 0.45
		return v * min(1, t/0.01) * max(0, min(1, (frames+2-t*60)/3))
	})
	b.later(frames/60.0, func() {
		b.thud(0.30, pan, 65.4, 0.10)
		b.bell(0.13, pan, midi(72), 0.5, 0.9)
	})
}
