# Jumpman Reassembled

*Jumpman* (Atari 800, 1983) and *Jumpman Junior* (ColecoVision, 1984) rebuilt
in readable Go, with their original graphics and sound or modern ones: **F9**
changes between them at any time. It runs on
Linux and Windows and doesn't need the ROM or the BIOS. See `PLAN.md` for
how it's built.

## Running

    make run                 # or: go run ./cmd/jumpman
    make linux               # build/jumpman
    make windows             # build/jumpman.exe

The game starts with a menu of cartridges: *Jumpman* (1983), the 30 levels of
the Atari 800's, and *Jumpman Junior* (1984), the ColecoVision's 12, remade as a
cartridge file (see `ROADMAP.md`). Junior's play as the original's, except that
level 12's birds fly their own way. The original itself, with its own routines,
isn't in the menu: the tests compare the remade cartridge with it. Escape
during play goes back to the menu; in a game it asks first.
`HAZARDS.md` explains how to add a hazard of your own.

The window starts as large as fits the monitor and can be resized;
**F11** (or Alt+Enter) toggles full screen.

Options: `-scale N` sets the window scale (default: the largest that
fits), `-fullscreen` starts full screen,
`-cartridge file.json` plays a cartridge file without the menu,
`-level N` plays only level N of the cartridge, for one player at
`-speed N` (default 3) with `-lives N` (default the cartridge's own, 4
or *Jumpman*'s 7; they choose among a level's variants),
without the title or the menus: when the last bomb is taken or the last
life lost, `*` plays it again,
`-report` (with `-cartridge`) prints how its levels drawn in pixels
fit the ColecoVision's limits, and exits (going past them only warns),
`-play session.txt` replays a recorded session and then hands over to
the keyboard, and `-debug` adds the debug menus (see below).

## Keys

The keyboard is controller 1.

| ColecoVision | Keyboard |
|---|---|
| Joystick | Arrow keys |
| Left fire (jump) | Z |
| Right fire | X |
| Keypad 0-9 | 0-9 (number row or numpad) |
| Keypad * | `-` (minus) or numpad `*` |
| Keypad # | `=` (equals) or numpad `/` |

To jump, press a direction and Z together.

In the game:

- **Enter** starts a game from Jumpman Junior's title screen, by way of the
  selection menu, and plays again once a game is over. In play it does nothing.
- **Backspace** opens the selection menu at any time, as **#** does.
- **\*** starts a game from the title screen, or plays again.
- **#** opens the selection menu.
- While a game is on, Escape, Backspace, **\*** and **#** would lose it, so the
  game stops and asks first, with KEEP PLAYING picked: Down and Enter leave,
  Enter alone or Escape goes on.
- **0** pauses. Any of 1-9 resumes. The screen says to press 8, but any
  of them works.
- **Pause** pauses too, and resumes. Pressed while Jumpman walks in, it pauses
  as soon as he can move.
- **F8** goes to the next of Jumpman Junior's modern sounds (`-sound` picks the
  one to start with), its name in the window's title: *ensemble*, with harmony
  and a hall; and three after the Commodore 64's SID, which play only the
  original's notes, dry: *sid*, *saws* (wider) and *sync* (rougher).
  `go run ./cmd/sound-kinds` records them all, with a page to compare them.
- **F9** fades Jumpman Junior between the original's
  graphics and modern ones,
  and its levels' sound with them. The game starts with the modern ones the
  first time, then with those that were on last time (`-modern` or
  `-modern=false` picks for one run); that's kept in `jumpman/settings.json`,
  next to the high scores. *Jumpman*'s 30 levels have modern
  graphics too, in their own colours, with modern sound on all of them: where Junior's
  Substation looks at Jupiter from its far side, Jumpman's Headquarters stands
  in the planet's clouds, as the games' manuals have it.
  Its winning screen is modern too: the three command centers, with the power back
  on in those of the game that was won. So is what follows a game: the level melting
  away red hot, the final scores, and the high scores, those shown with the title
  included. And so is its title: the lettering in neon, the sign with its bulbs, and
  the demo level with what flies and climbs in it. The menus are modern as well, the
  cartridge menu and the debug menu included, and so are Junior's title, its GET READY
  and high scores, and its ending. A cartridge asks for either look with
  `"modern"`, `"junior"` or `"jumpman"`.

*Jumpman* starts with the Atari 800 Jumpman's title: its tune, and
Jumpman jumping in, being lifted by the sign as it comes down, and dancing on it
over the scrolling line, then his demo level and the high scores, round and round
until a fire button or a digit is pressed. It comes back by itself when the
joystick hasn't moved for 2 1/4 minutes, in the menu, in play and while initials are
entered, and the game is gone, as in Jumpman (`"idle_title"`; fire and the digits
don't count, and if the joystick isn't touched at all in a game it's 1 3/4
minutes); a paused game stays. Then it has Jumpman's own menu: up and down
pick a game (some of the levels, all of them, or levels at random) and Z
or X plays it, or its number, 1-5, does both; then 1-4 is the number of
players. The speed isn't asked for: it's 4, and **1-8** in play change
it at once. Each game but the random one ends with a
winning screen. A game has Jumpman's 7 lives, and another every 10,000
points (`"lives"`); the other cartridges have 4, and one every 7,500.
Its status panel shows 6 spare lives and a "+" for more, the others' 12.
A level's end gives nothing for the lives left (`"no_life_bonus"`), its tune
starts as the last bomb is taken, and the next level comes as soon as it's
over (`"no_end_pause"`), as in Jumpman. After the last life the screen melts
away with noise, the final score and total bonus show while a tune plays, and
the menu comes by itself (`"game_over": "melt"`); a won game goes there from its
winning screen. Before the menu come Jumpman's high scores (`"high_scores"`), the
best scores and the best total bonuses, starting with those it was delivered
with; a new one asks for initials: up and down pick a letter, Z or X goes on. The
letter after a score is the game's, if it was won (a random game always has its R).
They're kept in `jumpman/jumpman-scores.json` in the user's
configuration directory (`~/.config` on Linux, `%AppData%` on Windows); delete it to
start again. A cartridge file gets a menu like it with `"menu"`
(`internal/cartridge/format.go`).

### Debug keys (`-debug`)

- **F10** opens a debug menu at any time and pauses the game. Up and down
  pick an item, left and right change the level, Enter (or Z or X)
  chooses, and F10 or Escape closes it. Its INFINITE LIVES makes deaths
  take no lives.
- **N** and **P** go to the next level and the one before, keeping the
  lives and scores.
