package app

import (
	"douyin/internal/bili"
	"github.com/egoist/mygo/ui"
	"os"
	"testing"
	"time"
)

func TestResponsiveFront(t *testing.T) {
	a := testShell(t)
	a.pref.Dark = true
	a.pref.Motion = false
	now := time.Now()
	a.dashboard.Days = map[string]day{}
	for i := range 68 {
		if i == 47 || i == 52 {
			continue
		}
		a.dashboard.Days[now.AddDate(0, 0, -i).Format(dateLayout)] = day{First: "10:11", Local: 2460 + i%7*800}
	}
	a.dashboard.climate.weather = weather{Place: findCities("南京")[0], At: now, Temp: "4°", Feels: "2°", Wind: "5 km/h", Sky: "天气实况", Source: "中央气象台", Days: []forecast{{"2026-12-18", 0, 4, "小雨"}, {"2026-12-19", -3, 2, "阴"}, {"2026-12-20", -5, 0, "晴"}}}
	for i := range 25 {
		a.current.items = append(a.current.items, item{Video: bili.Video{BVID: "BV000", Title: "视频卡片", Duration: time.Minute * time.Duration(i+1)}})
	}
	tt := ui.NewTester(a.view, 2110, 720)
	saveFrame(t, tt, "wide")
	for _, w := range []int{2110, 1440, 1280, 1000, 820} {
		tt.SetSize(w, choose(w > 1100, 820, 580))
		tt.Frame()
		for _, label := range []string{"FOOTPRINT", "南京市", "换一批", "老片回顾", "关注", "推荐", "热门", "视频卡片"} {
			if !tt.HasText(label) {
				t.Errorf("%d missing %s", w, label)
			}
		}
		if w == 1280 {
			saveFrame(t, tt, "normal")
		}
		if w == 820 {
			saveFrame(t, tt, "narrow")
		}
	}
	if err := tt.Click("足迹月视图"); err != nil || !a.dashboard.month {
		t.Fatalf("month %v", err)
	}
	if err := tt.Click("更换城市"); err != nil || a.modal != "更换城市" {
		t.Fatalf("weather %v", err)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Scroll(410, 471, 0, 640)
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("换一批") {
		t.Fatal("sticky row missing")
	}
	saveFrame(t, tt, "scrolled")
}
func TestHomeDaysAndGrid(t *testing.T) {
	now := time.Date(2026, 12, 17, 10, 0, 0, 0, time.Local)
	var d dashboard
	d.Days = map[string]day{"2026-12-17": {Local: 65, Cloud: 3000}, "2026-12-16": {Local: 32, Cloud: 900}, "2026-12-15": {Local: 31}}
	s := d.summary(now)
	if s.total != 996 || s.days != 2 || s.streak != 2 || s.longest != 2 {
		t.Fatal("bad active-day or backfill math", s)
	}
	for w, n := range map[float32]int{820: 3, 901: 4, 1100: 5, 1280: 6, 1700: 7, 2200: 8} {
		if _, got := gridSize(w, false); got != n {
			t.Fatalf("%v: got %d cols, want %d", w, got, n)
		}
	}
}
func TestWeatherProvider(t *testing.T) {
	if os.Getenv("BILI_PUBLIC_TEST") != "1" {
		t.Skip("weather integration")
	}
	wx, e := loadWeather(t.Context(), findCities("南京")[0])
	if e != nil {
		t.Fatal(e)
	}
	if len(wx.Days) < 1 || wx.Temp == "" {
		t.Fatal("missing forecast")
	}
	t.Log(wx.Source, len(wx.Days))
}
