package data

// The player's animation frames: sprite patterns.
var WalkRightFrames = [4]byte{0x34, 0x3C, 0x34, 0x3C} // WALK_RIGHT_FRAMES
var WalkLeftFrames = [4]byte{0x44, 0x4C, 0x44, 0x4C}  // WALK_LEFT_FRAMES
var ClimbFrames = [4]byte{0x54, 0x5C, 0x64, 0x6C}     // CLIMB_FRAMES
var TumbleFrames = [4]byte{0x74, 0x7C, 0x84, 0x8C}    // TUMBLE_FRAMES
var LineFrames = [4]byte{0x94, 0x9C, 0x94, 0x9C}      // LINE_FRAMES

// JumpArc is a jump's Y steps (JUMP_ARC, without its $FF end): it rises 12
// pixels, then drops 26.
var JumpArc = []int8{-2, -2, -2, -2, -2, -2, 0, 0, 0, 0, 2, 2, 2, 2, 2, 2, 2, 4, 4, 4}

// FallArc is a bounce's Y steps (FALL_ARC, without its $FF end).
var FallArc = []int8{-2, -2, 0, 0, 2, 2, 2, 2}

// BulletHitbox is the bullets' hitbox (BULLET_HITBOX). It overlaps the
// end of level 2's hazards' entry.
var BulletHitbox = Hitbox{Below: 6, Above: 6, Right: 4, Left: 4}

// L2HazardSpots are, per bomb, where level 2's two fires move to when it's
// taken (L2_HAZARD_SPOTS). A Y of 223, below the screen, hides one.
var L2HazardSpots = [16][2]YX{
	{{Y: 9, X: 39}, {Y: 41, X: 51}},      // 0
	{{Y: 9, X: 51}, {Y: 9, X: 111}},      // 1
	{{Y: 9, X: 135}, {Y: 9, X: 195}},     // 2
	{{Y: 9, X: 207}, {Y: 41, X: 195}},    // 3
	{{Y: 17, X: 51}, {Y: 223, X: 0}},     // 4
	{{Y: 73, X: 79}, {Y: 223, X: 0}},     // 5
	{{Y: 73, X: 167}, {Y: 223, X: 0}},    // 6
	{{Y: 17, X: 195}, {Y: 223, X: 0}},    // 7
	{{Y: 41, X: 51}, {Y: 73, X: 87}},     // 8
	{{Y: 41, X: 195}, {Y: 73, X: 159}},   // 9
	{{Y: 97, X: 123}, {Y: 117, X: 75}},   // 10
	{{Y: 129, X: 123}, {Y: 117, X: 171}}, // 11
	{{Y: 161, X: 39}, {Y: 223, X: 0}},    // 12
	{{Y: 161, X: 63}, {Y: 145, X: 123}},  // 13
	{{Y: 161, X: 183}, {Y: 145, X: 123}}, // 14
	{{Y: 161, X: 207}, {Y: 223, X: 0}},   // 15
}

// L3LadderYs are the starting Y of level 3's ladder sprites, 12-17
// (L3_LADDER_YS).
var L3LadderYs = [6]byte{255, 15, 31, 119, 135, 151}

// L4DropYs are, per object (sprites 4-7), the Y above the screen it's
// dropped from (L4_DROP_YS, which lists them from the last).
var L4DropYs = [4]byte{235, 245, 237, 247}

// WeaveTable is one weave of level 7's bullets: 16 offsets across their
// path (WEAVE_TABLE). They sum to 0.
var WeaveTable = [16]int8{5, 3, 3, 1, -1, -3, -3, -5, -5, -3, -3, -1, 1, 3, 3, 5}

// L8Letters are the letters of level 8's 12 bombs (L8_LETTERS).
const L8Letters = "EPYX JUMPMAN"

// L10MarkerSpots are the 8 places of level 10's marker (L10_MARKER_SPOTS).
var L10MarkerSpots = [8]YX{{Y: 5, X: 179}, {Y: 5, X: 35}, {Y: 109, X: 63}, {Y: 157, X: 107}, {Y: 143, X: 135}, {Y: 85, X: 135}, {Y: 73, X: 179}, {Y: 37, X: 179}}

// L12Gusts are level 12's four winds (L12_GUSTS): always right and down.
var L12Gusts = [4]Gust{{DX: 2, DY: 0}, {DX: 2, DY: 1}, {DX: 2, DY: 2}, {DX: 1, DY: 2}}

// L12Flap are the birds' patterns through one flap (L12_FLAP).
var L12Flap = [8]byte{0xEC, 0xF0, 0xF4, 0xF8, 0xFC, 0xF8, 0xF4, 0xF0}

// EndingBirds are where the three birds start in the ending (ENDING_BIRDS).
var EndingBirds = [3]YX{{Y: 24, X: 208}, {Y: 16, X: 224}, {Y: 36, X: 228}}

// EndingFires are where the towers' two fires are in the ending
// (ENDING_FIRES).
var EndingFires = [2]YX{{Y: 69, X: 27}, {Y: 69, X: 219}}

// EndingMoves is the player's dance in the ending (ENDING_MOVES).
var EndingMoves = []DanceStep{
	{First: DanceJumpRight, Ticks: 16, Then: DanceJumpStep},
	{First: DanceJumpLeft, Ticks: 16, Then: DanceJumpStep},
	{First: DanceJumpLeft, Ticks: 16, Then: DanceJumpStep},
	{First: DanceJumpRight, Ticks: 16, Then: DanceJumpStep},
	{First: DanceWalkRight, Ticks: 10, Then: DanceWalkRight},
	{First: DanceBounceRight, Ticks: 6, Then: DanceBounceStep},
	{First: DanceWalkLeft, Ticks: 18, Then: DanceWalkLeft},
	{First: DanceBounceLeft, Ticks: 6, Then: DanceBounceStep},
	{First: DanceWalkRight, Ticks: 8, Then: DanceWalkRight},
	{First: DanceBounceDown, Ticks: 6, Then: DanceBounceStep},
	{First: DanceBounceDown, Ticks: 6, Then: DanceBounceStep},
	{First: DanceFaceLadder, Ticks: 255, Then: DanceHold},
}
