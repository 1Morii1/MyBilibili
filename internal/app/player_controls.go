package app

// Port of MyDouyin's MyBili controls, seek preview and above-button menus.
// The video and the native UI have separate surfaces on Windows.
import (
	"douyin/internal/media"
	"fmt"
	"github.com/egoist/mygo/ui"
	"math"
	"time"
)

type playerBar struct {
	menu                            string
	dragging, tip, clear, listening bool
	fraction                        float32
	volumeBeforeMute                float64
	frames                          *media.Frames
	requested                       bool
	sheetURL                        string
	sheet                           *ui.Bitmap
	draft                           string
	input                           ui.Handle
	sending                         bool
}

func (p *watch) unmask() {
	if p.vp != nil && p.vp.host != nil {
		p.vp.host.Exclude(0, 0, 0, 0)
	}
}
func (p *watch) closeBar() {
	p.bar.menu = ""
	p.bar.tip = false
	p.unmask()
}
func (p *watch) cutout(e ui.Element, radius float32) {
	if p.vp == nil || p.vp.host == nil {
		return
	}
	host := p.vp.host
	e.Draw(func(_ *ui.Painter, r ui.Rect) {
		if p.bar.menu != "" || p.bar.tip {
			host.ExcludeRadius(r.X, r.Y, r.W, r.H, radius)
		}
	})
}
func (p *watch) popover(c *ui.Context, key string, anchor ui.Element, width float32, body func()) {
	if anchor.Clicked() {
		if p.bar.menu == key {
			p.closeBar()
		} else {
			p.bar.menu = key
		}
	}
	if p.bar.menu != key {
		return
	}
	open := true
	ui.PopoverBase(c.Key("popup-"+key), anchor, &open, func(panel ui.Element) {
		panel.AttachTo(anchor, ui.AnchorTop, ui.AnchorBottom).Margin(0, 0, 8, 0).Padding(5).Gap(1).Width(width).
			Radius(10).Background(ui.Hex("#292a30")).Border(.5, white.Alpha(.16)).Shadow(0, 8, 24, -4, ui.RGBA(0, 0, 0, .45)).Role(ui.RoleMenu)
		p.cutout(panel, 10)
		panel.Children(body)
	})
	if !open && p.bar.menu == key {
		p.closeBar()
	}
}
func (a *app) barChoice(c *ui.Context, label string, selected bool) bool {
	b := ui.ButtonBase(c.Key(label)).Height(31).PaddingX(9).Radius(7).AlignItems(ui.Center).Justify(ui.Center).FocusRing(false).Label(label).Role(ui.RoleMenuItemRadio).Checked(selected)
	if b.Hovered() || b.FocusVisible() {
		b.Background(white.Alpha(.13))
	}
	b.Children(func() {
		ui.Text(c, label).FontSize(13).TextColor(choose(selected, a.accent, white.Alpha(.91))).FontWeight(choose(selected, 700, 500)).SingleLine().Shrink(1).MinWidth(0)
	})
	return b.Clicked()
}
func barIcon(c *ui.Context, key, label string, enabled, on bool, z float32) ui.Element {
	b := ui.ButtonBase(c.Key(key)).Size(32*z, 32*z).Radius(8 * z).Center().FocusRing(false).Label(label).Tooltip(label).Disabled(!enabled)
	if enabled && b.Hovered() {
		b.Background(white.Alpha(.15))
	}
	fg := white
	if !enabled {
		fg = white.Alpha(.36)
	} else if on {
		fg = ui.Hex("#41c8ff")
	}
	b.Children(func() { icon(c, key, 17*z, fg) })
	return b
}
func barChip(c *ui.Context, key, label string, active bool, z float32) ui.Element {
	b := ui.ButtonBase(c.Key(key)).Height(28 * z).PaddingX(8 * z).Radius(8 * z).Center().Label(label).FocusRing(false)
	if b.Hovered() {
		b.Background(white.Alpha(.14))
	}
	b.Children(func() {
		ui.Text(c, label).SingleLine().FontWeight(600).FontSize(12.5 * z).TextColor(choose(active, white, white.Alpha(.64)))
	})
	return b
}
func (a *app) controls(c *ui.Context, p *watch, pos time.Duration, rect ui.Rect) {
	dur := p.duration()
	w := rect.W
	z := float32(1)
	if a.full || a.theater {
		z = playerScale(rect.W, rect.H)
	}
	room := w / z
	if room <= 0 {
		room = 900
	}
	gap := choose(room < 720, float32(2), 4)
	prev, prevOK := p.previous()
	next, nextOK := p.next()
	multi := len(p.parts) > 1 || len(p.episodes) > 1
	// Reserve the clock, navigation, volume and both fullscreen modes first.
	space := room - 20 - 32 - 110 - 32*3 - 7*gap
	take := func(cost float32, enabled bool) bool {
		if !enabled || space < cost {
			return false
		}
		space -= cost
		return true
	}
	nav := take(70, multi)
	hasNext := take(36, !multi && nextOK)
	quality := take(94, true)
	audio := take(104, len(p.pb.AcceptAudioQualities) > 0)
	dm := take(38, true)
	speed := take(54, true)
	subtitle := take(66, true)
	dmSet := take(36, true)
	pip := a.mini || take(36, !a.full)
	listen := take(36, p.vp != nil && p.vp.mp != nil && p.pb.DASH != nil && p.pb.DASH.Audio != nil)
	chapter := take(64, len(p.info.Chapters) > 0)
	accel := take(52, p.vp != nil && p.vp.mp != nil && p.pb.DASH != nil)
	clear := take(84, true)
	composer := take(151, a.full || a.theater || a.pref.Immersive)
	needMore := !quality || !dm || !speed || !subtitle || !dmSet || !audio
	if needMore {
		space -= 35
	}
	ui.Column(c.Key("controls")).Absolute().Bottom(0).Left(0).Right(0).Height(controlsHeight*z).ZIndex(15).
		Gradient(ui.RGBA(0, 0, 0, 0), ui.RGBA(0, 0, 0, .78), 180).Children(func() {
		a.progressBar(c, p, pos, dur, z)
		ui.Row(c.Key("player-actions")).Height(44 * z).PaddingX(10 * z).Gap(gap * z).AlignItems(ui.Center).Children(func() {
			if barIcon(c, choose(p.paused, "barPlay", "barPause"), "播放 / 暂停  Space", true, false, z).Clicked() {
				p.toggle()
			}
			if nav && barIcon(c, "back", "上一集", prevOK, false, z).Clicked() {
				a.open(prev)
				return
			}
			if nav || hasNext {
				if barIcon(c, "forward", choose(multi, "下一集", "下一条"), nextOK, false, z).Clicked() {
					a.open(next)
					return
				}
			}
			at := pos
			if p.bar.dragging {
				at = time.Duration(float64(dur) * float64(p.bar.fraction))
			}
			ui.Text(c, clock(at)+" / "+clock(dur)).FontSize(12*z).FontWeight(500).FontFeatures("tnum").TextColor(white.Alpha(.88)).SingleLine().Margin(0, 6*z, 0, 4*z)
			if dm {
				b := barChip(c, "danmaku", "弹", !a.pref.NoDM, z).Tooltip("开关弹幕  B")
				if b.Clicked() {
					a.pref.NoDM = !a.pref.NoDM
					a.save()
				}
			}
			if dmSet {
				b := barIcon(c, "dmAdjust", "弹幕设置", true, p.bar.menu == "dm", z)
				p.popover(c, "dm", b, 240, func() { a.dmMenu(c, p) })
			}
			if composer {
				a.composeBar(c, p, min(240, 144+space)*z, z)
			}
			if chapter {
				b := barChip(c, "chapter", "章节", true, z)
				p.popover(c, "chapter", b, 232, func() {
					ui.Scroll(c.Key("chapter-list")).Height(min(244, float32(len(p.info.Chapters))*31)).Children(func() {
						for _, ch := range p.info.Chapters {
							if a.barChoice(c, clock(ch.From)+"  "+ch.Title, ch.From <= pos && ch.To > pos) {
								p.closeBar()
								p.seek(ch.From)
							}
						}
					})
				})
			}
			ui.Box(c).Grow(1).MinWidth(0)
			if clear {
				sw := ui.ButtonBase(c.Key("clear-screen")).Height(28 * z).Radius(8).Gap(6 * z).PaddingX(6 * z).AlignItems(ui.Center).Label("清屏").Tooltip("隐藏弹幕和字幕").FocusRing(false)
				if sw.Hovered() {
					sw.Background(white.Alpha(.1))
				}
				sw.Children(func() {
					ui.Box(c).Size(26*z, 15*z).Radius(8 * z).Background(choose(p.bar.clear, a.accent, white.Alpha(.33))).Children(func() {
						ui.Box(c).Absolute().Top(2*z).Left(choose(p.bar.clear, float32(13), 2)*z).Size(11*z, 11*z).Radius(6 * z).Background(white)
					})
					ui.Text(c, "清屏").FontSize(12.5 * z).TextColor(white.Alpha(.85))
				})
				if sw.Clicked() {
					p.bar.clear = !p.bar.clear
				}
			}
			if subtitle {
				b := barChip(c, "subs", choose(p.sub >= 0, "字幕 开", "字幕"), p.sub >= 0, z)
				p.popover(c, "sub", b, 183, func() { a.subtitleChoices(c, p) })
			}
			if accel {
				b := barChip(c, "accel", "加速", p.vp != nil && p.vp.accel != nil, z)
				p.popover(c, "accel", b, 231, func() { a.accelMenu(c, p) })
			}
			if listen {
				if barIcon(c, "headphones", choose(p.bar.listening, "恢复画面", "听视频"), true, p.bar.listening, z).Clicked() {
					p.listen(!p.bar.listening)
				}
			}
			if quality {
				label := p.pb.QualityLabel
				if label == "" {
					label = "画质"
				}
				if p.pb.Quality == 126 {
					label = "DV 兼容"
				}
				b := barChip(c, "quality", label, true, z)
				p.popover(c, "quality", b, 176, func() { a.qualityChoices(c, p) })
			}
			if audio {
				label := p.pb.AudioQualityLabel
				if label == "" {
					label = audioLabel(p.pb)
				}
				if room < 920 {
					label = audioLabel(p.pb)
				}
				b := barChip(c, "audio", label, true, z).Tooltip("音质与输出")
				p.popover(c, "audio", b, 166, func() { a.audioChoices(c, p) })
			}
			if speed {
				name := choose(a.pref.Speed == 1, "倍速", fmt.Sprintf("%g×", a.pref.Speed))
				b := barChip(c, "speed", name, a.pref.Speed != 1, z)
				// Retain the numeric value for accessibility and keyboard automation.
				if a.pref.Speed == 1 {
					b.Label("1×")
				}
				p.popover(c, "speed", b, 91, func() { a.speedChoices(c, p) })
			}
			if needMore {
				b := barIcon(c, "dots", "更多播放选项", true, false, z)
				p.popover(c, "more", b, 156, func() {
					if a.barChoice(c, "音质与输出", false) {
						p.closeBar()
						a.openPrefs(outputPage)
					}
					if a.barChoice(c, "弹幕与字幕", false) {
						p.closeBar()
						a.openPrefs(dmPage)
					}
					if a.barChoice(c, "字幕轨道", false) {
						p.closeBar()
						a.present("字幕")
					}
					if a.barChoice(c, "倍速", false) {
						p.closeBar()
						a.present("倍速")
					}
					if a.barChoice(c, "清晰度", false) {
						p.closeBar()
						a.present("清晰度")
					}
					if a.barChoice(c, "清屏", p.bar.clear) {
						p.bar.clear = !p.bar.clear
						p.closeBar()
					}
					if p.bar.listening && a.barChoice(c, "恢复画面", false) {
						p.listen(false)
						p.closeBar()
					}
				})
			}
			a.volumeButton(c, p, z)
			if pip {
				if barIcon(c, "pip", choose(a.mini, "退出小窗", "小窗"), true, a.mini, z).Clicked() {
					a.toggleMini()
				}
			}
			if barIcon(c, choose(a.theater, "unfill", "theater"), choose(a.theater, "退出网页全屏", "网页全屏"), true, false, z).Tooltip("网页全屏  T").Clicked() {
				a.toggleTheater()
			}
			if barIcon(c, choose(a.full, "exit", "full"), "全屏  F", true, false, z).Clicked() {
				a.fullscreen(!a.full)
			}
		})
	})
}
func (p *watch) previous() (item, bool) {
	for i, v := range p.parts {
		if p.CID == v.CID && i > 0 {
			return p.parts[i-1], true
		}
	}
	if i := p.episodeIndex(); i > 0 {
		return p.episodes[i-1], true
	}
	return item{}, false
}
func (a *app) volumeButton(c *ui.Context, p *watch, z float32) {
	b := barIcon(c, choose(a.pref.Volume == 0, "mute", "volume"), "音量", true, false, z)
	wheel := func(ev ui.InputEvent) bool {
		if ev.Kind != ui.InputScroll || ev.DY == 0 || ev.Momentum {
			return false
		}
		delta := math.Copysign(.1, -float64(ev.DY))
		if ev.Precise {
			delta = max(-.1, min(.1, -float64(ev.DY)*.1/40))
		}
		a.pref.Volume = min(1, max(0, a.pref.Volume+delta))
		a.sound(p)
		return true
	}
	b.HandleInput(wheel)
	p.popover(c, "volume", b, 56, func() {
		ui.Text(c, fmt.Sprint(int(math.Round(a.pref.Volume*100)))).FontSize(12).TextColor(white).AlignSelf(ui.Center).Margin(5, 0)
		slider := ui.SliderBase(c.Key("loud"), &a.pref.Volume, 0, 1).Vertical().Size(26, 112).PaddingY(7).Step(.01).AlignSelf(ui.Center).Label("音量大小").HandleInput(wheel)
		if slider.Changed() {
			a.sound(p)
		}
		vol := float32(a.pref.Volume)
		slider.Draw(func(g *ui.Painter, r ui.Rect) {
			x := r.X + r.W/2
			top := r.Y + 7
			h := r.H - 14
			y := top + h*(1-vol)
			g.Fill(ui.Rect{X: x - 2, Y: top, W: 4, H: h}, white.Alpha(.32), 2)
			g.Fill(ui.Rect{X: x - 2, Y: y, W: 4, H: h * vol}, a.accent, 2)
			g.Fill(ui.Rect{X: x - 7, Y: y - 7, W: 14, H: 14}, white, 7)
		})
		if barIcon(c, choose(a.pref.Volume > 0, "volume", "mute"), "切换静音", true, false, 1).AlignSelf(ui.Center).Clicked() {
			a.mute(p)
		}
	})
}
