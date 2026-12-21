package app

import (
	"context"
	"douyin/internal/bili"
	"github.com/egoist/mygo/ui"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNativeShortcuts(t *testing.T) {
	a := testShell(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/xlive/web-interface/v1/webMain/getList":
			w.Write([]byte(`{"code":0,"data":{"recommend_room_list":[{"roomid":808,"uid":990,"uname":"测试主播","title":"正在播出的节目","cover":"//i.example/test.png","online":3000}]}}`))
		case "/x/msgfeed/reply":
			w.Write([]byte(`{"code":0,"data":{"items":[{"user":{"nickname":"小明"},"item":{"source_content":"这是一条测试消息","uri":"https://www.bilibili.com/video/BV1GJ411x7h7"}}]}}`))
		case "/session_svr/v1/session_svr/get_sessions":
			w.Write([]byte(`{"code":0,"data":{"session_list":[{"talker_id":23,"account_info":{"name":"测试朋友"},"last_msg":{"content":"最新一条私信"}}]}}`))
		case "/svr_sync/v1/svr_sync/fetch_session_msgs":
			w.Write([]byte(`{"code":0,"data":{"messages":[{"sender_uid":23,"content":"聊天测试"}]}}`))
		default:
			w.Write([]byte(`{"code":0,"data":{}}`))
		}
	}))
	defer server.Close()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "bilibili-session.json"), []byte(`{"sessdata":"fixture","dede_user_id":"7","account":{"mid":7,"name":"示例账号","vip_type":2,"vip_status":1}}`), 0600); err != nil {
		t.Fatal(err)
	}
	a.api = bili.New(bili.Config{BaseURL: server.URL, WebURL: server.URL, LiveBaseURL: server.URL, ProfileDir: dir})
	events := make(chan func(), 100)
	a.dispatch = func(f func()) {
		select {
		case events <- f:
		case <-a.ctx.Done():
		}
	}
	tt := ui.NewTester(a.view, 1680, 900)
	click := func(s string) {
		t.Helper()
		if e := tt.Click(s); e != nil {
			t.Fatal(e)
		}
	}
	wait := func(s string) {
		t.Helper()
		deadline := time.After(4 * time.Second)
		for !tt.HasText(s) {
			select {
			case fn := <-events:
				fn()
				tt.Frame()
			case <-deadline:
				t.Fatalf("missing %s: %v", s, tt.Texts())
			}
		}
	}
	for _, s := range []string{"大会员", "创作中心", "消息中心"} {
		click(s)
		if a.modal != s {
			t.Fatal("shortcut did not open native modal", s, a.modal)
		}
		if s == "消息中心" {
			wait("这是一条测试消息")
			click("私信")
			wait("测试朋友")
			click("查看会话")
			wait("聊天测试")
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
	}
	tt.SetSize(820, 570)
	click("更多导航")
	click("直播")
	wait("正在播出的节目")
	if a.current.items[0].room != 808 {
		t.Fatal("live room missing")
	}
	a.cancel()
}
func TestRoomPlayback(t *testing.T) {
	if os.Getenv("BILI_ROOM_TEST") != "1" {
		t.Skip("guest live playback")
	}
	a := testShell(t)
	rooms, _, e := a.api.LiveRecommend(a.ctx, 1)
	if e != nil || len(rooms) == 0 {
		t.Fatal("live feed unavailable", e)
	}
	t.Log("rooms", len(rooms))
	ctx, cancel := context.WithTimeout(a.ctx, 55*time.Second)
	defer cancel()
	for _, r := range rooms[:min(3, len(rooms))] {
		vp, e := openRoomStream(ctx, a.api, r.RoomID)
		if e != nil {
			t.Logf("room unavailable (%T)", e)
			continue
		}
		vp.live.SetMuted(true)
		vp.live.SetVolume(0)
		vp.Play()
		vp.live.Play()
		p := &watch{ctx: ctx, item: liveItem(r), liveRoom: r.RoomID, vp: vp}
		a.watch = p
		tt := ui.NewTester(a.view, 1280, 820)
		until := time.Now().Add(5 * time.Second)
		for time.Now().Before(until) {
			tt.Frame()
			if vp.engine != nil && vp.engine.PictureCount() > 1 {
				t.Log("live frames", vp.engine.PictureCount())
				vp.Close()
				return
			}
			time.Sleep(90 * time.Millisecond)
		}
		vp.Close()
	}
	t.Fatal("no playable live rooms")
}
