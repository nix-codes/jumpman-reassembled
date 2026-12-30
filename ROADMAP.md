# Roadmap: cartridges and a level editor

The port is done (see `PLAN.md`). The next goal is to let people make
and play their own levels. This file is the direction and the decisions
taken so far. Each step should be usable when it's done, and the later
ones are ideas more than commitments.

The editor comes last. First the game plays cartridges written by hand,
as if an editor had made them, so the format and the hazards are proven
in play before an editor is built on them.

## The idea

- A **cartridge** is a named set of levels, played in order, like a
  game of its own. *Jumpman Junior* is the built-in cartridge: the 12
  original levels.
- At start-up a menu picks the cartridge. Its levels are then played
  with the usual title, players, lives, scores and sounds.
- A level can use **hazards**, reusable pieces with settings (birds, how
  many and how fast, say), modelled on the original levels' own.
- A second cartridge, *Jumpman Junior Remade*, rebuilds the 12 levels in
  the format with those hazards: the test that they can express real
  levels.
- A documented **hazard API**, so a developer can add a hazard of their
  own.
- Last, a **visual editor** makes cartridges: levels are drawn with the
  mouse and test-played with a key.

Since 2026-12-30 only the remade cartridge is played: the built-in one isn't in the
menu any more, and stays as the reference the tests compare with. The remade one
has the title *Jumpman Junior* now.

## Decisions

- **The built-in cartridge stays as it is.** It keeps running the
  faithful code, quirks included, and the comparison tests keep checking
  it against the original frame by frame. Cartridges from files run on a
  new, separate path, so nothing done there can break it.
- **New levels start clean.** The original carries state left by earlier
  levels into the next (shared sprite slots, `SPECIAL_STATE`). The new
  path doesn't: each level, and each hazard in it, starts from its own
  settings, so a level plays the same however it's reached. The built-in
  cartridge keeps its carry-over.
- **Cartridges are JSON files.** Written by hand until the editor
  exists, then by the editor, and readable by people either way: diffs,
  small fixes by hand, sharing.
- **Hazards are new code, not the original routines.** The original
  levels' routines depend on their own layout, bomb order and sprite
  slots. A hazard is a version with settings, modelled on the original's
  behaviour, not checked against it.

## The cartridge format

One file per cartridge, `<name>.json`. A sketch, to be pinned down in
step 1 (saving comes with the editor):

```json
{
  "format": 1,
  "title": "MY CARTRIDGE",
  "levels": [
    {
      "name": "NOTHING TO IT",
      "bonus": 1000,
      "backdrop": 13,
      "start": {"x": 123, "y": 125},
      "bullets": 1,
      "map": [
        "                                ",
        "        []  *  []  *  []        ",
        "..."
      ],
      "events": [
        {"bomb": {"row": 1, "col": 13},
         "draw": [{"row": 2, "col": 19, "tiles": "  "}]}
      ],
      "hazards": [
        {"kind": "birds", "count": 3, "speed": 2}
      ]
    }
  ]
}
```

- `format` is the file's version, so later versions can still read
  older files.
- `map` is the play area, 22 rows of 32 characters in `data.MapChars`
  (as in `internal/data/levels.go`), with bombs drawn as `*`.
- Ladder and wavy-line columns are worked out from the map, not stored,
  so they can't disagree with it.
- `events` are only for bombs that change the level when taken: the
  tiles to draw.
