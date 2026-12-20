package app

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"time"

	"douyin/internal/ambience"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
	nativevideo "github.com/egoist/mygo/ui/video"
)

type appearancePrefs struct {
	Scheme, Accent, Material, Backdrop, BackdropMode string
	RandomExclude                                    []string
	Intensity, Blur, Rate                            float64
	ImageFile, VideoFile                             string
	Reduced, Sans, NoNumbers                         bool
	Radius                                           int
}
type viewingPrefs struct {
	Columns                                                                                           int
	HomeWidth, FirstTab                                                                               string
	HideDate, HideRefresh, HideReason, HideDuration, HideOwner, HideViews, HideDateOnCard, RefreshTab bool
	SideWidth                                                                                         int
	FirstPanel                                                                                        string
	SquareVideo, Immersive, StartPaused, StartFullscreen, OnTop, PauseBlur                            bool
	DanmakuScale, DanmakuAlpha, DanmakuSpeed, DanmakuArea, SubtitleScale, SubtitleBottom              float64
	HideColor, NoShadow, NoResume                                                                     bool
	SeekStep                                                                                          int
}

func defaultPreferences() preferences {
	return preferences{Volume: .55, Speed: 1, Dark: true, Motion: true,
		appearancePrefs: appearancePrefs{Backdrop: "smoke", BackdropMode: "fixed", Intensity: .65, Rate: 1, Radius: 12},
		viewingPrefs:    viewingPrefs{DanmakuScale: 1, DanmakuAlpha: 1, DanmakuSpeed: 1, DanmakuArea: .45, SubtitleScale: 1, SubtitleBottom: 16, SeekStep: 5}}
}

type sceneState struct {
	thumbs  map[string]*ui.Bitmap
	image   *ui.Bitmap
	video   *ui.VideoPlayer
	source  string
	epoch   time.Time
	seconds float32
}

