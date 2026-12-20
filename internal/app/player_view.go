package app

import (
	"douyin/internal/mpv"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

func (a *app) playerView(c *ui.Context, p *watch) {
	w, h := c.Size()
	if a.modal == "" && !c.Focused(a.search) && !c.Focused(p.bar.input) && p.bar.menu == "" {
		c.OnWindowShortcut(0, ui.KeyT, a.toggleTheater)
		c.OnWindowShortcut(0, ui.KeySpace, p.toggle)
		c.OnWindowShortcut(0, ui.KeyF, func() { a.fullscreen(!a.full) })
		c.OnWindowShortcut(0, ui.KeyB, func() { a.pref.NoDM = !a.pref.NoDM })
		c.OnWindowShortcut(0, ui.KeyM, func() { a.mute(p) })
		c.OnWindowShortcut(0, ui.KeyLeft, func() {
			if p.vp != nil {
				p.seek(p.vp.live.Position() - time.Duration(a.pref.SeekStep)*time.Second)
			}
		})
		c.OnWindowShortcut(0, ui.KeyRight, func() {
			if p.vp != nil {
				p.seek(p.vp.live.Position() + time.Duration(a.pref.SeekStep)*time.Second)
			}
		})
	}
	if a.full || a.theater {
		a.stage(c, p)
		return
	}
	layout := layoutForWatch(w, h, p.displayAspect(), p.Desc != "" && p.Desc != "-")
	if a.pref.SideWidth > 0 && layout.below == 0 {
		layout.sidebar = min(float32(a.pref.SideWidth), w-2*layout.padding-layout.gap-485)
	}
	if p.side == "评论" && layout.below == 0 && a.pref.SideWidth == 0 {
		layout.sidebar = max(layout.sidebar, min(390, w*.30, w-2*layout.padding-layout.gap-480))
	}
	var body ui.Element
	if layout.below > 0 {
		body = ui.Column(c.Key("watch-tall"))
	} else {
		body = ui.Row(c.Key("watch"))
	}
	body.Padding(watchTop, layout.padding, watchBottom, layout.padding).Grow(1).MinHeight(0).Gap(layout.gap).AlignItems(ui.Stretch).Children(func() {
		ui.Column(c.Key("left")).Grow(1).Basis(0).MinHeight(0).MinWidth(0).Gap(watchGap).AlignItems(ui.Stretch).Children(func() {
			if !a.pref.Immersive {
				ui.Text(c, choose(p.Title != "", p.Title, p.BVID)).Font(a.titleFont()).Height(watchTitle).FontSize(21).FontWeight(650).SingleLine().Tooltip(p.Title).TextColor(a.ink)
				ui.Text(c, p.caption()).Height(watchCaption).SingleLine().FontSize(12).TextColor(a.sub)
			}
			a.stage(c, p)
			ui.Row(c.Key("actions")).Gap(8).AlignItems(ui.Center).Height(watchActions).Children(func() {
				if a.pill(c, "赞  "+count(p.Stat.Like), p.rel.Liked) {
					a.interact(p, "赞")
				}
				if a.pill(c, "投币", p.rel.Coins > 0) {
					if a.api.LoggedIn() {
						a.present("投币")
					} else {
						a.login()
					}
				}
				if a.pill(c, "收藏", p.rel.Favorited) {
					a.folderDialog(true)
				}
				if a.pill(c, choose(a.current.kind == later, "移除", "稍后再看"), false) {
					a.interact(p, later)
				}
				ui.Box(c).Grow(1)
				if a.pill(c, "简介", p.side == "简介") {
					p.side = "简介"
				}
			})
			if layout.description > 0 && !a.pref.Immersive {
				a.glassBox(ui.Column(c).Padding(0, 16).Justify(ui.Center).Height(layout.description), 14).Children(func() {
					ui.Text(c, p.Desc).FontSize(13).TextColor(a.sub).LineHeight(1.48).MaxLines(choose(layout.description >= 56, 2, 1))
				})
			}
		})
		side := ui.Column(c.Key("right")).Shrink(0).MinHeight(0)
		if layout.below > 0 {
			side.Height(layout.below)
		} else {
			side.Width(layout.sidebar)
		}
		side.Gap(10).AlignItems(ui.Stretch).Children(func() {
			a.watchAuthor(c, p, layout.below > 0)
			if len(p.episodes) > 0 {
				a.seasonHeading(c, p)
			}
			ui.Row(c.Key("tabs")).Gap(6).Children(func() {
				tabs := []string{"推荐", "选集", "评论"}
				if len(p.episodes) > 0 && len(p.parts) <= 1 {
					tabs = []string{"推荐", "合集", "评论"}
				}
				for _, s := range tabs {
					if a.pill(c, s, p.side == s) {
						p.side = s
						p.list = ui.ListState{}
						p.scrollEpisode()
						if s == "评论" && len(p.comments) == 0 {
							a.comments(p)
						}
					}
				}
			})
			a.sidebar(c, p, layout.sidebar)
		})
	})
}
func (a *app) sidebar(c *ui.Context, p *watch, width float32) {
	switch p.side {
	case "合集":
		a.episodeList(c, p)
	case "简介":
		ui.Scroll(c.Key("desc")).Grow(1).Children(func() {
			ui.Text(c, choose(p.Desc != "", p.Desc, "暂无简介")).FontSize(14).LineHeight(1.65).TextColor(a.ink)
		})
	case "评论":
		a.commentPanel(c, p, width)
	default:
		list := p.related
		if p.side == "选集" {
			list = p.parts
		}
		if len(list) == 0 {
			ui.Text(c, choose(p.side == "选集", "没有其他分集", "暂无推荐")).TextColor(a.sub)
			return
		}
		thumb := min(176, max(108, width*.33))
		thumbH := thumb * 9 / 16
		ui.List(c.Key("list-"+p.side), &p.list, len(list), func(i int) {
			it := list[i]
			b := ui.ButtonBase(c.Key(i)).Padding(6, 3).Height(thumbH + 18).Gap(11).Radius(11).Label(it.Title).AlignItems(ui.Center).FocusRing(false)
			if b.Hovered() || it.CID == p.CID && p.CID > 0 {
				b.Background(a.glass)
			}
			b.Children(func() {
				ui.Box(c).Size(thumb, thumbH).Radius(8).Clip().Background(a.well).Children(func() {
					if im := a.picture(it.Cover, 256); im != nil {
						fill(ui.Image(c, im)).Fit(ui.Cover)
					}
					if it.Duration > 0 {
						ui.Text(c, clock(it.Duration)).Absolute().Bottom(4).Right(4).Background(ui.RGBA(0, 0, 0, .7)).Padding(2, 4).Radius(4).FontSize(10).TextColor(white)
					}
				})
				ui.Column(c).MinWidth(0).Grow(1).Gap(6).Children(func() {
					ui.Text(c, it.Title).FontSize(choose(width > 410, float32(15), 13)).FontWeight(550).LineHeight(1.4).MaxLines(2).TextColor(choose(b.Hovered() || it.CID == p.CID && p.CID > 0, a.blue, a.ink))
					ui.Text(c, it.Owner.Name).FontSize(choose(width > 410, float32(13), 11.5)).TextColor(a.sub).SingleLine()
				})
			})
			if b.Clicked() {
				a.open(it)
			}
		}).Grow(1).MinHeight(0)
	}
}
func (a *app) stage(c *ui.Context, p *watch) {
	box := ui.Box(c.Key("stage")).Label("视频播放区").MinWidth(0).MinHeight(0).Clip().Background(ui.Hex("#08090c"))
	if a.full || a.theater {
		fill(box)
	} else {
		box.Grow(1).Basis(0).Radius(choose(a.pref.SquareVideo, float32(0), a.radius(14)))
	}
	box.Children(func() {
		if p.loading || p.err != "" {
			fill(ui.Column(c)).Center().Gap(14).Children(func() {
				if p.err != "" {
					ui.Text(c, p.err).FontSize(14).MaxWidth(400).TextColor(white)
					if a.pill(c, "重新播放", true) {
						a.open(p.item)
					}
				} else {
					ui.Spinner(c).Size(32, 32).TextColor(white)
				}
			})
			return
		}
		vp := p.vp
		if vp == nil {
			return
		}
		rect := box.Bounds()
		now := c.Now()
		pos := vp.live.Position()
		if vp.live.Ended() && !p.finished && !vp.live.Seeking() {
			p.finished = true
			p.paused = true
			a.checkpoint(p)
			if a.pref.AutoNext {
				if n, ok := p.next(); ok {
					a.open(n)
					return
				}
			}
		}
		if !p.paused && time.Since(p.lastSaved) > 15*time.Second {
			a.checkpoint(p)
			p.lastSaved = time.Now()
		}
		var cut float32
		picture := fill(ui.ButtonBase(c.Key("picture"))).FocusRing(false).Label("播放或暂停")
		if a.mini {
			ui.Box(c.Key("mini-handle")).Absolute().Left(0).Right(0).Top(0).Height(26).DragWindow().ZIndex(14)
		}
		if vp.mp != nil {
			viewW, viewH := c.Size()
			radius := choose(a.full || a.theater || a.pref.SquareVideo, float32(0), a.radius(14))
			picture.Draw(func(_ *ui.Painter, r ui.Rect) {
				if a.watch != p || p.vp != vp || vp.closed {
					return
				}
				if p.bar.listening {
					vp.host.Hide()
					return
				}
				vp.host.Place(r.X, r.Y, r.W, r.H, viewW, viewH, cut, radius)
			})
		}
		picture.Children(func() {
			if p.bar.listening {
				fill(ui.Column(c)).Center().Gap(15).Gradient(ui.Hex("#201c36"), ui.Hex("#08121e"), 160).PassThrough().Children(func() {
					if img := a.picture(p.Cover, 544); img != nil {
						ui.Image(c, img).Size(min(340, rect.W*.4), min(170, rect.H*.38)).Fit(ui.Cover).Radius(12)
					}
					ui.Text(c, p.Title).FontSize(16).FontWeight(600).TextColor(white).SingleLine().MaxWidth(max(160, rect.W-60))
					ui.Text(c, "听视频  ·  "+p.Owner.Name).FontSize(13).TextColor(white.Alpha(.72))
				})
				return
			}
			if vp.mp == nil {
				video(c, vp).Fill().Fit(ui.Contain).PassThrough()
			}
			if pos > 0 && !p.bar.clear {
				bounds := picture.Bounds()
				frame := containedFrame(bounds.W, bounds.H, p.displayAspect())
				if frame.W > 0 {
					bottom := float32(0)
					barScale := choose(a.full || a.theater, playerScale(bounds.W, bounds.H), float32(1))
					bottom = max(0, controlsHeight*barScale-frame.Y)
					if vp.mp != nil {
						o := mpv.Overlay{Width: int(bounds.W), Height: int(bounds.H)}
						a.overlay(c, p, pos, frame, bottom, &o)
						if o != vp.osd {
							vp.osd = o
							vp.mp.SetOverlay(o)
						}
					} else {
						ui.Box(c.Key("video-overlay")).Absolute().Left(frame.X).Top(frame.Y).Size(frame.W, frame.H).PassThrough().Clip().Children(func() { a.overlay(c, p, pos, frame, bottom, nil) })
					}
				}
			}
		})
		if p.bar.clear && vp.mp != nil && vp.osd.Text != "" {
			vp.osd = mpv.Overlay{}
			vp.mp.SetOverlay(vp.osd)
		}
		if picture.DoubleClicked() {
			p.toggle()
			a.fullscreen(!a.full)
		} else if picture.Clicked() {
			p.toggle()
		}
		if e := vp.Err(); e != nil {
			if vp.mp != nil && !p.forceLegacy {
				p.forceLegacy = true
				a.stream(p, p.pb.Quality, pos)
				c.After(0)
				return
			}
			p.err = problem(e)
			vp.Pause()
			vp.live.Pause()
			c.After(0)
			return
		}
		if vp.mp != nil {
			c.After(choose(p.paused, 200*time.Millisecond, time.Second/30))
		} else if !p.paused {
			c.After(time.Second / 8)
		}
		px, py, over := box.PointerPosition()
		if p.lastShow.IsZero() || over && (px != p.pointerX || py != p.pointerY || py > rect.H-controlsHeight*playerScale(rect.W, rect.H)-5) {
			p.lastShow = now
			p.pointerX = px
			p.pointerY = py
		}
		if p.paused || p.bar.menu != "" || p.bar.dragging || c.Focused(p.bar.input) || p.bar.listening || now.Sub(p.lastShow) < 2800*time.Millisecond {
			cut = controlsHeight * choose(a.full || a.theater, playerScale(rect.W, rect.H), float32(1))
			a.controls(c, p, pos, rect)
		} else {
			if p.bar.tip {
				p.closeBar()
			}
			picture.Cursor(ui.CursorNone)
		}
		if vp.mp == nil && (vp.live.Seeking() || !p.paused && vp.engine != nil && (!vp.engine.Ready() || vp.engine.Buffering())) {
			fill(ui.Box(c)).PassThrough().Center().Children(func() { ui.Spinner(c).Size(34, 34).TextColor(white) })
		}
	})
}
func (a *app) mute(p *watch) {
	if a.pref.Volume > 0 {
		p.bar.volumeBeforeMute = a.pref.Volume
		a.pref.Volume = 0
	} else {
		a.pref.Volume = choose(p.bar.volumeBeforeMute > 0, p.bar.volumeBeforeMute, .55)
	}
	a.sound(p)
}
func (a *app) sound(p *watch) {
	if p.vp != nil {
		p.vp.live.SetVolume(a.pref.Volume)
		p.vp.live.SetMuted(a.pref.Volume == 0)
	}
}
func assText(s string) string {
	return strings.NewReplacer("\\", "＼", "{", "｛", "}", "｝", "\x00", "", "\r", "", "\n", "\\N").Replace(s)
}
func (a *app) overlay(c *ui.Context, p *watch, pos time.Duration, rect ui.Rect, bottom float32, o *mpv.Overlay) {
	scale := playerScale(rect.W, rect.H)
	subSize := scale * float32(a.pref.SubtitleScale)
	subMargin := min(rect.H*.3, float32(a.pref.SubtitleBottom)*scale) + bottom
	if p.sub >= 0 {
		i := sort.Search(len(p.subs), func(i int) bool { return p.subs[i].To > pos })
		if i < len(p.subs) && p.subs[i].From <= pos {
			if o != nil {
				o.Text = fmt.Sprintf(`{\an2\pos(%.0f,%.0f)\fs%.0f\bord1.5\shad0\1c&HFFFFFF&}%s`, rect.X+rect.W/2, rect.Y+rect.H-subMargin, 23*subSize, assText(p.subs[i].Text))
			} else {
				ui.Row(c).Absolute().Left(14).Right(14).Bottom(subMargin).Justify(ui.Center).PassThrough().Children(func() {
					ui.Text(c, p.subs[i].Text).MaxLines(3).FontSize(20*subSize).TextColor(white).Background(ui.RGBA(0, 0, 0, .64)).Radius(5).Padding(4, 8)
				})
			}
		}
	}
	if a.pref.NoDM {
		return
	}
	seg := int(pos/(6*time.Minute)) + 1
	if seg != p.segment {
		p.segment = seg
		p.bullets = nil
		go func() {
			ds, _ := a.api.DanmakuSegment(p.ctx, p.CID, seg)
			a.post(func() {
				if p.segment == seg {
					p.bullets = ds
				}
			})
		}()
	}
	// One bullet per lane per time slot. Position comes from the media clock,
	// so pausing, seeking and changing speed need no separate animation timer.
	scale *= float32(a.pref.DanmakuScale)
	lanes := min(30, max(1, int((rect.H-bottom)*float32(a.pref.DanmakuArea)/(27*scale))))
	life := time.Duration(float64(7*time.Second) / a.pref.DanmakuSpeed)
	first := sort.Search(len(p.bullets), func(i int) bool { return p.bullets[i].At > pos-life })
	var used [30]bool
	for i := first; i < len(p.bullets) && p.bullets[i].At <= pos; i++ {
		d := p.bullets[i]
		row := int(d.At/(700*time.Millisecond)) % lanes
		if used[row] || d.Text == "" {
			continue
		}
		used[row] = true
		if a.pref.HideColor {
			d.Color = 0xffffff
		}
		x := rect.W - float32(float64(pos-d.At)/float64(life))*(rect.W+min(560, 19*float32(len([]rune(d.Text))))*scale)
		if o != nil {
			if o.Text != "" {
				o.Text += "\n"
			}
			o.Text += fmt.Sprintf(`{\an7\q2\pos(%.0f,%.0f)\fs%.0f\bord%d\alpha&H%02X&\shad0\b1\1c&H%02X%02X%02X&}%s`, rect.X+x, rect.Y+(9+float32(row)*27)*scale, 20*scale, choose(a.pref.NoShadow, 0, 1), int(255*(1-a.pref.DanmakuAlpha)), byte(d.Color), byte(d.Color>>8), byte(d.Color>>16), assText(d.Text))
			continue
		}
		col := ui.RGB(byte(d.Color>>16), byte(d.Color>>8), byte(d.Color))
		line := ui.Text(c.Key(d.ID), d.Text).Absolute().Left(x).Top((9 + float32(row)*27) * scale).MaxWidth(560 * scale).SingleLine().FontWeight(600).FontSize(18 * scale).TextColor(col.Alpha(float32(a.pref.DanmakuAlpha))).PassThrough()
		if !a.pref.NoShadow {
			line.TextShadow(1, 1, 2, ui.Hex("#000000").Alpha(float32(a.pref.DanmakuAlpha)))
		}
	}
	if o == nil && !p.paused && len(p.bullets) > 0 {
		c.AnimationFrame()
	}
}
