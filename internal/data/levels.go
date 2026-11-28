package data

// Levels are levels 1-12.
var Levels = [12]Level{
	{ // 1
		Name:     Text{Row: 22, Col: 9, Chars: "\x75NOTHING TO IT"},
		Bonus:    1000,
		Backdrop: 0x0D,
		StartX:   123, StartY: 125,
		Bullets: 1,
		Map: [MapRows]string{
			"                                ", // 0
			"        []     []     []        ", // 1
			"        [] ,vo={}=ov, []        ", // 2
			"        [] ^`  []  `^ []        ", // 3
			"        []     []     []        ", // 4
			"   y======     []     ======y   ", // 5
			"   :           []           :   ", // 6
			"   :           []           :   ", // 7
			"   :    oo     []     oo    :   ", // 8
			"   :    ======={}=======    :   ", // 9
			"   :           []           :   ", // 10
			"   :           []           :   ", // 11
			"   :           []           :   ", // 12
			"   :           []           :   ", // 13
			"   :   S       []       S   :   ", // 14
			"       Zov,    []    ,voZ       ", // 15
			"    [] S `^=ov,[],vo=^` S []    ", // 16
			"   ={} S     `^{}^`     S {}=   ", // 17
			"    [] S       []       S []    ", // 18
			"    [] '       []       ' []    ", // 19
			"    []         []         []    ", // 20
			"___#####___##########___#####___", // 21
		},
		LadderColumns: []byte{67, 123, 179, 35, 211},
		WavyColumns:   []byte{55, 191},
		Bombs: []Bomb{
			{Row: 1, Col: 13, Event: Drawing{
				{Row: 2, Col: 19, Tiles: "  "},
				{Row: 3, Col: 19, Tiles: "  "},
			}},
			{Row: 1, Col: 18, Event: Drawing{
				{Row: 2, Col: 11, Tiles: "  "},
				{Row: 3, Col: 11, Tiles: "  "},
			}},
			{Row: 4, Col: 3},
			{Row: 4, Col: 28},
			{Row: 8, Col: 14, Event: Drawing{
				{Row: 9, Col: 10, Tiles: "   "},
			}},
			{Row: 8, Col: 17, Event: Drawing{
				{Row: 9, Col: 19, Tiles: "   "},
			}},
			{Row: 16, Col: 3},
			{Row: 16, Col: 28},
			{Row: 20, Col: 3},
			{Row: 20, Col: 12},
			{Row: 20, Col: 19},
			{Row: 20, Col: 28},
		},
	},
	{ // 2
		Name:     Text{Row: 22, Col: 10, Chars: "\x75FIRE! FIRE!"},
		Bonus:    2000,
		Backdrop: 0x09,
		StartX:   123, StartY: 5,
		Bullets: 1,
		Sprites: SpriteRange{First: 18, Count: 2},
		Map: [MapRows]string{
			"                                ", // 0
			"      []       []       []      ", // 1
			"   ==={}=   ==={}===   ={}===   ", // 2
			"      []       []       []      ", // 3
			"      []       []       []      ", // 4
			"      []       []       []      ", // 5
			"   ,vo===   == [] ==   ===ov,   ", // 6
			"   ^`          []          `^   ", // 7
			"               []               ", // 8
			"               []               ", // 9
			"   =========== [] ===========   ", // 10
			"               []               ", // 11
			"               []               ", // 12
			"   S           []           S   ", // 13
			"   Zov,        []        ,voZ   ", // 14
			"   S `^yovvvv  []  vvvvoy^` S   ", // 15
			"   S   : ````  []  ```` :   S   ", // 16
			"   S   :       []       :   S   ", // 17
			"   S   :       []       :   S   ", // 18
			"   '           []           '   ", // 19
			"               []               ", // 20
			"___######___########___######___", // 21
		},
		LadderColumns: []byte{51, 123, 195},
		WavyColumns:   []byte{23, 223},
		HitSprites:    &HitSprites{Sprites: SpriteRange{First: 18, Count: 2}, Hitbox: Hitbox{Below: 10, Above: 8, Right: 6, Left: 6}},
		Bombs: []Bomb{
			{Row: 1, Col: 3},
			{Row: 1, Col: 12},
			{Row: 1, Col: 19},
			{Row: 1, Col: 28},
			{Row: 5, Col: 3},
			{Row: 5, Col: 12},
			{Row: 5, Col: 19},
			{Row: 5, Col: 28},
			{Row: 9, Col: 8},
			{Row: 9, Col: 23},
			{Row: 13, Col: 12},
			{Row: 13, Col: 19},
			{Row: 20, Col: 3},
			{Row: 20, Col: 12},
			{Row: 20, Col: 19},
			{Row: 20, Col: 28},
		},
	},
	{ // 3
		Name:     Text{Row: 22, Col: 12, Chars: "\x75SREDDAL"},
		Bonus:    2500,
		Backdrop: 0x0E,
		StartX:   195, StartY: 29,
		Sprites: SpriteRange{First: 12, Count: 6},
		Map: [MapRows]string{
			"                                ", // 0
			"    []                    []    ", // 1
			"   ={}==                =={}=   ", // 2
			"    []                    []    ", // 3
			"    []                    []    ", // 4
			"   =====   ==========   =====   ", // 5
			"                                ", // 6
			"                                ", // 7
			"                                ", // 8
			"   =========        =========   ", // 9
			"                                ", // 10
			"                                ", // 11
			"                                ", // 12
			"   =========        =========   ", // 13
			"                                ", // 14
			"                                ", // 15
			"                                ", // 16
			"   ===   ===        ===   ===   ", // 17
			"                                ", // 18
			"                                ", // 19
			"                                ", // 20
			"___#####___##########___#####___", // 21
		},
		LadderColumns: []byte{35, 211, 111, 135},
		Bombs: []Bomb{
			{Row: 1, Col: 3},
			{Row: 1, Col: 28},
			{Row: 4, Col: 3},
			{Row: 4, Col: 28},
			{Row: 8, Col: 3},
			{Row: 8, Col: 28},
			{Row: 12, Col: 3},
			{Row: 12, Col: 28},
			{Row: 16, Col: 3},
			{Row: 16, Col: 28},
			{Row: 20, Col: 3},
			{Row: 20, Col: 28},
		},
	},
	{ // 4
		Name:     Text{Row: 22, Col: 10, Chars: "\x75HELLSTONES"},
		Bonus:    2000,
		Backdrop: 0x08,
		StartX:   123, StartY: 157,
		Sprites: SpriteRange{First: 4, Count: 4},
		Map: [MapRows]string{
			"                                ", // 0
			"               []               ", // 1
			"            ==={}===            ", // 2
			"               []               ", // 3
			"               []               ", // 4
			"     []        []        []     ", // 5
			"     {}=====   =========={}     ", // 6
			"     []                  []     ", // 7
			"     []                  []     ", // 8
			"     []        []        []     ", // 9
			"   ============{}   =========   ", // 10
			"               []               ", // 11
			"               []               ", // 12
			"         []    ===ov, []        ", // 13
			"      ==={}=       `^={}==      ", // 14
			"         []           []        ", // 15
			"         []    []     []        ", // 16
			"         ======{}   ====        ", // 17
			"               []               ", // 18
			"               []               ", // 19
			"               []               ", // 20
			"___##########______##########___", // 21
		},
		LadderColumns: []byte{43, 75, 123, 179, 203},
		HitSprites:    &HitSprites{Sprites: SpriteRange{First: 4, Count: 4}, Hitbox: Hitbox{Below: 6, Above: 6, Right: 4, Left: 4}},
		Bombs: []Bomb{
			{Row: 1, Col: 12},
			{Row: 1, Col: 19},
			{Row: 5, Col: 7},
			{Row: 5, Col: 11},
			{Row: 5, Col: 20},
			{Row: 5, Col: 24},
			{Row: 9, Col: 3},
			{Row: 9, Col: 11},
			{Row: 9, Col: 20},
			{Row: 9, Col: 28},
			{Row: 13, Col: 6},
			{Row: 13, Col: 25},
			{Row: 16, Col: 12},
			{Row: 16, Col: 20},
			{Row: 20, Col: 3},
			{Row: 20, Col: 28},
		},
	},
	{ // 5
		Name:     Text{Row: 22, Col: 7, Chars: "\x75FIGURITS REVENGE"},
		Bonus:    2000,
		Backdrop: 0x0A,
		StartX:   23, StartY: 157,
		Bullets: 2,
		Map: [MapRows]string{
			"                                ", // 0
			"         []             []      ", // 1
			"   ==  =={}=y=  =====   []      ", // 2
			"         [] :           []      ", // 3
			"         [] :           []      ", // 4
			"            :           []      ", // 5
			"            :           []      ", // 6
			"                        []      ", // 7
			"    []                  []      ", // 8
			"   ={}=====y=====y===========   ", // 9
			"    []     :     :              ", // 10
			"    []     :     :              ", // 11
			"    []     :     :      []  S   ", // 12
			"    []                  {}==Z   ", // 13
			"    [] ===   ===   ==== []  S   ", // 14
			"    []                  []  S   ", // 15
			"    []                  []  S   ", // 16
			"   ={}73 15=73 15=73 157,,, S   ", // 17
			"    []84=26 84=26 84=268^^^ S   ", // 18
			"    []                      '   ", // 19
			"    []                          ", // 20
			"___##########################___", // 21
		},
		LadderColumns: []byte{35, 75, 195, 211},
		WavyColumns:   []byte{223},
		Bombs: []Bomb{
			{Row: 1, Col: 4, Event: Drawing{
				{Row: 2, Col: 3, Tiles: "  "},
				{Row: 8, Col: 9, Tiles: "oo"},
			}},
			{Row: 1, Col: 13, Event: Drawing{
				{Row: 2, Col: 13, Tiles: " "},
			}},
			{Row: 5, Col: 10, Event: Drawing{
				{Row: 4, Col: 9, Tiles: "  "},
				{Row: 17, Col: 10, Tiles: "  "},
				{Row: 18, Col: 10, Tiles: " "},
			}},
			{Row: 8, Col: 14, Event: Drawing{
				{Row: 9, Col: 14, Tiles: "  "},
			}},
			{Row: 8, Col: 20, Event: Drawing{
				{Row: 4, Col: 24, Tiles: "  "},
				{Row: 5, Col: 24, Tiles: "  "},
				{Row: 2, Col: 21, Tiles: "==="},
			}},
			{Row: 8, Col: 28, Event: Drawing{
				{Row: 2, Col: 21, Tiles: "   "},
			}},
			{Row: 11, Col: 8, Event: Drawing{
				{Row: 17, Col: 19, Tiles: "   "},
				{Row: 18, Col: 19, Tiles: "   "},
			}},
			{Row: 11, Col: 14, Event: Drawing{
				{Row: 17, Col: 13, Tiles: "   "},
				{Row: 18, Col: 13, Tiles: "   "},
			}},
			{Row: 11, Col: 20, Event: Drawing{
				{Row: 17, Col: 7, Tiles: "   "},
				{Row: 18, Col: 7, Tiles: "   "},
			}},
			{Row: 20, Col: 8, Event: Drawing{
				{Row: 20, Col: 9, Tiles: "o"},
			}},
			{Row: 20, Col: 14, Event: Drawing{
				{Row: 20, Col: 15, Tiles: "o"},
			}},
			{Row: 20, Col: 20, Event: Drawing{
				{Row: 21, Col: 18, Tiles: "_____"},
			}},
			{Row: 20, Col: 25},
			{Row: 20, Col: 28, Event: Drawing{
				{Row: 1, Col: 26, Down: true, Tiles: "[[[[[[[["},
				{Row: 1, Col: 27, Down: true, Tiles: "]]]]]]]]"},
				{Row: 3, Col: 3, Tiles: "=="},
			}},
		},
	},
	{ // 6
		Name:     Text{Row: 22, Col: 13, Chars: "\x75WALLS"},
		Bonus:    1500,
		Backdrop: 0x0C,
		StartX:   23, StartY: 109,
		Sprites: SpriteRange{First: 20, Count: 6},
		Map: [MapRows]string{
			"                                ", // 0
			"   []                      []   ", // 1
			"   {}=   ==   ====   ==   ={}   ", // 2
			"   []                      []   ", // 3
			"   []                      []   ", // 4
			"   []                      []   ", // 5
			"   []     TT=      =TT     []   ", // 6
			"   []     []        []     []   ", // 7
			"   []     []        []     []   ", // 8
			"   []     []        []     []   ", // 9
			"   ====== []        [] ======   ", // 10
			"          []        []          ", // 11
			"          []        []          ", // 12
			"          [] ====== []          ", // 13
			"          []        []          ", // 14
			"   ====== []        [] ======   ", // 15
			"          []        []          ", // 16
			"          [] ==  == []          ", // 17
			"          []        []          ", // 18
			"          []        []          ", // 19
			"          []        []          ", // 20
			"___###___####__##__####___###___", // 21
		},
		LadderColumns: []byte{27, 83, 163, 219},
		WavyColumns:   []byte{119, 127},
		Bombs: []Bomb{
			{Row: 1, Col: 9},
			{Row: 1, Col: 14},
			{Row: 1, Col: 17},
			{Row: 1, Col: 22},
			{Row: 5, Col: 14},
			{Row: 5, Col: 17},
			{Row: 9, Col: 8},
			{Row: 9, Col: 23},
			{Row: 12, Col: 13},
			{Row: 12, Col: 18},
			{Row: 16, Col: 13},
			{Row: 16, Col: 18},
			{Row: 20, Col: 3},
			{Row: 20, Col: 12},
			{Row: 20, Col: 19},
			{Row: 20, Col: 28},
		},
	},
	{ // 7
		Name:     Text{Row: 22, Col: 12, Chars: "\x75ZIG-ZAG"},
		Bonus:    2000,
		Backdrop: 0x05,
		StartX:   123, StartY: 157,
		Bullets: 3,
		Map: [MapRows]string{
			"                                ", // 0
			"    []         []         []    ", // 1
			"    []  ,vo===={}====ov,  []    ", // 2
			"   ={}==^`     []     `^=={}=   ", // 3
			"    []         []         []    ", // 4
			"    [] S       []       S []    ", // 5
			"   ={}=Z   y   []   y   Z={}=   ", // 6
			"    [] S   :   []   :   S []    ", // 7
			"    [] S   :   []   :   S []    ", // 8
			"    [] S   :   []   :   S []    ", // 9
			"    [] S       []       S []    ", // 10
			"    [] S       []       S []    ", // 11
			"    [] S  ===  []  ===  S []    ", // 12
			"    [] S       []       S []    ", // 13
			"    [] S       []       S []    ", // 14
			"    [] S       []       S []    ", // 15
			"    [] S  ===  []  ===  S []    ", // 16
			"    [] S       []       S []    ", // 17
			"    [] S       []       S []    ", // 18
			"    []         []         []    ", // 19
			"    []         []         []    ", // 20
			"___##########################___", // 21
		},
		LadderColumns: []byte{35, 123, 211},
		WavyColumns:   []byte{55, 191},
		Bombs: []Bomb{
			{Row: 1, Col: 3, Event: Drawing{
				{Row: 2, Col: 8, Tiles: "   "},
				{Row: 3, Col: 7, Tiles: "   "},
			}},
			{Row: 1, Col: 11, Event: Drawing{
				{Row: 2, Col: 8, Tiles: "   "},
				{Row: 3, Col: 7, Tiles: "   "},
			}},
			{Row: 1, Col: 20, Event: Drawing{
				{Row: 2, Col: 21, Tiles: "   "},
				{Row: 3, Col: 22, Tiles: "   "},
			}},
			{Row: 1, Col: 28, Event: Drawing{
				{Row: 2, Col: 21, Tiles: "   "},
				{Row: 3, Col: 22, Tiles: "   "},
			}},
			{Row: 9, Col: 8, Event: Drawing{
				{Row: 9, Col: 15, Tiles: "  "},
				{Row: 10, Col: 15, Tiles: "  "},
			}},
			{Row: 9, Col: 23, Event: Drawing{
				{Row: 9, Col: 15, Tiles: "  "},
				{Row: 10, Col: 15, Tiles: "  "},
			}},
			{Row: 13, Col: 8, Event: Drawing{
				{Row: 11, Col: 15, Tiles: "  "},
				{Row: 12, Col: 15, Tiles: "  "},
			}},
			{Row: 13, Col: 23, Event: Drawing{
				{Row: 11, Col: 15, Tiles: "  "},
				{Row: 12, Col: 15, Tiles: "  "},
			}},
			{Row: 17, Col: 8, Event: Drawing{
				{Row: 13, Col: 15, Tiles: "  "},
				{Row: 14, Col: 15, Tiles: "  "},
			}},
			{Row: 17, Col: 23, Event: Drawing{
				{Row: 13, Col: 15, Tiles: "  "},
				{Row: 14, Col: 15, Tiles: "  "},
			}},
			{Row: 20, Col: 3, Event: Drawing{
				{Row: 13, Col: 4, Tiles: "  "},
				{Row: 14, Col: 4, Tiles: "  "},
				{Row: 6, Col: 28, Down: true, Tiles: "y"},
				{Row: 7, Col: 28, Down: true, Tiles: "::::::::::::"},
			}},
			{Row: 20, Col: 13},
			{Row: 20, Col: 18},
			{Row: 20, Col: 28, Event: Drawing{
				{Row: 13, Col: 26, Tiles: "  "},
				{Row: 14, Col: 26, Tiles: "  "},
				{Row: 6, Col: 3, Down: true, Tiles: "y"},
				{Row: 7, Col: 3, Down: true, Tiles: "::::::::::::"},
			}},
		},
	},
	{ // 8
		Name:     Text{Row: 22, Col: 10, Chars: "\x75SPELLBOUND"},
		Bonus:    1500,
		Backdrop: 0x02,
		StartX:   123, StartY: 5,
		Bullets: 2,
		Map: [MapRows]string{
			"                                ", // 0
			"             S    S             ", // 1
			"   =73       Z====Z       15=   ", // 2
			"    84   =y  S    S  y=   26    ", // 3
			"          :  S    S  :          ", // 4
			"          :  S    S  :          ", // 5
			"          :  S    S  :          ", // 6
			"             S    S             ", // 7
			"             S    S             ", // 8
			"    [] 15==  S    S  ==73 []    ", // 9
			"   ={}=26    S    S    84={}=   ", // 10
			"    []       S    S       []    ", // 11
			"    []       S    S       []    ", // 12
			"    []       S    S       []    ", // 13
			"    []       S    S       []    ", // 14
			"    []       '    '       []    ", // 15
			"    []    []        []    []    ", // 16
			"   ======={}==    =={}=======   ", // 17
			"          []        []          ", // 18
			"          []        []          ", // 19
			"          []        []          ", // 20
			"___####___###______###___####___", // 21
		},
		LadderColumns: []byte{35, 83, 163, 211},
		WavyColumns:   []byte{103, 143},
		Bombs: []Bomb{
			{Row: 16, Col: 3},
			{Row: 16, Col: 28},
			{Row: 9, Col: 3},
			{Row: 20, Col: 28},
			{Row: 13, Col: 25},
			{Row: 13, Col: 6},
			{Row: 1, Col: 28},
			{Row: 20, Col: 12},
			{Row: 1, Col: 3},
			{Row: 20, Col: 19},
			{Row: 9, Col: 28},
			{Row: 20, Col: 3},
		},
	},
	{ // 9
		Name:     Text{Row: 22, Col: 11, Chars: "\x75BLACKOUT"},
		Bonus:    2000,
		Backdrop: 0x06,
		StartX:   155, StartY: 157,
		Map: [MapRows]string{
			"                                ", // 0
			"    []                          ", // 1
			"   ={}y =ov,     ,vo== S ===y   ", // 2
			"    []:   `^=ov  ^`    S    :   ", // 3
			"    []:       `        S    :   ", // 4
			"    []:                S    :   ", // 5
			"    []:        ===y   =Z=   :   ", // 6
			"    []:   ===     :    S    :   ", // 7
			"    []:           :    S    :   ", // 8
			"    []            :    S    :   ", // 9
			"    []  ====ov,   : == S    :   ", // 10
			"    []       `^=o :    S    :   ", // 11
			"    []            :    S    :   ", // 12
			"    []            :    S []     ", // 13
			"    []       []   :    S []     ", // 14
			"   ===   =  ={}        S []     ", // 15
			"             []        S []     ", // 16
			"             []   ==== S []     ", // 17
			"             []        S vv     ", // 18
			"           ,vvv        ' ``     ", // 19
			"       ,vo=^```                 ", // 20
			"___####^`________############___", // 21
		},
		LadderColumns: []byte{35, 107, 203},
		WavyColumns:   []byte{183},
		Bombs: []Bomb{
			{Row: 1, Col: 3},
			{Row: 1, Col: 6},
			{Row: 1, Col: 15},
			{Row: 1, Col: 21},
			{Row: 1, Col: 25},
			{Row: 5, Col: 13},
			{Row: 5, Col: 18},
			{Row: 5, Col: 22},
			{Row: 9, Col: 9},
			{Row: 9, Col: 21},
			{Row: 14, Col: 3},
			{Row: 16, Col: 21},
			{Row: 17, Col: 7},
			{Row: 20, Col: 3},
			{Row: 20, Col: 17},
			{Row: 20, Col: 28},
		},
	},
	{ // 10
		Name:     Text{Row: 22, Col: 5, Chars: "\x75HERE THERE EVERYWHERE"},
		Bonus:    1500,
		Backdrop: 0x07,
		StartX:   35, StartY: 157,
		Bullets: 2,
		Sprites: SpriteRange{First: 18, Count: 1},
		Map: [MapRows]string{
			"                                ", // 0
			"    []       []           []    ", // 1
			"   ={}=     ={}==       =={}    ", // 2
			"    []       []           []    ", // 3
			"    []       []           []    ", // 4
			"    []       []           []    ", // 5
			"    []   ====       ======{}=   ", // 6
			"    []                    []    ", // 7
			"    []                    []    ", // 8
			"    []                    []    ", // 9
			"   ===ov,                 []    ", // 10
			"       `^=ov,[]     S     []    ", // 11
			"           `^{}=====Z     []    ", // 12
			"             []     S     []    ", // 13
			"             []     S     []    ", // 14
			"             []        ,vo{}=   ", // 15
			"    []       []     vo=^` []    ", // 16
			"   ={}=   =====     `     []    ", // 17
			"    []                    []    ", // 18
			"    []                    []    ", // 19
			"    []                    []    ", // 20
			"___######___####____#########___", // 21
		},
		LadderColumns: []byte{35, 107, 211},
		WavyColumns:   []byte{159},
		Bombs: []Bomb{
			{Row: 1, Col: 3},
			{Row: 1, Col: 12},
			{Row: 1, Col: 24},
			{Row: 5, Col: 12},
			{Row: 5, Col: 20},
			{Row: 5, Col: 28},
			{Row: 8, Col: 3},
			{Row: 13, Col: 28},
			{Row: 17, Col: 17},
			{Row: 20, Col: 3},
			{Row: 20, Col: 12},
			{Row: 20, Col: 28},
		},
	},
	{ // 11
		Name:     Text{Row: 22, Col: 10, Chars: "\x75HATCHLINGS"},
		Bonus:    1500,
		Backdrop: 0x0B,
		StartX:   223, StartY: 147,
		Sprites: SpriteRange{First: 26, Count: 2},
		Map: [MapRows]string{
			"                                ", // 0
			"    []                    []    ", // 1
			"   ={}==ov,[]        ,vo=={}=   ", // 2
			"    []   `^{}========^`   []    ", // 3
			"    []     []             []    ", // 4
			"    []     []             []    ", // 5
			"    [] === []       S     []    ", // 6
			"    []     []  =====Z==   []    ", // 7
			"    []     []       S     []    ", // 8
			"   =====   []       S     []    ", // 9
			"           []       S     []    ", // 10
			"           []   []  S     []    ", // 11
			"       ,voy====={}= S     []    ", // 12
			"   y==y^` :     []  S y======   ", // 13
			"   :  :   :     []  S :         ", // 14
			"          :     []  S :         ", // 15
			"    []    :     []  S :         ", // 16
			"   ={}=   :     []  S :         ", // 17
			"    []    :     []  S :         ", // 18
			"    []          []        ,,,   ", // 19
			"    []                ,vo=^^^   ", // 20
			"___####__####__####__#^`________", // 21
		},
		LadderColumns: []byte{35, 91, 131, 211},
		WavyColumns:   []byte{159},
		HitSprites:    &HitSprites{Sprites: SpriteRange{First: 27, Count: 1}, Hitbox: Hitbox{Below: 8, Above: 8, Right: 6, Left: 6}},
		Bombs: []Bomb{
			{Row: 1, Col: 3, Event: Drawing{
				{Row: 7, Col: 15, Tiles: "  "},
			}},
			{Row: 1, Col: 13, Event: Drawing{
				{Row: 3, Col: 14, Tiles: "  "},
			}},
			{Row: 1, Col: 17, Event: Drawing{
				{Row: 3, Col: 19, Tiles: "  "},
			}},
			{Row: 1, Col: 21, Event: Drawing{
				{Row: 3, Col: 14, Tiles: "  "},
			}},
			{Row: 1, Col: 28, Event: Drawing{
				{Row: 3, Col: 19, Tiles: "  "},
			}},
			{Row: 5, Col: 8, Event: Drawing{
				{Row: 13, Col: 4, Tiles: "  "},
			}},
			{Row: 6, Col: 17, Event: Drawing{
				{Row: 12, Col: 13, Tiles: "  "},
			}},
			{Row: 8, Col: 3, Event: Drawing{
				{Row: 13, Col: 24, Tiles: "  "},
			}},
			{Row: 12, Col: 3, Event: Drawing{
				{Row: 13, Col: 24, Tiles: "  "},
			}},
			{Row: 12, Col: 23, Event: Drawing{
				{Row: 15, Col: 16, Down: true, Tiles: "   "},
				{Row: 15, Col: 17, Down: true, Tiles: "   "},
			}},
			{Row: 12, Col: 28, Event: Drawing{
				{Row: 7, Col: 15, Tiles: "  "},
			}},
			{Row: 20, Col: 3, Event: Drawing{
				{Row: 12, Col: 13, Tiles: "  "},
			}},
			{Row: 20, Col: 11, Event: Drawing{
				{Row: 13, Col: 4, Tiles: "  "},
			}},
			{Row: 20, Col: 18, Event: Drawing{
				{Row: 7, Col: 26, Down: true, Tiles: "  "},
				{Row: 7, Col: 27, Down: true, Tiles: "  "},
			}},
		},
	},
	{ // 12
		Name:     Text{Row: 22, Col: 11, Chars: "\x75HURRICANE"},
		Bonus:    2000,
		Backdrop: 0x03,
		StartX:   123, StartY: 157,
		Sprites: SpriteRange{First: 28, Count: 3},
		Map: [MapRows]string{
			"                                ", // 0
			"    []         []         []    ", // 1
			"   ={}==     =={}==     =={}=   ", // 2
			"    []         []         []    ", // 3
			"    []         []         []    ", // 4
			"    []         []         []    ", // 5
			"    []         []         []    ", // 6
			"    []         []         []    ", // 7
			"    []    []   []   []    []    ", // 8
			"   ======={}========{}=======   ", // 9
			"          []        []          ", // 10
			"          []        []          ", // 11
			"          []        []          ", // 12
			"          []        []          ", // 13
			"    []    []   []   []    []    ", // 14
			"   ={}========={}========={}=   ", // 15
			"    []         []         []    ", // 16
			"    []         []         []    ", // 17
			"    []         []         []    ", // 18
			"    []         []         []    ", // 19
			"    []         []         []    ", // 20
			"___####______######______####___", // 21
		},
		LadderColumns: []byte{35, 83, 123, 163, 211},
		HitSprites:    &HitSprites{Sprites: SpriteRange{First: 28, Count: 3}, Hitbox: Hitbox{Below: 12, Above: 5, Right: 11, Left: 5}},
		Bombs: []Bomb{
			{Row: 1, Col: 3, Event: Drawing{
				{Row: 15, Col: 23, Tiles: "  "},
			}},
			{Row: 1, Col: 7, Event: Drawing{
				{Row: 9, Col: 7, Tiles: "  "},
				{Row: 9, Col: 13, Tiles: "  "},
			}},
			{Row: 1, Col: 13},
			{Row: 1, Col: 18},
			{Row: 1, Col: 24, Event: Drawing{
				{Row: 9, Col: 17, Tiles: "  "},
				{Row: 9, Col: 23, Tiles: "  "},
			}},
			{Row: 1, Col: 28, Event: Drawing{
				{Row: 15, Col: 18, Tiles: "  "},
			}},
			{Row: 8, Col: 3},
			{Row: 8, Col: 28},
			{Row: 12, Col: 13},
			{Row: 12, Col: 18},
			{Row: 20, Col: 3},
			{Row: 20, Col: 13},
			{Row: 20, Col: 18},
			{Row: 20, Col: 28},
		},
	},
}
