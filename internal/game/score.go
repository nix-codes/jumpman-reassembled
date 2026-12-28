package game

import (
	"jumpman/internal/cartridge"
	"jumpman/internal/data"
	"jumpman/internal/soundset"
)

// Scores and bonuses are BCD in the original: 6 digits for a score, 4 for
// the bonus, each adding up past its last digit lost. Here they are ints
// that wrap the same way.

const (
	scoreLimit = 1000000
	bonusLimit = 10000
)

// ADD_SCORE: adds points to the current player's score. Passing another
// multiple of 7,500, or of the cartridge's own number (cartridge.Lives),
// gives an extra life. (So does wrapping past 999,999, which changes the
// count of 7,500s too.)
func (g *Game) addScore(points int) {
	score, lifeEvery := &g.Players.Cur().Score, g.Cartridge.ExtraLifeEvery()
	before := *score / lifeEvery
	*score = (*score + points) % scoreLimit
	if n := *score / lifeEvery; n != before {
		if p := g.Players.Cur(); p.LifeGiven != 0 && n == p.LifeGiven {
			p.LifeGiven = 0
			return
		}
		g.extraLife()
	}
}

// takeScore takes points off the current player's score, down to 0. (Not in
// the original.) If that goes back past where they got an extra life, they
// don't get it again.
func (g *Game) takeScore(points int) {
	p, lifeEvery := g.Players.Cur(), g.Cartridge.ExtraLifeEvery()
	before := p.Score / lifeEvery
	p.Score = max(p.Score-points, 0)
	if p.Score/lifeEvery < before && p.LifeGiven == 0 {
		p.LifeGiven = before
	}
}

// ADD_BONUS: adds points to the bonus.
func (g *Game) addBonus(points int) { g.Bonus = (g.Bonus + points) % bonusLimit }

// EXTRA_LIFE: another life for the current player.
func (g *Game) extraLife() {
	g.play(soundset.ExtraLife)
	g.Players.Cur().Lives++
	g.drawLives()
}

// LOSE_LIFE: takes a life from the current player. It returns true when
// that was their last; otherwise it redraws the lives.
func (g *Game) loseLife() (last bool) {
	if g.InfiniteLives {
		return false
	}
	g.Players.Cur().Lives--
	if g.Players.Cur().Lives == 0 {
		return true
	}
	g.drawLives()
	return false
}

// Status panel positions.
const (
	livesPos     = 22*32 + 2
	speedPos     = 22*32 + 18
	levelNumPos  = 22*32 + 28
	scorePos     = 23*32 + 8
	playerNumPos = 23*32 + 18
	bonusPos     = 23*32 + 26
	lifeTile     = 0x60 // a little player, one per spare life
)

// DRAW_LIVES: a life tile for each of the current player's lives but the
// one in play, up to 12, or up to the cartridge's own number and a "+" for
// more, as the Atari 800 Jumpman (DrawStatusLine $4600: 6).
func (g *Game) drawLives() {
	lives := g.names()[livesPos : livesPos+cartridge.PanelLives]
	g.fill(lives, ' ')
	spare := g.Players.Cur().Lives - 1 // 255 with no lives: drawn as the most
	if spare == 0 {
		return
	}
	most, plus := g.Cartridge.LifeIcons()
	for i := range min(int(spare), most) {
		lives[i] = lifeTile
	}
	if plus && int(spare) > most {
		lives[most] = '+'
	}
}

// DRAW_PLAYER_NUM: the current player's number.
func (g *Game) drawPlayerNum() { g.putDigit(playerNumPos, g.Players.Current+1) }

// DRAW_SPEED: the current player's speed.
func (g *Game) drawSpeed() { g.putDigit(speedPos, g.Players.Cur().Speed) }

// DRAW_SCORE: the current player's score in the status panel.
func (g *Game) drawScore() { g.drawScoreAt(scorePos) }

// DRAW_SCORE_AT: the current player's score at pos.
func (g *Game) drawScoreAt(pos int) { g.drawNumber(pos, g.Players.Cur().Score, 6) }

// DRAW_BONUS: the bonus in the status panel.
func (g *Game) drawBonus() { g.drawNumber(bonusPos, g.Bonus, 4) }

// DRAW_LEVEL_NUM: the level in the status panel.
func (g *Game) drawLevelNum() { g.drawBCDA(levelNumPos, int(g.Level)) }

// DRAW_BCD_A: draws n (0-99) as two digits at pos. The original keeps n
// in SCRATCH2 while it draws it.
func (g *Game) drawBCDA(pos, n int) {
	g.Scratch2 = byte(n/10<<4 | n%10)
	g.drawNumber(pos, n, 2)
}

// DRAW_BCD: draws n as digits at pos, with leading zeros as spaces but
// the last digit always drawn.
func (g *Game) drawNumber(pos, n, digits int) {
	shown := false
	for i := digits - 1; i >= 0; i-- {
		d := n / pow10(i) % 10
		if d != 0 || shown || i == 0 {
			g.putDigit(pos, byte(d))
			shown = true
		} else {
			g.putTile(pos, ' ')
		}
		pos++
	}
}

func pow10(n int) int {
	p := 1
	for range n {
		p *= 10
	}
	return p
}

// BONUS_TICK: every 256 frames of play: 100 off the bonus, while it has
// hundreds left.
func (g *Game) bonusTick() {
	if !g.Clock.BonusTick {
		return
	}
	g.Clock.BonusTick = false
	if g.Bonus < 100 {
		return
	}
	g.Bonus -= 100
	g.play(soundset.BonusTick)
	g.drawBonus()
}

// LIFE_BONUS: at the end of a level, after the bonus has gone to the
// score: 25 x LEVEL points for each life, one life at a time, counted up
// in the bonus field. With Rules.NoLifeBonus there's none, only what's left
// of the level's end tune.
func (g *Game) lifeBonus() {
	g.rules.letterBonus()
	if g.Cartridge.Rules.NoLifeBonus {
		for g.Sound.Playing() {
			g.waitFrames(1)
		}
		return
	}
	g.clearBonus()
	g.printTexts(data.LifeBonusText)
	for range g.Level {
		g.addBonus(25)
	}
	g.drawNumber(22*32+26, g.Bonus, 4) // after "JUMPMAN = "
	g.delay30()
	perLife := g.Bonus
	g.Bonus = 0
	lives := g.Players.Cur().Lives
	for {
		g.lifeBonusStep(perLife)
		if lives--; lives == 0 {
			break
		}
	}
}

// CLEAR_BONUS: the bonus to 0, redrawn.
func (g *Game) clearBonus() {
	g.Bonus = 0
	g.drawBonus()
}

// LIFE_BONUS_STEP: adds points to the score and the bonus, redraws both,
// and plays a note.
func (g *Game) lifeBonusStep(points int) {
	g.addScore(points)
	g.drawScore()
	g.addBonus(points)
	g.drawBonus()
	g.play(soundset.LifeBonus)
	g.delay30()
}
