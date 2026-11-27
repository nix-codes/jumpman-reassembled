package os7

// The BIOS sound driver. Stage 3 of the port writes it; until then the
// game is silent and these do nothing.

// SoundInit ($1FEE) sets up the driver with n sound areas and the
// cartridge's sound table at table (each entry: the sound's data address
// and its area's), and silences the chip.
func (b *BIOS) SoundInit(n int, table int) {}

// PlayIt ($1FF1) starts sound number song (from 1).
func (b *BIOS) PlayIt(song int) {}

// SoundMan ($1FF4) advances the playing sounds by one frame.
func (b *BIOS) SoundMan() {}

// PlaySongs ($1F61) sends the sounds' current notes to the chip.
func (b *BIOS) PlaySongs() {}
