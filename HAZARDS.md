# Writing a hazard

A hazard is something on a cartridge's level besides its map: birds,
fires, moving ladders. Each kind is Go code in `internal/hazard`,
registered by name, and a level file lists its hazards by kind, with
that kind's settings:

```json
"hazards": [{"kind": "birds", "count": 3}, {"kind": "wind"}]
```

This guide shows how to add a kind. Its example is `patrol`
(`internal/hazard/patrol.go`), a guard pacing between two points, which
is small enough to read in full.

Hazards run only on cartridges other than the built-in *Jumpman Junior*,
whose levels keep the original's own routines.

## Hazard or level setting?

A hazard adds something that moves, shows sprites, or reacts to the
player. Changes to the level's own rules are level settings instead,
fields of the level in the file and of `cartridge.Level`, run by the
game: `weave` (the bullets weave), `dark`, `hidden_bombs`,
`bombs_needed` (the level ends before all its bombs are taken), `spell`
(level 8's letters) and `touch_draws` (drawings made as bombs are
touched), `variants` (one level of several, chosen for all the
players by the lives left as the last turn on the level before ends), the shapes'
`curtain` (stamps that hide the level until the player goes by) and `hide`
(colours that the bombs hide in turn). Those need more of the game than a
hazard can reach. Add a setting the same way they were added, in `internal/cartridge/format.go`
and `internal/game/hazards.go`.

## Adding a kind

1. Write a file in `internal/hazard` with a type that implements
   `Hazard`, and any of the optional interfaces it needs.
2. Register it from an `init` function, with a function that reads its
   settings and returns a new hazard, or an error that says what's
   wrong.
