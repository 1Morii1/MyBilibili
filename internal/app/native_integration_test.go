package app

import (
	"context"
	"fmt"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"os"
	"testing"
	"time"
)

// MyGo requires the actual main goroutine. Run separately with a disposable
// profile, an invisible window and muted audio rather than the user's login.
func TestMain(m *testing.M) {
	if os.Getenv("BILI_MPV_EMBED_TEST") != "1" {
		os.Exit(m.Run())
	}
	if err := nativeCheck(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(0)
}
func nativeCheck() error {
	dir, err := os.MkdirTemp("", "mpv-shell-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	mygo.App.SetName("MyBilibili-EmbeddedTest")
	for _, k := range []mygo.PathName{mygo.PathUserData, mygo.PathCache, mygo.PathLogs, mygo.PathTemp} {
		mygo.App.SetPath(k, dir)
	}
	a := create(dir)
	a.mpvDLL = os.Getenv("MYBILI_TEST_MPV")
	a.pref.Volume = 0
	a.pref.HideStats = true
	a.pref.HideWeather = true
	var verdict error
	mygo.App.WhenReady(func() {
		a.win = mygo.NewWindow(mygo.WindowOptions{Title: "MyBilibili embedded test", Width: 1280, Height: 820, TitleBarStyle: mygo.TitleBarHidden, TitleBarHeight: 52, Hidden: true, Content: ui.View(a.view)})
		a.dispatch = a.win.Update
		ctx, cancel := context.WithCancel(a.ctx)
		a.current = &feed{route: route{kind: home}, ctx: ctx, cancel: cancel}
		a.submit("BV1GJ411x7h7")
		started := time.Now()
		step := 0
		var next func()
		finish := func(e error) {
			verdict = e
			a.closeVideo()
			a.cancel()
			time.AfterFunc(250*time.Millisecond, mygo.App.Quit)
		}
		next = func() {
			if time.Since(started) > 60*time.Second {
				finish(fmt.Errorf("timeout at step %d", step))
				return
			}
			p := a.watch
			if p != nil && p.err != "" {
				finish(fmt.Errorf("player: %s", p.err))
				return
			}
			if p != nil && p.vp != nil {
				if step == 12 {
					if p.vp.mp != nil || p.vp.mf == nil || p.fallbackMessage == "" {
						finish(fmt.Errorf("missing DLL did not trigger fallback"))
						return
					}
					fmt.Println("missing DLL: restored system playback")
					finish(nil)
					return
				}
				if p.vp.mp == nil {
					finish(fmt.Errorf("unexpected native fallback %s", p.fallbackMessage))
					return
				}
				if _, err := a.win.CapturePage(); err != nil {
					finish(err)
					return
				}
				s := p.vp.mp.State()
				if s.Err != nil {
					finish(s.Err)
					return
				}
				if s.Position >= 650*time.Millisecond {
					fmt.Printf("step=%d media=%dx%d pos=%v vo=%s ao=%s codec=%s rate=%d\n", step, s.W, s.H, s.Position, s.VO, s.AO, s.AudioCodec, s.OutputRate)
					switch step {
					case 0:
						if !p.vp.host.Placed() {
							finish(fmt.Errorf("native surface not placed"))
							return
						}
						if s.VO != "gpu-next" || s.AO != "wasapi" {
							finish(fmt.Errorf("missing hardware output"))
							return
						}
						a.present("音质与输出")
					case 1:
						a.dismiss()
						p.toggle()
						p.seek(5 * time.Second)
						p.toggle()
					case 2:
						if s.Position < 4*time.Second || s.Seeking {
							step--
							break
						}
						a.pref.Accelerate = true
						a.selectQuality(p, 32)
					case 3:
						if p.pb.Quality != 32 || s.Position < 4*time.Second {
							if s.Position < 4*time.Second {
								step--
								break
							}
							finish(fmt.Errorf("failed quality change"))
							return
						}
						if p.vp.accel == nil {
							finish(fmt.Errorf("accelerator failed: %s", p.fallbackMessage))
							return
						}
						a.openPrefs(themesPage)
					case 4:
						a.dismiss()
						p.bar.menu = "volume"
						p.lastShow = time.Now()
					case 5:
						p.closeBar()
						a.toggleMini()
					case 6:
						if !a.mini || !a.theater {
							finish(fmt.Errorf("mini window not active"))
							return
						}
						a.toggleMini()
						p.listen(true)
					case 7:
						if p.vp.host.Placed() {
							finish(fmt.Errorf("picture still shown in listen mode"))
							return
						}
						p.listen(false)
					case 8:
						if !p.vp.host.Placed() || s.W == 0 || s.H == 0 {
							step--
							break
						}
						a.toggleTheater()
					case 9:
						a.toggleTheater()
						p.page.Y = 10000
					case 10:
						if p.page.Y < 620 {
							p.page.Y = 10000
							step--
							break
						}
						if p.vp.host.Placed() {
							finish(fmt.Errorf("video covered comments at offset %.1f", p.page.Y))
							return
						}
						p.page.Y = 0
					case 11:
						if !p.vp.host.Placed() {
							finish(fmt.Errorf("video did not return after scroll"))
							return
						}
						a.mpvDLL = dir + "/missing.dll"
						a.stream(p, 0, s.Position)
					}
					step++
				}
			}
			time.AfterFunc(250*time.Millisecond, func() { a.post(next) })
		}
		next()
	})
	if err = mygo.App.Run(); err != nil {
		return err
	}
	return verdict
}
