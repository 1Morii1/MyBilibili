package mpv

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func sample(t *testing.T) Config {
	t.Helper()
	dll := os.Getenv("MYBILI_TEST_MPV")
	if dll == "" || os.Getenv("BILI_MPV_LOCAL_TEST") != "1" {
		t.Skip("requires pinned libmpv and HDR/FLAC fixtures")
	}
	return Config{DLL: dll, Video: filepath.Join(os.TempDir(), "pq-test.m4s"), Audio: filepath.Join(os.TempDir(), "flac-test.m4s"), Headless: true, RequireFLAC: true}
}
func TestDecode(t *testing.T) {
	cfg := sample(t)
	ctx, cancel := context.WithTimeout(t.Context(), 18*time.Second)
	defer cancel()
	p, err := Open(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		p.Close()
		select {
		case <-p.Done():
		case <-time.After(5 * time.Second):
			t.Error("close timed out")
		}
	}()
	s := p.State()
	t.Logf("%+v", s)
	if s.AudioCodec != "flac" || s.SampleRate != 96000 || s.SourceTransfer != "pq" {
		t.Fatalf("unexpected tracks: %+v", s)
	}
	p.Play()
	time.Sleep(time.Second)
	t.Logf("%+v", p.State())
	if p.Position() <= 0 {
		t.Fatal("not advancing")
	}
	p.Seek(3 * time.Second)
	time.Sleep(time.Second / 2)
	if p.Position() < 3*time.Second {
		t.Fatal("failed to seek")
	}
}
