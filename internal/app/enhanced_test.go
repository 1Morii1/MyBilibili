package app

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"douyin/internal/bili"
	"douyin/internal/mpv"
)

func TestMPVTracks(t *testing.T) {
	if os.Getenv("BILI_MPV_LOCAL_TEST") != "1" {
		t.Skip("local fixtures")
	}
	files := map[string]string{"/v.m4s": "pq-test.m4s", "/a.m4s": "flac-test.m4s"}
	cdn := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := files[r.URL.Path]
		if name == "" || r.Header.Get("Referer") != "https://www.bilibili.com/" {
			http.Error(w, "denied", 403)
			return
		}
		http.ServeFile(w, r, filepath.Join(os.TempDir(), name))
	}))
	defer cdn.Close()
	stream := bili.Playback{MediaHeaders: map[string]string{"Referer": "https://www.bilibili.com/"}, DASH: &bili.DASHStream{
		Video: bili.DASHMedia{ID: 125, URLs: []string{cdn.URL + "/v.m4s"}}, Audio: &bili.DASHMedia{ID: 30251, URLs: []string{cdn.URL + "/a.m4s"}}}}
	testMPV(t, cdn.Client(), stream, true)
}
func TestMPVOnline(t *testing.T) {
	if os.Getenv("BILI_PUBLIC_TEST") != "1" || os.Getenv("MYBILI_TEST_MPV") == "" {
		t.Skip("public test")
	}
	a := testShell(t)
	v, _, e := details(a.ctx, a.api, item{Video: bili.Video{BVID: "BV1GJ411x7h7"}})
	if e != nil {
		t.Fatal(e)
	}
	pb, e := a.enhancedTracks(a.ctx, v, bili.Playback{}, 0, 0)
	if e != nil {
		t.Fatal(e)
	}
	testMPV(t, a.api.MediaClient(), pb, false)
}
func testMPV(t *testing.T, client *http.Client, pb bili.Playback, hdr bool) {
	p, err := openTracks(t.Context(), client, pb, mpv.Config{Headless: true, DLL: os.Getenv("MYBILI_TEST_MPV")})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	p.Play()
	time.Sleep(time.Second)
	s := p.State()
	t.Logf("playback: %+v", s)
	if s.Position <= 0 || s.Err != nil || s.AudioCodec == "" {
		t.Error("playback not advancing")
	}
	if hdr && (s.SourceTransfer != "pq" || s.AudioCodec != "flac" || s.SampleRate != 96000) {
		t.Error("lost original tracks")
	}
}
