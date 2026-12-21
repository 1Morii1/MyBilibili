package app

import (
	"context"
	"douyin/internal/bili"
	"fmt"
	"github.com/egoist/mygo/ui"
	"strings"
	"time"
)

type replyEditor struct {
	input          ui.Handle
	text, target   string
	root, parent   int64
	focus, sending bool
}

func (a *app) watchSurface() ui.Color {
	return blendColor(a.panel, choose(a.pref.Dark, ui.Hex("#18181b"), white), .62).Alpha(.96)
}

func (a *app) watchPage(c *ui.Context, p *watch, w, h float32) {
	layout := layoutForWatch(w, h, p.displayAspect())
	stacked := layout.below > 0
	if a.pref.SideWidth > 0 && !stacked {
		layout.sidebar = min(float32(a.pref.SideWidth), w-2*layout.padding-layout.gap-485)
	}
	width := w - 2*layout.padding
	if !stacked {
		width -= layout.gap + layout.sidebar
	}
	caption := choose(a.pref.Immersive, float32(0), 66)
	stageH := min(width/p.displayAspect(), h-watchHeader-watchTop-caption-104)
	stageH = max(308, stageH)
	if stacked {
		stageH = min(width/p.displayAspect(), h*.55)
	}
	outer := ui.Row(c.Key("watch")).Grow(1).MinHeight(0).Padding(0, layout.padding).Gap(layout.gap).AlignItems(ui.Stretch)
	outer.Children(func() {
		ui.Scroll(c.Key(fmt.Sprintf("watch-%p", p))).Grow(1).Basis(0).MinWidth(0).MinHeight(0).TrackScroll(&p.page).Children(func() {
			ui.Column(c).Padding(watchTop, 0, 32, 0).Gap(16).Children(func() {
				ui.Column(c).Children(func() {
					if !a.pref.Immersive {
						ui.Column(c).Height(caption).Gap(4).Children(func() {
							ui.Text(c, choose(p.Title != "", p.Title, p.BVID)).Font(a.titleFont()).FontWeight(650).FontSize(21).Height(31).SingleLine().Tooltip(p.Title)
							ui.Text(c, p.caption()).FontSize(12).TextColor(a.sub).SingleLine()
						})
					}
					ui.Column(c).Height(stageH).AlignItems(ui.Stretch).Children(func() { a.stage(c, p) })
					if p.liveRoom == 0 {
						a.watchDetails(c, p, width)
					}
				})
				if stacked {
					ui.Column(c).Height(max(340, h-stageH-caption-watchHeader-200)).Children(func() { a.watchRail(c, p, width, true) })
				}
				if p.liveRoom == 0 {
					a.commentPanel(c, p, width)
				}
			})
		})
		if !stacked {
			ui.Column(c).Width(layout.sidebar).Shrink(0).MinHeight(0).Children(func() { a.watchRail(c, p, layout.sidebar, false) })
		}
	})
	if p.page.Y > stageH*.65 {
		b := ui.ButtonBase(c.Key("back-to-picture")).Absolute().Bottom(20).Right(layout.padding+choose(stacked, float32(12), layout.sidebar+layout.gap+12)).Height(34).PaddingX(14).Radius(17).Background(a.panel).Border(1, a.rim).Label("回到播放区").Center()
		b.Children(func() { ui.Text(c, "↑  回到播放区").FontSize(12).TextColor(a.blue) })
		if b.Clicked() {
			p.page.Y = 0
		}
	}
}

