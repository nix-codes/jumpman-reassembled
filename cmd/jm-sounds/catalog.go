package main

// A JM sound: one or more voices, sound data the Atari game's SoundVBI
// plays (each started by StartSound on a channel of its own), heard
// together.
type jmSound struct {
	Name  string // file name
	Title string
	Where string // what plays it in JM
	Tune  bool   // music rather than an effect
	// Voices the sound starts at once.
	Voices []voice
	// Seq plays the voices one after another, on one channel, a few
	// frames apart, rather than together.
	Seq bool
	// Drop lists voices (by index) the Coleco version leaves out, when
	// the chip has too few channels.
	Drop []int
}

// voice is a sound data address in a block of JM's disk, and the
// priority StartSound gets for it (its high nibble is the gap at the end
// of each note).
type voice struct {
	Block    string // "main", "stage3" or "levelNN"
	Addr     uint16
	Priority uint8
}

func main1(addr uint16, prio uint8) voice { return voice{"main", addr, prio} }
func lvl(block string, addr uint16, prio uint8) voice {
	return voice{block, addr, prio}
}

// catalog is every sound in JM's sound data that something on the disk
// starts, found from the SoundPtr stores before each StartSound
// (game-recomp's asm-names.txt names them). Sounds the code makes by
// writing POKEY's registers itself (the fall's whistle, the entry tone,
// the melt, level 3's bombs, 6's saucer, 17's birds, 30's flashes) aren't
// here.
var catalog = []jmSound{
	// Tunes.
	{Name: "title", Title: "Title tune", Where: "Title screen (PlayTitleTune), 4 voices", Tune: true,
		Voices: []voice{{"stage3", 0x0D00, 0x10}, {"stage3", 0x0D80, 0x10}, {"stage3", 0x0E00, 0x14}, {"stage3", 0x0E80, 0x10}},
		// The fourth voice is one held C4, early in the tune.
		Drop: []int{3}},
	{Name: "level-start", Title: "Level start", Where: "Each level's start (PlayLevelTune)", Tune: true,
		Voices: []voice{main1(0x5100, 0x10), main1(0x514B, 0x10)}},
	{Name: "level-end-1", Title: "Level end 1", Where: "A level's end, picked at random (PlayTune 0)", Tune: true,
		Voices: []voice{main1(0x2000, 0x20), main1(0x2025, 0x20)}},
	{Name: "level-end-2", Title: "Level end 2", Where: "A level's end (PlayTune 1)", Tune: true,
		Voices: []voice{main1(0x2040, 0x20), main1(0x2067, 0x20)}},
	{Name: "level-end-3", Title: "Level end 3", Where: "A level's end (PlayTune 2)", Tune: true,
		Voices: []voice{main1(0x2098, 0x20), main1(0x20B7, 0x20)}},
	{Name: "level-end-4", Title: "Level end 4", Where: "A level's end (PlayTune 3)", Tune: true,
		Voices: []voice{main1(0x20E0, 0x20), main1(0x20F9, 0x20)}},
	{Name: "level-end-5", Title: "Level end 5", Where: "A level's end (PlayTune 4)", Tune: true,
		Voices: []voice{main1(0x2130, 0x20), main1(0x214B, 0x20)}},
	{Name: "level-end-6", Title: "Level end 6", Where: "A level's end (PlayTune 5)", Tune: true,
		Voices: []voice{main1(0x2178, 0x20), main1(0x219D, 0x20)}},
	{Name: "death", Title: "Death", Where: "Jumpman dies (PlayerDying)", Tune: true,
		Voices: []voice{main1(0x4360, 0x10), main1(0x438D, 0x10)}},
	{Name: "game-over", Title: "Game over", Where: "Game over screen", Tune: true,
		Voices: []voice{main1(0x21C0, 0x10), main1(0x21E1, 0x10)}},
	{Name: "game-end", Title: "Game end", Where: "End screen, all levels done (with the fireworks)", Tune: true,
		Voices: []voice{main1(0x2260, 0x10), main1(0x2380, 0x10)}},
	{Name: "high-score", Title: "High score fanfare", Where: "After entering a high score", Tune: true,
		Voices: []voice{main1(0x2210, 0x10), main1(0x2239, 0x10)}},
	{Name: "unused-tune", Title: "Unused tune", Where: "Leftover in level 18's block; nothing starts it", Tune: true,
		Voices: []voice{lvl("level18", 0x2B00, 0x10), lvl("level18", 0x2B4B, 0x10)}},

	// Effects every level has.
	{Name: "jump", Title: "Jump", Where: "Jumpman jumps", Voices: []voice{main1(0x3BCA, 0x08)}},
	{Name: "walk", Title: "Walk step", Where: "Every other step walking", Voices: []voice{main1(0x3772, 0x04)}},
	{Name: "climb", Title: "Climb step", Where: "Every other step on a ladder", Voices: []voice{main1(0x374E, 0x04)}},
	{Name: "fall", Title: "Fall", Where: "A fall starts (also level 14's dragon, the title animation)", Voices: []voice{main1(0x433A, 0x08)}},
	{Name: "thud", Title: "Thud", Where: "A fall ends on a girder", Voices: []voice{main1(0x42D5, 0x08)}},
	{Name: "bomb", Title: "Bomb defused", Where: "Taking a bomb (also levels 11, 15)", Voices: []voice{main1(0x4BDD, 0x08)}},
	{Name: "bullet", Title: "Bullet", Where: "A bullet starts (also levels 6, 26, the title animation)", Voices: []voice{main1(0x4974, 0x07)}},
	{Name: "bonus-tick", Title: "Bonus tick", Where: "The bonus drops by 100", Voices: []voice{main1(0x4ACD, 0x07)}},
	{Name: "extra-life", Title: "Extra life", Where: "An extra life is awarded", Voices: []voice{main1(0x51CD, 0x20)}},
	{Name: "menu", Title: "Menu", Where: "The menu's text appears", Voices: []voice{main1(0x2604, 0x10)}},
	{Name: "variant", Title: "Variant", Where: "A variant's name appears in the menu", Voices: []voice{main1(0x2613, 0x10)}},
	{Name: "initial", Title: "Initial entered", Where: "A letter of a high score's initials", Voices: []voice{main1(0x6A47, 0x08)}},
	{Name: "bonus-line", Title: "Bonus line", Where: "Each line of a variant's completion bonus", Voices: []voice{main1(0x5F67, 0x0F)}},
	{Name: "title-anim-1", Title: "Title animation 1", Where: "The title's animation (AnimSounds 0)", Voices: []voice{main1(0x5B82, 0x08)}},
	{Name: "title-anim-2", Title: "Title animation 2", Where: "The title's animation (AnimSounds 2)", Voices: []voice{main1(0x5B87, 0x08)}},

	// Effects of one level (or a few).
	{Name: "l02-robot", Title: "Robot", Where: "Level 2 (Robots I): a waiting robot is released by a bomb (RobotSound)", Voices: []voice{lvl("level02", 0x29F1, 0x07)}},
	{Name: "l03-explode", Title: "Explosion", Where: "Level 3 (Bombs Away): a falling bomb explodes", Voices: []voice{lvl("level03", 0x2AC0, 0x04)}},
	{Name: "l05-turn", Title: "Vampire turns", Where: "Level 5: a vampire turns towards Jumpman", Voices: []voice{lvl("level05", 0x2A74, 0x07)}},
	{Name: "l06-saucer-hit", Title: "Saucer hit", Where: "Level 6: a saucer is hit", Voices: []voice{lvl("level06", 0x2D80, 0x06)}},
	{Name: "l07-rung", Title: "Rung", Where: "Level 7", Voices: []voice{lvl("level07", 0x2976, 0x10)}},
	{Name: "l09-girder", Title: "Girder drawn", Where: "Level 9: a girder is drawn", Voices: []voice{lvl("level09", 0x2A93, 0x07)}},
	{Name: "l10-flame", Title: "Flame", Where: "Level 10", Voices: []voice{lvl("level10", 0x2A1C, 0x08)}},
	{Name: "l11-scare", Title: "Scared", Where: "Level 11: the two scared sounds, together", Voices: []voice{lvl("level11", 0x2DAF, 0x07), lvl("level11", 0x2DBC, 0x07)}},
	{Name: "l12-branch", Title: "Robot branches", Where: "Level 12: a robot takes a branch (level 14's is silent)", Voices: []voice{lvl("level12", 0x2AC0, 0x06)}},
	{Name: "l13-bounce", Title: "Bounce", Where: "Level 13", Voices: []voice{lvl("level13", 0x2A57, 0x04)}},
	{Name: "l14-sword", Title: "Sword", Where: "Level 14", Voices: []voice{lvl("level14", 0x2D3B, 0x07)}},
	{Name: "l18-turn", Title: "Turn", Where: "Level 18: a segment turns", Voices: []voice{lvl("level18", 0x2BD9, 0x07)}},
	{Name: "l22-homing", Title: "Homing", Where: "Level 22: a flake homes in", Voices: []voice{lvl("level22", 0x2A47, 0x04)}},
	{Name: "l22-fly-off", Title: "Fly off", Where: "Level 22: a flake flies off", Voices: []voice{lvl("level22", 0x2A74, 0x04)}},
	{Name: "l22-freeze", Title: "Freeze", Where: "Level 22: Jumpman freezes", Voices: []voice{lvl("level22", 0x2B90, 0x07)}},
	{Name: "l26-hit", Title: "Gunman hit", Where: "Level 26", Voices: []voice{lvl("level26", 0x2B82, 0x07)}},
	{Name: "l27-chatter", Title: "Chatter", Where: "Level 27: its 8 bleeps (ChatterSounds), here one after another", Seq: true,
		Voices: []voice{lvl("level27", 0x2B49, 0x02), lvl("level27", 0x2B4E, 0x02), lvl("level27", 0x2B53, 0x02), lvl("level27", 0x2B58, 0x02),
			lvl("level27", 0x2B5D, 0x02), lvl("level27", 0x2B62, 0x02), lvl("level27", 0x2B67, 0x02), lvl("level27", 0x2B6C, 0x02)}},
	{Name: "l27-bleep-1", Title: "Bleep 1", Where: "Level 27: a robot touches something", Voices: []voice{lvl("level27", 0x2B49, 0x02)}},
	{Name: "l27-bleep-2", Title: "Bleep 2", Where: "Level 27: a robot touches something", Voices: []voice{lvl("level27", 0x2B4E, 0x02)}},
	{Name: "l27-bleep-3", Title: "Bleep 3", Where: "Level 27: a robot touches something", Voices: []voice{lvl("level27", 0x2B53, 0x02)}},
	{Name: "l27-bleep-4", Title: "Bleep 4", Where: "Level 27: a robot touches something", Voices: []voice{lvl("level27", 0x2B58, 0x02)}},
	{Name: "l27-bleep-5", Title: "Bleep 5", Where: "Level 27: a robot touches something", Voices: []voice{lvl("level27", 0x2B5D, 0x02)}},
	{Name: "l27-bleep-6", Title: "Bleep 6", Where: "Level 27: a robot touches something", Voices: []voice{lvl("level27", 0x2B62, 0x02)}},
	{Name: "l27-bleep-7", Title: "Bleep 7", Where: "Level 27: a robot touches something", Voices: []voice{lvl("level27", 0x2B67, 0x02)}},
	{Name: "l27-bleep-8", Title: "Bleep 8", Where: "Level 27: a robot touches something", Voices: []voice{lvl("level27", 0x2B6C, 0x02)}},
}
