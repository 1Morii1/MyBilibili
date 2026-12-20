package app

import (
	"context"
	"douyin/internal/bili"
	"fmt"
	"github.com/egoist/mygo/ui"
	"strings"
	"time"
)

type peoplePage struct {
	query       string
	page, total int
	busy, more  bool
	err         string
	authors     []bili.Author
	seen        map[int64]bool
	list        ui.ListState
}
type peopleState struct {
	mid          int64
	main, search *peoplePage
	query        string
	deadline     time.Time
	recent       []bili.DynamicUp
	cancel       context.CancelFunc
	ctx          context.Context
}

func (a *app) forgetPeople() {
	if a.people.cancel != nil {
		a.people.cancel()
	}
	a.people = peopleState{}
}
func (a *app) ensurePeople() {
	if !a.api.LoggedIn() || a.dispatch == nil {
		return
	}
	mid := a.api.CurrentAccount().MID
	if a.people.main != nil && a.people.mid == mid {
		return
	}
	a.forgetPeople()
	ctx, cancel := context.WithCancel(a.ctx)
	a.people = peopleState{mid: mid, main: &peoplePage{}, ctx: ctx, cancel: cancel}
	a.peopleMore(a.people.main)
	go func() {
		ups, e := a.api.DynamicUps(ctx)
		if e != nil || ctx.Err() != nil {
			return
		}
		a.post(func() {
			if ctx.Err() == nil {
				a.people.recent = ups
			}
		})
	}()
}
func (a *app) peopleMore(l *peoplePage) {
	if l == nil || l.busy {
		return
	}
	l.busy = true
	l.err = ""
	if l.seen == nil {
		l.seen = make(map[int64]bool)
	}
	ctx := a.people.ctx
	page, q := l.page+1, l.query
	go func() {
		items, total, more, err := a.api.Following(ctx, page, q)
		if ctx.Err() != nil {
			return
		}
		a.post(func() {
			if ctx.Err() != nil || a.people.main != l && a.people.search != l {
				return
			}
			l.busy = false
			if err != nil {
				l.err = problem(err)
				l.more = false
				return
			}
			start := len(l.authors)
			for _, it := range items {
				if !l.seen[it.MID] {
					l.seen[it.MID] = true
					l.authors = append(l.authors, it)
				}
			}
			l.page = page
			l.total = total
			l.more = more && len(l.authors) > start
		})
	}()
}
func (a *app) allPeople() {
	if !a.api.LoggedIn() {
		a.login()
		return
	}
	a.ensurePeople()
	a.people.search = nil
	a.people.query = ""
	a.people.deadline = time.Time{}
	a.present("全部关注")
}
func (a *app) face(c *ui.Context, name, url string, size float32) {
	ui.Box(c).Size(size, size).Radius(size / 2).Center().Clip().Background(a.accent.Alpha(.14)).Shrink(0).Children(func() {
		if im := a.picture(url, 96); im != nil {
			fill(ui.Image(c, im)).Fit(ui.Cover)
		} else if n := []rune(name); len(n) > 0 {
			ui.Text(c, string(n[0])).FontSize(size * .39).FontWeight(600).TextColor(a.blue)
		}
	})
}
func (a *app) creatorStrip(c *ui.Context, f *feed, pad float32) {
	a.ensurePeople()
	users := a.people.main
	ui.Column(c.Key("up-bar")).Padding(13, pad, 13, pad).Gap(12).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Text(c, "关注的 UP 主").Font(a.titleFont()).FontSize(20).FontWeight(600)
			if users != nil && users.total > 0 {
				ui.Text(c, fmt.Sprintf("%d 人", users.total)).FontSize(12).TextColor(a.sub)
			}
			ui.Box(c).Grow(1)
			if f.id > 0 && a.pill(c, "全部投稿", false) {
				a.goTo(route{kind: updates}, false)
			}
			if a.pill(c, "全部关注", true) {
				a.allPeople()
			}
		})
		a.pane(ui.ScrollHorizontal(c.Key("creator-strip")).Height(105), 14).Children(func() {
			ui.Row(c).Padding(11, 13).Gap(6).AlignItems(ui.Center).Children(func() {
				seen := map[int64]bool{}
				render := func(up bili.Author, fresh bool) {
					if seen[up.MID] || up.MID <= 0 || len(seen) >= 40 {
						return
					}
					seen[up.MID] = true
					slot := c.Key(up.MID)
					btn := ui.ButtonBase(slot).Size(88, 80).Column().Radius(12).Gap(6).Center().Label(up.Name).Tooltip("查看 " + up.Name + " 的投稿")
					if f.id == up.MID {
						btn.Background(a.accent.Alpha(.14))
					} else if btn.Hovered() {
						btn.Background(a.well)
					}
					btn.Children(func() {
						a.face(slot, up.Name, up.Avatar, 45)
						ui.Text(slot, up.Name).MaxWidth(80).SingleLine().FontSize(12).TextColor(choose(f.id == up.MID, a.blue, a.ink))
						if fresh {
							ui.Box(slot).Absolute().Top(5).Right(19).Size(10, 10).Radius(5).Background(ui.Hex("#fb7299")).Border(1, a.panel)
						}
					})
					if btn.Clicked() {
						a.goTo(route{kind: updates, id: up.MID, label: up.Name}, false)
					}
				}
				if f.id > 0 {
					for _, it := range a.people.recent {
						if it.MID == f.id {
							render(it.Author, false)
						}
					}
					if users != nil {
						for _, u := range users.authors {
							if u.MID == f.id {
								render(u, false)
							}
						}
					}
					render(bili.Author{Name: f.label, MID: f.id}, false)
				}
				for _, it := range a.people.recent {
					render(it.Author, it.Updated)
				}
				if users != nil {
					for _, u := range users.authors {
						render(u, false)
					}
					if len(seen) == 0 {
						a.peopleStatus(c, users)
					}
				}
			})
		})
	})
}
func (a *app) peopleStatus(c *ui.Context, l *peoplePage) {
	switch {
	case l.busy:
		ui.Spinner(c).Size(22, 22).TextColor(a.accent)
	case l.err != "":
		ui.Text(c, l.err).FontSize(12).MaxWidth(350).TextColor(a.sub)
		if strings.Contains(l.err, "登录") {
			if a.pill(c, "重新登录", true) {
				a.login()
			}
		} else if a.pill(c, "重试", false) {
			a.peopleMore(l)
		}
	case l.more:
		if a.pill(c, "加载更多", false) {
			a.peopleMore(l)
		}
	case len(l.authors) == 0:
		ui.Text(c, choose(l.query != "", "没有匹配的 UP 主", "关注列表暂时为空")).FontSize(13).TextColor(a.sub)
	}
}
func (a *app) peopleDialog(c *ui.Context) {
	ps := &a.people
	w, h := c.Size()
	ui.Column(c.Key("people")).Width(min(w-50, 560)).Height(min(h-56, 670)).Padding(20, 22).Gap(13).Background(a.panel).Radius(22).AlignItems(ui.Stretch).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(9).Children(func() {
			ui.Text(c, "全部关注").FontSize(20).FontWeight(650)
			if ps.main != nil && ps.main.total > 0 {
				ui.Text(c, fmt.Sprint(ps.main.total)).TextColor(a.sub)
			}
			ui.Box(c).Grow(1)
			if a.button(c, "refresh", "刷新关注", false) {
				a.forgetPeople()
				a.ensurePeople()
			}
			if a.button(c, "close", "关闭", false) {
				a.dismiss()
			}
		})
		input := ui.TextInput(c.Key("find-up"), &ps.query).Label("搜索关注的 UP 主").Height(38).Placeholder("按昵称搜索全部关注")
		if input.Changed() {
			ps.deadline = time.Now().Add(310 * time.Millisecond)
			ps.search = nil
		}
		q := strings.TrimSpace(ps.query)
		l := ps.main
		if q != "" {
			if (ps.search == nil || ps.search.query != q) && !input.Composing() {
				if time.Now().After(ps.deadline) || input.Submitted() {
					ps.search = &peoplePage{query: q}
					a.peopleMore(ps.search)
				} else {
					c.After(time.Until(ps.deadline))
				}
			}
			l = ps.search
		}
		if l == nil {
			return
		}
		_, last := l.list.Visible()
		if l.more && last >= len(l.authors)-3 && !l.busy && l.err == "" {
			a.peopleMore(l)
		}
		ui.List(c.Key("following-"+q), &l.list, len(l.authors)+1, func(i int) {
			if i == len(l.authors) {
				ui.Row(c).Height(55).Center().Gap(10).Children(func() { a.peopleStatus(c, l) })
				return
			}
			up := l.authors[i]
			ui.Row(c.Key(up.MID)).Height(67).Gap(12).PaddingX(5).AlignItems(ui.Center).Children(func() {
				a.face(c, up.Name, up.Avatar, 43)
				name := ui.Text(c, up.Name).FontSize(14).FontWeight(600).Grow(1).MinWidth(0).SingleLine().Cursor(ui.CursorPointer)
				if name.Clicked() || a.pill(c, "查看投稿", false) {
					a.goTo(route{kind: updates, id: up.MID, label: up.Name}, true)
				}
				if a.pill(c, "空间", false) {
					a.goTo(route{kind: space, id: up.MID, label: up.Name}, true)
				}
			})
		}).Grow(1).MinHeight(0)
	})
}