func (a *app) watchDetails(c *ui.Context, p *watch, width float32) {
	ui.Column(c.Key("details")).Background(a.watchSurface()).Radius(12).Padding(0, 14, 14, 14).Children(func() {
		if !a.pref.Immersive {
			ui.Row(c).Height(49).AlignItems(ui.Center).Gap(9).Children(func() {
				if a.button(c, "dm", "显示弹幕", !a.pref.NoDM) {
					a.pref.NoDM = !a.pref.NoDM
				}
				if a.button(c, "dmAdjust", "弹幕偏好", false) {
					a.openPrefs(dmPage)
				}
				if width >= 740 {
					ui.Text(c, count(p.Stat.Danmaku)+" 条弹幕").FontSize(12).TextColor(a.sub)
				}
				ui.Box(c).Grow(1)
				a.composeBar(c, p, width-choose(width >= 740, float32(220), 135), 1)
			})
			ui.Box(c).Height(1).Background(a.rim)
		}
		ui.Row(c.Key("actions")).Height(49).AlignItems(ui.Center).Gap(choose(width < 640, float32(6), 14)).Children(func() {
			for i, x := range []struct {
				label, key string
				n          int64
				active     bool
			}{
				{"赞", "thumb", p.Stat.Like, p.rel.Liked}, {"投币", "coin", p.Stat.Coin, p.rel.Coins > 0}, {"收藏", "star", p.Stat.Favorite, p.rel.Favorited}, {"复制视频链接", "share", p.Stat.Share, false},
			} {
				b := ui.ButtonBase(c.Key(i)).Height(34).Radius(8).PaddingX(4).Gap(6).AlignItems(ui.Center).Label(x.label).Tooltip(x.label)
				col := choose(x.active || b.Hovered(), a.blue, a.sub)
				b.Children(func() {
					icon(c, x.key, choose(width < 640, float32(18), 22), col)
					if width >= 650 || i < 3 {
						ui.Text(c, count(x.n)).FontSize(12).FontWeight(600).TextColor(col)
					}
				})
				if b.Clicked() {
					switch i {
					case 0:
						a.interact(p, "赞")
					case 1:
						if a.api.LoggedIn() {
							a.present("投币")
						} else {
							a.login()
						}
					case 2:
						a.folderDialog(true)
					case 3:
						if p.BVID != "" {
							c.WriteClipboardThen("https://www.bilibili.com/video/"+p.BVID, func(e error) { a.notify(choose(e == nil, "视频链接已复制", "复制失败")) })
						}
					}
				}
			}
			ui.Box(c).Grow(1)
			if a.button(c, "later", choose(a.current.kind == later, "移除稍后再看", "稍后再看"), false) {
				a.interact(p, later)
			}
			if a.actionText(c, "简介", a.sub) {
				p.expandDesc = !p.expandDesc
			}
			if a.actionText(c, "评论", a.sub) {
				p.jumpComments = true
			}
		})
		if p.Desc != "" && p.Desc != "-" {
			desc := ui.Text(c, p.Desc).FontSize(14).TextColor(a.ink).LineHeight(1.65).Selectable()
			if !p.expandDesc {
				desc.MaxLines(3)
			}
			if desc.Truncated() || p.expandDesc {
				if a.actionText(c, choose(p.expandDesc, "收起简介", "展开简介"), a.blue) {
					p.expandDesc = !p.expandDesc
				}
			}
		}
		if len(p.tags) > 0 {
			ui.Row(c).Margin(12, 0, 1, 0).Gap(8).Wrap().Children(func() {
				for i, t := range p.tags {
					b := ui.ButtonBase(c.Key(i)).Height(28).PaddingX(13).Radius(14).Center().Background(a.well).Label("搜索标签 " + t)
					b.Children(func() { ui.Text(c, t).FontSize(12).TextColor(choose(b.Hovered(), a.blue, a.sub)).SingleLine() })
					if b.Clicked() {
						a.submit(t)
					}
				}
			})
		}
	})
}
func (a *app) watchRail(c *ui.Context, p *watch, width float32, stacked bool) {
	ui.Scroll(c.Key(fmt.Sprintf("rail-%p", p))).Grow(1).MinHeight(0).TrackScroll(&p.rail).Children(func() {
		ui.Column(c).Padding(watchTop, 0, 24, 0).Gap(12).Children(func() {
			a.watchAuthor(c, p, stacked)
			if len(p.episodes) > 0 {
				a.seasonHeading(c, p)
			}
			if len(p.parts) > 1 {
				if a.smallChoice(c, "选集", p.side == "选集") {
					p.side = choose(p.side == "选集", "推荐", "选集")
					p.list = ui.ListState{}
					p.scrollEpisode()
				}
			}
			if p.side == "合集" && len(p.episodes) > 0 {
				ui.Column(c).Height(min(280, float32(len(p.episodes))*44+14)).Children(func() { a.episodeList(c, p) })
			}
			if p.side == "选集" && len(p.parts) > 1 {
				ui.List(c.Key("parts"), &p.list, len(p.parts), func(i int) {
					it := p.parts[i]
					b := ui.ButtonBase(c.Key(i)).Height(39).Justify(ui.Start).PaddingX(10).Radius(9).Label(it.Title)
					if b.Hovered() || it.CID == p.CID {
						b.Background(a.well)
					}
					b.Children(func() {
						ui.Text(c, it.Title).Grow(1).MinWidth(0).SingleLine().FontSize(13).TextColor(choose(it.CID == p.CID, a.blue, a.ink))
					})
					if b.Clicked() {
						a.open(it)
					}
				}).Height(min(228, float32(len(p.parts))*39))
			}
			ui.Column(c.Key("recommendations")).Padding(10, 10, 14, 10).Gap(9).Background(a.watchSurface()).Border(1, a.rim).Radius(13).Children(func() {
				b := ui.ButtonBase(c.Key("rec-title")).Label("推荐").Height(28).AlignItems(ui.Center).Justify(ui.Start).Gap(7)
				b.Children(func() {
					ui.Text(c, choose(p.liveRoom > 0, "推荐直播", "推荐")).Font(a.titleFont()).FontWeight(600).FontSize(17).TextColor(choose(b.Hovered(), a.blue, a.ink))
				})
				if b.Clicked() {
					p.page.Y = 0
					p.side = "推荐"
				}
				if len(p.related) == 0 {
					ui.Text(c, choose(p.loading, "加载中…", "暂无推荐")).TextColor(a.sub).FontSize(12)
				}
				for i, it := range p.related {
					a.watchSuggestion(c.Key(i), it, width)
				}
			})
		})
	})
}
func (a *app) watchSuggestion(c *ui.Context, it item, width float32) {
	thumb := min(192, (width-32)*.465)
	b := ui.ButtonBase(c).Height(max(75, thumb*9/16+8)).Gap(10).Radius(9).Label(it.Title).FocusRing(false).AlignItems(ui.Center)
	if b.Hovered() {
		b.Background(a.well)
	}
	b.Children(func() {
		ui.Box(c).Size(thumb, thumb*9/16).Shrink(0).Radius(8).Clip().Background(a.well).Children(func() {
			if im := a.picture(it.Cover, 320); im != nil {
				fill(ui.Image(c, im)).Fit(ui.Cover)
			}
			if it.Duration > 0 {
				ui.Text(c, clock(it.Duration)).Absolute().Bottom(4).Right(4).Font("Consolas").FontSize(11).TextColor(white).Background(ui.RGBA(0, 0, 0, .78)).Padding(2, 4).Radius(4)
			}
		})
		ui.Column(c).Grow(1).MinWidth(0).Gap(4).Children(func() {
			ui.Text(c, it.Title).MaxLines(2).LineHeight(1.37).FontSize(choose(width >= 360, float32(14), 12.5)).FontWeight(550).Tooltip(it.Title).TextColor(choose(b.Hovered(), a.blue, a.ink))
			ui.Text(c, "UP  "+it.Owner.Name).SingleLine().FontSize(11.5).TextColor(a.sub)
			ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
				icon(c, "play", 12, a.sub)
				ui.Text(c, count(it.Stat.View)).FontSize(11).TextColor(a.sub)
				if it.room == 0 {
					icon(c, "dm", 12, a.sub)
					ui.Text(c, count(it.Stat.Danmaku)).FontSize(11).TextColor(a.sub)
				}
			})
		})
	})
	if b.Clicked() {
		a.open(it)
	}
}
func (a *app) commentEditor(c *ui.Context, p *watch) {
	r := &p.reply
	me := a.api.CurrentAccount()
	ui.Row(c.Key("comment-input")).Padding(10, 6, 18, 6).AlignItems(ui.Center).Gap(12).Children(func() {
		a.face(c, choose(me.Name != "", me.Name, "我"), me.Avatar, 39)
		if r.parent != 0 && a.actionText(c, "取消回复", a.sub) {
			r.parent = 0
			r.root = 0
			r.target = ""
		}
		field := ui.TextInputBase(c.Key("draft"), &r.text).Label("评论输入框").Bind(&r.input).MinWidth(0).Grow(1).Height(43).Radius(9).Background(a.well).PaddingX(13).FontSize(13).Placeholder(choose(r.parent == 0, "发一条友善的评论吧", "回复 @"+r.target))
		if r.focus {
			field.Focus()
			r.focus = false
		}
		send := ui.ButtonBase(c.Key("submit")).Height(36).Radius(9).PaddingX(15).Center().Background(a.accent).Disabled(r.sending || strings.TrimSpace(r.text) == "" || p.AID == 0).Label("发布评论")
		send.Children(func() { ui.Text(c, choose(r.sending, "发布中", "发布")).FontSize(13).TextColor(white) })
		if send.Clicked() {
			a.publishComment(p)
		}
	})
}
func (a *app) publishComment(p *watch) {
	if !a.api.LoggedIn() {
		a.login()
		return
	}
	r := &p.reply
	text, root, parent, aid := strings.TrimSpace(r.text), r.root, r.parent, p.AID
	if text == "" || aid <= 0 || r.sending {
		return
	}
	r.sending = true
	go func() {
		ctx, cancel := context.WithTimeout(p.ctx, 15*time.Second)
		defer cancel()
		cm, err := a.api.PostComment(ctx, aid, root, parent, text)
		a.post(func() {
			if a.watch != p {
				return
			}
			r.sending = false
			if err != nil {
				a.notify(problem(err))
				return
			}
			if strings.TrimSpace(r.text) == text && r.parent == parent {
				r.text = ""
				r.parent = 0
				r.root = 0
				r.target = ""
			}
			if cm.Content == "" {
				cm.Content = text
			}
			if root == 0 {
				p.comments = appendDistinct([]bili.Comment{cm}, p.comments)
			} else {
				for i := range p.comments {
					if p.comments[i].RPID == root {
						parent := &p.comments[i]
						parent.ReplyCount++
						parent.PreviewReplies = appendDistinct([]bili.Comment{cm}, parent.PreviewReplies)
						if th := p.chat.threads[root]; th != nil {
							th.items = appendDistinct([]bili.Comment{cm}, th.items)
						}
					}
				}
			}
			p.Stat.Reply++
			a.notify("评论已提交")
		})
	}()
}
