package data

// The game's text. Characters that aren't text are written as \x
// escapes: the title's graphics, and on the play screen, the game's
// tiles ($60-$7F).

// TitleStrings is TITLE_STRINGS.
var TitleStrings = []Text{
	{Row: 1, Col: 7, Chars: "\x82\x80\x80\x80\x81\x82\x80\x80\x89\x8B\x93\x00\x8E\x80\x80\x8F\x8E\x80\x91"},
	{Row: 2, Col: 6, Chars: "\x84\x80\x83\x00\x00\x84\x80\x83\x88\x80\x8C\x94\x8E\x80\x91\x96\x95\x80\x91"},
	{Row: 3, Col: 6, Chars: "\x82\x80\x80\x80\x81\x82\x85\x00\x82\x85\x8D\x80\x80\x91\x00\x8A\x80\x97"},
	{Row: 4, Col: 5, Chars: "\x84\x80\x83\x00\x00\x84\x80\x83\x87\x80\x83\x8E\x80\x91\x00\x8E\x80\x98\x90"},
	{Row: 5, Col: 5, Chars: "\x82\x80\x80\x80\x81\x82\x80\x80\x80\x86\x8E\x80\x91\x00\x8E\x80\x91\x92\x80\x8F\x1E\x1F"},
	{Row: 6, Col: 9, Chars: "\x84\x80\x83"},
	{Row: 7, Col: 9, Chars: "\x82\x85"},
	{Row: 9, Col: 12, Chars: "presents"},
	{Row: 12, Col: 7, Chars: "\x99\x9A\x9A\x9A\x9A\x9A\x9A\x9A\x9A\x9A\x9A\x9A\x9A\x9A\x9A\x9A\x9A\x9B"},
	{Row: 13, Col: 7, Chars: "\x9C JUMPMAN JUNIOR \x9C"},
	{Row: 14, Col: 7, Chars: "\x9D\x9A\x9A\x9A\x9A\x9A\x9A\x9A\x9A\x9A\x9A\x9A\x9A\x9A\x9A\x9A\x9A\x9E"},
	{Row: 17, Col: 4, Chars: "Game Design: Randy Glover"},
	{Row: 18, Col: 4, Chars: "Programming: Chris Capener"},
	{Row: 21, Col: 5, Chars: "\x1D 1984 EPYX CORPORATION"},
	{Row: 23, Col: 7, Chars: "PRESS # TO START GAME"},
}

// MenuHelp is MENU_HELP.
var MenuHelp = []Text{
	{Row: 19, Col: 2, Chars: "DURING GAME PLAY:"},
	{Row: 21, Col: 3, Chars: "PRESS 0 TO PAUSE ACTION"},
}

// KeysHelp is KEYS_HELP.
var KeysHelp = []Text{
	{Row: 22, Col: 3, Chars: "PRESS * TO PLAY GAME AGAIN"},
	{Row: 23, Col: 3, Chars: "PRESS # FOR SELECTION MENU"},
}

// StatusLabels is STATUS_LABELS.
var StatusLabels = []Text{
	{Row: 22, Col: 14, Chars: "\x61SP"},
	{Row: 22, Col: 19, Chars: "\x61LEVEL"},
	{Row: 23, Col: 2, Chars: "SCORE"},
	{Row: 23, Col: 14, Chars: "\x61PL"},
	{Row: 23, Col: 19, Chars: "\x61BONUS"},
}

// PauseText is PAUSE_TEXT.
var PauseText = []Text{
	{Row: 23, Col: 2, Chars: "*PAUSE*: PRESS 8 TO CONTINUE"},
}

// TotalScoreText is TOTAL_SCORE_TEXT.
var TotalScoreText = []Text{
	{Row: 11, Col: 7, Chars: "TOTAL SCORE:"},
}

// HighScoresText is HIGH_SCORES_TEXT.
var HighScoresText = []Text{
	{Row: 0, Col: 7, Chars: "*** HIGH SCORES ***"},
	{Row: 22, Col: 3, Chars: "USE STICK TO SELECT LETTER"},
	{Row: 23, Col: 3, Chars: "- PRESS BUTTON TO ENTER IT"},
}

// LifeBonusText is LIFE_BONUS_TEXT.
var LifeBonusText = []Text{
	{Row: 22, Col: 15, Chars: "  JUMPMAN = "},
}

// LetterBonusText is LETTER_BONUS_TEXT.
var LetterBonusText = []Text{
	{Row: 22, Col: 15, Chars: "EACH LETTER=250"},
}

// EndingText is ENDING_TEXT.
var EndingText = []Text{
	{Row: 11, Col: 7, Chars: "CONGRATULATIONS !!!"},
}

// PlayersText is PLAYERS_TEXT.
const PlayersText = "NUMBER OF PLAYERS (1-4) ?"

// SpeedText is SPEED_TEXT.
const SpeedText = "PLAYER #  SPEED (1-8) ?"

// GetReadyText is GET_READY_TEXT.
const GetReadyText = "PLAYER #  GET READY !"

// InitialChars is INITIAL_CHARS.
const InitialChars = " ABCDEFGHIJKLMNOPQRSTUVWXYZ./?-*"

// GetReadyColours are, per player, the GET READY screen's colours, as
// the backdrop register takes them: text colour, then backdrop
// (GET_READY_COLOURS).
var GetReadyColours = [4]byte{0xF4, 0xFC, 0xF6, 0xFD}