func (s *sceneState) close() {
	if s.video != nil {
		s.video.Close()
	}
	s.video = nil
	s.image = nil
	s.source = ""
}
func (a *app) thumb(t *ambience.Theme) *ui.Bitmap {
	key := fmt.Sprint(t.ID, a.pref.Dark)
	if a.scene.thumbs == nil {
		a.scene.thumbs = map[string]*ui.Bitmap{}
	}
	if v, ok := a.scene.thumbs[key]; ok {
		return v
	}
	bmp := t.Preview(a.pref.Dark)
	a.scene.thumbs[key] = bmp
	return bmp
}
func (a *app) shuffleTheme() {
	var ids []string
	for _, t := range ambience.All {
		if t.ID != a.pref.Backdrop && !a.excluded(t.ID) {
			ids = append(ids, t.ID)
		}
	}
	if len(ids) > 0 {
		a.pref.Backdrop = ids[rand.IntN(len(ids))]
	}
}
func (a *app) excluded(id string) bool {
	for _, s := range a.pref.RandomExclude {
		if s == id {
			return true
		}
	}
	return false
}
func (a *app) chooseTheme(id string) {
	a.scene.close()
	a.scene.epoch = time.Time{}
	a.scene.seconds = 0
	a.pref.Flat = false
	a.pref.BackdropMode = "fixed"
	a.pref.Backdrop = ambience.ByID(id).ID
	a.save()
}
func (a *app) setScheme(name string) {
	a.pref.Scheme = name
	if name != "auto" {
		a.pref.Dark = name == "dark"
	}
	if a.win != nil {
		src := choose(a.pref.Dark, mygo.ThemeDark, mygo.ThemeLight)
		if name == "auto" {
			src = mygo.ThemeSystem
		}
		mygo.Theme.SetSource(src)
		if name == "auto" {
			a.pref.Dark = mygo.Theme.IsDark()
		}
	}
}
func (a *app) switchTheme() { a.setScheme(choose(a.pref.Dark, "light", "dark")); a.save() }
func (a *app) loadBackground(mode, path string) error {
	stat, err := os.Stat(path)
	if err != nil || stat.IsDir() {
		return fmt.Errorf("找不到壁纸文件")
	}
	var im *ui.Bitmap
	var v *ui.VideoPlayer
	if mode == "image" {
		if stat.Size() > 64<<20 {
			return fmt.Errorf("请选择小于 64 MB 的图片")
		}
		b, e := os.ReadFile(path)
		if e != nil {
			return e
		}
		im, e = ui.DecodeBitmapScaled(b, 2560)
		if e != nil {
			return fmt.Errorf("无法读取这张图片")
		}
		a.pref.ImageFile = path
	} else {
		v, err = nativevideo.Open(path)
		if err != nil {
			return fmt.Errorf("无法播放该壁纸")
		}
		v.SetMuted(true)
		v.SetVolume(0)
		v.SetLoop(true)
		v.SetRate(a.pref.Rate)
		a.pref.VideoFile = path
	}
	a.scene.close()
	a.scene.image = im
	a.scene.video = v
	a.scene.source = path
	a.pref.Flat = false
	a.pref.BackdropMode = mode
	return nil
}
func (a *app) pickBackground(mode string) {
	if a.win == nil {
		return
	}
	title, ext := "选择背景图片", []string{"jpg", "jpeg", "png", "webp", "bmp"}
	if mode == "video" {
		title, ext = "选择本地视频壁纸", []string{"mp4", "mov", "m4v", "wmv"}
	}
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: a.win, Title: title, Filters: []mygo.FileFilter{{Name: title, Extensions: ext}}})
		if err != nil || len(paths) == 0 {
			return
		}
		a.post(func() {
			if err := a.loadBackground(mode, paths[0]); err != nil {
				a.settings.note = err.Error()
				return
			}
			a.settings.note = filepath.Base(paths[0])
			a.save()
		})
	}()
}
func (a *app) background(c *ui.Context) {
	if a.pref.Flat {
		return
	}
	s := &a.scene
	mode := a.pref.BackdropMode
	if mode == "image" || mode == "video" {
		path := choose(mode == "image", a.pref.ImageFile, a.pref.VideoFile)
		if path != s.source || path == "" {
			if err := a.loadBackground(mode, path); err != nil {
				a.notify("无法打开壁纸，已恢复内置背景")
				a.pref.BackdropMode = "fixed"
				s.close()
			}
		}
	}
	active := !a.intro.active && a.pref.Motion && !a.pref.Reduced && !c.Preferences().ReduceMotion && a.watch == nil && c.WindowActive() && a.modal == ""
	if s.video != nil && s.video.Err() != nil {
		s.close()
		a.pref.BackdropMode = "fixed"
		a.notify("壁纸解码失败，已恢复内置背景")
	}
	if s.image != nil {
		fill(ui.Image(c, s.image)).Fit(ui.Cover).Blur(float32(a.pref.Blur)).PassThrough()
	} else if s.video != nil {
		if active && !s.video.Playing() {
			s.video.Play()
		} else if !active && s.video.Playing() {
			s.video.Pause()
		}
		fill(ui.Video(c, s.video)).Fit(ui.Cover).PassThrough()
	} else {
		t := ambience.ByID(a.pref.Backdrop)
		still := a.thumb(t)
		if s.seconds == 0 {
			s.seconds = 4
		}
		if !active {
			s.epoch = time.Time{}
		} else if s.epoch.IsZero() {
			s.epoch = c.Now()
		}
		at := s.seconds
		epoch := s.epoch
		if active {
			if dt := c.Now().Sub(epoch).Seconds(); dt > 0 {
				at += float32(dt * a.pref.Rate)
				s.seconds = at
				s.epoch = c.Now()
				epoch = s.epoch
			}
		}
		dark := a.pref.Dark
		fill(ui.Box(c.Key("artwork"))).PassThrough().Draw(func(p *ui.Painter, r ui.Rect) {
			phase := at
			if active {
				phase += float32(p.Now().Sub(epoch).Seconds() * a.pref.Rate)
			}
			t.Paint(p, r, dark, phase, active, still)
		})
	}
	strength := float32(a.pref.Intensity)
	if a.watch != nil {
		strength *= .79
	}
	wash := choose(a.pref.Dark, ui.Hex("#080911"), ui.Hex("#fbfaf8"))
	fill(ui.Box(c)).Background(wash.Alpha(1 - strength*.94)).PassThrough()
}
func (a *app) numberFont() string { return choose(a.pref.NoNumbers, "Microsoft YaHei UI", "Consolas") }
func (a *app) titleFont() string  { return choose(a.pref.Sans, "Microsoft YaHei UI", "SimSun") }
func (a *app) radius(n float32) float32 {
	if n > 18 {
		return n
	}
	return min(n*float32(a.pref.Radius)/12, 24)
}

