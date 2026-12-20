package app

import (
	"context"
	"douyin/internal/bili"
	"fmt"
	"github.com/egoist/mygo/ui"
	"os"
	"testing"
	"time"
)

func TestCategoryAlignment(t *testing.T) {
	a := testShell(t)
	a.openPrefs(quickPage)
	for _, size := range [][2]int{{1280, 820}, {820, 570}} {
		tt := ui.NewTester(a.view, size[0], size[1])
		saveFrame(t, tt, "categories")
		x, ok := tt.Find("主题与背景")
		y, ok2 := tt.Find("快捷键")
		if !ok || !ok2 || x.X != y.X {
			t.Errorf("settings category positions %v %v", x, y)
		} else {
			t.Log(x, y)
		}
	}
}
func TestSpaceNavigation(t *testing.T) {
	a := testShell(t)
	a.current.route = route{kind: space, id: 650459184, label: "测试UP"}
	tt := ui.NewTester(a.view, 1280, 820)
	for _, s := range []string{"合集和系列", "粉丝", "获赞", "动态"} {
		if !tt.HasText(s) {
			t.Errorf("space missing %q", s)
		}
	}
}
func TestWatchCreator(t *testing.T) {
	a := testShell(t)
	ctx, cancel := context.WithCancel(a.ctx)
	defer cancel()
	p := &watch{ctx: ctx, cancel: cancel, side: "合集", loading: true, item: item{Video: bili.Video{Owner: bili.Author{MID: 12, Name: "测试作者"}, BVID: "BV6", CID: 12, Title: "测试视频"}, playlist: &bili.Season{Title: "从零开始的电力系统知识"}}}
	a.watch = p
	p.author = authorProfile{ready: true, SpaceProfile: bili.SpaceProfile{MID: 12, Level: 5, Name: p.Owner.Name, Sign: "前大厂数据分析总监 | 半退休 | 价值投资践行者\n尊重数据，尊重逻辑，尊重常识。", Fans: 12891, Likes: 17288, Following: 295}}
	for i := range 23 {
		p.playlist.Episodes = append(p.playlist.Episodes, bili.SeasonEpisode{BVID: fmt.Sprintf("BV%d", i), Title: fmt.Sprintf("电力知识 · 第 %d 课，测试超长标题的显示和播放时间", i+1), Duration: 1061 * time.Second})
	}
	p.episodes = seasonItems(p.item)
	p.recent = p.episodes[:3]
	p.scrollEpisode()
	if v, ok := p.next(); !ok || v.BVID != "BV7" {
		t.Fatal("missing next episode")
	}
	if v, ok := p.previous(); !ok || v.BVID != "BV5" {
		t.Fatal("missing previous episode")
	}
	for _, size := range [][2]int{{1280, 820}, {820, 570}, {940, 1370}} {
		tt := ui.NewTester(a.view, size[0], size[1])
		if !tt.HasText("从零开始") || !tt.HasText("7 / 23") {
			t.Fatal(tt.Texts())
		}
		if err := tt.Click("UP 主资料"); err != nil {
			t.Fatal(err)
		}
		if !tt.HasText("最近发布") {
			t.Fatal(tt.Texts())
		}
		saveFrame(t, tt, fmt.Sprintf("pop%d", size[0]))
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		saveFrame(t, tt, fmt.Sprintf("watch%d", size[0]))
		if err := tt.Click("推荐"); err != nil {
			t.Fatal(err)
		}
		if err := tt.Click("查看合集"); err != nil || p.side != "合集" {
			t.Fatal(err)
		}
	}
	p.parts = []item{{Video: bili.Video{CID: 12, Title: "第一部分"}}, {Video: bili.Video{CID: 13, Title: "第二部分"}}}
	tt := ui.NewTester(a.view, 1280, 820)
	if err := tt.Click("选集"); err != nil || !tt.HasText("第二部分") {
		t.Fatal(err, tt.Texts())
	}
	if err := tt.Click("查看合集"); err != nil || !tt.HasText("第 7 课") {
		t.Fatal(err, tt.Texts())
	}
}
func TestCreatorLive(t *testing.T) {
	if os.Getenv("BILI_SPACE_TEST") != "1" {
		t.Skip("opt in")
	}
	a := testShell(t)
	events := make(chan func(), 200)
	a.dispatch = func(fn func()) {
		select {
		case events <- fn:
		case <-a.ctx.Done():
		}
	}
	a.goTo(route{kind: space, id: 650459184, label: "互联网老登"}, true)
	tt := ui.NewTester(a.view, 1280, 820)
	wait := func() {
		deadline := time.After(35 * time.Second)
		for {
			select {
			case fn := <-events:
				fn()
				tt.Frame()
			case <-time.After(350 * time.Millisecond):
				if !a.current.creator.page.busy {
					return
				}
			case <-deadline:
				t.Fatal("timed out")
			}
		}
	}
	wait()
	s := a.current.creator
	if !s.ready || len(s.page.items) == 0 {
		t.Fatal(s.failure, s.page.err)
	}
	for n := 0; s.page.more && n < 5; n++ {
		a.creatorMore(a.current, s.page)
		wait()
		if s.page.err != "" {
			t.Fatal(s.page.err)
		}
	}
	t.Log(s.Name, len(s.page.items), "expected", s.ArchiveCount, "preview", s.page.preview, "plays", s.Plays, s.estimated)
	if int64(len(s.page.items)) != s.ArchiveCount {
		t.Errorf("missing uploads (%d of %d)", len(s.page.items), s.ArchiveCount)
	}
	for _, size := range [][2]int{{1280, 820}, {820, 570}, {1695, 1117}} {
		tt.SetSize(size[0], size[1])
		tt.Frame()
		wait()
		saveFrame(t, tt, fmt.Sprintf("space%d", size[0]))
		if err := tt.Click("列表"); err != nil || !s.listMode {
			t.Fatal(err)
		}
		if err := tt.Click("网格"); err != nil || s.listMode {
			t.Fatal(err)
		}
	}
	tt.SetSize(1280, 820)
	if err := tt.Click("最多播放"); err != nil {
		t.Fatal(err)
	}
	if len(s.page.items) < 2 || s.page.items[0].Stat.View < s.page.items[1].Stat.View {
		t.Fatal("sort failed")
	}
	if err := tt.Click("搜索 TA 的视频"); err != nil {
		t.Fatal(err)
	}
	tt.Type("SST")
	tt.Key(0, ui.KeyEnter)
	if s.page.keyword != "SST" || len(s.page.items) == 0 {
		t.Fatal("search failed", s.page.keyword, len(s.page.items))
	}
	if err := tt.Click("合集和系列"); err != nil {
		t.Fatal(err)
	}
	wait()
	t.Log("collections", len(s.page.items))
	saveFrame(t, tt, "shelves")
	if len(s.page.items) == 0 {
		t.Fatal(s.page.err)
	}
	if err := tt.Click(s.page.items[0].Title); err != nil {
		t.Fatal(err)
	}
	wait()
	if s.page.shelf == nil || len(s.page.items) == 0 {
		t.Fatal(s.page.err)
	}
	t.Log("collection items", len(s.page.items))
	saveFrame(t, tt, "shelf")
	tt.Key(0, ui.KeyEscape)
	if s.page.shelf != nil || s.page.tab != seriesTab {
		t.Fatal("back failed")
	}
	a.cancel()
}
