package app

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"time"
)

func gridSize(w float32, big bool) (float32, int) {
	pad, cols := float32(56), 6
	switch {
	case w <= 900:
		pad, cols = 18, 3
	case w < 1100:
		pad, cols = 40, 4
	case w < 1280:
		pad, cols = 40, 5
	case w >= 2200:
		pad, cols = max(88, (w-2024)/2), 8
	case w >= 1700:
		pad, cols = 88, 7
	}
	if big {
		cols = max(2, cols-2)
	}
	return pad, cols
}
func (a *app) homeGrid(w float32) (float32, int) {
	pad, cols := gridSize(w, a.pref.Quiet)
	if w >= 1280 {
		if a.pref.HomeWidth == "compact" {
			pad = max(pad, (w-1600)/2)
		}
		if a.pref.HomeWidth == "fluid" {
			pad = min(pad, 48)
		}
	}
	if n := a.pref.Columns; n >= 4 && n <= 6 {
		cols = min(n, max(2, int((w-pad*2+16)/188)))
	}
	return pad, cols
}
func (a *app) pane(e ui.Element, r float32) ui.Element {
	return a.material(e, r)
}
func (a *app) frontHeader(c *ui.Context) {
	w, _ := c.Size()
	pad, _ := a.homeGrid(w)
	if a.watch != nil {
		pad = min(36, max(14, w*.0125))
	}
	if a.modal == "" && (a.watch == nil || (!c.Focused(a.watch.bar.input) && !c.Focused(a.watch.reply.input))) && !c.Focused(a.search) && c.Shortcut(0, ui.KeySlash) {
		a.focus = true
	}
	ui.Row(c.Key("front-title")).Height(60).DragWindow().Padding(0, 145, 0, pad).Gap(11).AlignItems(ui.Center).Children(func() {
		if (a.watch != nil || a.current.kind == space) && a.button(c, "back", "返回", false) {
			a.back()
			return
		}
		logo := ui.ButtonBase(c.Key("home")).Size(36, 42).Center().Label("回到首页").FocusRing(false)
		logo.Children(func() {
			if !a.intro.active {
				ui.Icon(c, tvLogo).Size(34, 29.75).TextColor(choose(logo.Hovered(), a.accent, a.ink))
			}
		})
		if logo.Clicked() {
			if a.watch == nil && a.current.kind == home {
				a.current.list.ScrollTo(0, ui.Start)
			} else {
				a.goTo(route{kind: home}, false)
			}
		}
		ui.Box(c).Grow(1)
		width := min(520, max(182, w-1040))
		if w < 1320 {
			width = min(370, max(180, w-760))
		}
		if w < 1030 {
			width = choose(w < 925, float32(164), 200)
		}
		a.pane(ui.Row(c.Key("compact-search")).Height(42).Gap(11).PaddingX(15).Width(width).AlignItems(ui.Center), 22).Children(func() {
			send := ui.ButtonBase(c.Key("find")).Size(18, 24).Center().Label("搜索")
			send.Children(func() { icon(c, "search", 17, a.ink) })
			field := ui.TextInputBase(c.Key("input"), &a.query).Bind(&a.search).Grow(1).MinWidth(0).Placeholder("搜索视频、UP 主").FontSize(14).TextColor(a.ink).Label("搜索内容")
			if a.focus {
				a.focus = false
				field.Focus()
			}
			if a.query != "" {
				if a.button(c, "close", "清空", false) {
					a.query = ""
				}
			} else {
				ui.Text(c, "/").Font(a.numberFont()).FontSize(13).TextColor(a.sub).Padding(3, 8).Radius(5).Border(1, a.well)
			}
			if send.Clicked() || field.Submitted() && !field.Composing() {
				a.submit(a.query)
			}
		})
		if w >= 1350 {
			ui.Box(c).Width(3)
		}
		a.pane(ui.Row(c.Key("shortcuts")).Height(44).Gap(choose(w >= 1460, float32(8), 2)).PaddingX(8).AlignItems(ui.Center), 23).Children(func() {
			if w >= 1000 && a.button(c, "zone", "分区", false) {
				a.present("分区")
			}
			if w >= 1280 {
				if a.button(c, "tv", "直播", a.current.kind == livePage) {
					a.goTo(route{kind: livePage}, true)
				}
				if a.button(c, "vip", "大会员", false) {
					a.present("大会员")
				}
				if a.button(c, "mail", "消息中心", false) {
					a.openInbox("回复我的", 0, "")
				}
			}
			if w >= 925 && a.button(c, "moments", "关注动态", a.current.kind == updates) {
				a.goTo(route{kind: updates}, false)
			}
			if a.button(c, "history", "观看历史", false) {
				a.goTo(route{kind: history}, true)
			}
			if w >= 1280 && a.button(c, "creator", "创作中心", false) {
				a.openStudio()
			}
			if w < 1280 && a.button(c, "dots", "更多导航", false) {
				a.present("更多导航")
			}
			ui.Box(c).Size(1, 15).Background(a.ink.Alpha(.14))
			if a.button(c, "star", "我的收藏", false) {
				a.folderDialog(false)
			}
			if a.button(c, "later", "稍后再看", false) {
				a.goTo(route{kind: later}, true)
			}
			if a.button(c, "anime", "番剧", false) {
				a.goTo(route{kind: anime}, true)
			}
		})
		theme := a.pane(ui.ButtonBase(c.Key("theme")).Width(choose(w >= 1200, float32(86), 42)).Height(42).Center().Label("切换深浅色").Tooltip("单击切换明暗，右键选择主题").FocusRing(false), 22)
		theme.Children(func() {
			off := theme.AnimateTo("slide", choose(a.pref.Dark || w < 1200, float32(5), 49), ui.Animation{Duration: 275 * time.Millisecond})
			ui.Box(c).Absolute().Left(off).Top(5).Size(32, 32).Radius(16).Gradient(choose(a.pref.Dark, ui.Hex("#2e2638"), ui.Hex("#fff2bd")), choose(a.pref.Dark, ui.Hex("#016998"), ui.Hex("#ffab42")), 170).Border(1, white.Alpha(.11)).Center().Children(func() { icon(c, choose(a.pref.Dark, "moon", "sun"), 16, white.Alpha(.8)) })
		})
		if theme.RightClicked() {
			a.openPrefs(themesPage)
		}
		if theme.Clicked() {
			a.switchTheme()
		}
		a.pane(ui.Box(c).Size(42, 42).Center(), 21).Children(func() {
			if a.button(c, "settings", "偏好设置", false) {
				a.openPrefs(quickPage)
			}
		})
		if w >= 1380 {
			upload := a.pane(ui.ButtonBase(c.Key("upload")).Height(40).PaddingX(15).Gap(7).Label("投稿 · 网页").AlignItems(ui.Center), 21)
			upload.Children(func() { icon(c, "upload", 15, a.ink); ui.Text(c, "投稿").FontSize(13).FontWeight(550) })
			if upload.Clicked() {
				c.OpenURL("https://member.bilibili.com/platform/upload/video/frame")
			}
		}
		if a.api.LoggedIn() {
			user := a.api.CurrentAccount()
			b := ui.ButtonBase(c.Key("avatar")).Size(37, 37).Center().Radius(19).Clip().Background(a.well).Border(1, a.rim).Label("我的账号").Tooltip(user.Name)
			b.Children(func() {
				if img := a.picture(user.Avatar, 80); img != nil {
					fill(ui.Image(c, img)).Fit(ui.Cover)
				} else {
					icon(c, "brand", 21, a.ink)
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
func (a *app) frontPage(c *ui.Context, f *feed) {
	w, h := c.Size()
	pad, cols := a.homeGrid(w)
	f.cols = cols
	if len(f.items) == 0 && f.more && !f.busy && f.err == "" && time.Now().After(f.nextTry) {
		a.more(f)
	}
	rows := (len(f.items) + cols - 1) / cols
	first, last := f.list.Visible()
	if last >= rows && f.more && !f.busy && f.err == "" {
		if wait := time.Until(f.nextTry); wait > 0 {
			c.After(wait)
		} else {
			a.more(f)
		}
	}
	f.list.KeepOffset = true
	f.list.Key = func(i int) any { return fmt.Sprintf("%s-%d-%d", f.kind, cols, i) }
	f.list.Header = func(i int) bool { return i == 1 }
	ui.List(c.Key("home-list-"+f.kind), &f.list, rows+3, func(i int) {
		switch i {
		case 0:
			if f.kind == updates && a.api.LoggedIn() {
				a.creatorStrip(c, f, pad)
			} else {
				a.dashboardView(c, w, h, pad)
			}
		case 1:
			a.categoryRow(c, f, pad, first > 0)
		case rows + 2:
			ui.Column(c).Height(choose(rows == 0, float32(132), 80)).Gap(13).Center().Children(func() {
				if f.busy || f.more && f.err == "" {
					ui.Spinner(c).Size(24, 24).TextColor(a.accent)
					return
				}
				if f.err != "" {
					ui.Text(c, f.err).MaxWidth(520).TextColor(a.sub)
					if (f.kind == updates || f.kind == classic) && !a.api.LoggedIn() {
						if a.pill(c, "扫码登录", true) {
							a.login()
						}
					} else if a.pill(c, "重试", true) {
						a.more(f)
					}
				} else {
					ui.Text(c, choose(rows == 0, "暂无视频", "没有更多了")).TextColor(a.sub).FontSize(13)
				}
			})
		default:
			ui.Row(c).Gap(16).Padding(5, pad, 23, pad).AlignItems(ui.Stretch).Children(func() {
				for j := range cols {
					idx := (i-2)*cols + j
					if idx < len(f.items) {
						a.card(c.Key(idx), f.items[idx])
					} else {
						ui.Box(c).Grow(1).Basis(0)
					}
				}
			})
		}
	}).Grow(1).MinHeight(0)
}
func (a *app) categoryRow(c *ui.Context, f *feed, pad float32, stuck bool) {
	w, _ := c.Size()
	row := ui.Row(c.Key("categories")).Padding(0, pad, 15, pad).Height(60).Gap(choose(w > 1100, float32(29), 17)).AlignItems(ui.Center)
	if stuck {
		row.Background(a.panel.Alpha(.985)).Padding(5, pad)
	}
	row.Children(func() {
		for _, s := range []string{home, hot, updates, classic} {
			active := s == f.kind
			b := ui.ButtonBase(c.Key(s)).Height(42).Center().Label(s).FocusRing(false)
			b.Children(func() {
				ui.Text(c, s).Font(a.titleFont()).FontSize(choose(w >= 1100, float32(24), 20)).LetterSpacing(.5).TextColor(choose(active || b.Hovered(), a.ink, a.sub.Alpha(.84)))
				if active {
					ui.Box(c).Absolute().Bottom(0).Height(2).Left(0).Right(0).Background(a.accent)
				}
			})
			if b.Clicked() {
				if !active || f.kind == updates && f.id > 0 {
					a.goTo(route{kind: s}, false)
				} else if a.pref.RefreshTab {
					a.reload()
				}
			}
		}
		if f.kind == updates && f.id > 0 {
			if ui.Text(c, "只看 · "+f.label+"   ×").TextColor(a.blue).FontSize(13).SingleLine().MaxWidth(max(92, w*.18)).Cursor(ui.CursorPointer).Clicked() {
				a.goTo(route{kind: updates}, false)
			}
		}
		if f.kind == classic {
			ui.Row(c.Key("sources")).Gap(5).AlignItems(ui.Center).Children(func() { a.classicSource(c) })
		}
		ui.Box(c).Grow(1)
		if f.previous != nil && a.pill(c, "上一批", false) {
			a.post(f.previousBatch)
		}
		if a.pref.HideRefresh {
			return
		}
		b := ui.ButtonBase(c.Key("refresh")).Height(32).Radius(17).PaddingX(12).Gap(8).AlignItems(ui.Center).Label("换一批").Disabled(f.swap)
		if b.Hovered() {
			b.Background(a.well)
		}
		b.Children(func() {
			if f.swap {
				ui.Spinner(c).Size(15, 15).TextColor(a.accent)
			} else {
				icon(c, "refresh", 16, a.sub)
			}
			ui.Text(c, "换一批").FontSize(13).TextColor(a.ink)
		})
		if b.Clicked() {
			a.reload()
		}
	})
}
func (a *app) observe(c *ui.Context, e ui.Element, it item) {
	if a.intro.active || it.Exposure == nil || a.current.kind != home || a.modal != "" || !c.WindowActive() {
		return
	}
	r := e.Bounds()
	_, h := c.Size()
	if r.H > 0 && min(h, r.Y+r.H)-max(80, r.Y) >= r.H*.5 {
		a.recommend.Observe(it.Exposure, false)
	}
}
func (a *app) cityChooser(c *ui.Context) {
	wx := &a.dashboard.climate
	ui.TextInput(c.Key("city"), &wx.query).Placeholder("输入城市或区县名称").Height(38).AutoFocus().Label("城市")
	list := findCities(wx.query)
	if len(list) == 0 {
		ui.Text(c, "没有匹配城市").TextColor(a.sub)
	}
	for _, v := range list {
		if a.pill(c, v.Name+"  ·  "+v.Province+" "+v.Region, v == wx.Place) {
			a.pref.City = v.Name
			a.pref.Station = v.Province
			a.save()
			*wx = climate{}
			a.dismiss()
		}
	}
}
func (a *app) dashboardView(c *ui.Context, w, h, pad float32) {
	ui.Column(c.Key("dashboard")).Padding(choose(h >= 700, float32(22), 10), pad, 7, pad).Gap(21).AlignItems(ui.Stretch).Children(func() {
		if !a.pref.HideStats || !a.pref.HideWeather {
			inner := w - pad*2
			weatherW := min(480, max(380, w*.28))
			if w >= 1860 && inner >= 1596 {
				weatherW = inner - 1216 - 16
			}
			if w < 1160 {
				weatherW = max(285, w*.285)
			}
			if a.pref.HideStats {
				weatherW = min(480, inner)
			}
			statsW := inner
			if !a.pref.HideWeather {
				statsW -= weatherW + 16
			}
			height := min(240, max(184, h*.278))
			if w >= 1650 {
				height = 240
			}
			ui.Row(c.Key("dash-cards")).Height(height).Gap(16).AlignItems(ui.Stretch).Children(func() {
				if !a.pref.HideStats {
					a.footprint(c, statsW, height)
				}
				if !a.pref.HideWeather {
					a.weatherView(c, weatherW, height)
				}
			})
		}
		if a.pref.HideDate {
			return
		}
		now := time.Now()
		ui.Row(c.Key("date")).Gap(20).Height(16).AlignItems(ui.Center).Children(func() {
			label := fmt.Sprintf("%02d 月 %02d 日 · 周%s", now.Month(), now.Day(), string([]rune("日一二三四五六")[now.Weekday()]))
			ui.Text(c, label).FontSize(11).LetterSpacing(1.4).TextColor(a.sub)
			ui.Text(c, "FOR YOU").Font(a.numberFont()).FontSize(12).LetterSpacing(1.5).TextColor(a.sub)
			ui.Text(c, fmt.Sprintf("NO. %03d", now.YearDay())).Font(a.numberFont()).FontWeight(600).LetterSpacing(1.5).FontSize(12).TextColor(a.accent)
		})
	})
}
