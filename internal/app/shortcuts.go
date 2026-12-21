package app

import (
	"context"
	"douyin/internal/bili"
	"fmt"
	"github.com/egoist/mygo/ui"
	"time"
)

func (a *app) openStudio() {
	ctx := a.present("创作中心")
	a.studio = authorProfile{}
	if a.api.LoggedIn() {
		me := a.api.CurrentAccount()
		a.loadAuthor(ctx, &a.studio, bili.Author{MID: me.MID, Name: me.Name, Avatar: me.Avatar})
	}
}
func (a *app) accountTools(c *ui.Context) {
	if !a.api.LoggedIn() {
		ui.Text(c, choose(a.modal == "大会员", "登录后查看大会员状态与播放权益", "登录后查看投稿、合集和作品数据")).FontSize(14).TextColor(a.sub)
		if a.pill(c, "扫码登录", true) {
			a.login()
		}
		return
	}
	me := a.api.CurrentAccount()
	ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
		a.face(c, me.Name, me.Avatar, 46)
		ui.Column(c).Grow(1).MinWidth(0).Gap(5).Children(func() {
			ui.Text(c, me.Name).FontSize(17).SingleLine().FontWeight(600)
			ui.Text(c, fmt.Sprintf("UID %d   ·   LV%d   ·   %.1f 硬币", me.MID, me.Level, me.Coins)).FontSize(12).TextColor(a.sub)
		})
	})
	if a.modal == "大会员" {
		label := "普通会员"
		if me.IsVIP() {
			label = choose(me.VIPLabel != "", me.VIPLabel, "大会员")
		}
		ui.Column(c).Radius(14).Background(a.accent.Alpha(.10)).Padding(16).Gap(8).Children(func() {
			ui.Text(c, label).FontSize(20).FontWeight(600).TextColor(a.blue)
			ui.Text(c, "高画质、Hi-Res 和 HDR 的可用性取决于账号权益、片源与播放设备。").FontSize(13).LineHeight(1.6).TextColor(a.sub)
		})
		if a.pill(c, "音质与输出", true) {
			a.openPrefs(outputPage)
		}
		if a.pill(c, "浏览番剧", false) {
			a.goTo(route{kind: anime}, true)
		}
		return
	}
	u := &a.studio
	if u.ready {
		a.authorStats(c, u, true)
		ui.Text(c, fmt.Sprintf("公开投稿   %d", u.ArchiveCount)).TextColor(a.sub).FontSize(13)
	} else if u.failure != "" {
		ui.Text(c, u.failure).TextColor(a.sub)
	} else {
		ui.Spinner(c).Size(20, 20).TextColor(a.blue)
	}
	for _, x := range []struct{ name, tab string }{{"我的投稿", uploadsTab}, {"合集和系列", seriesTab}, {"我的动态", postsTab}} {
		if a.pill(c, x.name, x.tab == uploadsTab) {
			a.goTo(route{kind: space, id: me.MID, label: me.Name}, true)
			if x.tab != uploadsTab {
				a.selectCreator(a.current, x.tab, "pubdate", "", nil)
			}
		}
	}
	if a.pill(c, "查看收到的评论", false) {
		a.openInbox("回复我的", 0, "")
	}
}

type inboxState struct {
	ctx            context.Context
	tab, name, err string
	peer           int64
	items          []bili.Notice
	next           bili.NoticeCursor
	loading        bool
	list           ui.ListState
}

