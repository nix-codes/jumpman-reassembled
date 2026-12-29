package main

// fadeFrames is how many frames F9's change of graphics takes. The sound's
// takes as long (modernsound).
const fadeFrames = 20

// fade is how far the picture has gone from the original's graphics, 0, to
// the modern ones, fadeFrames.
type fade struct {
	at    int
	drawn bool // the picture has been drawn since the last step
}

// step moves a frame towards the modern graphics if on, else away from them.
// It waits for the picture: the first modern one can take a while, and
// Ebitengine then makes up for lost updates, which would skip the fade.
func (f *fade) step(on bool) {
	if !f.drawn {
		return
	}
	f.drawn = false
	if on {
		f.at = min(fadeFrames, f.at+1)
	} else {
		f.at = max(0, f.at-1)
	}
}

// set goes all the way at once.
func (f *fade) set(on bool) {
	f.at = 0
	if on {
		f.at = fadeFrames
	}
}

// classic is how much of the original's graphics shows over the modern
// ones, 0 to 1, starting and ending gently.
func (f *fade) classic() float32 {
	x := 1 - float32(f.at)/fadeFrames
	return x * x * (3 - 2*x)
}
