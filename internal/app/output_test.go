package app

import (
	"douyin/internal/bili"
	"douyin/internal/mpv"
	"github.com/egoist/mygo/ui"
	"strings"
	"testing"
)

func TestOutputControls(t *testing.T) {
	a := testShell(t)
	a.current.kind = history
	tt := ui.NewTester(a.view, 820, 570)
	click := func(s string) {
		t.Helper()
		if err := tt.Click(s); err != nil {
			t.Fatal(err)
		}
	}
	click("偏好设置")
	click("音质与输出")
	if !tt.HasText("Hi-Res 优先") || a.pref.LegacyPlayer || a.pref.Exclusive {
		t.Fatal("incorrect output defaults")
	}
	click("WASAPI 独占开关")
	if !a.pref.Exclusive {
		t.Fatal("exclusive preference")
	}
	click("偏好设置")
	click("音质与输出")
	click("自动画质优先 HDR")
	if !a.pref.PreferHDR {
		t.Fatal("HDR preference")
	}
	click("偏好设置")
	click("音质与输出")
	click("系统播放器")
	if !a.pref.LegacyPlayer {
		t.Fatal("legacy preference")
	}
}

func TestEnhancedSelection(t *testing.T) {
	a := testShell(t)
	base := bili.Playback{CID: 1, DASH: &bili.DASHStream{}, VideoTracks: []bili.DASHMedia{{ID: 80, CodecID: 7, URLs: []string{"regular"}}, {ID: 125, CodecID: 12, URLs: []string{"hdr10"}}, {ID: 126, Codecs: "dvh1.08", CodecID: 12, URLs: []string{"dv"}}},
		AudioTracks: []bili.DASHMedia{{ID: 30250, Codecs: "ec-3"}, {ID: 30251, Codecs: "fLaC"}, {ID: 30280, Codecs: "mp4a.40.2"}}}
	for _, qn := range []int{80, 125, 126} {
		pb, e := a.enhancedTracks(a.ctx, item{}, base, qn, 0)
		if e != nil || pb.DASH.Video.ID != qn || !isFLAC(pb.DASH.Audio) || pb.AudioQuality != 30251 {
			t.Fatal("wrong default track", qn, e)
		}
		alt, e := a.enhancedTracks(a.ctx, item{}, pb, qn, 30280)
		if e != nil || alt.DASH.Audio.ID != 30280 || pb.DASH.Audio.ID != 30251 || alt.Quality != qn {
			t.Fatal("switch changed other tracks", e)
		}
	}
	for _, tt := range []struct{ trc, prim, out string }{{"pq", "bt.2020", "HDR10 / PQ"}, {"gamma2.2", "bt.709", "SDR"}, {"", "", "输出待检测"}} {
		if out := outputLabel(mpv.Info{TargetTransfer: tt.trc, TargetPrimaries: tt.prim}); out != tt.out {
			t.Fatal("wrong output label", out)
		}
	}
	if out := assText("{\\pos(0,0)}\n你好"); strings.Contains(out, "{") || strings.Contains(out, "\n") {
		t.Fatal("unescaped subtitle or danmaku")
	}
}