func (a *app) openInbox(tab string, peer int64, name string) {
	s := &inboxState{ctx: a.present("消息中心"), tab: tab, peer: peer, name: name}
	a.inbox = s
	if a.api.LoggedIn() {
		a.readInbox(s)
	}
}
func (a *app) readInbox(s *inboxState) {
	if s.loading || a.dispatch == nil {
		return
	}
	s.loading = true
	s.err = ""
	cursor := s.next
	go func() {
		ctx, cancel := context.WithTimeout(s.ctx, 14*time.Second)
		defer cancel()
		items, next, err := a.api.Inbox(ctx, s.tab, s.peer, cursor)
		a.post(func() {
			if a.inbox != s || s.ctx.Err() != nil {
				return
			}
			s.loading = false
			if err != nil {
				s.err = problem(err)
				return
			}
			s.items = append(s.items, items...)
			s.next = next
		})
	}()
}
func (a *app) inboxView(c *ui.Context, s *inboxState) {
	w, h := c.Size()
	ui.Column(c.Key("inbox")).Size(min(714, w-60), min(660, h-52)).Background(a.panel).Radius(20).Border(1, a.rim).Padding(21).Gap(12).AlignItems(ui.Stretch).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			if s.peer > 0 && a.button(c, "back", "返回私信", false) {
				a.openInbox("私信", 0, "")
			}
			ui.Text(c, choose(s.peer > 0, s.name, "消息中心")).Font(a.titleFont()).FontSize(22).FontWeight(650).SingleLine().Grow(1).MinWidth(0)
			if a.button(c, "refresh", "刷新消息", false) {
				a.openInbox(s.tab, s.peer, s.name)
			}
			if a.button(c, "close", "关闭", false) {
				a.dismiss()
			}
		})
		if s.peer == 0 {
			ui.Row(c).Gap(9).Children(func() {
				for _, tab := range []string{"回复我的", "@我", "收到的赞", "系统通知", "私信"} {
					if a.pill(c, tab, s.tab == tab) && tab != s.tab {
						a.openInbox(tab, 0, "")
					}
				}
			})
		} else {
			ui.Text(c, "最近 30 条消息 · 只读").FontSize(12).TextColor(a.sub)
		}
		ui.Box(c).Height(1).Background(a.rim)
		ui.List(c.Key(fmt.Sprintf("notifications-%p", s)), &s.list, len(s.items)+1, func(i int) {
			if i == len(s.items) {
				ui.Column(c).Center().Height(choose(i == 0, float32(185), 74)).Gap(12).Children(func() {
					switch {
					case !a.api.LoggedIn():
						ui.Text(c, "登录后查看消息").TextColor(a.sub)
						if a.pill(c, "扫码登录", true) {
							a.login()
						}
					case s.loading:
						ui.Spinner(c).Size(21, 21).TextColor(a.blue)
					case s.err != "":
						ui.Text(c, s.err).TextColor(a.sub)
						if a.pill(c, "重试", false) {
							a.readInbox(s)
						}
					case i == 0:
						ui.Text(c, "暂无消息").TextColor(a.sub)
					case s.next != (bili.NoticeCursor{}):
						if a.pill(c, "加载更多", false) {
							a.readInbox(s)
						}
					}
				})
				return
			}
			n := s.items[i]
			ui.Row(c.Key(i)).Gap(12).Padding(12, 6).Children(func() {
				a.face(c, n.Title, n.Avatar, 38)
				ui.Column(c).Grow(1).MinWidth(0).Gap(7).Children(func() {
					ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
						ui.Text(c, n.Title).FontSize(14).FontWeight(600).SingleLine().MinWidth(0).Grow(1)
						if n.Unread > 0 {
							ui.Text(c, fmt.Sprint(n.Unread)).FontSize(11).TextColor(white).Background(a.accent).Padding(3, 7).Radius(12)
						}
						ui.Text(c, n.When).FontSize(12).TextColor(a.sub)
					})
					if n.Text != "" {
						ui.Text(c, n.Text).FontSize(14).LineHeight(1.55).Selectable()
					}
					if n.Quote != "" {
						ui.Text(c, n.Quote).TextColor(a.sub).MaxLines(3).FontSize(13).Padding(7, 10).Background(a.well).Radius(7)
					}
					if n.BVID != "" && a.actionText(c, "查看视频", a.blue) {
						a.open(item{Video: bili.Video{BVID: n.BVID}})
					}
					if n.Talker > 0 && a.actionText(c, "查看会话", a.blue) {
						a.openInbox("私信", n.Talker, n.Title)
					}
					ui.Box(c).Height(1).Background(a.rim)
				})
			})
		}).Grow(1).MinHeight(0)
	})
}