type frostedPane struct{ tint ui.Color }

func (v frostedPane) PaintMaterial(p *ui.Painter, r ui.Rect, corners [4]float32) {
	if p.Accelerated() {
		glass.Blur{Radius: 16}.PaintMaterial(p, r, corners)
	}
	p.FillRadii(r, corners, v.tint)
}
func (a *app) material(e ui.Element, r float32) ui.Element {
	r = a.radius(r)
	e.Radius(r).Border(1, a.rim)
	switch a.pref.Material {
	case "flat":
		return e.Background(a.panel).Border(1, a.well)
	case "clear":
		return e.Material(glass.Glass{Style: glass.Clear, Tint: a.panel.Alpha(.38), Clarity: .97}).Shadow(0, 6, 18, -4, a.shade)
	case "prism":
		return e.Material(glass.Glass{Style: glass.Regular, Tint: a.accent.Alpha(.13), Clarity: .66}).BorderLinearGradient(ui.LinearGradient{From: white.Alpha(.64), To: a.accent.Alpha(.45), Angle: 120}).Shadow(0, 9, 25, -5, a.shade)
	default:
		return e.Material(frostedPane{a.glass}).Shadow(0, 9, 24, -7, a.shade)
	}
}
func blendColor(x, y ui.Color, m float64) ui.Color {
	channel := func(a, b uint8) uint8 { return uint8(math.Round(float64(a)*(1-m) + float64(b)*m)) }
	return ui.RGB(channel(x.R, y.R), channel(x.G, y.G), channel(x.B, y.B))
}
func (a *app) theme(c *ui.Context) {
	dark := a.pref.Dark
	sw := ambience.ByID(a.pref.Backdrop).Colors(dark)
	bg := ui.Hex(sw[0])
	tone := ui.Hex(sw[2])
	t := ui.LightTheme()
	if dark {
		t = ui.DarkTheme()
		a.palette = palette{bg, ui.Hex("#f6f5f7"), ui.Hex("#c1bfcb"), blendColor(ui.Hex("#19191f"), tone, .055), ui.RGBA(24, 23, 30, .83), white.Alpha(.15), ui.RGBA(0, 0, 0, .4), white.Alpha(.085), ui.Hex("#00aeec"), ui.Hex("#7edbff")}
	} else {
		a.palette = palette{bg, ui.Hex("#17181a"), ui.Hex("#515462"), white, white.Alpha(.74), white.Alpha(.9), ui.RGBA(24, 31, 56, .15), ui.RGBA(35, 42, 66, .07), ui.Hex("#00aeec"), ui.Hex("#0079a6")}
	}
	if dark {
		a.glass = blendColor(a.panel, bg, .16).Alpha(.83)
	}
	switch a.pref.Accent {
	case "pink":
		a.accent = ui.Hex("#fb7299")
		a.blue = choose(dark, ui.Hex("#ff9db8"), ui.Hex("#b62857"))
	case "blue":
		a.accent = ui.Hex("#0099ef")
		a.blue = choose(dark, ui.Hex("#62c9ff"), ui.Hex("#0067ae"))
	case "wallpaper":
		a.accent = blendColor(tone, choose(dark, white, ui.Hex("#141129")), .28)
		a.blue = blendColor(tone, choose(dark, white, ui.Hex("#141129")), .5)
	}
	t.Text = a.ink
	t.Accent = a.accent
	t.Focus = a.accent.Alpha(.5)
	t.Selection = a.accent.Alpha(.27)
	c.SetTheme(t)
}
