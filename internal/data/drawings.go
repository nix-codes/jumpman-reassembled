package data

// L6Wavy is L6_WAVY.
var L6Wavy = Drawing{
	{Row: 1, Col: 15, Down: true, Tiles: "SSSSSSSSSS"},
	{Row: 1, Col: 16, Down: true, Tiles: "SSSSSSSSSS"},
	{Row: 2, Col: 15, Tiles: "ZZ"},
	{Row: 11, Col: 15, Tiles: "''"},
}

// L6Dotted is L6_DOTTED.
var L6Dotted = Drawing{
	{Row: 1, Col: 15, Tiles: "  "},
	{Row: 2, Col: 15, Tiles: "yy"},
	{Row: 3, Col: 15, Down: true, Tiles: "::::::::"},
	{Row: 3, Col: 16, Down: true, Tiles: "::::::::"},
	{Row: 11, Col: 15, Tiles: "  "},
}

// EndingScene is ENDING_SCENE.
var EndingScene = Drawing{
	{Row: 23, Col: 2, Tiles: "____________________________"},
	{Row: 23, Col: 10, Tiles: "############"},
	{Row: 16, Col: 3, Tiles: "=========================="},
	{Row: 16, Col: 11, Tiles: "TT"},
	{Row: 16, Col: 19, Tiles: "TT"},
	{Row: 9, Col: 2, Tiles: "7"},
	{Row: 9, Col: 5, Tiles: "5"},
	{Row: 10, Col: 2, Tiles: "8TT6"},
	{Row: 9, Col: 26, Tiles: "7"},
	{Row: 9, Col: 29, Tiles: "5"},
	{Row: 10, Col: 26, Tiles: "8TT6"},
	{Row: 11, Col: 3, Down: true, Tiles: "[[[[["},
	{Row: 11, Col: 4, Down: true, Tiles: "]]]]]"},
	{Row: 11, Col: 27, Down: true, Tiles: "[[[[["},
	{Row: 11, Col: 28, Down: true, Tiles: "]]]]]"},
	{Row: 17, Col: 11, Down: true, Tiles: "[[[[[["},
	{Row: 17, Col: 12, Down: true, Tiles: "]]]]]]"},
	{Row: 17, Col: 19, Down: true, Tiles: "[[[[[["},
	{Row: 17, Col: 20, Down: true, Tiles: "]]]]]]"},
}
