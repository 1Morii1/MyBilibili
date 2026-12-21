package app

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"time"
)

func (a *app) view(c *ui.Context) {
	if a.ctx.Err() != nil || a.current == nil {
		return
	}
	a.theme(c)
	if a.modal == "" && !a.intro.active {
		c.OnWindowShortcut(ui.Ctrl, ui.KeyK, func() {
			if !a.full && !a.theater {
				a.focus = true
			}
		})
		c.OnWindowShortcut(ui.Alt, ui.KeyLeft, a.back)
		if a.watch == nil {
			c.OnShortcut(0, ui.KeyF5, a.reload)
		}
	}
	if a.modal == "" && !a.intro.active {
		c.OnShortcut(0, ui.KeyEscape, a.back)
	}
	root := ui.Box(c.Key("root")).Fill().Background(a.bg)
	a.tick(c, root)
	root.Children(func() {
		if !a.full && !a.theater {
			a.background(c)
			if a.watch == nil && a.current.kind == space && !a.pref.Flat {
				fill(ui.Box(c)).Background(a.bg.Alpha(.37)).PassThrough()
			}
		} else if a.scene.video != nil && a.scene.video.Playing() {
			a.scene.video.Pause()
		}
		fill(ui.Column(c.Key("shell"))).ZIndex(1).AlignItems(ui.Stretch).Children(func() {
			f, oldPlayer := a.current, a.watch
			if !a.full && !a.theater {
				if a.watch != nil || a.current.front() || f.kind == space {
					a.frontHeader(c)
				} else {
					a.header(c)
				}
			}
			if f != a.current || oldPlayer != a.watch {
				c.After(0)
				return
			}
			if p := a.watch; p != nil {
				a.playerView(c, p)
			} else {
				if a.current.front() {
					a.frontPage(c, a.current)
				} else if f.kind == space {
					a.creatorView(c, f)
				} else {
					a.browse(c, a.current)
				}
			}
		})
		if a.modal != "" {
			a.dialog(c)
		}
		if a.toast != "" && time.Now().Before(a.until) {
			c.After(time.Until(a.until))
			ui.Row(c.Key("toast")).Absolute().Left(0).Right(0).Bottom(62).Justify(ui.Center).ZIndex(300).PassThrough().Children(func() {
				ui.Text(c, a.toast).FontSize(13).TextColor(white).Background(ui.RGBA(20, 22, 29, .91)).Padding(11, 19).Radius(20).MaxWidth(580)
			})
		}
	})
	a.introView(c)
}
func (a *app) header(c *ui.Context) {
	w, _ := c.Size()
	f := a.current
	ui.Row(c.Key("title")).Height(watchHeader).Padding(0, 151, 0, 26).Gap(12).AlignItems(ui.Center).DragWindow().Children(func() {
		if a.watch != nil || len(a.stack) > 0 || f.kind != home {
			if a.button(c, "back", "返回", false) {
				a.back()
			}
		}
		logo := ui.ButtonBase(c.Key("home")).Height(38).Gap(8).PaddingX(3).AlignItems(ui.Center).FocusRing(false).Label("回到首页")
		logo.Children(func() {
			icon(c, "brand", 27, a.accent)
			if w > 900 || a.watch == nil {
				ui.Text(c, "MyBilibili").Font("Segoe UI").FontSize(20).FontWeight(700).LetterSpacing(-.7).TextColor(a.ink)
			}
		})
		if logo.Clicked() {
			a.goTo(route{kind: home}, false)
		}
		ui.Box(c).Grow(1)
		if a.watch != nil {
			a.searchBar(c, true)
			ui.Box(c).Grow(1)
		}
		a.glassBox(ui.Row(c.Key("nav")).Height(39).PaddingX(5).Gap(3).AlignItems(ui.Center), 21).Children(func() {
			if a.button(c, "history", "观看历史", f.kind == history || f.kind == cloud) {
				a.goTo(route{kind: history}, true)
			}
			if a.button(c, "fav", "我的收藏", f.kind == fav) {
				a.folderDialog(false)
			}
			if a.button(c, "later", "稍后再看", f.kind == later) {
				a.goTo(route{kind: later}, true)
			}
			ui.Box(c).Size(1, 16).Background(a.ink.Alpha(.14))
			if a.button(c, "settings", "偏好设置", false) {
				a.openPrefs(quickPage)
			}
		})
		if a.button(c, choose(a.pref.Dark, "sun", "moon"), "切换深浅色", false) {
			a.switchTheme()
		}
		if a.api.LoggedIn() {
			user := a.api.CurrentAccount()
			b := ui.ButtonBase(c.Key("avatar")).Size(34, 34).Center().Radius(17).Clip().Background(a.accent).Label("账号").Tooltip(user.Name)
			b.Children(func() {
				if img := a.picture(user.Avatar, 80); img != nil {
					fill(ui.Image(c, img)).Fit(ui.Cover)
				} else {
					ui.Text(c, "我").TextColor(white)
				}
			})
			if b.Clicked() {
				a.present("我的账号")
			}
		} else if a.pill(c, "登录", true) {
			a.login()
		}
	})
}
func (a *app) searchBar(c *ui.Context, small bool) {
	w, _ := c.Size()
	width := min(float32(630), w*.62)
	h := float32(51)
	if small {
		width = min(490, w-665)
		if w <= 900 {
			width = w - 563
		}
		h = 37
	}
	bar := a.glassBox(ui.Row(c.Key("search")).Width(width).Height(h).Padding(0, 5, 0, 17).AlignItems(ui.Center).Gap(10), h/2)
	if c.Focused(a.search) {
		bar.Border(1, a.accent.Alpha(.65))
	}
	bar.Children(func() {
		icon(c, "search", 17, a.sub)
		field := ui.TextInputBase(c.Key("input"), &a.query).Bind(&a.search).Grow(1).MinWidth(0).Placeholder(choose(small, "搜索视频", "搜索视频、番剧或粘贴 BV 号")).FontSize(14).TextColor(a.ink).Label("搜索内容")
		if a.focus {
			a.focus = false
			field.Focus()
		}
		if a.query != "" {
			if a.button(c, "close", "清空", false) {
				a.query = ""
			}
		} else if !small {
			ui.Text(c, "Ctrl  K").Font(a.numberFont()).FontSize(11).TextColor(a.sub).Border(1, a.ink.Alpha(.12)).Radius(5).Padding(3, 7)
		}
		b := ui.ButtonBase(c.Key("submit")).Width(choose(small, float32(58), 82)).Height(h - 10).Center().Radius(h / 2).Background(a.ink).Label("搜索")
		if b.Hovered() {
			b.Background(a.accent)
		}
		b.Children(func() { ui.Text(c, "搜索").FontSize(13).FontWeight(600).TextColor(choose(b.Hovered(), white, a.bg)) })
		if b.Clicked() || field.Submitted() && !field.Composing() {
			a.submit(a.query)
		}
	})
}
func (a *app) browse(c *ui.Context, f *feed) {
	w, h := c.Size()
	pad := max(float32(30), (w-1540)/2)
	compact := h < 700
	ui.Column(c.Key("browse")).Grow(1).MinHeight(0).AlignItems(ui.Stretch).Children(func() {
		ui.Row(c).Height(choose(compact, float32(65), 92)).Center().Children(func() { a.searchBar(c, false) })
		ui.Column(c).Padding(choose(compact, float32(1), 10), pad, 15, pad).Gap(7).Children(func() {
			now := time.Now()
			eyebrow := fmt.Sprintf("%02d 月 %02d 日   /   周%s      ", now.Month(), now.Day(), string([]rune("日一二三四五六")[now.Weekday()]))
			ui.Row(c).Gap(11).AlignItems(ui.Center).Children(func() {
				ui.Text(c, eyebrow).LetterSpacing(1.5).FontSize(11).TextColor(a.sub)
				ui.Text(c, choose(f.kind == home, "FOR YOU", "BILIBILI")).LetterSpacing(2.4).FontSize(10.5).FontWeight(600).TextColor(a.blue)
			})
			ui.Row(c.Key("switcher")).Height(37).Gap(24).AlignItems(ui.Center).Children(func() {
				switch {
				case f.kind == search || (f.kind == anime || f.kind == livePage) && f.term != "":
					for _, name := range []string{search, anime, livePage} {
						if a.tab(c, choose(name == search, "视频", name), name == f.kind) {
							a.goTo(route{kind: name, term: f.term}, true)
						}
					}
					ui.Text(c, "“"+f.term+"”").FontSize(14).SingleLine().TextColor(a.sub).MaxWidth(w * .38)
				case f.kind == livePage || f.kind == liveFollow:
					for _, tab := range []string{livePage, liveFollow} {
						if a.tab(c, tab, f.kind == tab) && f.kind != tab {
							a.goTo(route{kind: tab}, true)
						}
					}
				case f.kind == history || f.kind == cloud:
					for _, name := range []string{history, cloud} {
						if a.tab(c, choose(name == history, "本地历史", cloud), name == f.kind) {
							a.goTo(route{kind: name}, true)
						}
					}
				case f.kind == fav || f.kind == space || f.kind == later || f.kind == region || f.kind == anime:
					ui.Text(c, choose(f.label != "", f.label, f.kind)).TextColor(a.ink).FontSize(21).FontWeight(650).MaxWidth(w * .55).SingleLine()
					if f.kind == fav && a.pill(c, "切换收藏夹", false) {
						a.folderDialog(false)
					}
				default:
					for _, name := range []string{home, hot, updates, anime} {
						if a.tab(c, name, name == f.kind) {
							a.goTo(route{kind: name}, false)
						}
					}
				}
				ui.Box(c).Grow(1)

				if f.kind == history && len(f.items) > 0 && a.pill(c, "清空本地历史", false) {
					a.present("清空本地历史")
				}
				name := choose(f.kind == home, "换一批", "刷新")
				b := ui.ButtonBase(c.Key("refresh")).Height(31).PaddingX(13).Gap(6).AlignItems(ui.Center).Radius(16).Border(1, a.ink.Alpha(.13)).Label(name)
				if b.Hovered() {
					b.Background(a.glass)
				}
				b.Children(func() { icon(c, "refresh", 15, a.sub); ui.Text(c, name).FontSize(12).TextColor(a.sub) })
				if b.Clicked() {
					a.reload()
				}
			})
		})
		cols := min(6, max(2, int((w-pad*2+20)/286)))
		if a.pref.Quiet {
			cols = max(2, cols-1)
		}
		rows := (len(f.items) + cols - 1) / cols
		f.list.KeepOffset = true
		f.list.Key = func(i int) any { return fmt.Sprintf("%d-%d", cols, i) }
		ui.List(c.Key("feed-"+f.kind), &f.list, rows+1, func(i int) {
			if i >= rows-1 && f.more && f.err == "" && !f.busy {
				a.more(f)
			}
			if i == rows {
				ui.Column(c).Height(choose(rows == 0, float32(185), 75)).Gap(12).Center().Children(func() {
					switch {
					case f.busy:
						ui.Spinner(c).Size(24, 24).TextColor(a.accent)
					case f.err != "":
						ui.Text(c, f.err).TextColor(a.sub).FontSize(14)
						if !a.api.LoggedIn() && (f.kind == liveFollow || f.kind == cloud || f.kind == updates || f.kind == later || f.kind == fav) {
							if a.pill(c, "扫码登录", true) {
								a.login()
							}
						} else if a.pill(c, "重试", true) {
							a.more(f)
						}
					case rows == 0:
						ui.Text(c, choose(f.kind == history, "还没有观看记录", "暂无相关视频")).TextColor(a.sub)
					case !f.more:
						ui.Text(c, "已经到底了").FontSize(12).TextColor(a.sub)
					}
				})
				return
			}
			ui.Row(c).Gap(20).Padding(4, pad, 21, pad).AlignItems(ui.Stretch).Children(func() {
				for j := range cols {
					idx := i*cols + j
					if idx < len(f.items) {
						a.card(c.Key(idx), f.items[idx])
					} else {
						ui.Box(c).Grow(1).Basis(0)
					}
				}
			})
		}).Grow(1).MinHeight(0)
	})
}
func (a *app) tab(c *ui.Context, name string, active bool) bool {
	b := ui.ButtonBase(c.Key(name)).Height(37).Center().Label(name).FocusRing(false)
	b.Children(func() {
		ui.Text(c, name).Font("Microsoft YaHei UI").FontSize(20).FontWeight(choose(active, 650, 400)).TextColor(choose(active || b.Hovered(), a.ink, a.sub.Alpha(.76)))
		if active {
			ui.Box(c).Absolute().Bottom(0).Height(2.5).Left(0).Right(0).Radius(2).Background(a.accent)
		}
	})
	return b.Clicked()
}
func (a *app) card(c *ui.Context, it item) {
	b := ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(8).AlignItems(ui.Stretch)
	a.observe(c, b, it)
	hov := b.Hovered()
	p := float32(0)
	if !a.pref.Reduced {
		p = b.AnimateTo("rise", choose(hov, float32(1), 0), ui.Animation{Duration: 165 * time.Millisecond})
	}
	b.Translate(0, -3*p)
	b.Children(func() {
		box := ui.ButtonBase(c.Key("cover")).AspectRatio(16.0 / 9).Radius(a.radius(12)).Clip().Background(a.well).Label(it.Title).FocusRing(false)
		if hov {
			box.Shadow(0, 7, 18, -4, a.shade)
		}
		box.Children(func() {
			if img := a.picture(it.Cover, 544); img != nil {
				fill(ui.Image(c, img)).Fit(ui.Cover).Scale(1+.025*p, 1+.025*p)
			} else if a.current.kind == space && it.Cover == "" {
				fill(ui.Box(c)).Gradient(a.accent.Alpha(.17), a.well, 140).Center().Children(func() { icon(c, choose(it.shelf != nil, "folder", "layers"), 32, a.blue) })
			}
			if hov && it.Exposure != nil && a.current.kind == home {
				ui.Box(c.Key("feedback")).Absolute().Top(6).Right(6).Size(32, 30).Center().Radius(9).Background(a.panel).Children(func() {
					if a.button(c, "dots", "推荐反馈", false) {
						a.feedback = it
						a.present("推荐反馈")
					}
				})
			}
			if it.Duration > 0 && !a.pref.HideDuration {
				ui.Text(c, clock(it.Duration)).Absolute().Right(8).Bottom(7).Font("Consolas").FontSize(11.5).FontWeight(600).Padding(3, 6).Radius(5).TextColor(white).Background(ui.RGBA(9, 10, 15, .76))
			}
			if it.Badge != "" {
				ui.Text(c, it.Badge).Absolute().Top(8).Left(8).FontSize(11).Padding(3, 7).Radius(5).TextColor(white).Background(a.accent.Alpha(.94))
			}
			if pos := a.resume(it); pos > 0 && it.Duration > 0 {
				ui.Box(c).Absolute().Left(0).Bottom(0).Height(3).WidthPercent(min(100, 100*float32(pos)/float32(it.Duration))).Background(a.accent)
			}
		})
		title := ui.Text(c, it.Title).FontSize(14).FontWeight(500).LineHeight(1.5).Height(42).MaxLines(2).TextColor(choose(hov, a.blue, a.ink)).Tooltip(it.Title)
		meta := a.cardInfo(c, it)
		if a.current.front() && !a.pref.HideReason && it.RcmdReason != "" && it.RcmdReason != "已关注" {
			ui.Text(c, it.RcmdReason).FontSize(10.5).SingleLine().TextColor(choose(a.pref.Dark, ui.Hex("#f6b383"), ui.Hex("#b7581a"))).Background(ui.Hex("#ff932d").Alpha(.12)).Padding(2, 6).Radius(5).AlignSelf(ui.Start)
		}
		if box.RightClicked() && it.Exposure != nil && a.current.kind == home {
			a.feedback = it
			a.present("推荐反馈")
		}
		if a.modal == "" && (box.Clicked() || title.Clicked() || meta.Clicked()) {
			if a.current.kind == home && it.Exposure != nil && (box.Clicked() || title.Clicked()) {
				a.recommend.Observe(it.Exposure, true)
			}
			a.activateCard(c, it)
		}
	})
}
