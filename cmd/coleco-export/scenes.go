package main

import (
	"bytes"
	"fmt"
	"log"
	"strings"

	"jumpman/internal/cartridge"
	"jumpman/internal/data"
	"jumpman/internal/font"
	"jumpman/internal/scene"
	"jumpman/internal/screen"
	"jumpman/internal/soundset"
)

// Scene script ops, as the ROM's RUN_SCENE reads them.
const (
	scEnd      = 0 // the scene's end
	scScreen   = 1 // backdrop, then 32 colour groups: the screen cleared, display off
	scPatterns = 2 // first character, count (0: 256), DW the patterns' address
	scNames    = 3 // DW position, count, step (1 rightward, 32 down), the characters
	scSound    = 4 // the event (sounds.inc's EV_)
	scWait     = 5 // DW frames
	scKey      = 6 // DW frames (0: no end): held until a press
	scSkip     = 7 // a press ends the scene from here on
)

// Scene screen setups, as the Go game's (package game, sceneScreen):
// "text" is TEXT_SCREEN's colours (characters $00-$7F white, $80-$A7
// dark yellow, the rest clear) and the BIOS's font; "tiles" is the play
// screen's characters, the font and the game's tiles, in player 1's
// GET READY colours.
const (
	textWhite        = 0xF0
	textYellow       = 0xA0
	textWhiteGroups  = 0x10
	textColourGroups = 0x15
)

// scenes are the cartridge's title screen and ending as scripts the ROM
// runs (TITLE_SCENE, ENDING_SCENE; 0 for none). The ROM shows them in
// Graphics II with the three thirds alike, which looks as the Go game's
// Graphics I screens. The steps it can show so far: screen, tiles, text,
// draw, sound, wait, key and skip; a scene with another is an error.
// Characters a screen doesn't set are blank on the ROM (the Go game's
// tiles screen keeps those play left).
func scenes(cart *cartridge.Cartridge) string {
	var b strings.Builder
	b.WriteString(`
; Scene scripts (RUN_SCENE): each op a byte, then its arguments.
SC_END		EQU 0	; the scene's end
SC_SCREEN	EQU 1	; backdrop, 32 colour groups: the screen cleared, display off
SC_PATTERNS	EQU 2	; first character, count (0: 256), DW the patterns
SC_NAMES	EQU 3	; DW position, count, step (1 or 32), the characters
SC_SOUND	EQU 4	; the event
SC_WAIT		EQU 5	; DW frames
SC_KEY		EQU 6	; DW frames (0: no end), held until a press
SC_SKIP		EQU 7	; a press ends the scene from here on
`)
	var blocks [][]byte // pattern data, shared by the scenes
	block := func(p []byte) int {
		for i, q := range blocks {
			if bytes.Equal(p, q) {
				return i
			}
		}
		blocks = append(blocks, p)
		return len(blocks) - 1
	}
	for _, s := range []struct {
		label string
		sc    scene.Scene
	}{{"TITLE_SCENE", cart.TitleScreen}, {"ENDING_SCENE", cart.Ending}} {
		if s.sc == nil {
			fmt.Fprintf(&b, "\n%s\tEQU 0\t; none\n", s.label)
			continue
		}
		fmt.Fprintf(&b, "\n%s:\n", s.label)
		for _, st := range s.sc {
			sceneStep(&b, st, block)
		}
		b.WriteString("\tDB SC_END\n")
	}
	for i, p := range blocks {
		fmt.Fprintf(&b, "\nSCENE_PATTERNS_%d:\n", i)
		dbLines(&b, p, 8)
	}
	return b.String()
}

// sceneStep writes a step's ops.
func sceneStep(b *strings.Builder, st scene.Step, block func([]byte) int) {
	patterns := func(first int, p []byte) {
		fmt.Fprintf(b, "\tDB SC_PATTERNS,%d,%d\n\tDW SCENE_PATTERNS_%d\n", first, len(p)/8%256, block(p))
	}
	names := func(pos, step int, chars []byte) {
		fmt.Fprintf(b, "\tDB SC_NAMES\n\tDW %d\n\tDB %d,%d,%s\n", pos, len(chars), step, hexList(chars))
	}
	switch {
	case st.Screen != nil:
		if st.Screen.Mode == scene.ModePixels {
			log.Fatal("a scene has a screen of pixels, which the ROM can't show")
		}
		var t screen.Table
		font.LoadASCII(&t)
		var groups [32]byte
		backdrop := byte(st.Screen.Backdrop)
		if st.Screen.Mode == scene.ModeTiles {
			copy(t[data.FirstTile*8:], data.TilePatterns()[:0x20*8])
			for i := range groups {
				groups[i] = data.GetReadyColours[0]
			}
		} else {
			for i := range textColourGroups {
				groups[i] = textYellow
			}
			for i := range textWhiteGroups {
				groups[i] = textWhite
			}
			backdrop |= 0xF0
		}
		fmt.Fprintf(b, "\tDB SC_SCREEN,$%02X,%s\n", backdrop, hexList(groups[:]))
		patterns(0, t[:128*8])
	case st.Tiles != nil:
		var p []byte
		for _, r := range st.Tiles.Patterns {
			rows, _ := scene.PatternBytes(r) // checked as the cartridge was read
			p = append(p, rows...)
		}
		patterns(st.Tiles.First, p)
	case st.Text != nil:
		chars, _ := scene.Chars(st.Text.Chars)
		names(st.Text.Row*scene.Cols+st.Text.Col, 1, chars)
	case st.Draw != nil:
		for _, s := range st.Draw {
			step := 1
			if s.Down {
				step = 32
			}
			tiles := make([]byte, len(s.Tiles))
			for i := range tiles {
				tiles[i] = data.MapTile(s.Tiles[i])
			}
			names(s.Row*32+s.Col, step, tiles)
		}
	case st.Sound != "":
		e, _ := soundset.Named(st.Sound)
		fmt.Fprintf(b, "\tDB SC_SOUND,EV_%s\n", label(e.Name))
	case st.Wait > 0:
		fmt.Fprintf(b, "\tDB SC_WAIT\n\tDW %d\n", st.Wait)
	case st.Key != nil:
		fmt.Fprintf(b, "\tDB SC_KEY\n\tDW %d\n", st.Key.Ticks)
	case st.Skip:
		b.WriteString("\tDB SC_SKIP\n")
	default:
		log.Fatalf("a scene step the ROM can't show yet: %s", stepName(st))
	}
}

// stepName is a step's key in the cartridge's file.
func stepName(st scene.Step) string {
	for name, set := range map[string]bool{"walk": st.Walk != nil, "birds": st.Birds != nil, "fires": st.Fires != nil,
		"dance": st.Dance != nil, "art": st.Art != nil, "colours": st.Colours != nil, "slide": st.Slide != nil,
		"marquee": st.Marquee != nil, "path": st.Path != nil, "demo": st.Demo != nil, "cycle": st.Cycle != nil,
		"shapes": st.Shapes != nil, "fill": st.Fill != nil, "print": st.Print != nil, "hues": st.Hues != nil,
		"player": st.Player != nil, "poses": st.Poses != nil, "jolt": st.Jolt != nil, "lower": st.Lower != nil} {
		if set {
			return name
		}
	}
	return "?"
}
