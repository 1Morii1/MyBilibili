package mpv

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
	"unsafe"
)

func TestEmbeddedD3D(t *testing.T) {
	if os.Getenv("BILI_MPV_DEVICE_TEST") != "1" {
		t.Skip("opt-in silent Windows device test")
	}
	cfg := sample(t)
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	root, _, e := createWindow.Call(0, uintptr(unsafe.Pointer(class("STATIC"))), 0, 0x80000000, 0, 0, 960, 540, 0, 0, 0, 0)
	if root == 0 {
		t.Fatal(e)
	}
	defer destroyWindow.Call(root)
	h, err := attach(root)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Destroy()
	h.Place(20, 20, 800, 450, 960, 540, 0, 14)
	cfg.Headless = false
	cfg.Window = h.Handle
	peek := user.NewProc("PeekMessageW")
	dispatch := user.NewProc("DispatchMessageW")
	var msg [8]uint64
	done := make(chan error, 1)
	go func() {
		ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
		defer cancel()
		for _, source := range []string{"pq-test.m4s", "dovi-test.mp4"} {
			cfg.Video = filepath.Join(os.TempDir(), source)
			p, e := Open(ctx, cfg)
			if e != nil {
				done <- e
				return
			}
			p.SetOverlay(Overlay{Text: "测试", Width: 800, Height: 450})
			p.Play()
			time.Sleep(1500 * time.Millisecond)
			s := p.State()
			t.Logf("device=%+v", s)
			if source == "dovi-test.mp4" && s.Matrix != "dolbyvision" {
				t.Errorf("Dolby Vision metadata not detected, matrix %q", s.Matrix)
			}
			if s.VO != "gpu-next" || s.AO != "wasapi" || s.Position < time.Millisecond*250 || s.SampleRate != 96000 || s.SourceTransfer != "pq" {
				t.Error("device playback failed")
			}
			p.Close()
			<-p.Done()
		}
		done <- nil
	}()
	for {
		for {
			ok, _, _ := peek.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, 1)
			if ok == 0 {
				break
			}
			dispatch.Call(uintptr(unsafe.Pointer(&msg)))
		}
		select {
		case e := <-done:
			if e != nil {
				t.Fatal(e)
			}
			return
		case <-time.After(5 * time.Millisecond):
		}
	}
}