3. Use it in a level file.
4. Test it (see [Testing](#testing)).

## The example: patrol

### Settings

```go
func init() {
	Register(Kind{Name: "patrol", New: newPatrol})
}

func newPatrol(settings []byte, _ Level) (Hazard, error) {
	var s struct {
		From   int  `json:"from"`
		To     int  `json:"to"`
		Y      int  `json:"y"`
		Speed  *int `json:"speed"`
		Colour *int `json:"colour"`
	}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	...
}
```

`New` gets the hazard's JSON object and the level (where its bombs are,
and its map, or its pixels for a level drawn in shapes: `hazard.Level`). `Decode` reads the object into a struct and
refuses fields the struct doesn't have, so a misspelt setting is an
error, not ignored. A pointer field tells a setting that's left out from
one set to 0, so it can have a default.

Check every setting, and say what's wrong in terms of the file:
`"speed" is 5: it should be 1-4`. The game adds the level and the
hazard's place in the list, so the person editing the file reads
`level 3 (MY LEVEL): hazard 2: patrol: "speed" is 5: it should be 1-4`.
`New` is called as the file is read, so a broken file is refused before
anything plays. A hazard that refers to bombs checks them with
`level.HasBomb` (see `fires.go`).

`New` is called more than once for each hazard in a file: as the file is
read (to check it, and to count its sprites and ask for ladders), and
again each time the level starts, for a fresh hazard. So it must only
read its settings and return a new value: no changes to anything outside
it, and the same settings must always give the same hazard. What
`Sprites()` says must follow from the settings alone, since the game
checks the 20 slots against the hazard made as the file is read.

### The interface

```go
type Hazard interface {
	Sprites() int
	Start(w World)
	Tick(w World)
	Draw(s []screen.Sprite)
	Touches(x, y byte) bool
}
```

- `Sprites` is how many sprites it shows. It must not change: the game
  gives the hazard that many slots.
- `Start` runs as the level starts, for each player's turn. The game
  makes the hazard afresh each time, but `Start` must still set all its
  state, so that it starts the same however the level is reached.
- `Tick` runs on each game-speed tick: how often depends on the speed
  the player chose. Movement goes here.
- `Draw` writes its sprites' attributes into `s`: position, pattern and
  colour, all of them, every time.
- `Touches` reports whether it kills the player at `x, y`. The `Hits`
  helper tests one sprite against a hitbox the way the original does.

The patrol's `Tick` moves it `speed` pixels towards the end it's heading
for and turns it there; `Touches` is `Hits` with its hitbox.

### Optional interfaces

A hazard implements these if it needs them:

| Interface | Method | Runs |
|---|---|---|
| `Restarter` | `Restart(w)` | after the player loses a life, as they start again |
| `DeadFramer` | `DeadFrame(w, phase)` | every frame from a death to the next life, the player `Lying`, `Appearing` or, on the last, `Alive`; and as a level with `atari_player` ends, while its tune plays (`Ended`) |
| `Waker` | `Wakes()` | after each `DeadFrame`, on a level with `atari_player` and bullets: whether it touched the dead player, which sets the bullets going too |
| `Framer` | `Frame(w)` | every frame of play (60 a second), whatever the speed: for animations |
| `LateFramer` | `LateFrame(w)` | at the end of every frame of play, after the player's move, on a level with `atari_player`; not in the frame a death begins |
| `BombToucher` | `BombTouched(w)` | when the player touches a bomb, before it's taken |
| `BombTaker` | `BombTaken(w, row, col)` | when the bomb at row, col is taken |
| `Jumper` | `Jumped(w)` | after the first step of any jump |
| `BombHolder` | `Bombs()` | as the level starts: bombs of its own, added to the bombs left, taken with `World.DefuseBomb`. A level drawn in pixels with one can have no `"bombs"` |
| `Ladder` | `LadderColumns()` | as the file is read: its sprites are ladders, climbed at these X positions |
| `Floor` | `Floor()` | every frame, after `Frame`, on a level with `atari_player` only: pictures that hold the player up as a girder does, and where the last frame showed them |
| `Carrier` | `Carry()`, `Column()` | every frame, after `Frame` and before the player's move, on a level with `atari_player` only: whether the player is on its moving ladder and how many clocks it takes them across, and the X they climb it at |
| `Pusher` | `Push(w)` | as the joystick is read (each tick unless jumping or falling, and as a jump lands): a direction to jump in instead, with fire, or 0 |
| `Freezer` | `Frozen()` | as the joystick is read, before `Pusher`s: whether the player is frozen, so that the joystick and fire do nothing; jumps, ropes, slopes and falls go on |
| `Shooter` | `Shoot(w, stick, fire)` | each tick, before the hazards' `Tick`s, whatever the player is doing: the joystick's direction and fire. While a level has one, fire never jumps |
| `Dotter` | `Dots()` | each frame drawn: dots to show besides the hazard's sprites, over the playfield and under the sprites, as the Atari's bullets are |
| `Opener` | `Opened()`, `OpensAfter()` | each frame of play: whether the level's second screen (`"second_screen"`) comes now; and as the file is read: how many bombs the player takes before it can. A level with a second screen has one, others none |
| `SideShooter` | `ShootsAside()` | never called: having it, fire with the joystick to a side doesn't jump, and is the hazard's (`World.Joystick`); with the stick up or let go it's the player's as ever |

A `Ladder`'s columns are asked for once, as the file is read, and join
the map's for the whole level: they can't change in play, so a ladder
hazard's sprites must move only up and down those columns (as `lifts`
do), never sideways.

The patrol is a `Restarter`, so the player doesn't start again next to
it, and a `Framer`, so its animation keeps the same pace at every game
speed.

### The World

Hooks get a `World`: what a hazard can see and do of the game.

| Method | |
|---|---|
| `Random()`, `QuickRandom()` | random bytes from the game's own numbers (7 steps, or 1) |
| `Player()` | where the player is |
| `PlayerAt()` | the same as numbers that can be below 0, above the screen |
| `PlayerPicture()` | which of `pixel.AtariFigure`'s pictures the player is in, from 1 |
| `TouchesPlayer(art, x, y)` | whether a picture's pixels are on the player's: the body's with the Atari 800 Jumpman's player, else the hitbox |
| `TouchesField(art, x, y)` | whether a picture's pixels are on anything drawn in the playfield, bombs too: JM's own shapes with the Atari 800 Jumpman's player, whose bounces lift the playfield 2 lines for a moment |
| `Speed()` | the game's speed, 1-8: frames between ticks |
| `Joystick()` | where the player's joystick points, and whether fire is held |
| `PlayerMoves()` | whether the player moves in this frame, after the hazards' `Frame`: on a tick, or a step of a fall |
| `PlayerFalling()` | whether the player is falling to their death |
| `ColourPlayer(c)` | shows the whole player in a colour, 0 unseen, until it's called again; -1 gives them the level's colours back, which each level starts with |
| `MovePlayer(dx, dy)`, `PlacePlayer(x, y)` | move the player, or put them somewhere |
| `SpritesTouching()` | the video chip's collision flag on the last frame: any two sprites touching |
| `Solid(x, y)` | whether the map has a girder or ladder at a pixel, to land on |
| `PlaySound(e)` | play a sound event, as the cartridge's sound set has it |
| `AddScore(points)` | add to the player's score, and show it |
| `Score()`, `TakeScore(points)` | the player's score, and points taken off it, down to 0 |
| `DefuseBomb()` | take one of a `BombHolder`'s bombs: the bomb's sound, 100 points, one bomb fewer left; the last ends the level |
| `DrawShape(name, x, y)`, `EraseShape(name, x, y)` | stamp one of the level's shapes (its `"art"`) into the playfield, or take it off, on a level drawn in pixels |
| `DrawOverlay(name, x, y)`, `EraseOverlay(name, x, y)` | the same over the playfield: it doesn't jolt with it, and nothing touches it (use `TouchesPlayer`) |
| `OverlayBehind(behind)` | puts what `DrawOverlay` drew behind the playfield, or over it again |
| `Pixel(x, y)` | the colour of the playfield's pixel at x, y, on a level drawn in pixels |
| `LowerField(x, y, w, h, by)` | move a box of the playfield down over what's there, on a level drawn in pixels |

