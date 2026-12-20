package main

import (
	"fmt"
	"log"
	"strings"

	"jumpman/internal/cartridge"
	"jumpman/internal/soundset"
)

// The ROM's level wipe (Jumpman's opening, wipe.asm), for a cartridge
// whose "opening" is "wipe".
//
// The wipe shows a window of 22 rows sliding up a stack of 44: the new
// level's rows as it starts, on top of the old picture: the level before
// at its end (every bomb taken), or a blank screen. With in lines of the
// new level on, in = 8k+p, cell row r shows the last p lines of stack
// row 21-k+r, then the first 8-p of row 22-k+r: a vertical pair of tiles
// (A, B). Over the 4 steps of one k the pairs stay put; only p changes.
// The ROM gives each distinct pair on screen a tile of its own in each
// third, rebuilt for each p, from two banks of tiles a third (wipeBank).
//
// The pairs come from the levels, not from each transition: each level's
// pairs are numbered (keys) over its start and its end, the tile above
// row 0 being the empty tile, 0. The ROM keys the stack's rows from the
// new level's start keys, the old level's end keys, and between them the
// one row whose pairs join the two pictures (stack row 22: the new
// level's bottom row above the old one's top row), whose pairs it finds
// as the wipe starts. A blank old picture is one pair, (0, 0).

// wipeBank is how many tiles a third has for each of the ROM's two
// banks: thirds 0 and 1 128, third 2 96 (its tiles 192-255 are the
// status panel's).
var wipeBank = [3]int{128, 128, 96}

// wipeKeys are a level's pairs and keys: its start's, and its end's
// where they differ.
type wipeKeys struct {
	pairs  [][2]byte           // each key's tiles, the one above first
	start  [playRows * 32]byte // each cell's key as the level starts
	end    [playRows * 32]byte // and at its end (row 0's unused: the joining row)
	top    [32]byte            // the end's top row's tiles
	bottom [32]byte            // the start's bottom row's tiles
}

func levelWipeKeys(n int, starts, ends [playRows * 32]tile, bombs [][]cellChange) *wipeKeys {
	list := uniqueTiles(starts, bombs)
	if list[0] != (tile{}) {
		log.Fatalf("level %d: tile 0 isn't empty", n)
	}
	index := map[tile]byte{}
	for i, t := range list {
		index[t] = byte(i)
	}
	w := &wipeKeys{}
	keyOf := map[[2]byte]int{}
	key := func(a, b byte) byte {
		p := [2]byte{a, b}
		k, ok := keyOf[p]
		if !ok {
			k = len(w.pairs)
			keyOf[p] = k
			w.pairs = append(w.pairs, p)
		}
		return byte(k)
	}
	above := func(pic *[playRows * 32]tile, cell int) byte {
		if cell < 32 {
			return 0
		}
		return index[pic[cell-32]]
	}
	for cell := range starts {
		w.start[cell] = key(above(&starts, cell), index[starts[cell]])
	}
	for cell := 32; cell < len(ends); cell++ {
		w.end[cell] = key(above(&ends, cell), index[ends[cell]])
	}
	for x := range 32 {
		w.top[x] = index[ends[x]]
		w.bottom[x] = index[starts[(playRows-1)*32+x]]
	}
	if len(w.pairs) > 256 {
		log.Fatalf("level %d: wipe: %d pairs, more than a byte numbers", n, len(w.pairs))
	}
	return w
}

// wipeFit checks that every k of the wipe from old (nil: blank) into new
// fits each third's bank, and returns the most tiles each third uses.
func wipeFit(name string, old, new *wipeKeys) (most [3]int) {
	for k := 0; k <= playRows; k++ {
		for t := range 3 {
			newKeys, oldKeys := map[byte]bool{}, map[byte]bool{}
			joining := map[[2]byte]bool{}
			for r := t * 8; r < min(playRows, t*8+8); r++ {
				s := playRows - k + r // the stack's row
				for x := range 32 {
					switch {
					case s < playRows:
						newKeys[new.start[s*32+x]] = true
					case s == playRows:
						var top byte // a blank old picture's: 0
						if old != nil {
							top = old.top[x]
						}
						joining[[2]byte{new.bottom[x], top}] = true
					case old == nil:
						oldKeys[0] = true
					default:
						oldKeys[old.end[(s-playRows)*32+x]] = true
					}
				}
			}
			n := len(newKeys) + len(joining) + len(oldKeys)
			if n > wipeBank[t] {
				log.Fatalf("wipe %s: k %d, third %d: %d tiles, more than its bank's %d", name, k, t, n, wipeBank[t])
			}
			most[t] = max(most[t], n)
		}
	}
	return most
}

