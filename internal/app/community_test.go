package app

import (
	"context"
	"douyin/internal/bili"
	"encoding/json"
	"github.com/egoist/mygo/ui"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFollowedUP(t *testing.T) {
	a := testShell(t)
	dir := t.TempDir()
	session, _ := json.Marshal(bili.Session{SESSDATA: "fixture", DedeUserID: "88", Account: bili.Account{MID: 88}})
	if err := os.WriteFile(filepath.Join(dir, "bilibili-session.json"), session, 0600); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/x/relation/followings/search":
			if r.URL.Query().Get("name") != "测试" {
				t.Error("missing nickname query")
			}
			w.Write([]byte(`{"code":0,"data":{"total":1,"list":[{"mid":103,"uname":"测试作者丙"}]}}`))
		case "/x/web-interface/nav":
			w.Write([]byte(`{"code":0,"data":{"wbi_img":{"img_url":"https://i.example/12345678901234567890123456789012.png","sub_url":"https://i.example/12345678901234567890123456789012.png"}}}`))
		case "/x/space/wbi/arc/search":
			if r.URL.Query().Get("mid") != "103" {
				t.Error("wrong creator")
			}
			w.Write([]byte(`{"code":0,"data":{"page":{"pn":1,"ps":20,"count":1},"list":{"vlist":[{"bvid":"BV1GJ411x7h7","title":"只看指定作者的投稿","author":"测试作者丙"}]}}}`))
		case "/x/relation/followings":
			w.Write([]byte(`{"code":0,"data":{"total":2,"list":[{"mid":101,"uname":"测试作者甲"},{"mid":102,"uname":"没有新稿的作者"}]}}`))
		default:
			w.Write([]byte(`{"code":0,"data":{"items":[],"list":[],"has_more":false}}`))
		}
	}))
	defer server.Close()
	a.api = bili.New(bili.Config{ProfileDir: dir, BaseURL: server.URL, WebURL: server.URL})
	if !a.api.LoggedIn() {
		t.Fatal("invalid test session")
	}
	events := make(chan func(), 50)
	a.dispatch = func(fn func()) {
		select {
		case events <- fn:
		case <-a.ctx.Done():
		}
	}
	a.current.kind = updates
	tt := ui.NewTester(a.view, 1280, 820)
	if err := tt.Click("全部关注"); err != nil {
		t.Fatal(err)
	}
	end := time.After(3 * time.Second)
	for !tt.HasText("没有新稿的作者") {
		select {
		case fn := <-events:
			fn()
			tt.Frame()
		case <-end:
			t.Fatal("missing followed account without new uploads")
		}
	}
	saveFrame(t, tt, "following")
	if err := tt.Click("搜索关注的 UP 主"); err != nil {
		t.Fatal(err)
	}
	tt.Type("测试")
	tt.Key(0, ui.KeyEnter)
	wait := func(label string) {
		t.Helper()
		timeout := time.After(3 * time.Second)
		for !tt.HasText(label) {
			select {
			case f := <-events:
				f()
				tt.Frame()
			case <-timeout:
				t.Fatalf("missing %s, state %v", label, tt.Texts())
			}
		}
	}
	wait("测试作者丙")
	if err := tt.Click("查看投稿"); err != nil {
		t.Fatal(err)
	}
	if a.current.id != 103 {
		t.Fatal("creator selection failed")
	}
	wait("只看指定作者的投稿")
	if err := tt.Click("全部投稿"); err != nil || a.current.id != 0 {
		t.Fatal("unable to clear filter", err)
	}
	a.cancel()
}
func TestCommentThreadDisplay(t *testing.T) {
	a := testShell(t)
	ctx, cancel := context.WithCancel(a.ctx)
	defer cancel()
	p := &watch{side: "评论", loading: true, ctx: ctx, item: item{Video: bili.Video{AID: 3, Title: "示例视频"}}, comments: []bili.Comment{{Author: "小林", MID: 12, RPID: 1, Content: "第一条评论", Likes: 123, Pinned: true, Level: 5, Location: "江苏", Created: time.Now().Add(-time.Hour), ReplyCount: 2, PreviewReplies: []bili.Comment{{RPID: 2, Author: "小陈", Content: "这是一条楼中楼回复"}}}}}
	a.watch = p
	tt := ui.NewTester(a.view, 1280, 820)
	if !tt.HasText("第一条评论") {
		t.Fatal("parent comment missing")
	}
	for _, s := range []string{"置顶", "123", "这是一条楼中楼回复", "最热", "最新"} {
		if !tt.HasText(s) {
			t.Errorf("missing %s", s)
		}
	}
	saveFrame(t, tt, "comments")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/x/v2/reply/reply" {
			w.Write([]byte(`{"code":0,"data":{}}`))
			return
		}
		if r.URL.Query().Get("pn") == "1" {
			w.Write([]byte(`{"code":0,"data":{"page":{"size":1,"count":2},"replies":[{"rpid":2,"member":{"uname":"小陈"},"content":{"message":"第一条回复"}}]}}`))
			return
		}
		w.Write([]byte(`{"code":0,"data":{"page":{"size":1,"count":2},"replies":[{"rpid":2},{"rpid":3,"member":{"uname":"小李"},"content":{"message":"第二条回复"}}]}}`))
	}))
	defer server.Close()
	a.api = bili.New(bili.Config{BaseURL: server.URL, WebURL: server.URL})
	events := make(chan func(), 8)
	a.dispatch = func(f func()) { events <- f }
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	for _, s := range []string{"查看 2 条回复  ›", "更多回复"} {
		click(s)
		select {
		case f := <-events:
			f()
			tt.Frame()
		case <-time.After(3 * time.Second):
			t.Fatal("reply timeout")
		}
	}
	if len(p.chat.threads[1].items) != 2 || !tt.HasText("第二条回复") {
		t.Fatal("replies not deduplicated")
	}
	click("收起回复")
	if tt.HasText("第二条回复") {
		t.Fatal("did not collapse")
	}
	p.comments[0].Content = strings.Repeat("长评论测试文字", 50)
	p.comments[0].Pictures = []bili.CommentPicture{{URL: ""}}
	tt.Frame()
	click("展开全文")
	if !p.chat.expanded[1] {
		t.Fatal("did not expand")
	}
	p.comments[0].Content = "带图的评论"
	tt.Frame()
	click("查看评论图片")
	if a.modal != "评论图片" {
		t.Fatal("picture not opened")
	}
	tt.Key(0, ui.KeyEscape)
	tt.SetSize(820, 570)
	tt.Frame()
	if _, ok := tt.Find("最新"); !ok {
		t.Fatal("missing sort in compact view")
	}

}
