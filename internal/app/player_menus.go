package app

import (
	"fmt"
	"strings"
	"time"

	"douyin/internal/bili"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (a *app) qualityChoices(c *ui.Context, p *watch) {
	if a.barChoice(c, "自动", false) {
		p.closeBar()
		a.selectQuality(p, 0)
		return
	}
	for _, q := range p.pb.AcceptQualities {
		label := q.Label
		if label == "" {
			label = bili.QualityLabel(q.QN)
		}
		if q.QN == 125 {
			label = "HDR"
		} else if q.QN == 126 {
			label = "杜比视界 · 兼容"
		}
		if q.NeedVIP {
			label += " · 大会员"
		} else if q.NeedLogin {
			label += " · 登录"
		}
		if a.barChoice(c, label, p.pb.Quality == q.QN) {
			p.closeBar()
			switch {
			case q.NeedLogin:
				a.login()
			case q.NeedVIP:
				a.notify("需要大会员权限")
			case p.pb.Quality != q.QN:
				a.selectQuality(p, q.QN)
			}
			return
		}
	}
}
func (a *app) audioChoices(c *ui.Context, p *watch) {
	for _, q := range p.pb.AcceptAudioQualities {
		if p.vp != nil && p.vp.mp == nil && (q.QN == 30251 || q.QN == 30250) {
			continue
		}
		if a.barChoice(c, q.Label, p.pb.AudioQuality == q.QN) {
			p.closeBar()
			if p.vp != nil && q.QN != p.pb.AudioQuality {
				p.audioOverride = q.QN
				a.stream(p, p.pb.Quality, p.vp.live.Position())
			}
			return
		}
	}
	if a.barChoice(c, "音质与输出…", false) {
		p.closeBar()
		a.openPrefs(outputPage)
	}
}
func (a *app) speedChoices(c *ui.Context, p *watch) {
	for _, v := range []float64{2, 1.75, 1.5, 1.25, 1, .75, .5} {
		if a.barChoice(c, fmt.Sprintf("%g×", v), a.pref.Speed == v) {
			a.setRate(v)
			p.closeBar()
			a.save()
			return
		}
	}
}
func (a *app) subtitleChoices(c *ui.Context, p *watch) {
	if a.barChoice(c, "关闭字幕", p.sub < 0) {
		p.closeBar()
		p.sub = -1
		p.subs = nil
		return
	}
	if len(p.info.Subtitles) > 0 {
		ui.Scroll(c.Key("sub-list")).Height(min(190, float32(len(p.info.Subtitles))*31)).Children(func() {
			for i, s := range p.info.Subtitles {
				if a.barChoice(c, s.Label, p.sub == i) {
					p.closeBar()
					a.loadSubtitle(p, i)
					return
				}
			}
		})
	} else if p.info.NeedLoginSubtitle {
		if a.barChoice(c, "登录查看字幕", false) {
			p.closeBar()
			a.login()
		}
	} else {
		ui.Text(c, "暂无字幕").AlignSelf(ui.Center).FontSize(12).TextColor(white.Alpha(.58)).PaddingY(8)
	}
	if a.barChoice(c, "字幕设置…", false) {
		p.closeBar()
		a.openPrefs(dmPage)
	}
}
func (a *app) loadSubtitle(p *watch, i int) {
	if i < 0 || i >= len(p.info.Subtitles) {
		return
	}
	p.sub = i
	p.subs = nil
	url := p.info.Subtitles[i].URL
	go func() {
		subs, e := a.api.FetchSubtitle(p.ctx, url)
		a.post(func() {
			if a.watch != p || p.sub != i {
				return
			}
			if e != nil {
				p.sub = -1
				a.notify(problem(e))
				return
			}
			p.subs = subs
		})
	}()
}
func (a *app) dmMenu(c *ui.Context, p *watch) {
	ui.Column(c).Padding(10).Gap(12).Children(func() {
		for _, r := range []struct {
			label        string
			v            *float64
			lo, hi, step float64
		}{
			{"不透明度", &a.pref.DanmakuAlpha, .1, 1, .05}, {"显示区域", &a.pref.DanmakuArea, .15, 1, .05}, {"弹幕字号", &a.pref.DanmakuScale, .6, 1.8, .1}, {"飞行速度", &a.pref.DanmakuSpeed, .5, 2, .1},
		} {
			ui.Row(c.Key(r.label)).AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Text(c, r.label).Width(54).FontSize(12).TextColor(white)
				sl := ui.Slider(c.Key("slide"), r.v, r.lo, r.hi).Step(r.step).Grow(1).MinWidth(0).Label(r.label)
				if sl.Changed() {
					a.pref.NoDM = false
				}
				ui.Text(c, fmt.Sprintf("%.0f%%", *r.v*100)).Width(35).FontSize(11.5).TextColor(white)
			})
		}
		if a.barChoice(c, "更多弹幕设置…", false) {
			p.closeBar()
			a.openPrefs(dmPage)
		}
	})
}
func (a *app) composeBar(c *ui.Context, p *watch, width, z float32) {
	ui.Row(c.Key("danmaku-input")).Width(width).Height(30*z).Radius(8).Clip().Background(white.Alpha(.14)).Border(1, white.Alpha(.18)).AlignItems(ui.Center).Children(func() {
		fg := choose(a.full || a.theater, white, a.ink)
		input := ui.TextInputBase(c.Key("text"), &p.bar.draft).Bind(&p.bar.input).MinWidth(0).Grow(1).PaddingX(8).Placeholder("发一条友好的弹幕吧").PlaceholderColor(fg.Alpha(.52)).TextColor(fg).FontSize(12 * z).Label("弹幕输入框")
		text := strings.TrimSpace(p.bar.draft)
		blocked := text == "" || p.bar.sending || p.vp == nil || p.CID <= 0
		send := ui.ButtonBase(c.Key("send")).Height(30 * z).Center().PaddingX(9).Disabled(blocked).Label("发送弹幕").Background(choose(blocked, white.Alpha(.1), a.accent))
		send.Children(func() { ui.Text(c, choose(p.bar.sending, "…", "发送")).FontSize(12 * z).TextColor(white) })
		if !blocked && (send.Clicked() || input.Submitted() && !input.Composing()) {
			if !a.api.LoggedIn() {
				a.login()
				return
			}
			p.bar.sending = true
			at := p.vp.live.Position()
			go func() {
				_, err := a.api.SendDanmaku(p.ctx, p.AID, p.CID, at, text, 0xffffff, 1)
				a.post(func() {
					p.bar.sending = false
					if p != a.watch {
						return
					}
					if err != nil {
						a.notify(problem(err))
						return
					}
					if p.bar.draft == text {
						p.bar.draft = ""
					}
					a.notify("弹幕已发送")
				})
			}()
		}
	})
}
func (a *app) toggleTheater() {
	if a.mini {
		a.toggleMini()
		return
	}
	if a.full {
		a.fullscreen(false)
		a.theater = true
	} else {
		a.theater = !a.theater
	}
	if a.watch != nil {
		a.watch.lastShow = time.Time{}
		a.watch.closeBar()
	}
}
func (a *app) toggleMini() {
	if a.win == nil {
		return
	}
	if a.mini {
		a.mini = false
		a.theater = a.wasTheater
		a.win.SetMinimumSize(820, 570)
		a.win.SetAlwaysOnTop(a.pref.OnTop)
		a.win.SetBounds(a.oldBounds)
		if a.wasMaximized {
			a.win.Maximize()
		}
	} else {
		a.wasTheater = a.theater
		a.wasMaximized = a.win.IsMaximized()
		if a.wasMaximized {
			a.win.Unmaximize()
		}
		a.oldBounds = a.win.Bounds()
		a.mini = true
		a.theater = true
		a.win.SetMinimumSize(480, 270)
		a.win.SetAlwaysOnTop(true)
		a.win.SetBounds(mygo.Rectangle{X: a.oldBounds.X + max(0, a.oldBounds.Width-592), Y: a.oldBounds.Y + max(0, a.oldBounds.Height-347), Width: 560, Height: 315})
	}
	if a.watch != nil {
		a.watch.lastShow = time.Time{}
		a.watch.closeBar()
	}
}
func (p *watch) listen(on bool) {
	if p.vp == nil || p.vp.mp == nil {
		return
	}
	p.bar.listening = on
	p.vp.mp.SetAudioOnly(on)
	if on {
		p.vp.host.Hide()
	}
}