// wipe is wipe.inc: OPENING_WIPE, and for a wiping cartridge each level's
// wipe data, Ln_WIPE: its keys, pairs, end's top row and end's keys.
// Every way a level can open must fit the ROM's banks: from a blank
// screen, or from any level's end.
func wipe(cart *cartridge.Cartridge, starts, ends [][playRows * 32]tile, bombs [][][]cellChange) string {
	var b strings.Builder
	if cart.Opening != cartridge.Wipe {
		b.WriteString("\n; The cartridge's levels don't open with the wipe.\n")
		for i := range starts {
			fmt.Fprintf(&b, "L%d_WIPE EQU 0\n", i+1)
		}
		return b.String()
	}
	keys := make([]*wipeKeys, len(starts))
	for i := range starts {
		keys[i] = levelWipeKeys(i+1, starts[i], ends[i], bombs[i])
	}
	// WP_CONVERT and WP_RESTORE show a level's end and start in bank 1,
	// each distinct tile of a third once.
	for i := range starts {
		for _, pic := range []*[playRows * 32]tile{&starts[i], &ends[i]} {
			for t := range 3 {
				seen := map[tile]bool{}
				for c := t * 256; c < min(len(pic), t*256+256); c++ {
					seen[pic[c]] = true
				}
				if len(seen) > wipeBank[t] {
					log.Fatalf("wipe: level %d, third %d: %d distinct tiles, more than its bank's %d", i+1, t, len(seen), wipeBank[t])
				}
			}
		}
	}
	var most [3]int
	for i, w := range keys {
		// The openings the ROM plays: from a blank screen, and from the
		// level before's end (the last's before the first).
		for _, j := range []int{-1, (i + len(keys) - 1) % len(keys)} {
			name, old := fmt.Sprintf("blank -> %d", i+1), (*wipeKeys)(nil)
			if j >= 0 {
				name, old = fmt.Sprintf("%d -> %d", j+1, i+1), keys[j]
			}
			m := wipeFit(name, old, w)
			for t := range 3 {
				most[t] = max(most[t], m[t])
			}
		}
	}
	size := 0
	for i, w := range keys {
		p := fmt.Sprintf("L%d_WIPE", i+1)
		fmt.Fprintf(&b, "\n; Level %d's wipe (wipe.asm's WR_): its keys, pairs and end's top row, then each row's end keys that differ.\n", i+1)
		fmt.Fprintf(&b, "%s:\n\tDW %s_KEYS,%s_PAIRS,%s_TOP\n", p, p, p, p)
		var rows []string
		for r := range playRows {
			rows = append(rows, fmt.Sprintf("%s_ROW%d", p, r))
		}
		fmt.Fprintf(&b, "\tDW %s\n", strings.Join(rows, ","))
		fmt.Fprintf(&b, "; %s_KEYS: each cell's key as the level starts (row 0's tile above: 0, empty).\n%s_KEYS:\n", p, p)
		dbLines(&b, w.start[:], 32)
		fmt.Fprintf(&b, "; %s_PAIRS: each key's tiles: the one above, then the cell's own.\n%s_PAIRS:\n", p, p)
		var pairs []byte
		for _, pr := range w.pairs {
			pairs = append(pairs, pr[0], pr[1])
		}
		dbLines(&b, pairs, 32)
		fmt.Fprintf(&b, "; %s_TOP: the end's top row's tiles.\n%s_TOP:\n", p, p)
		dbLines(&b, w.top[:], 32)
		fmt.Fprintf(&b, "; %s_ROWn: the end's keys in row n where they differ from the start's: column, key; $FF ends them (row 0's: none, the joining row).\n", p)
		patch := 0
		for r := range playRows {
			var bs []byte
			for x := range 32 {
				if cell := r*32 + x; r > 0 && w.end[cell] != w.start[cell] {
					bs = append(bs, byte(x), w.end[cell])
				}
			}
			bs = append(bs, 0xFF)
			fmt.Fprintf(&b, "%s:\n\tDB %s\n", rows[r], hexList(bs))
			patch += len(bs)
		}
		size += 6 + 2*playRows + len(w.start) + len(pairs) + len(w.top) + patch
	}
	fmt.Printf("wipe: %d bytes of data; at most %v tiles a third, of %v\n", size, most, wipeBank)
	return b.String()
}

// cartInc is cart.inc: the cartridge's settings the ROM assembles by
// (EQUs only, included before the code).
func cartInc(cart *cartridge.Cartridge) string {
	set := cart.SoundSet
	if set == nil {
		set = soundset.JMJ
	}
	var b strings.Builder
	fmt.Fprintf(&b, "\n; OPENING_WIPE: 1 if levels open with Jumpman's wipe (wipe.asm), 0 if they're drawn at once.\nOPENING_WIPE EQU %d\n", b2i(cart.Opening == cartridge.Wipe))
	fmt.Fprintf(&b, "; WP_BANK1_T2: the bottom third's bank 1 of the wipe's tiles starts at this tile.\nWP_BANK1_T2 EQU %d\n", wipeBank[2])
	fmt.Fprintf(&b, "; TUNE_BEFORE_APPEAR: 1 if the player appears once the level-start tune is over.\nTUNE_BEFORE_APPEAR EQU %d\n", b2i(set.TuneBeforeAppear))
	return b.String()
}
