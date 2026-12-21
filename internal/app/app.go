// Package app is the Windows-only MyBilibili shell. View state and the
// history index belong to the UI thread. Workers post results through win.Update.
package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"douyin/internal/bili"
	"douyin/internal/media"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type record struct {
	Item item
	At   time.Duration
}
type preferences struct {
	SkipIntro bool
	appearancePrefs
	viewingPrefs
	LegacyPlayer, Exclusive, PreferHDR, Accelerate bool
	AudioQN                                        int
	NoBadges                                       bool
	ClassicMask                                    int
	HideStats, HideWeather                         bool
	City, Station                                  string
	Dark, Quiet, NoDM, Flat, Motion, AutoNext      bool
	Volume, Speed                                  float64
	History                                        []record
}
type app struct {
	inbox                          *inboxState
	studio                         authorProfile
	intro                          reveal
	commentImage                   *ui.Bitmap
	people                         peopleState
	mini, wasMaximized, wasTheater bool
	oldBounds                      mygo.Rectangle
	scene                          sceneState
	settings                       settingsState
	mpvDLL                         string
	feedback                       item
	hidden                         map[string]bool
	win                            *mygo.Window
	dispatch                       func(func())
	ctx                            context.Context
	cancel                         context.CancelFunc
	api                            *bili.Client
	config                         string
	pref                           preferences
	palette
	current     *feed
	stack       []*feed
	watch       *watch
	query       string
	search      ui.Handle
	focus       bool
	modal       string
	modalCancel context.CancelFunc
	qr          *ui.Bitmap
	status      string
	folders     []bili.FavFolder
	busy        bool
	cache       map[string]*picture
	imageSlots  chan struct{}
	toast       string
	until       time.Time
	full        bool
	theater     bool
	recommend   *bili.HomeSession
	dashboard   dashboard
}