- `hazards` are the level's hazards by kind, with that kind's settings.
- `title_screen` and `ending` (2026-12-05, optional) are the
  cartridge's own title and ending, as scenes: steps run in order
  (package `scene`), such as
  `[{"screen": {"mode": "text", "backdrop": 4}}, {"text": {"row": 13,
  "col": 7, "chars": "{9C} MY CARTRIDGE {9C}"}}, {"sound": "title"},
  {"walk": {"x": 55, "y": 85, "steps": 68}}, {"wait": 228}]`; the
  ending's steps also `draw` (map characters), `birds`, `fires` and
  `dance`, animations that run during a `wait`. An `art` step draws a
  picture, rows of `#` and `.`, at any pixel, on characters of its own
  from `first` (a multiple of 8), in one colour, or `hidden` (colour 0)
  for a later step to show, as Jumpman's title draws its logos. A
  `colours` step sets bands, `[{"first": 184, "count": 8, "colour": 15,
  "background": 5}]`: whole colour groups' colour and background (0:
  none), as Jumpman's title's colour bands (TitleDLI1-5), which change
  colours partway down the screen; on Graphics I a band is the groups
  of the characters drawn in it, and showing a hidden picture is a band
  with its colour. A `slide` step, `{"art": [168], "lines": 22,
  "frames": 5}`, moves art steps' pictures down a line every so many
  frames, as Jumpman's title slides a block of its picture down 22
  lines (TitleScrollBitmap); on tiles each line is the picture redrawn
  a pixel lower on its characters, the cells it leaves cleared, so the
  picture can take more characters on its way. A screen of mode `pixels`
  (2026-12-28) has a colour for each pixel instead, for Jumpman's title,
  and steps of its own (`internal/scene/pixels.go`): `shapes` (a level's
  `art` and `draw`), `fill`, `print` and `hues`, a colour that cycles.
  With `letters` of its own, wider than the font's, it can `print` them, and
  a `ticker` scrolls them through a window, some in another colour
  (`internal/scene/letters.go`).
  A `path` step's sprites can go in the Atari's colour clocks (`clocks`), and
  a new screen can keep its player (`keep_player`): the demo level's.
  Its player is Jumpman's (`internal/scene/player.go`): a `player` step
  moves them with input of its own on the shapes' `touch`, `poses` has them
  dance, `jolt` shows the screen some lines higher for some frames, and
  `lower` slides a block down, lifting whoever it touches.
  A `high_scores` step shows the cartridge's high scores, and `again`, the last,
  starts the scene from the first; with `"idle_title": true` the title also comes
  back when the joystick hasn't moved for a while (`internal/game/idle.go`).
  Only the faithful cartridge uses it. Without a title and an ending there's
  none: the cartridge starts at the selection menu, and after its last
  level goes straight on to its levels at random (no defaults, the
  user's choice, 2026-12-05). Jumpman Junior Remade's title and ending are the
  original's, as scenes, and the tests play them against the original.

## Steps

1. **Cartridges.** *Done (2026-11-28).* Package `cartridge`: the
   format, read with checks and clear messages (map size, unknown
   characters, no bombs, events on bombs that aren't there, values out
   of range), and the cartridges that come with the game, embedded from
   `internal/cartridge/cartridges/`. A menu at start-up picks the
   cartridge, `-cartridge file.json` skips it, and Escape during play
   goes back to it. Levels have only what level 1 has: map, bombs,
   events, bullets. *Jumpman Junior Remade* has levels 1 and 5, which
   have no routines of their own; a test plays each against the
   original with recorded input, and the whole state matches at every
   frame.

   How it's built: the game takes a cartridge. On any but the original,
   the levels' routines and what the original does by level number
   (level 3's collision check, 8's letters, 9's darkness, 11 and 12 on a
   death) are off, and the ending starts clean. After the last level
   comes the ending, then the cartridge's levels at random, picked as
   the original picks its 12. Not done: checking that the start isn't
   in a wall, which needs a rule for what a wall is; it can come with
   the editor.
2. **Hazards.** *Done (2026-11-28).* Package `hazard`: the interface a
   hazard implements (Sprites, Start, Tick, Draw, Touches, and
   optionally Restart after a death), the `World` the game gives it
   (random numbers, the player, sounds), and a registry of kinds that
   reads and checks each kind's settings. *Hurricane* became two kinds,
   `birds` (`count`, 1-8) and `wind`, so either can be used without the
   other; it joins *Jumpman Junior Remade* as its level 3. Hazards get
   sprite slots 12-31 (20 in all, checked as a file is read), and are
   made afresh at each level start. Bomb hooks are left for step 3,
   where the first hazard that needs them comes.

   Tests: the birds' and wind's behaviour; a test-only kind that checks
   the game calls each hook, shows its sprite and kills on touch; and the
   remade Hurricane in play (birds on screen, the player pushed by the
   wind, and killed by birds alone). Breaking the birds' touch, the
   wind's push or the game's hit check fails them.
3. **More hazards, until the remade cartridge is whole.** Modelled on the
   other levels: fires (2), moving ladders (3), falling stones (4),
   sliding bars (6), weaving bullets (7), the teleport marker (10),
   hatchlings and their chaser (11). Some level rules may fit better as
   level settings than as hazards: hidden bombs (9), letters (8). Each
   level is played side by side with the original to see how close it
   is; one that can't be rebuilt shows what the format lacks.

   *Done (2026-11-28).* Jumpman Junior Remade has all 12 levels, in
   order. Hazard kinds: `birds`, `wind`, `fires`, `lifts`, `stones`,
   `bars`, `teleporter`, `hatchlings`. Level settings: `weave`, `dark`,
   `hidden_bombs`, `spell`, `touch_draws`. Driven by the original's
   input on the recorded sessions, every remade level but 12 shows the
   same as the original's at every frame wait (12's birds fly their own
   random paths). Each kind and setting has a test that fails when it's
   broken.

   Jumpman Junior Remade is written by `cmd/remade`
   (`make remade`) from the original's data, with each level's hazards
   converted from its tables (package `remade`); a test checks the file
   is up to date. Hazards can now react to a bomb being taken and run
   on every frame, and are told the level's map and bombs to check their
   settings against.

   - Level 2: `fires`, moving to a bomb's places when it's taken. On the
     recorded long session, the remade level shows the same as the
     original (player, score, lives, bombs, every sprite's place and
     colour) at all 5,412 frame waits, through all 16 bombs.
   - Level 7: a level setting, `"weave": true`, rather than a hazard: it
     changes the bullets, which are the level's already. Same as the
     original at all 3,157 frame waits of its scripted session.
   - Level 9: two level settings, `"dark": true` and `"hidden_bombs": 8`.
     Hidden bombs are picked as the original picks them, so the remade
     level is the same as the original's on both its sessions, screen
     tiles included (the comparison now looks at those for every
     level).
   - Level 10: `teleporter`, a marker moving through its spots, which
     takes the player to it when a bomb is touched (a new hook,
     BombToucher). Same as the original on both its sessions.
   - Level 8: a level setting, `"spell"`: the word, the panel's place,
     and each bomb's letter (by its place, since a file's bombs don't
     keep the original's order). The end-of-level letter bonus is the
     original's, shared. Same as the original on its three sessions,
     the letter bonus included.
   - Level 4: `stones`, which need to know where the map is solid (a
     new World method, Solid, the original's landing test shared).
     Parked as the player appears, as the original's are. Same as the
     original on its scripted session, and on the long session, which
     plays it for real (comparing only sprites on screen: the original
     leaves a parked one's X from an earlier level).
   - Level 3: `lifts`, ladders that slide up and down. A hazard can now
     be a ladder (hazard.Ladder): its columns join the map's as the
     level is read, and as on level 3 the sprite collision flag counts
     as touching a ladder, so any two sprites touching do. Same as the
     original on the long session, through all 12 bombs.
   - Level 6: a level setting, `"touch_draws"` (drawings made in turn,
     one per bomb touched: the centre climb's wavy and dotted lines;
     their columns join the map's), and `bars`, which slide out one per
     bomb touched and shove the player. Hazards can now read the sprite
     collision flag and the original's one-step random number. Same as
     the original on both its sessions.
   - Level 11: `hatchlings`, a hatch where each bomb was taken, whose
     chaser comes out and creeps towards the player. Same as the
     original on both its sessions.
4. **The hazard API.** *Done (2026-11-28).* `HAZARDS.md`: when a
   hazard and when a level setting, adding a kind, the interface and
   its optional hooks, the World, the rules (repeatability, positions,
   sprites, patterns, colours, sounds), testing, and the kinds there
   are. Its example is a new kind, `patrol`, a guard pacing between two
   points, tested on its own and in play. Loading hazards at run time
   (a scripting language such as Lua) only if it's wanted later.
5. **The editor.** Opened from the menu, on a cartridge. A tile palette
   and painting with the mouse; pieces that come in pairs or sets
   (ladders, girder ends, wavy lines) placed as one; the player start;
   bombs and their events; hazards from the registry, with their
   settings; the level's name, bonus, backdrop and bullets; adding,
   removing and ordering levels; undo; test-playing the level with a key
   and back; saving. Levels of other cartridges, including the remade
   one, as starting points.

## Open questions

- Where the player's own cartridge files live (next to the program, or
  the user's config directory), and whether the menu lists a folder of
  them. For now the menu has the included ones, and `-cartridge` adds
  one.
- Whether the editor works in the game's own 256x192 screen, scaled, or
  in a bigger window with panels beside the level.
- How sprite limits (4 on a line, 32 in all) are shown to the designer.
- The video chip's limits on cartridge levels. The game draws through
  a model of the TMS9918A: 64 sprite images, 32 sprites, 4 on a line,
  15 colours. The original's images fill all 64 slots, so a hazard with
  a new look has no room. The user's view (2026-11-28): cartridges
  shouldn't be bound by the ColecoVision, but the decision waits until a
  real hazard needs it; none is planned soon. When it comes: a hazard
  kind's default images in its Go code, which a cartridge file can
  override with named pixel art (the user's choice). The built-in
  cartridge keeps the chip's limits exactly either way.
  Levels drawn in pixels (`"shapes"`, 2026-12-03, for the faithful JM
  levels) are the first content past the chip: colours per row of a
  tile, tiles per third and sprites on a line are reported per level
  (`-report`), never enforced.
