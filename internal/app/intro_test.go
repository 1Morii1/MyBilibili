package app

import (
	"github.com/egoist/mygo/ui"
	"testing"
	"time"
)

func TestGlassReveal(t *testing.T) {
	a := testShell(t)
	a.startIntro()
	tt := ui.NewTester(a.view, 1280, 820)
	if !tt.HasText("跳过开场动画") || a.intro.bmp == nil {
		t.Fatal("intro not showing")
	}
	tt.Advance(1470 * time.Millisecond)
	saveFrame(t, tt, "intro-dark")
	tt.Advance(2600 * time.Millisecond)
	saveFrame(t, tt, "intro-flight")
	if !a.intro.active || a.intro.frame != 106 {
		t.Fatal("missing brand flight", a.intro.frame)
	}
	tt.Advance(550 * time.Millisecond)
	tt.Frame()
	if a.intro.active || a.intro.bmp != nil || !tt.HasText("推荐") {
		t.Fatal("intro did not release")
	}
	a.pref.Dark = false
	a.startIntro()
	tt.Frame()
	tt.Advance(time.Second)
	saveFrame(t, tt, "intro-light")
	tt.ClickAt(470, 200)
	tt.Advance(320 * time.Millisecond)
	tt.Frame()
	if a.intro.active {
		t.Fatal("intro click failed")
	}
	a.startIntro()
	tt.Frame()
	tt.Key(0, ui.KeySpace)
	tt.Advance(320 * time.Millisecond)
	tt.Frame()
	if a.intro.active {
		t.Fatal("intro keyboard skip failed")
	}
	a.pref.Reduced = true
	a.startIntro()
	tt.Frame()
	if a.intro.active {
		t.Fatal("reduce motion ignored")
	}
}
