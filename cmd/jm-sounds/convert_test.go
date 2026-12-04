package main

import "testing"

// A tone and a noise, in sound data at $2000: the conversion plays the
// same frames on the Coleco's chip, through the BIOS's driver.
func TestConvert(t *testing.T) {
	m := make([]byte, 0x10000)
	copy(m[0x2000:], []byte{
		0x01, 0xA6, 0x79, 10, 0x3C, 5, // C4 for 10 frames, C5 for 5, volume 6
		0x01, 0xA0, 0x0A, 40, // a rest of 40 frames (over a rest's 31)
		0x01, 0xA4, 0x51, 3, 0x00, // G4 for 3, the end
	})
	copy(m[0x2100:], []byte{0x01, 0x88, 0x20, 4, 0x01, 0xC8, 0xFA, 2, 0x00}) // white noise, then the buzz

	s := jmSound{Name: "test"}
	regs0, err := play(m, voice{"main", 0x2000, 0x10})
	if err != nil {
		t.Fatal(err)
	}
	regs1, err := play(m, voice{"main", 0x2100, 0x07})
	if err != nil {
		t.Fatal(err)
	}
	// 10 + 5 + 40 + 3 frames, and the end's.
	if len(regs0) != 59 || len(regs1) != 7 {
		t.Fatalf("voices of %d and %d frames, not 59 and 7", len(regs0), len(regs1))
	}
	// The gap (priority $10): AUDF 0 in a note's last frame.
	if regs0[8].F != 0x79 || regs0[9].F != 0 || regs0[10].F != 0x3C {
		t.Errorf("frames 8-10: %v, not C4, the gap, C5", regs0[8:11])
	}
	frames := make([]pokeyFrame, len(regs0)+4)
	for i := range frames {
		if i < len(regs0) {
			frames[i][0] = regs0[i]
		}
		if i < len(regs1) {
			frames[i][1] = regs1[i]
		}
	}
	cs := convert(s, frames)
	if !cs.Used[0] || !cs.Used[1] || !cs.Clock || cs.Used[2] {
		t.Fatalf("channels %v (clock %v), not the noise, tone 1 and tone 3 for the noise's rate", cs.Used, cs.Clock)
	}
	if got := cs.Frames[0][1]; got != (chState{true, 427, 4}) {
		t.Errorf("C4 at volume 6: %+v, not period 427 (3.5 x $7A) at attenuation 4", got)
	}
	if err := check(cs, drive(cs.songs(), len(frames))); err != nil {
		t.Error(err)
	}
}
