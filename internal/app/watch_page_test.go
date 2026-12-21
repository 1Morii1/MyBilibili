package app

import (
	"douyin/internal/bili"
	"fmt"
	"github.com/egoist/mygo/ui"
	"testing"
	"time"
)

func TestWatchPage(t *testing.T) {
	a := testShell(t)
	p := &watch{ctx: a.ctx, loading: true, item: item{Video: bili.Video{AID: 11, CID: 1, BVID: "BV111", Title: "视频标题", Desc: "这是视频简介，测试多栏布局。", Owner: bili.Author{MID: 123, Name: "测试 UP 主"}, Stat: bili.Stat{Reply: 114, View: 107811, Danmaku: 511, Like: 2688, Favorite: 751, Share: 17, Coin: 69}}, tags: []string{"第一视角", "FPS", "电子竞技", "教程攻略"}}}
	a.watch = p
	for i := range 15 {
		p.related = append(p.related, item{Video: bili.Video{Title: fmt.Sprintf("推荐视频 %d 第二行的长标题，播放与弹幕", i), Owner: p.Owner, Stat: p.Stat, Duration: 124 * time.Second}})
		p.comments = append(p.comments, bili.Comment{RPID: int64(i + 1), Author: "评论者", Created: time.Now(), Content: fmt.Sprint("这是第 ", i+1, " 条评论"), Likes: 78, Level: 4})
	}
	for _, sz := range [][2]int{{1280, 820}, {820, 570}, {1920, 1080}} {
		p.page.Y = 0
		tt := ui.NewTester(a.view, sz[0], sz[1])
		stage, _ := tt.Find("视频播放区")
		desc, ok := tt.Find(p.Desc)
		cm, ok2 := tt.Find("评论输入框")
		rec, ok3 := tt.Find(p.related[0].Title)
		if !ok || !ok2 || !ok3 || desc.Y < stage.Y+stage.H || cm.Y < desc.Y || rec.X < stage.X+stage.W {
			t.Fatal(stage, desc, cm, rec)
		}
		saveFrame(t, tt, fmt.Sprintf("newpage%d", sz[0]))
		if e := tt.Click("评论"); e != nil {
			t.Fatal(e)
		}
		tt.Frame()
		if p.page.Y == 0 {
			t.Fatal("comments jump failed")
		}
		if e := tt.Click("评论输入框"); e != nil {
			t.Fatal(e)
		}
		tt.Type("ffbb")
		if a.full || a.pref.NoDM || p.reply.text != "ffbb" {
			t.Fatal("composer captured by video shortcuts")
		}
		saveFrame(t, tt, fmt.Sprintf("newcomments%d", sz[0]))
		p.reply.text = ""
		if e := tt.Click("回到播放区"); e != nil {
			t.Fatal(e)
		}
	}
}