func create(dir string) *app {
	ctx, cancel := context.WithCancel(context.Background())
	a := &app{ctx: ctx, cancel: cancel, config: filepath.Join(dir, "settings.json"),
		api:   bili.New(bili.Config{ProfileDir: dir, Direct: true, PreferH264: true, SDROnly: true}),
		cache: map[string]*picture{}, imageSlots: make(chan struct{}, 7),
		recommend: &bili.HomeSession{},
		pref:      defaultPreferences()}
	if raw, e := os.ReadFile(a.config); e == nil {
		p := defaultPreferences()
		if json.Unmarshal(raw, &p) == nil && p.Volume >= 0 && p.Volume <= 1 && p.Speed >= .5 && p.Speed <= 2 {
			a.pref = p
		}
	}
	if a.pref.BackdropMode == "random" {
		a.shuffleTheme()
	}
	return a
}
func (a *app) save() {
	data, err := json.Marshal(a.pref)
	if err == nil {
		err = os.WriteFile(a.config+".tmp", data, 0600)
	}
	if err == nil {
		err = os.Rename(a.config+".tmp", a.config)
	}
	if err != nil {
		a.notify("设置写入失败，请检查目录权限")
	}
}
func Run(dir string, icon []byte, arg string, prepareMPV func(string) (string, error)) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	mygo.App.SetName("MyBilibili")
	mygo.App.SetVersion("1.5.0")
	for _, key := range []mygo.PathName{mygo.PathUserData, mygo.PathCache, mygo.PathLogs, mygo.PathTemp} {
		p := filepath.Join(dir, string(key))
		if err := os.MkdirAll(p, 0700); err != nil {
			return err
		}
		mygo.App.SetPath(key, p)
		if key == mygo.PathCache {
			if e := os.Setenv("LOCALAPPDATA", p); e != nil {
				return e
			}
		}
		if key == mygo.PathTemp {
			for _, env := range []string{"TEMP", "TMP"} {
				if err := os.Setenv(env, p); err != nil {
					return err
				}
			}
		}
	}
	if !mygo.App.RequestSingleInstanceLock() {
		return nil
	}
	a := create(dir)
	dll, err := prepareMPV(dir)
	if err != nil {
		log.Printf("libmpv: %v", err)
	}
	a.mpvDLL = dll
	mygo.App.OnSecondInstance(func(args []string, _ string) {
		if a.win != nil {
			a.win.Show()
			a.win.Focus()
			if len(args) > 0 {
				a.submit(strings.Join(args, " "))
			}
		}
	})
	mygo.App.WhenReady(func() {
		a.win = mygo.NewWindow(mygo.WindowOptions{Title: "MyBilibili", Width: 1280, Height: 820, MinWidth: 820, MinHeight: 570,
			StateKey: "main", TitleBarStyle: mygo.TitleBarHidden, TitleBarHeight: 52,
			BackgroundColor: choose(a.pref.Dark, "#111419", "#f5f4f1"), Content: ui.View(a.view)})
		a.dispatch = a.win.Update
		if a.pref.Scheme == "auto" {
			a.setScheme("auto")
		} else {
			a.setScheme(choose(a.pref.Dark, "dark", "light"))
		}
		mygo.Theme.OnUpdated(func() {
			if a.pref.Scheme == "auto" {
				a.pref.Dark = mygo.Theme.IsDark()
				a.win.Invalidate()
			}
		})
		a.win.SetAlwaysOnTop(a.pref.OnTop)
		a.win.OnBlur(func() {
			if p := a.watch; a.pref.PauseBlur && p != nil && p.vp != nil && !p.paused && !p.finished {
				p.toggle()
			}
		})
		_ = a.win.SetIcon(icon)
		a.win.OnEnterFullScreen(func() {
			if a.watch != nil {
				a.full = true
				a.win.Invalidate()
			}
		})
		a.win.OnLeaveFullScreen(func() { a.full = false; a.win.Invalidate() })
		a.win.OnClose(func(*mygo.CloseEvent) { a.shutdown() })
		mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { a.shutdown() })
		start := a.pref.FirstTab
		switch start {
		case hot, updates, classic:
		default:
			start = home
		}
		a.goTo(route{kind: start}, false)
		if strings.TrimSpace(arg) == "" && !a.pref.SkipIntro && !a.pref.Reduced {
			a.startIntro()
		}
		a.win.Invalidate()
		if strings.TrimSpace(arg) != "" {
			a.submit(arg)
		}
		if a.api.LoggedIn() {
			go func() { _, _ = a.api.CheckAndRefreshCookie(a.ctx) }()
		}
	})
	return mygo.App.Run()
}
func (a *app) shutdown() {
	if a.ctx.Err() != nil {
		return
	}
	a.scene.close()
	a.flushStats(time.Now(), true)
	a.closeVideo()
	a.cancel()
	a.save()
	media.ShutdownPlayback(1500 * time.Millisecond)
}
func (a *app) post(f func()) {
	a.dispatch(func() {
		if a.ctx.Err() == nil {
			f()
		}
	})
}
func (a *app) notify(s string) { a.toast = s; a.until = time.Now().Add(2500 * time.Millisecond) }
func (a *app) fullscreen(on bool) {
	if on && a.mini {
		a.toggleMini()
	}
	a.full = on
	if a.watch != nil {
		a.watch.closeBar()
		a.watch.lastShow = time.Time{}
	}
	if a.win != nil {
		a.win.SetFullScreen(on)
	}
}
func (a *app) back() {
	switch {
	case a.modal != "":
		a.dismiss()
	case a.watch != nil && a.watch.bar.menu != "":
		a.watch.closeBar()
	case a.mini:
		a.toggleMini()
	case a.full:
		a.fullscreen(false)
	case a.theater:
		a.theater = false
	case a.watch != nil:
		a.closeVideo()
		if a.current.kind == history || a.current.kind == later || a.current.kind == fav {
			a.reload()
		}
	case a.current.creator != nil && a.current.creator.parent != nil:
		a.current.creator.back()
	case len(a.stack) > 0:
		a.current.cancel()
		i := len(a.stack) - 1
		a.current = a.stack[i]
		a.stack = a.stack[:i]
		a.query = a.current.term
	case a.current.kind != home:
		a.goTo(route{kind: home}, false)
	}
}
func (a *app) submit(q string) {
	q = strings.TrimSpace(q)
	if q == "" {
		return
	}
	if bv := bili.ExtractBVID(q); bv != "" {
		a.open(item{Video: bili.Video{BVID: bv}})
		return
	}
	if strings.HasPrefix(q, "https://b23.tv/") || strings.HasPrefix(q, "http://b23.tv/") {
		a.notify("正在解析短链接")
		go func() {
			link, err := a.api.ResolveShortLink(a.ctx, q)
			a.post(func() {
				if err != nil || bili.ExtractBVID(link) == "" {
					a.notify("无法识别这个短链接")
					return
				}
				a.submit(link)
			})
		}()
		return
	}
	a.goTo(route{kind: search, term: q}, true)
}
func problem(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return "连接超时，请重试"
	}
	log.Printf("request failed (%T)", err)
	s := err.Error()
	if strings.Contains(s, "403") || strings.Contains(s, "-412") || strings.Contains(s, "-352") {
		return "B 站暂时限制了请求，请稍后重试"
	}
	if strings.Contains(s, "-101") {
		return "请先登录 B 站"
	}
	if strings.Contains(s, "-404") {
		return "没有找到这个视频"
	}
	if strings.Contains(s, "http") || len([]rune(s)) > 68 {
		return "网络连接失败，请检查网络后重试"
	}
	return strings.TrimPrefix(s, "bili: ")
}
func clock(t time.Duration) string {
	s := int(max(t, 0) / time.Second)
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%02d:%02d", s/60, s%60)
}
func count(n int64) string {
	if n >= 100000000 {
		return fmt.Sprintf("%.1f亿", float64(n)/1e8)
	}
	if n >= 10000 {
		return fmt.Sprintf("%.1f万", float64(n)/1e4)
	}
	return fmt.Sprint(n)
}
func choose[T any](ok bool, yes, no T) T {
	if ok {
		return yes
	}
	return no
}
