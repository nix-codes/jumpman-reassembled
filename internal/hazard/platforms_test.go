package hazard

import (
	"fmt"
	"strings"
	"testing"

	"jumpman/internal/screen"
)

const aPlatform = `{"kind": "platforms", "platforms": [{"x": 74, "y": 94, "colour": 4, "path": "a"}],
	"paths": {"a": [[0, 1, 2], [1, 0, 2], [-1, -1, 2], {"go": "a"}]}}`

func TestPlatformSettings(t *testing.T) {
	for _, tt := range []struct{ old, new, want string }{
		{`[{"x": 74, "y": 94, "colour": 4, "path": "a"}]`, `[]`, `"platforms" has 0`},
		{`"colour": 4`, `"colour": 1`, `"colour" is 1`},
		{`"path": "a"`, `"path": "z"`, `"path" is "z"`},
		{`"x": 74`, `"x": 224`, `on path "a" it goes to x 227, y 96: x should be 8-224`},
		{`[1, 0, 2]`, `{"when": "top left", "go": "a"}`, `"when" is "top left"`},
	} {
		object := strings.Replace(aPlatform, tt.old, tt.new, 1)
		if _, _, err := Parse([]byte(object), Level{}); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: error %v, want %q", tt.new, err, tt.want)
		}
	}
}

// TestPlatforms: a step every tick, a move of n steps taking n; they hold the
// player up where the last frame showed them, but not one a bullet touches;
// and they stand still past a dead player, unless a bullet touches them.
func TestPlatforms(t *testing.T) {
	p := mustNew(t, aPlatform).(*platforms)
	w := &fakeWorld{speed: 4}
	p.Start(w)
	s := make([]screen.Sprite, p.Sprites())
	if p.Draw(s); s[0].Y != hiddenY || len(p.Floor()) != 0 {
		t.Error("it's there before play")
	}
	was := ""
	for i, want := range strings.Fields("74,95 74,96 75,96 77,96 75,95 74,94 74,95") {
		p.Frame(w)
		if f := p.Floor(); i == 0 && len(f) != 0 || i > 0 && (len(f) != 1 || fmt.Sprintf("%d,%d", f[0].X, f[0].Y) != was) {
			t.Errorf("step %d: the player stands on %v, want %s", i+1, f, was)
		}
		p.Draw(s)
		if got := fmt.Sprintf("%d,%d", s[0].X, s[0].Y+1); got != want || s[1].X != s[0].X+16 || s[0].Pattern != 0xA4+8*byte((i+1)&1) || s[1].Pattern != s[0].Pattern+4 {
			t.Errorf("step %d: drawn as %+v, want at %s", i+1, s, want)
		}
		was = want
		for range 3 {
			p.Frame(w)
		}
	}
	w.shot = true
	if p.Frame(w); len(p.Floor()) != 0 {
		t.Error("it holds up a player a bullet touches")
	}
	at := func() string { p.Draw(s); return fmt.Sprint(s[0].X, s[0].Y) }
	w.shot = false
	still := at()
	for range 40 {
		p.DeadFrame(w, Lying)
	}
	if at() != still {
		t.Error("it moves while the player is dead")
	}
	w.shot = true
	for range 4 {
		p.DeadFrame(w, Lying)
	}
	if at() == still {
		t.Error("a bullet over the dead player doesn't set it going")
	}
}
