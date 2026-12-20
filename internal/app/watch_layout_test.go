package app

import (
	"math"
	"testing"
	"time"

	"douyin/internal/bili"
	"github.com/egoist/mygo/ui"
)

func TestWatchUsesWindowSize(t *testing.T) {
	a := testShell(t)
	p := &watch{item: item{Video: bili.Video{Title: "宽屏视频", Desc: "视频简介", Owner: bili.Author{Name: "测试作者"}}}, side: "推荐", loading: true}
	a.watch = p
	tt := ui.NewTester(a.view, 1280, 820)
	for _, window := range [][2]int{{820, 570}, {1280, 820}, {1366, 768}, {1920, 1080}, {2484, 1376}, {2560, 1440}, {3440, 1440}, {3840, 2160}, {940, 1370}, {1280, 820}} {
		w, h := window[0], window[1]
		tt.SetSize(w, h)
		tt.Frame()
		box, ok := tt.Find("视频播放区")
		if !ok {
			t.Fatal("stage missing", tt.Texts())
		}
		action, ok := tt.Find("简介")
		if !ok || action.Y+action.H > float32(h) || action.X+action.W > float32(w) {
			t.Fatalf("%v: action outside window %+v", window, action)
		}
		tabs, ok := tt.Find("推荐")
		if !ok || tabs.Y+tabs.H > float32(h) || tabs.X+tabs.W > float32(w) {
			t.Fatalf("%v: tabs outside window %+v", window, tabs)
		}
		if box.X > 38 || box.Y > 145 || box.W < float32(w)*.58 || box.H-controlsHeight < 246 {
			t.Errorf("%v: underused stage %v", window, box)
		}
		if h > w && tabs.Y < box.Y+box.H {
			t.Errorf("narrow window did not stack panels")
		}
		if h < w && tabs.X <= box.X+box.W {
			t.Errorf("%v: sidebar overlaps picture", window)
		}
		t.Logf("%dx%d -> %.0fx%.0f, left %.0f, top %.0f", w, h, box.W, box.H-controlsHeight, box.X, box.Y)
		if w == 2484 && (box.W < 1850 || box.H-controlsHeight < 1020) {
			t.Errorf("wide window still constrained %v", box)
		}
		tt.Key(0, ui.KeyF)
		tt.Frame()
		full, ok := tt.Find("视频播放区")
		if !ok || full.X != 0 || full.Y != 0 || full.W != float32(w) || full.H != float32(h) || tt.HasText("推荐") {
			t.Fatalf("fullscreen %v: %+v", window, full)
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if restored, _ := tt.Find("视频播放区"); restored != box {
			t.Fatalf("did not restore layout: %v -> %v", box, restored)
		}
	}
}

func TestPictureAspectAndAnnotations(t *testing.T) {
	for _, ratio := range []float32{16.0 / 9, 4.0 / 3, 9.0 / 16, 2.39, 1} {
		for _, size := range [][2]float32{{2484, 1376}, {1600, 900}, {820, 570}, {3440, 1440}, {1080, 1920}} {
			w, h := size[0], size[1]
			r := containedFrame(w, h, ratio)
			if math.Abs(float64(r.W/r.H-ratio)) > .0001 || r.X < 0 || r.Y < 0 || r.X*2+r.W != w || r.Y*2+r.H != h || r.W < w-1 && r.H < h-1 {
				t.Errorf("fit %v at %v: %+v", size, ratio, r)
			}
		}
	}
}
func checkFullPlayer(t *testing.T, tt *ui.Tester, p *watch) {
	t.Helper()
	originalDesc := p.Desc
	defer func() { p.Desc = originalDesc; p.sub = -1; p.subs = nil }()
	p.Desc = "测试视频简介"
	p.sub = 0
	p.subs = []bili.SubtitleCue{{To: time.Minute, Text: "自适应字幕位置测试"}}
	checkSubtitle := func() {
		t.Helper()
		tt.Frame()
		sub, ok := tt.Find("自适应字幕位置测试")
		progress, visible := tt.Find("播放进度")
		if !ok || !visible || sub.Y+sub.H >= progress.Y || sub.Y < 1 {
			t.Fatalf("subtitle and control placement: sub=%+v progress=%+v", sub, progress)
		}
	}
	tt.SetSize(2484, 1376)
	tt.Frame()
	picture, ok := tt.Find("播放或暂停")
	if !ok || picture.W < 1850 || picture.H < 1020 {
		t.Fatalf("actual player undersized %+v", picture)
	}
	t.Logf("live picture %.0fx%.0f", picture.W, picture.H)
	checkSubtitle()
	saveFrame(t, tt, "adaptive-window")
	tt.Key(0, ui.KeyF)
	tt.Frame()
	tt.Advance(time.Millisecond * 40)
	full, ok := tt.Find("播放或暂停")
	if !ok || full.W != 2484 || full.H != 1376 || tt.HasText("简介") {
		t.Fatalf("actual fullscreen %+v", full)
	}
	checkSubtitle()
	saveFrame(t, tt, "adaptive-full")
	tt.SetSize(1920, 1080)
	tt.Frame()
	if screen, _ := tt.Find("播放或暂停"); screen.W != 1920 || screen.H != 1080 {
		t.Fatalf("resize while fullscreen %+v", screen)
	}
	checkSubtitle()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if err := tt.Click("全屏  F"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if r, _ := tt.Find("视频播放区"); r.W != 1920 || r.H != 1080 {
		t.Fatalf("fullscreen control yielded %+v", r)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.SetSize(1280, 820)
	tt.Frame()
}
