package main

import (
	"fmt"
	"log"
	"strings"
)

// PROTOTYPE: the ROM's level wipe, for one transition (level 1's end
// into level 2), to measure what it costs.
//
// The wipe shows a window of 22 rows sliding up a stack of 44: the new
// level's rows on top of the old picture's. With in lines of the new
// level on, in = 8k+p, cell row r shows the last p lines of stack row
// 21-k+r, then the first 8-p of row 22-k+r: a vertical pair of tiles
// (A, B) at phase p (p 0: B alone). Over the 4 steps of one k the
// pairs stay put; only p changes. So each pair gets a key, and the ROM
// gives each key on screen a tile of its own in each third, rebuilt for
// each p.

// wipeBank is how many tiles a third has for each of the ROM's two
// banks: thirds 0 and 1 128, third 2 96 (its tiles 192-255 are the
// status panel's).
var wipeBank = [3]int{128, 128, 96}

func wipeProto(newTiles, oldTiles [playRows * 32]tile) string {
	const rows = 2 * playRows
	stack := func(r, x int) tile {
		switch {
		case r < 0:
			return tile{}
		case r < playRows:
			return newTiles[r*32+x]
		}
		return oldTiles[(r-playRows)*32+x]
	}
	// The tiles, and the pairs' keys.
	var list []tile
	tileIndex := map[tile]int{}
	addTile := func(t tile) int {
		if i, ok := tileIndex[t]; ok {
			return i
		}
		tileIndex[t] = len(list)
		list = append(list, t)
		return len(list) - 1
	}
	type pair struct{ a, b int }
	var pairs []pair
	pairKey := map[pair]int{}
	keys := make([]byte, rows*32)
	for r := range rows {
		for x := range 32 {
			p := pair{addTile(stack(r-1, x)), addTile(stack(r, x))}
			k, ok := pairKey[p]
			if !ok {
				k = len(pairs)
				pairKey[p] = k
				pairs = append(pairs, p)
			}
			keys[r*32+x] = byte(k)
		}
	}
	if len(pairs) > 256 {
		log.Fatalf("wipe: %d pairs, more than a byte numbers", len(pairs))
	}
	// Each third's keys for each k fit its bank.
	most := [3]int{}
	for k := 0; k <= playRows; k++ {
		for t := range 3 {
			seen := map[byte]bool{}
			for r := t * 8; r < min(playRows, t*8+8); r++ {
				for x := range 32 {
					seen[keys[(playRows-k+r)*32+x]] = true
				}
			}
			if len(seen) > wipeBank[t] {
				log.Fatalf("wipe: k %d, third %d: %d pairs, more than its bank's %d tiles", k, t, len(seen), wipeBank[t])
			}
			most[t] = max(most[t], len(seen))
		}
	}
	fmt.Printf("wipe 1->2: %d tiles, %d pairs, at most %v pairs a third\n", len(list), len(pairs), most)

	var b strings.Builder
	fmt.Fprintf(&b, "\n; PROTOTYPE: level 1's end wiped into level 2 (wipe.asm).\n")
	fmt.Fprintf(&b, "WP_BANK1_T2 EQU %d\n", wipeBank[2])
	fmt.Fprintf(&b, "\n; WP_KEYS: the stack's %d rows of 32 cells (level 2, then level 1's end), each the key of its pair: the tile above and its own.\nWP_KEYS:\n", rows)
	dbLines(&b, keys, 32)
	fmt.Fprintf(&b, "\n; WP_KEY_A_LO, _A_HI, _B_LO, _B_HI: each key's tiles' addresses (A the one above), 256 each.\n\tALIGN 256\n")
	addr := func(name string, of func(pair) int, hi bool) {
		fmt.Fprintf(&b, "%s:\n", name)
		for i := range 256 {
			if i%16 == 0 {
				b.WriteString("\tDB ")
			}
			t := 0
			if i < len(pairs) {
				t = of(pairs[i])
			}
			if hi {
				fmt.Fprintf(&b, "HIGH (WP_TILES+%d)", t*16)
			} else {
				fmt.Fprintf(&b, "LOW (WP_TILES+%d)", t*16)
			}
			if i%16 == 15 {
				b.WriteString("\n")
			} else {
				b.WriteString(",")
			}
		}
	}
	addr("WP_KEY_A_LO", func(p pair) int { return p.a }, false)
	addr("WP_KEY_A_HI", func(p pair) int { return p.a }, true)
	addr("WP_KEY_B_LO", func(p pair) int { return p.b }, false)
	addr("WP_KEY_B_HI", func(p pair) int { return p.b }, true)
	fmt.Fprintf(&b, "\n; WP_TILES: the stack's distinct tiles: 8 pattern bytes, then 8 colour bytes.\nWP_TILES:\n")
	for i, t := range list {
		fmt.Fprintf(&b, "\tDB %s ; %d\n", hexList(t[:]), i)
	}
	return b.String()
}
