package ambience

import (
	"github.com/egoist/mygo/ui"
	"image/jpeg"
	"os"
	"testing"
)

func TestThemes(t *testing.T) {
	if len(All) != 13 {
		t.Fatal("missing presets")
	}
	for _, s := range All {
		s.compile()
		if s.err != nil {
			t.Errorf("%s: %v", s.ID, s.err)
		}
	}
}
func TestBakePreviews(t *testing.T) {
	if os.Getenv("BILI_BAKE") != "1" {
		t.Skip("regenerate only when preset source changes")
	}
	for _, s := range All {
		t.Run(s.ID, func(t *testing.T) {
			t.Parallel()
			for _, dark := range []bool{true, false} {
				s.compile()
				if s.err != nil {
					t.Fatal(s.err)
				}
				im := ui.Render(func(c *ui.Context) { ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) { s.render(p, r, dark, 4) }) }, 384, 216, 1)
				f, e := os.Create(s.asset(dark))
				if e != nil {
					t.Fatal(e)
				}
				e = jpeg.Encode(f, im, &jpeg.Options{Quality: 94})
				f.Close()
				if e != nil {
					t.Fatal(e)
				}
			}
		})
	}
}
