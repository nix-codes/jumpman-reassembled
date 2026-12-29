package modernsound

// Kind is one of the modern sounds there are to choose from: what plays the
// same cues, each in its own way.
type Kind int

const (
	Ensemble Kind = iota // synths with harmony, a hall and designed effects (band.go)
	SID                  // a chip much like the Commodore 64's: one hard, clear sawtooth a voice, dry (chip.go)
	Saws                 // the same, each voice three sawtooths wide, in stereo
	Sync                 // the same, its sawtooths torn by hard sync
	kinds
)

var kindNames = [kinds]string{"ensemble", "sid", "saws", "sync"}

func (k Kind) String() string { return kindNames[k] }

// Next is the kind after k, the first after the last.
func (k Kind) Next() Kind { return (k + 1) % kinds }

// KindNamed is the kind called name.
func KindNamed(name string) (Kind, bool) {
	for k, n := range kindNames {
		if n == name {
			return Kind(k), true
		}
	}
	return 0, false
}

// player plays cues, a frame's at a time, and gives a sample at a time.
type player interface {
	cue(c cue)
	next() (left, right float64)
}

func newPlayer(k Kind) player {
	switch k {
	case SID:
		return newChip(&sidStyle)
	case Saws:
		return newChip(&sawsStyle)
	case Sync:
		return newChip(&syncStyle)
	}
	return newBand()
}
