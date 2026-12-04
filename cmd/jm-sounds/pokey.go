package main

import "math"

// The Atari's POKEY, as far as JM's sounds use it: four channels clocked
// at 64 kHz (AUDCTL 0), each a divider that, every AUDF+1 ticks, sends
// its output through the distortion AUDC's high bits pick. Its noise
// comes from polynomial counters run at the machine's clock.
const (
	atariClock = 1789772.5 // NTSC
	tick64k    = 28        // machine cycles per 64 kHz tick
)

type pokey struct {
	poly4, poly5, poly17 uint32
	div                  [4]int
	out                  [4]bool
	tick                 int
	phase                float64
	dcIn, dcOut          float64
}

func newPokey() *pokey { return &pokey{poly4: 1, poly5: 1, poly17: 1} }

// cycle advances the polynomial counters by one machine cycle.
func (p *pokey) cycle() {
	p.poly4 = (p.poly4<<1 | (p.poly4>>3^p.poly4>>2)&1) & 0xF
	p.poly5 = (p.poly5<<1 | (p.poly5>>4^p.poly5>>2)&1) & 0x1F
	p.poly17 = (p.poly17<<1 | (p.poly17>>16^p.poly17>>11)&1) & 0x1FFFF
}

// pulse is a channel's divider running out: the distortion decides the
// output. Bit 7 clear: only when the 5-bit counter's output is 1. Then
// bit 5 set: a square (pure tone); bit 6 set: the 4-bit counter's
// output; else the 17-bit counter's (white noise).
func (p *pokey) pulse(ch int, c uint8) {
	if c&0x80 == 0 && p.poly5&1 == 0 {
		return
	}
	switch {
	case c&0x20 != 0:
		p.out[ch] = !p.out[ch]
	case c&0x40 != 0:
		p.out[ch] = p.poly4&1 != 0
	default:
		p.out[ch] = p.poly17&1 != 0
	}
}

// render plays the frames, each 1/60 s, and returns mono samples at rate
// Hz, scaled as package psg scales the Coleco's chip: a channel at full
// volume swings a quarter of the range.
func (p *pokey) render(frames []pokeyFrame, rate int) []int16 {
	cyclesPerSample := atariClock / float64(rate)
	var out []int16
	for _, f := range frames {
		for range rate / 60 {
			p.phase += cyclesPerSample
			n := int(p.phase)
			p.phase -= float64(n)
			var sum float64
			for range n {
				p.cycle()
				if p.tick++; p.tick == tick64k {
					p.tick = 0
					for ch, r := range f {
						if p.div[ch]--; p.div[ch] < 0 {
							p.div[ch] = int(r.F)
							p.pulse(ch, r.C)
						}
					}
				}
				for ch, r := range f {
					vol := float64(r.C&0x0F) / 15 * 0.25
					if r.C&0x10 != 0 || p.out[ch] { // bit 4: the volume alone
						sum += vol
					}
				}
			}
			if n > 0 {
				sum /= float64(n)
			}
			// The same 20 Hz high-pass as package psg's.
			o := sum - p.dcIn + 0.9974*p.dcOut
			p.dcIn, p.dcOut = sum, o
			out = append(out, int16(math.Max(-1, math.Min(1, o))*32767))
		}
	}
	return out
}
