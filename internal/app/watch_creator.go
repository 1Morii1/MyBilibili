package app

import (
	"cmp"
	"context"
	"douyin/internal/bili"
	"fmt"
	"github.com/egoist/mygo/ui"
	"time"
)

func seasonItems(v item) []item {
	if v.playlist == nil {
		return nil
	}
	var list []item
	for _, e := range v.playlist.Episodes {
		if e.BVID == "" {
			continue
		}
		list = append(list, item{playlist: v.playlist, source: v.source, Video: bili.Video{AID: e.AID, BVID: e.BVID, CID: e.CID, Title: e.Title, Cover: e.Cover, Duration: e.Duration, Owner: v.Owner}})
	}
	return list
}
func (p *watch) refreshEpisodes() {
	source := p.source
	if source == nil || p.playlist == nil || len(source.items) <= len(p.episodes) {
		return
	}
	p.playlist = source.playlist()
	p.episodes = seasonItems(p.item)
}
func (p *watch) episodeIndex() int {
	for i, v := range p.episodes {
		if v.BVID == p.BVID {
			return i
		}
	}
	return -1
}
func (p *watch) scrollEpisode() {
	if p.side == "合集" {
		if idx := p.episodeIndex(); idx >= 0 {
			p.list.ScrollTo(max(0, idx-1), ui.Start)
		}
	}
	if p.side == "选集" {
		for i, v := range p.parts {
			if v.CID == p.CID {
				p.list.ScrollTo(i, ui.Center)
				break
			}
		}
	}
}
func (a *app) seasonHeading(c *ui.Context, p *watch) {
	n := len(p.episodes)
	current := p.episodeIndex() + 1
	if p.source != nil && p.source.more {
		n = max(n, p.source.shelf.Count)
	}
	title := cmp.Or(p.playlist.Title, "视频合集")
	b := ui.ButtonBase(c.Key("season")).Label("查看合集").Height(42).Gap(7).Radius(10).PaddingX(11).AlignItems(ui.Center).Background(a.glass).Clip().FocusRing(false)
	b.Children(func() {
		icon(c, "layers", 15, a.blue)
		ui.Text(c, title).SingleLine().Grow(1).Basis(0).MinWidth(0).TextColor(choose(b.Hovered(), a.blue, a.ink)).FontSize(13.5).FontWeight(600).Tooltip(title)
		ui.Text(c, choose(current == 0, fmt.Sprintf("共 %d 集", n), fmt.Sprintf("%d / %d", current, n))).FontSize(12).TextColor(a.sub)
		icon(c, "forward", 13, a.sub)
		ui.Box(c).Absolute().Bottom(0).Left(0).Height(2).WidthPercent(100 * float32(current) / float32(n)).Background(a.accent)
	})
	if b.Clicked() {
		p.side = "合集"
		p.list = ui.ListState{}
		p.scrollEpisode()
	}
}
func (a *app) episodeList(c *ui.Context, p *watch) {
	size := len(p.episodes)
	if p.source != nil && p.source.more {
		size++
	}
	a.glassBox(ui.Column(c.Key("episode-frame")).Grow(1).MinHeight(0).Padding(6), 13).Children(func() {
		ui.List(c.Key("episodes"), &p.list, size, func(i int) {
			if i == len(p.episodes) {
				if p.source.err != "" {
					if a.pill(c, "重试加载更多", false) {
						a.creatorMore(a.current, p.source)
					}
				} else {
					ui.Text(c, "加载中…").FontSize(12).TextColor(a.sub)
					a.creatorMore(a.current, p.source)
				}
				return
			}
			it := p.episodes[i]
			active := it.BVID == p.BVID
			b := ui.ButtonBase(c.Key(i)).Height(44).Gap(8).Radius(9).PaddingX(9).AlignItems(ui.Center).Label(it.Title).FocusRing(false)
			if active {
				b.Background(a.accent.Alpha(.14))
			} else if b.Hovered() {
				b.Background(a.well)
			}
			fg := choose(active || b.Hovered(), a.blue, a.ink)
			b.Children(func() {
				if active {
					icon(c, "barPlay", 15, a.blue)
				} else {
					ui.Text(c, fmt.Sprint(i+1)).Font("Consolas").FontSize(12).MinWidth(15).TextColor(a.sub)
				}
				ui.Text(c, it.Title).Grow(1).Basis(0).MinWidth(0).SingleLine().Tooltip(it.Title).FontSize(13).TextColor(fg).FontWeight(choose(active, 650, 450))
				if it.Duration > 0 {
					ui.Text(c, clock(it.Duration)).Font("Consolas").FontSize(12).TextColor(choose(active, a.blue, a.sub))
				}
			})
			if b.Clicked() && !active {
				a.open(it)
			}
		}).Grow(1).MinHeight(0)
	})
}
func (a *app) watchAuthor(c *ui.Context, p *watch, compact bool) {
	u := &p.author
	name := cmp.Or(u.Name, p.Owner.Name, "哔哩哔哩")
	mid := p.Owner.MID
	a.glassBox(ui.Column(c.Key("up")).Padding(choose(compact, float32(7), 12)).Gap(9), 15).Children(func() {
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			avatar := ui.ButtonBase(c.Key("author")).Size(42, 42).Radius(21).Center().Label("UP 主资料").FocusRing(false)
			avatar.Children(func() { a.face(c, name, cmp.Or(u.Avatar, p.Owner.Avatar), 42) })
			ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
				author := ui.Text(c, name).FontSize(15).FontWeight(650).SingleLine().Cursor(ui.CursorPointer).Tooltip(name)
				if mid > 0 && author.Clicked() {
					a.goTo(route{kind: space, id: mid, label: name}, true)
				}
				if u.Sign != "" && !compact {
					ui.Text(c, u.Sign).MaxLines(2).LineHeight(1.45).TextColor(a.sub).FontSize(12).Tooltip(u.Sign)
				} else if p.Badge != "" {
					ui.Text(c, p.Badge).FontSize(12).TextColor(a.sub).SingleLine()
				}
			})
			if mid > 0 {
				if a.button(c, "mail", "发消息", false) {
					c.OpenURL(fmt.Sprintf("https://message.bilibili.com/#/whisper/%d", mid))
				}
				a.profilePopover(c, p, avatar)
			}
		})
		if mid > 0 {
			ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
				if a.pill(c, "进入空间", false) {
					a.goTo(route{kind: space, id: mid, label: name}, true)
				}
				if u.ready {
					ui.Box(c).Grow(1)
					if a.api.CurrentAccount().MID != mid {
						label := choose(u.changing, "处理中", choose(u.IsFollowing, "已关注", "＋关注")) + " " + count(u.Fans)
						if a.pill(c, label, !u.IsFollowing) {
							a.follow(u)
						}
					} else {
						ui.Text(c, count(u.Fans)+" 粉丝").FontSize(12).TextColor(a.sub)
					}
				}
			})
		}
	})
}
func (a *app) loadRecent(p *watch) {
	if a.dispatch == nil || p.recentBusy || len(p.recent) > 0 {
		return
	}
	p.recentBusy = true
	p.recentErr = ""
	owner := p.Owner
	go func() {
		ctx, cancel := context.WithTimeout(p.ctx, 20*time.Second)
		defer cancel()
		videos, _, _, err := a.api.CreatorUploads(ctx, owner.MID, 1, "pubdate", owner.Name, "")
		a.post(func() {
			if a.watch != p {
				return
			}
			p.recentBusy = false
			if err != nil {
				p.recentErr = problem(err)
				return
			}
			if int64(len(videos)) == p.author.ArchiveCount {
				var total int64
				for _, v := range videos {
					if v.Stat.View <= 0 {
						total = 0
						break
					}
					total += v.Stat.View
				}
				p.author.estimated = total
			}
			for _, v := range videos[:min(3, len(videos))] {
				p.recent = append(p.recent, item{Video: v})
			}
		})
	}()
}
func (a *app) profilePopover(c *ui.Context, p *watch, anchor ui.Element) {
	now := time.Now()
	if anchor.Clicked() {
		if p.bar.menu == "author" {
			p.closeBar()
			p.hoverAt = time.Time{}
			return
		}
		p.bar.menu = "author"
		p.hoverCard = false
		a.loadRecent(p)
	} else if anchor.Hovered() && p.bar.menu == "" && a.modal == "" {
		if p.hoverAt.IsZero() {
			p.hoverAt = now
		}
		if wait := 320*time.Millisecond - now.Sub(p.hoverAt); wait > 0 {
			c.After(wait)
		} else {
			p.bar.menu = "author"
			p.hoverCard = true
			p.leaveAt = time.Time{}
			a.loadRecent(p)
		}
	} else {
		p.hoverAt = time.Time{}
	}
	if p.bar.menu != "author" {
		return
	}
	open := true
	u := &p.author
	ui.PopoverBase(c.Key("profile-popup"), anchor, &open, func(panel ui.Element) {
		panel.AttachTo(anchor, ui.AnchorBottom, ui.AnchorTop).Width(374).Padding(15).Radius(16).Background(a.panel).Border(1, a.rim).Shadow(0, 10, 32, -5, a.shade).Gap(11)
		p.cutout(panel, 16)
		if p.hoverCard {
			if anchor.Hovered() || panel.Hovered() {
				p.leaveAt = time.Time{}
			} else {
				if p.leaveAt.IsZero() {
					p.leaveAt = now
				}
				if left := 260*time.Millisecond - now.Sub(p.leaveAt); left > 0 {
					c.After(left)
				} else {
					open = false
				}
			}
		}
		panel.Children(func() {
			a.profileBanner(c, u, 69)
			ui.Row(c).Margin(-30, 6, 0, 6).Gap(12).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(54, 54).Radius(27).Center().Background(a.panel).Children(func() { a.face(c, p.Owner.Name, cmp.Or(u.Avatar, p.Owner.Avatar), 48) })
				ui.Text(c, cmp.Or(u.Name, p.Owner.Name)).FontSize(18).FontWeight(650).SingleLine().Grow(1).MinWidth(0)
				if u.Level > 0 {
					ui.Text(c, fmt.Sprintf("LV%d", u.Level)).TextColor(a.blue).FontWeight(700).FontSize(12)
				}
			})
			a.authorStats(c, u, true)
			if u.Sign != "" {
				ui.Text(c, u.Sign).FontSize(13).MaxLines(2).LineHeight(1.5).TextColor(a.sub).Tooltip(u.Sign)
			}
			ui.Row(c).Gap(8).Children(func() { a.authorActions(c, u) })
			ui.Box(c).Height(1).Background(a.rim)
			ui.Row(c).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "最近发布").FontWeight(650).FontSize(14)
				ui.Box(c).Grow(1)
				if a.smallChoice(c, "查看全部 ›", false) {
					a.goTo(route{kind: space, id: p.Owner.MID, label: p.Owner.Name}, true)
				}
			})
			if p.recentBusy {
				ui.Text(c, "正在加载…").FontSize(12).TextColor(a.sub)
			} else if len(p.recent) == 0 {
				ui.Text(c, cmp.Or(p.recentErr, "暂无可见投稿")).FontSize(12).TextColor(a.sub).MaxLines(2)
			}
			ui.Row(c).Gap(9).Children(func() {
				for i, v := range p.recent {
					b := ui.ButtonBase(c.Key(i)).Width(108).Label(v.Title).FocusRing(false)
					b.Children(func() {
						ui.Column(c).Width(108).Gap(5).Children(func() {
							ui.Box(c).Height(61).Clip().Radius(7).Background(a.well).Children(func() {
								if im := a.picture(v.Cover, 256); im != nil {
									fill(ui.Image(c, im)).Fit(ui.Cover)
								}
								if v.Duration > 0 {
									ui.Text(c, clock(v.Duration)).Absolute().Bottom(3).Right(3).Background(ui.RGBA(0, 0, 0, .7)).TextColor(white).FontSize(10).Padding(2, 4).Radius(3)
								}
							})
							ui.Text(c, v.Title).MaxLines(2).FontSize(12).LineHeight(1.45).TextColor(choose(b.Hovered(), a.blue, a.ink)).Tooltip(v.Title)
							ui.Text(c, count(v.Stat.View)+" · "+ageOf(v)).FontSize(11).TextColor(a.sub).SingleLine()
						})
					})
					if b.Clicked() {
						a.open(v)
					}
				}
			})
		})
	})
	if !open && p.bar.menu == "author" {
		p.closeBar()
	}
}
