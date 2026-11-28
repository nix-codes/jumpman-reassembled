package session

import (
	"path/filepath"
	"testing"

	"jumpman/internal/input"
	"jumpman/internal/reference/script"
)

// TestMatchesScript: on every recorded session, the input at each frame
// (and a few past the end) is what package reference/script, which the
// comparison tests replay, reads there.
func TestMatchesScript(t *testing.T) {
	paths, err := filepath.Glob("../game/testdata/sessions/*.txt")
	if err != nil || len(paths) == 0 {
		t.Fatalf("no sessions found (%v)", err)
	}
	for _, path := range paths {
		s, err := Load(path)
		if err != nil {
			t.Fatal(err)
		}
		ref, err := script.Load(path)
		if err != nil {
			t.Fatal(err)
		}
		if s.End() != ref.End() {
			t.Errorf("%s: ends at %d, the script at %d", path, s.End(), ref.End())
		}
		for f := range ref.End() + 10 {
			j := ref.At(f)
			want := input.Controller{Up: j.Up, Down: j.Down, Left: j.Left, Right: j.Right, FireLeft: j.FireLeft, FireRight: j.FireRight}
			if j.Key >= 0 {
				want.Keys[j.Key] = true
			}
			if got := s.At(f); got != want {
				t.Fatalf("%s frame %d: %+v, the script %+v", path, f, got, want)
			}
		}
	}
}

// TestParseErrors: what a session can't have.
func TestParseErrors(t *testing.T) {
	for _, text := range []string{"12", "a-3:up", "5-3:up", "1:jump", "1:key10", "-1:up"} {
		if _, err := Parse(text); err == nil {
			t.Errorf("%q: no error", text)
		}
	}
	s, err := Parse("; a comment\npoke 7051=05 at 839D\n0-2:right, 1:keystar\n4:none")
	if err != nil {
		t.Fatal(err)
	}
	if !s.At(1).Right || !s.At(1).Keys[input.KeyStar] || s.At(3).Right || s.End() != 5 {
		t.Fatalf("frame 1 %+v, frame 3 %+v, end %d", s.At(1), s.At(3), s.End())
	}
}
