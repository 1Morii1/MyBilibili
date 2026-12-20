package app

import (
	"context"
	"douyin/internal/bili"
	"fmt"
	"github.com/egoist/mygo/ui"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func testShell(t *testing.T) *app {
	a := create(t.TempDir())
	t.Cleanup(a.cancel)
	ctx, cancel := context.WithCancel(a.ctx)
	a.current = &feed{route: route{kind: home}, ctx: ctx, cancel: cancel}
	return a
}
func TestShell(t *testing.T) {
	a := testShell(t)
	a.pref.Dark = false
	for i := 0; i < 12; i++ {
		a.current.items = append(a.current.items, item{Video: bili.Video{BVID: fmt.Sprint(i), Title: fmt.Sprintf("视频 %d", i), Duration: time.Minute}})
	}
	tt := ui.NewTester(a.view, 1280, 820)
	if !tt.HasText("推荐") || !tt.HasText("视频 0") {
		t.Fatal(tt.Texts())
	}
	if err := tt.Click("切换深浅色"); err != nil {
		t.Fatal(err)
	}
	if !a.pref.Dark {
		t.Fatal("theme unchanged")
	}
	if err := tt.Click("偏好设置"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("自动连播") {
		t.Fatal(tt.Texts())
	}
	if err := tt.Click("自动连播"); err != nil {
		t.Fatal(err)
	}
	if !a.pref.AutoNext {
		t.Fatal("autoplay switch did not respond")
	}
	if err := tt.Click("大封面模式开关"); err != nil {
		t.Fatal(err)
	}
	if !a.pref.Quiet {
		t.Fatalf("unresponsive toggle, modal=%q", a.modal)
	}
	tt.Key(0, ui.KeyEscape)
	if a.modal != "" {
		t.Fatal("escape did not close settings")
	}
	tt.SetSize(820, 570)
	tt.Key(ui.Ctrl, ui.KeyK)
	tt.Type("测试")
	if a.query != "测试" {
		t.Errorf("search focus: %q", a.query)
	}
}
func TestLocalHistory(t *testing.T) {
	a := testShell(t)
	v := item{Video: bili.Video{BVID: "BV1GJ411x7h7", CID: 12}}
	a.pref.History = []record{{v, time.Minute}}
	a.save()
	b := create(filepath.Dir(a.config))
	defer b.cancel()
	if b.resume(v) != time.Minute {
		t.Fatal("missing progress")
	}
	v.CID++
	if b.resume(v) != 0 {
		t.Fatal("unexpected resume for another part")
	}
	b.goTo(route{kind: history}, true)
	if len(b.current.items) != 1 {
		t.Fatal("local history missing")
	}
}
func saveFrame(t *testing.T, tt *ui.Tester, name string) {
	if dir := os.Getenv("BILI_SNAPSHOT_DIR"); dir != "" {
		f, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err = png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
	}
}
func TestPublicPlayback(t *testing.T) {
	if os.Getenv("BILI_PUBLIC_TEST") != "1" {
		t.Skip("opt-in test using public Bilibili data")
	}
	a := testShell(t)
	a.pref.NoDM = true
	if os.Getenv("BILI_SNAPSHOT_DIR") != "" {
		a.dashboard.climate.weather, _ = loadWeather(a.ctx, findCities("南京")[0])
	}
	vs, err := a.recommend.Batch(a.ctx, a.api, false, 6)
	if err != nil || len(vs) == 0 {
		t.Fatalf("feed: %v", err)
	}
	for i, v := range vs {
		a.current.items = append(a.current.items, item{Video: v})
		if i < 12 {
			key := bili.ResizeImageURL(v.Cover, 544, 306)
			data, e := a.api.FetchImage(a.ctx, key)
			if e != nil {
				continue
			}
			bmp, _ := ui.DecodeBitmapScaled(data, 544)
			a.cache[key] = &picture{bmp: bmp}
			a.cache[bili.ResizeImageURL(v.Cover, 256, 144)] = &picture{bmp: bmp}
		}
	}
	tt := ui.NewTester(a.view, 1280, 820)
	saveFrame(t, tt, "home")
	a.pref.Dark = false
	tt.Frame()
	saveFrame(t, tt, "light")
	a.pref.Dark = true
	tt.Frame()
	saveFrame(t, tt, "dark")
	a.present("偏好设置")
	tt.Frame()
	saveFrame(t, tt, "options")
	a.dismiss()
	a.pref.Dark = false
	it, parts, err := details(a.ctx, a.api, item{Video: bili.Video{BVID: "BV1GJ411x7h7"}})
	if err != nil {
		t.Fatal(err)
	}
	p := &watch{item: it, parts: parts, related: a.current.items, side: "推荐", ctx: a.ctx, sub: -1, loading: true}
	a.watch = p
	tt.Frame()
	saveFrame(t, tt, "watch")
	p.pb, p.vp, err = resolve(a.ctx, a.api, it, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer p.vp.Close()
	p.vp.live.SetVolume(0)
	p.vp.live.SetMuted(true)
	p.loading = false
	p.vp.Play()
	p.vp.live.Play()
	p.lastSaved = time.Now()
	until := time.Now().Add(20 * time.Second)
	for time.Now().Before(until) {
		tt.Frame()
		tt.Advance(30 * time.Millisecond)
		if err := p.vp.Err(); err != nil {
			t.Fatal(err)
		}
		if p.vp.live.Position() > time.Second && p.vp.engine.PictureCount() > 0 {
			break
		}
		time.Sleep(35 * time.Millisecond)
	}
	t.Logf("resolution %s, progress %v, frames %v", p.pb.QualityLabel, p.vp.live.Position(), p.vp.engine.PictureCount())
	saveFrame(t, tt, "play")
	checkFullPlayer(t, tt, p)
	if p.vp.live.Position() < time.Second || p.vp.engine.PictureCount() == 0 {
		t.Fatal("no video progress")
	}
	p.toggle()
	if !p.paused {
		t.Fatal("pause failed")
	}
	p.seek(5 * time.Second)
	p.toggle()
	tt.Frame()
	tt.SetSize(820, 570)
	saveFrame(t, tt, "small")
}
