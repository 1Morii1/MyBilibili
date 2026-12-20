package app

// The frames come from the local MARGIN Glass Reveal engine. The landing
// is laid out live so resizing or switching DPI cannot miss the brand.
import (
	"embed"
	"fmt"
	"github.com/egoist/mygo/ui"
	"time"
)

//go:embed intro/*.webp intro/tv.svg
var revealAssets embed.FS
var tvLogo = func() *ui.SVG { data, _ := revealAssets.ReadFile("intro/tv.svg"); return ui.MustParseSVG(data) }()

type reveal struct {
	active      bool
	start, skip time.Time
	frame       int
	bmp         *ui.Bitmap
}

func (a *app) startIntro() {
	a.intro = reveal{active: true, frame: -1}
	if a.win != nil {
		a.win.Invalidate()
	}
}
func (a *app) skipIntro(now time.Time) {
	if a.intro.skip.IsZero() {
		a.intro.skip = now
	}
}

// CSS cubic-bezier(.65,0,.35,1) as used by the extension.
func revealEase(x float32) float32 {
	if x <= 0 {
		return 0
	}
	if x >= 1 {
		return 1
	}
	low, high := float32(0), float32(1)
	for range 15 {
		t := (low + high) / 2
		u := 1 - t
		if 1.95*u*u*t+1.05*u*t*t+t*t*t < x {
			low = t
		} else {
			high = t
		}
	}
	return high * high * (3 - 2*high)
}
func (a *app) introView(c *ui.Context) {
	s := &a.intro
	if !s.active {
		return
	}
	if a.watch != nil || !a.current.front() || a.modal != "" || a.pref.Reduced || c.Preferences().ReduceMotion {
		*s = reveal{}
		return
	}
	now := c.Now()
	if s.start.IsZero() {
		s.start = now
	}
	elapsed := now.Sub(s.start)
	if len(c.KeysDown()) > 0 {
		a.skipIntro(now)
	}
	if elapsed >= 4500*time.Millisecond || !s.skip.IsZero() && now.Sub(s.skip) >= 250*time.Millisecond {
		*s = reveal{}
		c.After(0)
		return
	}
	idx := min(105, int(elapsed*30/time.Second))
	flying := elapsed >= 3750*time.Millisecond
	if flying {
		idx = 106
	}
	if !s.skip.IsZero() && s.bmp != nil {
		idx = s.frame
	}
	if idx != s.frame {
		mode := choose(a.pref.Dark, "dark", "light")
		data, err := revealAssets.ReadFile(fmt.Sprintf("intro/%s-%d.webp", mode, idx))
		if err == nil {
			s.bmp, err = ui.DecodeBitmap(data)
		}
		if err != nil {
			*s = reveal{}
			c.After(0)
			return
		}
		s.frame = idx
	}
	w, h := c.Size()
	f := float32(elapsed-3750*time.Millisecond) / float32(time.Second)
	fade := float32(1)
	if flying {
		fade = 1 - revealEase(f/.5)
	}
	skipAlpha := float32(1)
	if !s.skip.IsZero() {
		skipAlpha = 1 - revealEase(float32(now.Sub(s.skip))/float32(250*time.Millisecond))
	}
	ui.Overlay(c.Key("opening"), func() {
		cover := fill(ui.ButtonBase(c.Key("skip-intro"))).Modal().FocusRing(false).AutoFocus().Label("跳过开场动画")
		cover.HandleInput(func(e ui.InputEvent) bool {
			if e.Kind == ui.InputPointerDown || e.Kind == ui.InputScroll || e.Kind == ui.InputKeyDown {
				a.skipIntro(c.Now())
				return true
			}
			return false
		})
		if cover.Clicked() || cover.OverlayShortcut(0, ui.KeyEscape) {
			a.skipIntro(now)
		}
		cover.Children(func() {
			fill(ui.Image(c, s.bmp)).Fit(ui.Cover).Opacity(max(0, fade*skipAlpha)).PassThrough()
			if flying {
				k := revealEase(f / .75)
				pad, _ := a.homeGrid(w)
				x, y := w*.5+(pad+18-w*.5)*k, h*.5+(30-h*.5)*k
				from := max(w/1152, h/720) * 204.8 * .62 * .961 * choose(a.pref.Dark, float32(.9), .8)
				size := from + (34-from)*k
				color := blendColor(choose(a.pref.Dark, white, ui.Hex("#00aeec")), a.ink, float64(k))
				ui.Icon(c.Key("landing-logo"), tvLogo).Absolute().Left(x-size/2).Top(y-size*21/48).Size(size, size*21/24).TextColor(color).Opacity(skipAlpha).PassThrough()
			}
		})
	})
	if flying || !s.skip.IsZero() {
		c.AnimationFrame()
	} else {
		c.After(time.Second/30 - elapsed%(time.Second/30))
	}
}
