package data

// CartridgeSprites are sprite patterns that hazard kinds add, in slots
// the original leaves empty (only $A4 is). A cartridge with one of those
// kinds has them loaded after SpritePatterns; others, the original
// included, keep the original's patterns. When a level needs more than the free slots hold,
// patterns will have to be loaded per level instead.
var CartridgeSprites = map[byte]Sprite{
	// $A4: the robot of Jumpman's level 2, ROBOTS I (its RobotShape
	// facing out, the neck 2 rows shorter and 10 wide, to stand on a
	// girder as the player does).
	0xA4: {
		"....##..........",
		"..######........",
		".##....##.......",
		".##....##.......",
		"..######........",
		"....##..........",
		"....##..........",
		"...#..#.........",
		"..#....#........",
		".#......#.......",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
	},
}
