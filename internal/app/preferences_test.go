package app

import (
	"douyin/internal/ambience"
	"douyin/internal/bili"
	"fmt"
	"github.com/egoist/mygo/ui"
	"path/filepath"
	"testing"
	"time"
)

func TestPreferencesNavigation(t *testing.T) {
	a := testShell(t)
	tt := ui.NewTester(a.view, 1280, 820)
	click := func(name string) {
		t.Helper()
		if e := tt.Click(name); e != nil {
			t.Fatalf("click %q: %v", name, e)
		}
	}
	click("偏好设置")
	saveFrame(t, tt, "quick")
	click("主题与背景")
	saveFrame(t, tt, "gallery")
	for _, v := range ambience.All {
		if a.thumb(v) == nil {
			t.Fatal("missing preview", v.Name)
		}
		click(v.Name)
		if a.pref.Backdrop != v.ID {
			t.Fatalf("%s not applied", v.ID)
		}
	}
	click("极光")
	tt.Key(0, ui.KeyEscape)
	b := create(filepath.Dir(a.config))
	defer b.cancel()
	if b.pref.Backdrop != "aurora" {
		t.Fatal("theme lost on reload")
	}
	click("偏好设置")
	for i, p := range pages {
		click(p.name)
		if a.settings.page != i {
			t.Fatalf("expected %d got %d", i, a.settings.page)
		}
		saveFrame(t, tt, fmt.Sprintf("pref%d", i))
	}
	tt.SetSize(820, 570)
	for i, p := range pages {
		click(p.name)
		if a.settings.page != i {
			t.Fatal("navigation", p.name)
		}
	}
	click("主题与背景")
	saveFrame(t, tt, "settings-small")
	tt.Key(0, ui.KeyEscape)
	a.watch = &watch{ctx: a.ctx, loading: true, item: item{Video: bili.Video{Title: "视频标题", Duration: 5 * time.Minute}}}
	tt.Frame()
	click("偏好设置")
	click("界面与字体")
	click("哔哩粉")
	click("棱镜")
	if a.pref.Accent != "pink" || a.pref.Material != "prism" {
		t.Fatal("color/material not applied")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	saveFrame(t, tt, "prism")
	click("偏好设置")
	click("搜索设置")
	tt.Type("音轨")
	if a.settings.page != outputPage || !tt.HasText("Hi-Res 优先") {
		t.Fatal("search did not resolve output settings", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	a.pref.History = []record{{At: time.Minute}}
	a.backupSettings(false)
	a.pref.Accent = "blue"
	a.backupSettings(true)
	if a.pref.Accent != "pink" || len(a.pref.History) != 1 {
		t.Fatal("preferences restore changed history or lost accent")
	}

}
