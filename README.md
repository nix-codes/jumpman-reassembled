# Jumpman Reassembled

*Jumpman* (Atari 800, 1983) and *Jumpman Junior* (ColecoVision, 1984) rebuilt
in readable Go for Linux and Windows. No ROM or BIOS needed.

Play with the classic graphics and sound or with modern ones: **F9** fades
between them at any time.

![Junior's level 1, fading from classic to modern and back](docs/screenshots/junior-f9.gif)

| | Classic | Modern |
|---|---|---|
| **Jumpman** | ![Jumpman's title, classic](docs/screenshots/jumpman-title-classic.png) | ![Jumpman's title, modern](docs/screenshots/jumpman-title-modern.png) |
| | ![Jumpman's level 1, classic](docs/screenshots/jumpman-level-classic.png) | ![Jumpman's level 1, modern](docs/screenshots/jumpman-level-modern.png) |
| **Jumpman Junior** | ![Junior's title, classic](docs/screenshots/junior-title-classic.png) | ![Junior's title, modern](docs/screenshots/junior-title-modern.png) |
| | ![Junior's level 11, classic](docs/screenshots/junior-level-classic.png) | ![Junior's level 11, modern](docs/screenshots/junior-level-modern.png) |

## The games

- **Jumpman**: all 30 levels, with the Atari's title, demo level, menu, high
  scores and winning screens. 7 lives, and another every 10,000 points.
- **Jumpman Junior**: all 12 levels. 4 lives, and another every 7,500 points.
  They play as the original's, except that level 12's birds fly their own way.

Both are for 1 to 4 players.

## Installing

Download the archive for your system from the
[releases page](https://github.com/nix-codes/jumpman-reassembled/releases).
The game is a single file: nothing else to install, and to remove it, delete it.

- **Windows** (64-bit): extract the `.zip` and double-click `jumpman.exe`. The
  program isn't signed, so Windows may warn about it: choose *More info*, then
  *Run anyway*.
- **Linux** (64-bit Intel or AMD, glibc 2.34 or later, such as Ubuntu 22.04):

      tar -xzf jumpman-reassembled-*-linux-amd64.tar.gz
      cd jumpman-reassembled-*-linux-amd64
      ./jumpman

## Running

From the source, with Go installed:

    make run                 # or: go run ./cmd/jumpman
    make linux               # build/jumpman
    make windows             # build/jumpman.exe

The game's options:

| Option | |
|---|---|
| `-fullscreen` | start full screen |
| `-scale N` | window scale (default: the largest that fits) |
| `-modern`, `-modern=false` | modern or classic for this run (default: the last used) |
| `-cartridge file.json` | play a cartridge file, without the cartridge menu |
| `-level N` | play only level N; `-speed N` and `-lives N` go with it |
| `-debug` | add the debug keys |

`-help` lists the rest.

## Keys

| Key | |
|---|---|
| Arrows | move, and pick in menus |
| Z | jump, with a direction |
| Z or X | start *Jumpman*, and choose in menus |
| 0-9 | the keypad: number of players, speed |
| Enter | start *Jumpman Junior*, or play again |
| Backspace | selection menu |
| 0 or Pause | pause; 1-9 or Pause goes on |
| Escape | back to the cartridge menu |
| F9 | classic or modern |
| F11, Alt+Enter | full screen |

Leaving a game that's on asks first. In *Jumpman*, 1-8 change the speed during
play. The ColecoVision's `*` is `-` or numpad `*`, and its `#` is `=` or
numpad `/`.

With `-debug`, **F10** opens a menu with a level picker and infinite lives, and
**N** and **P** go to the next level and the one before.

Settings and *Jumpman*'s high scores are kept in `jumpman/` in your configuration folder:
`~/.config` on Linux, `%AppData%` on Windows.

## Developing

- `./release.sh v1.0.0`: builds the archives of a release; `--publish` puts it on GitHub
- `PLAN.md`: how the port is built and tested against the original
- `HAZARDS.md`: how to add a hazard of your own
- `ROADMAP.md`: plans for cartridges and a level editor
- `internal/cartridge/format.go`: the cartridge format and its settings
