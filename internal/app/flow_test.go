package app

import (
	"github.com/egoist/mygo/ui"
	"os"
	"testing"
	"time"
)

// TestPublicNavigation uses an isolated guest profile. No account operations.
func TestPublicNavigation(t *testing.T) {
	if os.Getenv("BILI_PUBLIC_TEST") != "1" {
		t.Skip("uses live public Bilibili endpoints")
	}
	a := testShell(t)
	events := make(chan func(), 32)
	a.dispatch = func(fn func()) {
		select {
		case events <- fn:
		case <-a.ctx.Done():
		}
	}
	a.pref.Volume = 0
	a.pref.NoDM = false
	tt := ui.NewTester(a.view, 1280, 820)
	wait := func(desc string, ready func() bool) {
		t.Helper()
		until := time.Now().Add(25 * time.Second)
		for !ready() {
			select {
			case fn := <-events:
				fn()
			case <-time.After(35 * time.Millisecond):
			}
			tt.Frame()
			tt.Advance(time.Millisecond * 32)
			if a.watch != nil && a.watch.err != "" {
				t.Fatal(a.watch.err)
			}
			if time.Now().After(until) {
				t.Fatalf("%s timeout: %q", desc, tt.Texts())
			}
		}
		t.Log(desc)
	}
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	a.goTo(route{kind: home}, false)
	wait("home", func() bool { return len(a.current.items) > 0 })
	initial := a.current.items[0].BVID
	old := a.current.seen
	click("换一批")
	if len(a.current.items) == 0 {
		t.Fatal("empty during refresh")
	}
	wait("fresh batch", func() bool { return a.current.previous != nil && !a.current.swap })
	for _, it := range a.current.items {
		if old[it.BVID] {
			t.Fatal("duplicate across refresh")
		}
	}
	click("上一批")
	wait("previous batch", func() bool { return len(a.current.items) > 0 && a.current.items[0].BVID == initial })
	tt.Key(ui.Ctrl, ui.KeyK)
	tt.Type("故宫")
	tt.Key(0, ui.KeyEnter)
	wait("search", func() bool { return a.current.kind == search && len(a.current.items) > 0 })
	tt.Frame()
	saveFrame(t, tt, "results")
	tt.ClickAt(145, 309)
	if a.watch == nil {
		t.Fatal("cover didn't open")
	}
	tt.Key(0, ui.KeyEscape)
	if a.watch != nil {
		t.Fatal("back during loading failed")
	}
	// Submitting a BV opens the native player, including its async track loaders.
	a.submit("BV1GJ411x7h7")
	wait("real player", func() bool { return a.watch != nil && a.watch.vp != nil && a.watch.vp.live.Position() > time.Second })
	p := a.watch
	tt.Key(0, ui.KeySpace)
	if !p.paused {
		t.Fatal("pause button")
	}
	tt.Key(0, ui.KeySpace)
	if p.paused {
		t.Fatal("resume")
	}
	tt.Key(0, ui.KeyF)
	if !a.full {
		t.Fatal("enter fullscreen")
	}
	tt.Key(0, ui.KeyEscape)
	if a.full {
		t.Fatal("leave fullscreen")
	}
	tt.Key(0, ui.KeyT)
	if !a.theater || !tt.HasText("弹幕输入框") {
		t.Fatal("missing cinema mode composer", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	if a.theater || a.watch != p {
		t.Fatal("cinema exit lost playback")
	}
	click("音量")
	if !tt.HasText("音量大小") {
		t.Fatal("volume flyout not displayed")
	}
	saveFrame(t, tt, "volume")
	tt.Key(0, ui.KeyEscape)
	if p.bar.menu != "" || a.watch != p {
		t.Fatal("volume menu escape")
	}
	click("弹幕设置")
	if !tt.HasText("弹幕字号") {
		t.Fatal("missing danmaku menu")
	}
	saveFrame(t, tt, "dmoptions")
	tt.Key(0, ui.KeyEscape)
	if r, ok := tt.Find("播放进度"); ok {
		tt.Move(r.X+r.W*.25, r.Y+r.H*.5)
		tt.Advance(time.Millisecond * 80)
		if !p.bar.tip {
			t.Fatal("seek preview not visible")
		}
		saveFrame(t, tt, "seek-preview")
		tt.Move(r.X, r.Y-40)
	}
	click("1×")
	click("1.25×")
	if a.pref.Speed != 1.25 {
		t.Fatal("speed")
	}
	click("评论")
	wait("comments", func() bool { return !p.commentsBusy && len(p.comments) > 0 })
	tt.Frame()
	saveFrame(t, tt, "public-comments")
	click("最新")
	wait("newest comments", func() bool { return p.chat.sort == 2 && !p.commentsBusy && len(p.comments) > 0 })
	tt.Frame()
	saveFrame(t, tt, "newest-comments")
	click("推荐")
	wait("danmaku", func() bool { return len(p.bullets) > 0 })
	tt.Frame()
	saveFrame(t, tt, "live")
	click(p.pb.QualityLabel)
	saveFrame(t, tt, "quality")
	for _, d := range p.pb.FallbackDASH {
		t.Log("available", d.Video.ID, d.Video.Codecs)
	}
	click("清晰 480P")
	wait("change quality", func() bool { return !p.loading && p.vp != nil && p.vp.live.Position() > time.Second })
	t.Log("quality", p.pb.QualityLabel)
	if p.pb.Quality != 32 {
		t.Errorf("requested 480p, got %d", p.pb.Quality)
	}
	p.seek(21 * time.Second)
	wait("seek", func() bool { return p.vp.live.Position() >= 20*time.Second && !p.vp.live.Seeking() })
	tt.Key(0, ui.KeyEscape)
	if a.watch != nil || a.current.kind != search {
		t.Fatal("failed to return to search")
	}
	click("观看历史")
	if len(a.current.items) != 1 {
		t.Fatal("missing progress")
	}
	tt.ClickAt(146, 316)
	wait("resume", func() bool { return a.watch != nil && a.watch.vp != nil && a.watch.vp.live.Position() > 19*time.Second })
	a.closeVideo()
	a.goTo(route{kind: anime}, false)
	wait("bangumi", func() bool { return len(a.current.items) > 0 })
	if a.current.items[0].Season == 0 {
		t.Fatal("missing season ID")
	}
	a.goTo(route{kind: hot}, false)
	wait("popular", func() bool { return len(a.current.items) > 0 })
	a.goTo(route{kind: updates}, false)
	tt.Frame()
	if !tt.HasText("扫码登录") {
		t.Fatalf("guest prompt: %v", tt.Texts())
	}
	click("扫码登录")
	wait("QR prompt", func() bool { return a.qr != nil })
	tt.Key(0, ui.KeyEscape)
	if a.modal != "" {
		t.Fatal("close login")
	}
	a.cancel()
}