## Rules

- **Keep the game repeatable.** Use only `World.Random` and
  `QuickRandom` for chance, never `math/rand` or the time: the same
  input must play the same game (the recorded sessions and tests depend
  on it).
- **Positions are sprite positions,** bytes, wrapping as the chip's do. A
  sprite at Y is drawn from line Y+1. Ys from 191 to 223 are below the
  screen: Y 223 (`hiddenY`) is where hidden sprites are parked. Ys from
  224 up are above the top, partly showing.
- **Never draw a sprite at Y 208.** The chip takes it as the end of the
  sprite list, and hides every sprite after it.
- **Sprites:** a level's hazards have 20 slots between them, checked as
  the file is read. More than four sprites on a line can't all show: the
  game flickers a level's sprites so that each shows some of the time.
  The colour's top bit, `screen.EarlyClock`, draws a sprite 32 pixels
  left, so it can sit just off the left edge, and `Hits` ignores it.
- **Patterns** are the game's 16x16 sprite patterns, numbered in 4s.
  Those the kinds use: $04 stone, $08 ladder, $A8-$B4 fire, $B8-$C4
  marker, $C8 bar, $CC-$D8 hatch, $DC-$E8 chaser, $EC-$FC bird. A
  kind lists the slots it draws with as its `Kind.Slots`. It can bring
  its own patterns too, as `Kind.Sprites` (by slot, in $A4-$FC, where
  the original keeps its levels' own): they're loaded over the
  original's as a level with it starts, and the original's come back
  for the next level and the ending. A level can't have such a kind and
  another that draws with the original's patterns in the same slots;
  the file is refused. `robots` brings JM's robot, in $A4-$B8, and `bombs` JM's falling
  bomb and its explosion, in $BC-$DC, and `blocks` a 4×4 square, in $A4, and `vampires` JM's
  vampire's 7 frames, in $A4-$BC, and `saucers` JM's saucer's 6 frames
  and the player's shot, in $A4-$BC, and `rungs` JM's carried rung, in
  $A4, and `prizes` JM's "500", in $A8-$AC, and `pieces` JMJ's girder
  tile as 6-pixel pieces, in $A4-$A8, and `flames` JM's flame, in
  $A4-$B8, and `runaways` JM's running bomb, in $A4, and `hunters` JM's
  robot, in $A4-$B8, and `hail` JM's hailstone, in $A4, and `dragons`
  JM's dragon and sword, in $A4-$C0, and `gates` JM's "500", in $A4-$A8, and `platforms`
  JM's platform, in $A4-$B0, and `roost` JM's bird, in $A4-$C4, and `balls`
  JM's ball, in $A4-$B0, and `slideladder` JM's rungs and mark, in $A4-$AC,
  and `flakes` JM's snowflake, in $A4-$C0, and `gunmen` JM's gunman, in $A4-$B8,
  and `seekers` JM's level 27's robot, in $A4-$B0,
  and `elevators` JM's lift, in $A4-$A8, and `keys` JM's key, in $A4.
- **Colours** are the chip's: 0 transparent, 1 black, 2 medium green, 3
  light green, 4 dark blue, 5 light blue, 6 dark red, 7 cyan, 8 medium
  red, 9 light red, 10 dark yellow, 11 light yellow, 12 dark green, 13
  magenta, 14 grey, 15 white.
- **Sounds** are events (package `soundset`): a name, `"kind/what"`,
  and JMJ's sounds for it, numbers in `data.Sounds`:
  `soundset.Songs("stones/bounce", 26)`. A cartridge's sound set can
  give the event other sounds; without, JMJ's play. Those the kinds use:
  22 and 23 firing, 26 bounce, 34 teleport, 37 chaser, 38 and 39 wind
  (and their own: `bombs`' whistle and bang, `vampires`' squeak,
  `saucers`' hit and whistle); `rungs/place` is 24 (JM's set: JM's rung sound). A
  kind can bring its own: `AddSound(song)`, in a package variable's
  setup, adds it to the game's table after the original's and returns
  its number for `soundset.Songs` (`bombs` adds its whistle and bang
  so). Put it in one of the driver's
  7 areas that the kinds it's likely to share a level with don't use: a
  sound started in an area cuts off the one playing there.
- **Sounds made by code** follow something as it moves: a
  `soundset.Held` song is one note played again each frame until
  `soundset.Release`, and `soundset.Hold` sets its tone. The event's
  sounds get the game's copy of the song (`Context.Song`) and a height
  (`World.PlaySoundAt`): `bombs`' whistle is at the falling bomb's
  height, as JM's. A kind whose held sound must stop as the player dies
  is a `Quieter`.

- **The modern look** (`"modern": "junior"`) knows only the kinds modelled on
  Jumpman Junior's (`juniorHazards` in `internal/game/junior.go`). A level
  with any other keeps the original's graphics and sound: its sprites wouldn't
  be seen. Teach packages `modern` and `modernsound` a kind before adding it there.

## Testing

In `internal/hazard/hazard_test.go`, `fakeWorld` is a `World` you can
set up and look into: where the player is, whether sprites touch, where
the floor is, the sounds played. `TestPatrol` checks its settings'
errors, then drives it hook by hook and looks at its state, its sprites
and its hits.

To see it in play, `internal/game/hazards_test.go` has `playLevel`, which
starts a game on a cartridge made in the test: `TestPatrolInPlay` puts a
patrol across the player's start and checks it kills them.

A kind modelled on one of the original's levels can be checked against
it: add the level to `internal/remade` (`make remade` writes Jumpman
Junior Remade), and its recorded sessions to `TestRemadeBehaviour` in
`internal/game/cartridge_test.go`, which plays both with the original's
input and compares what the player sees at every frame.

## The kinds

| Kind | Settings | |
|---|---|---|
| `birds` | `count` 1-8 | fly with changing gusts; kill (level 12) |
| `wind` | | pushes the player right, with its sound (level 12) |
| `fires` | `moves`: per bomb, where the fires go | move when a bomb is taken; kill (level 2) |
| `lifts` | `ladders`: `x`, `y`, `down`; `top`, `foot` | moving ladders the player climbs (level 3) |
| `stones` | `count` 1-8 | dropped at the player, bounce; kill (level 4) |
| `bars` | `ys` | slide out one per bomb touched; shove the player (level 6) |
| `teleporter` | `spots` | a marker a touched bomb takes the player to (level 10) |
| `hatchlings` | | a chaser hatches where each bomb is taken; kills (level 11) |
| `robots` | `robots`: `x`, `y`, `groups` of legs `[dx, dy, steps]`, `colour` | walk their paths a group of legs per bomb taken; kill (JM's level 2, ROBOTS I) |
| `bombs` | `count` 1-4, `from`, `to`, `bottom` | fall at random Xs through everything, whistling, and explode at the bottom; kill (JM's level 3, BOMBS AWAY) |
| `blocks` | `count` 1-4 | fly as the bullets do, flashing; a touch bumps the player into a jump, up, right or left (JM's level 4, JUMPING BLOCKS) |
| `vampires` | `vampires`: `x`, `y`, `wake` (bombs taken); `colour` | hang asleep until woken, then fly a step every 7 frames, turning at the player when level with them; kill, asleep too (JM's level 5, VAMPIRE) |
| `saucers` | `count` 1-4, `colours`, `shot_colour` | fly straight, turning at random; kill; the player shoots them down for 25 points, fire shooting instead of jumping (a `Shooter`), at most 4 shots (JM's level 6, INVASION) |
| `rungs` | `shape`, `x`, `y`, `count`, `dy`, `player_y`, `carry`, `colour` | a carry bomb gives the player a rung; carried to the ladder's column at the next piece's height, it's drawn there as the level's ladder shape: the ladder is built up a piece at a time (JM's level 7, GRAND PUZZLE I; pixel levels only) |
| `prizes` | `bombs`, `points`, `goes_on` | bombs worth `points` more (0-9999, 400), showing JM's flashing "500" over the player; its time goes on through a death and the level's end with `goes_on` (JM's level 7's top bombs and level 30's second screen; pixel levels only) |
| `fines` | `bombs`, `points` (1-9999) | bombs that take `points` back, but only what's over the last 256 of them if the score's own last 256 have as many, as JM's sum has it (JM's level 30's second screen; pixel levels only) |
| `pieces` | `drops`: `bomb`, `shape`, `x`, `y`, `from`; `bottom`, `colour` | a drop's bomb takes a 6×6 piece out of a girder (a hole) and it falls, pushing through each girder it meets, which is redrawn 2-5 lines higher, with a clunk; kills (JM's level 9, LOOK OUT BELOW; pixel levels only) |
| `flames` | `shape`, `colours` | each jump starts a flame under the player's feet, which burns the level's shape out of what's there, girder or ladder; doesn't kill (JM's level 10, HOT FOOT; pixel levels only) |
| `runaways` | `shape`, `spots`, `count`, `colour` | the level's bombs sit on random spots, drawn as `shape` (a colour that means nothing to the player), and run away, at random and when the player comes into their square; one the player touches, sitting or running, is defused. They don't kill (JM's level 11, RUNAWAY; pixel levels only) |
| `hail` | `count` (1-4, 4), `colours` (2-15 each) | stones that fall straight down from above the player, 2 lines a tick, and bounce down, right or left at random off anything drawn; out at the bottom, they start again above the player; one colour for all, the next of `colours` each frame; still while the player is dead; kill, to the pixel (JM's level 13, HAILSTONES) |
| `dragons` | `dragons`: `x` (from -64), `y`, `colour`, `path`; `heights`: by name, a Y; `paths`: as `hunters`', a fork's `"when"` a height's name; `sword_colour`, `points` (0-1000), `hits` (4), `walls`: `x`, `y`, `width`, `height`, `by` | walk a network of paths, taking a fork if the player is at its height or lower; no chance in it; kill, to the pixel. The player throws a sword at them, one at a time, with fire and a side (a `SideShooter`): one hit starts again from its place, for `points`, and every `hits` hits the next of `walls` moves down (JM's level 14, DRAGON SLAYER) |
| `hunters` | `middle`: `x`, `y`; `hunters`: `x`, `y`, `colour`, `path`; `paths`: by name, moves `[dx, dy, steps]` and `{"when": quarter, "go": path}` | walk a network of paths, at its forks turning by the quarter of the screen the player is in, whistling; no chance in it; kill, to the pixel (JM's level 12, ROBOTS II). Another walker on such a network can use `paths.go` with its own conditions |
| `gates` | `shape`; `gates`: `x`, `y`, `open`, `shut`, `from`, `goes`, `swings`, `guards`; `guard`: `left`, `right`, `y`; `points` (100-9999, 500), `bombs`: `shape`, `x`, `y`, `opens`, `shuts`, `seen`; `actions`: `bomb`, `opens`, `shuts`, `fades` | bars that grow down to shut a way or shrink to open it, a line a tick, by the bombs taken, on their own, or against a player who comes near; bombs of its own behind them, extra ones: they count for the level's, but it doesn't need them; bombs that make the player fade out of sight, and past the guards. The bars kill, to the pixel (JM's level 15, GRAND PUZZLE II; pixel levels only) |
| `platforms` | `platforms`: `x`, `y`, `colour`, `path`; `paths`: as `hunters`', without forks, a move's `dx` in clocks (a pixel and a half) | 24×6 platforms that go round on paths, a step a tick, through a player's fall too; still while the player is dead; they hold the player up as a girder does (a `Floor`), but don't carry them along; harmless (JM's level 16, RIDE AROUND; levels with `atari_player` only) |
| `elevators` | `elevators` (1-4): `x`, `top` (from -32), `bottom`, `colour` | 24×6 elevators that sink a line a tick from `top` to `bottom` and start again at `top`, through a player's fall too; still while the player is dead; they hold the player up as a girder does (a `Floor`), who so goes down with them; harmless (JM's level 29, GOING DOWN; levels with `atari_player` only) |
| `keys` | `after` (1-255), `caught_colour` (2-15, 10), `keys`: `x`, `y`, `colour`, `path`; `paths`: as `balls`' | keys that go round on paths, a step a tick, and kill, to the pixel; once `after` bombs are taken they change to `caught_colour`, and one the player touches opens the level's second screen (an `Opener`); no chance in it; still while the player is dead (JM's level 30, GRAND PUZZLE III; levels with a `"second_screen"` only) |
| `roost` | `y`, `birds`: `x` (1-4), `colours` (2-15 each), `every` (8) | birds that start at the bottom and rise 2 lines a tick, drifting 2 clocks a tick towards the player, through what's drawn a line a tick; level with the player they fly straight at them; out at the top, they start again; one colour for all, the next of `colours` every `every` frames; no chance in it; still while the player is dead; kill, to the pixel (JM's level 17, THE ROOST) |
| `balls` | `balls`: `x`, `y`, `colour`, `path`; `paths`: as `platforms`', and `{"rest": steps}` stands still | balls that roll round on paths, a step a tick, through a player's fall too; at each step of its path one clicks and flashes white; no chance in it; still while the player is dead; kill, to the pixel (JM's level 18, ROLL ME OVER) |
| `slideladder` | `x`, `y`, `rungs`, `left`, `right`, `colour`; `marks`: `x`, `y`; `colours` (2-15 each), `every` (8) | a ladder that slides 3 pixels a tick from `left` to `right` and back, through a player's fall too, climbed at its middle; the player goes with it on each of their ticks they touch it, jumping and falling too (a `Carrier`); still while the player is dead; the marks, 12×2, hang still and kill, to the pixel, white, but flashing in `colours` while the player is on the ladder (JM's level 19, LADDER CHALLENGE; levels with `atari_player` only) |
| `flakes` | `count` (1-4), `frames` (1-250), `colours` (2-15 each), `every` (8) | snowflakes that come in at a random height from either side and fly across, 3 pixels every 4th frame at any speed, turning straight at the player on their column or their line; harmless but for freezing the player they touch (a `Freezer`), who flashes in their colour, for `frames` (246) or until a flake touches them falling; the flake flies off upwards, drifting at random; still while the player is dead (JM's level 22, FREEZE) |
| `shadows` | `count` (1-4, 3), `colour` (2-15, 14) | shadows of the player: each bomb taken lets out the next, which goes the way the player has gone from where the life started, a step a tick, in the Atari 800 Jumpman's figure; one that catches up with the player kills them, to the pixel; still through the player's fall, gone once they're dead (JM's level 23, FOLLOW THE LEADER) |
| `guards` | `right`, `left` (shapes), `guards` (1-8: `x`, `y`) | guards that stand still and turn to face the player, as drawn in the level's shapes, behind the playfield, and so hidden by a `curtain`; they kill on touch, to the pixel, seen or not; over the playfield while the player appears after a death (JM's level 25, MYSTERY MAZE) |
| `gunmen` | `gunmen`: `x` (from -64), `y`, `colour`, `path`; `middles`: `x`, `y` each; `right_y`; `back`: `x`, `y`, `path`; `paths`: as `hunters`'; `shot_colour`, `points` (0-1000) | walk a network of paths as `hunters` do, a step a tick, harmless to touch; level with the player, across or down, each fires at them, a shot at a time, which kills, to the pixel; fire with a direction shoots that way and never jumps (a `Shooter`); one that's hit goes on from `back`, for points, and the quarters meet at the next of `middles` (on the right always at `right_y`); no chance in it; still while the player is dead, but the shots fly on (JM's level 26, GUNFIGHTER) |
| `seekers` | `seekers`: `x`, `y`, `colour`; `places` (1-64: `x`, `y`); `ways`: pairs of places, from 1; `opened`: `way`, `bombs`: `x`, `y` each | walk a grid of places, 2 clocks or lines a tick, through a player's fall too: at each a seeker looks where the player is, across or up and down at random, and goes the way that leads there to the next place, or stands if there is none; a bomb of `opened` opens its way; bleep now and then, touching the player or each other; still while the player is dead; kill, to the pixel (JM's level 27, ROBOTS III) |
| `patrol` | `from`, `to`, `y`, `speed`, `colour` | paces between two points; kills (this guide's example) |
