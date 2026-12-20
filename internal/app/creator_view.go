package app

import (
	"cmp"
	"fmt"
	"github.com/egoist/mygo/ui"
)

func (a *app) creatorView(c *ui.Context, f *feed) {
	if f.creator == nil {
		a.startCreator(f)
	}
	s := f.creator
	p := s.page
	if !s.HasPlays && s.estimated == 0 && p.tab == uploadsTab && p.keyword == "" && s.ArchiveCount > 0 && int64(len(p.items)) == s.ArchiveCount {
		s.estimated = totalViews(p.items)
	}
	w, h := c.Size()
	pad := max(24, min(w*.07, 130), (w-1760)/2)
	width := w - 2*pad
	cols := max(2, min(6, int((width+20)/252)))
	if s.listMode {
		cols = 1
	}
	rows := (len(p.items) + cols - 1) / cols
	first, _ := p.list.Visible()
	p.list.KeepOffset = true
	p.list.Header = func(i int) bool { return i == 1 }
	p.list.Key = func(i int) any { return fmt.Sprintf("%d-%d", cols, i) }
	ui.List(c.Key(fmt.Sprintf("space-%p", p)), &p.list, rows+3, func(i int) {
		switch i {
		case 0:
			ui.Column(c).Padding(9, pad, 24, pad).Children(func() { a.creatorHero(c, s, width, h) })
		case 1:
			a.creatorTabs(c, f, p, pad, width, first > 0)
		case rows + 2:
			ui.Column(c).Height(116).Center().Gap(8).Children(func() {
				switch {
				case p.busy:
					ui.Spinner(c).Size(22, 22).TextColor(a.accent)
				case p.err != "":
					ui.Text(c, p.err).TextColor(a.sub).MaxWidth(width)
					if a.pill(c, "重试", true) {
						a.creatorMore(f, p)
					}
				case p.more:
					if a.pill(c, "继续加载", false) {
						a.creatorMore(f, p)
					}
				case p.preview && (p.keyword != "" || !s.ready || int64(len(p.items)) < s.ArchiveCount):
					ui.Text(c, fmt.Sprintf("投稿接口受限，当前可见 %d 条", len(p.items))).FontSize(13).TextColor(a.sub)
					if !a.api.LoggedIn() && a.pill(c, "扫码登录", true) {
						a.login()
					}
				case rows == 0 && !a.api.LoggedIn() && (p.tab == postsTab || p.tab == foldersTab):
					ui.Text(c, "暂无公开内容，登录后可重试").TextColor(a.sub)
					if a.pill(c, "扫码登录", true) {
						a.login()
					}
				case rows == 0:
					ui.Text(c, choose(p.keyword != "", "没有找到匹配的视频", "暂无可见内容")).TextColor(a.sub)
				default:
					ui.Text(c, fmt.Sprintf("共 %d 条", len(p.items))).FontSize(12).TextColor(a.sub)
				}
			})
		default:
			ui.Row(c).Padding(5, pad, 19, pad).Gap(19).AlignItems(ui.Stretch).Children(func() {
				for j := range cols {
					idx := (i-2)*cols + j
					if idx >= len(p.items) {
						ui.Box(c).Grow(1).Basis(0)
						continue
					}
					if cols == 1 {
						a.creatorRow(c.Key(idx), p.items[idx])
					} else {
						a.card(c.Key(idx), p.items[idx])
					}
				}
			})
		}
		if i >= rows && p == s.page && p.err == "" && !p.busy && p.more {
			a.creatorMore(f, p)
		}
	}).Grow(1).MinHeight(0)
}
func (a *app) profileBanner(c *ui.Context, u *authorProfile, height float32) {
	ui.Box(c).Height(height).Clip().Radius(a.radius(16)).Gradient(blendColor(a.panel, a.accent, .32), blendColor(a.panel, a.accent, .07), 145).Children(func() {
		if img := a.picture(u.Banner, 1440); img != nil {
			fill(ui.Image(c, img)).Fit(ui.Cover)
		}
		fill(ui.Box(c)).Gradient(a.bg.Alpha(.02), a.bg.Alpha(.93), 180)
	})
}
func (a *app) creatorHero(c *ui.Context, s *creatorState, width, h float32) {
	u := &s.authorProfile
	compact := width < 950 || h < 700
	a.profileBanner(c, u, min(width*.17, h*.235, 265))
	ui.Column(c).Margin(-28, 7, 0, 7).Gap(11).Children(func() {
		ui.Row(c).Gap(15).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(60, 60).Background(a.panel).Radius(30).Center().Children(func() { a.face(c, u.Name, u.Avatar, 54) })
			ui.Text(c, fmt.Sprintf("SPACE    UID %d", u.MID)).Font("Consolas").LetterSpacing(1.1).FontSize(12).TextColor(a.ink)
			if u.Level > 0 {
				ui.Text(c, fmt.Sprintf("LV%d", u.Level)).Font("Consolas").FontSize(13).FontWeight(700).TextColor(a.blue)
			}
			if u.VIPLabel != "" {
				ui.Text(c, u.VIPLabel).TextColor(a.blue).FontSize(12)
			}
		})
		ui.Row(c).Gap(26).AlignItems(ui.End).Children(func() {
			ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(8).Children(func() {
				ui.Text(c, cmp.Or(u.Name, fmt.Sprintf("UID %d", u.MID))).Font(a.titleFont()).FontSize(choose(compact, float32(32), min(54, width*.041))).FontWeight(650).MaxLines(2).Tooltip(u.Name)
				if u.Official != "" {
					ui.Text(c, u.Official).FontSize(13).TextColor(a.blue).MaxLines(2)
				}
				if u.Sign != "" {
					bio := ui.Text(c, u.Sign).FontSize(choose(compact, float32(13), 15)).TextColor(a.sub).LineHeight(1.65)
					if !s.expanded {
						bio.MaxLines(3)
					}
					if s.expanded || bio.Truncated() {
						if ui.Text(c, choose(s.expanded, "收起", "展开简介")).Cursor(ui.CursorPointer).FontSize(12).TextColor(a.blue).Clicked() {
							s.expanded = !s.expanded
						}
					}
				} else if u.failure != "" {
					ui.Text(c, u.failure).FontSize(13).TextColor(a.sub)
				}
			})
			ui.Column(c).Gap(15).AlignItems(ui.End).Children(func() {
				a.authorStats(c, u, compact)
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					a.authorActions(c, u)
					if a.button(c, "dots", "打开网页空间", false) {
						c.OpenURL(fmt.Sprintf("https://space.bilibili.com/%d", u.MID))
					}
				})
			})
		})
	})
}
func (a *app) authorStats(c *ui.Context, u *authorProfile, compact bool) {
	ui.Row(c).Gap(choose(compact, float32(18), 28)).Children(func() {
		for i, stat := range []struct {
			label string
			n     int64
		}{{"粉丝", u.Fans}, {"关注", u.Following}, {"获赞", u.Likes}, {"播放", u.Plays}} {
			ui.Column(c.Key(i)).Gap(3).AlignItems(ui.End).Children(func() {
				value := choose(choose(i == 3, u.HasPlays, u.ready), count(stat.n), "—")
				tip := ""
				if i == 3 && !u.HasPlays {
					tip = "平台暂未提供总播放量"
					if u.estimated > 0 {
						value = "≈" + count(u.estimated)
						tip = "全部公开投稿的播放次数合计，可能与平台统计有差异"
					}
				}
				num := ui.Text(c, value).FontSize(choose(compact, float32(18), 24)).FontWeight(600).TextColor(a.ink)
				if tip != "" {
					num.Tooltip(tip)
				}
				ui.Text(c, stat.label).FontSize(12).TextColor(a.sub)
			})
		}
	})
}
func (a *app) authorActions(c *ui.Context, u *authorProfile) {
	if u.MID == 0 || a.api.CurrentAccount().MID == u.MID {
		return
	}
	if u.ready && a.pill(c, choose(u.changing, "处理中", choose(u.IsFollowing, "已关注", "＋ 关注")), !u.IsFollowing) {
		a.follow(u)
	}
	if a.pill(c, "私信 ↗", false) {
		c.OpenURL(fmt.Sprintf("https://message.bilibili.com/#/whisper/%d", u.MID))
	}
}
func (a *app) creatorTabs(c *ui.Context, f *feed, p *creatorPage, pad, width float32, stuck bool) {
	s := f.creator
	root := ui.Column(c).Padding(9, pad, 14, pad).Gap(9)
	if stuck {
		root.Background(a.panel.Alpha(.99))
	}
	root.Children(func() {
		tools := func() {
			if p.tab == uploadsTab {
				ui.Row(c.Key("author-search")).Height(32).Width(min(217, width*.19)).Gap(6).PaddingX(10).Radius(10).Background(a.well).AlignItems(ui.Center).Children(func() {
					icon(c, "search", 14, a.sub)
					field := ui.TextInputBase(c.Key("query"), &s.query).Label("搜索 TA 的视频").Placeholder("搜索 TA 的视频").Grow(1).MinWidth(0).FontSize(12)
					if field.Submitted() && !field.Composing() {
						a.selectCreator(f, p.tab, p.order, s.query, nil)
					}
					if s.query != "" && ui.Text(c, "×").FontSize(17).Cursor(ui.CursorPointer).Clicked() {
						s.query = ""
						a.selectCreator(f, p.tab, p.order, "", nil)
					}
				})
				for _, order := range []string{"pubdate", "click"} {
					if a.smallChoice(c, choose(order == "click", "最多播放", "最新发布"), order == p.order) {
						a.selectCreator(f, p.tab, order, s.query, nil)
					}
				}
				ui.Box(c).Size(1, 15).Background(a.rim)
			}
			if a.smallChoice(c, "网格", !s.listMode) {
				s.listMode = false
			}
			if a.smallChoice(c, "列表", s.listMode) {
				s.listMode = true
			}
		}
		wrap := width < 1050 && p.tab == uploadsTab
		ui.Row(c).AlignItems(ui.Center).Gap(choose(width < 1150, float32(13), 19)).Children(func() {
			for _, tab := range []string{uploadsTab, seriesTab, articleTab, musicTab, foldersTab, postsTab} {
				active := p.tab == tab
				b := ui.ButtonBase(c.Key(tab)).Height(39).Gap(6).Center().Label(tab).FocusRing(false)
				b.Children(func() {
					ui.Text(c, tab).Font(a.titleFont()).FontSize(choose(width < 1150, float32(19), 23)).TextColor(choose(active || b.Hovered(), a.ink, a.sub))
					if tab == uploadsTab && s.ArchiveCount > 0 {
						ui.Text(c, fmt.Sprint(s.ArchiveCount)).Font("Consolas").FontSize(12).TextColor(a.sub)
					}
					if active {
						ui.Box(c).Absolute().Bottom(0).Height(2).Left(0).Right(0).Background(a.accent)
					}
				})
				if b.Clicked() {
					if active && p.shelf != nil {
						s.back()
					} else if !active {
						s.query = ""
						a.selectCreator(f, tab, "pubdate", "", nil)
					}
				}
			}
			ui.Box(c).Grow(1)
			if !wrap {
				ui.Row(c).Gap(5).AlignItems(ui.Center).Children(tools)
			}
		})
		if wrap {
			ui.Row(c).Gap(5).AlignItems(ui.Center).Children(tools)
		}
		if p.shelf != nil {
			ui.Row(c).Gap(14).AlignItems(ui.Center).Children(func() {
				if a.pill(c, "‹ 返回"+p.tab, false) {
					s.back()
				}
				ui.Text(c, p.shelf.Title).FontSize(17).FontWeight(600).Grow(1).MinWidth(0).SingleLine()
				if p.shelf.Count > 0 {
					ui.Text(c, fmt.Sprintf("共 %d 个视频", p.shelf.Count)).TextColor(a.sub).FontSize(12)
				}
			})
		}
	})
}
func (a *app) smallChoice(c *ui.Context, text string, on bool) bool {
	b := ui.ButtonBase(c.Key(text)).Label(text).PaddingX(10).Height(30).Center().Radius(8).FocusRing(false)
	if on || b.Hovered() {
		b.Background(a.glass)
	}
	b.Children(func() {
		ui.Text(c, text).FontSize(12.5).TextColor(choose(on, a.blue, a.sub)).FontWeight(choose(on, 650, 450))
	})
	return b.Clicked()
}
func (a *app) creatorRow(c *ui.Context, it item) {
	b := ui.ButtonBase(c).Grow(1).Basis(0).Gap(20).Height(108).AlignItems(ui.Center).Justify(ui.Start).Label(it.Title).Radius(11)
	if b.Hovered() {
		b.Background(a.glass)
	}
	b.Children(func() {
		ui.Box(c).Size(192, 108).Clip().Radius(11).Background(a.well).Center().Children(func() {
			if im := a.picture(it.Cover, 544); im != nil {
				fill(ui.Image(c, im)).Fit(ui.Cover)
			} else {
				icon(c, "layers", 28, a.blue)
			}
			if it.Duration > 0 {
				ui.Text(c, clock(it.Duration)).FontSize(11).Absolute().Bottom(5).Right(5).Padding(2, 5).Radius(4).Background(ui.RGBA(0, 0, 0, .7)).TextColor(white)
			}
		})
		ui.Column(c).Grow(1).MinWidth(0).Gap(8).Children(func() {
			ui.Text(c, it.Title).FontSize(16).FontWeight(550).MaxLines(2)
			if it.Desc != "" {
				ui.Text(c, it.Desc).SingleLine().TextColor(a.sub).FontSize(13)
			}
			a.cardInfo(c, it)
		})
	})
	if b.Clicked() {
		a.activateCard(c, it)
	}
}
