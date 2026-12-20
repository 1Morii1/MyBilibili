package app

import (
	"cmp"
	"context"
	"douyin/internal/bili"
	"fmt"
	"github.com/egoist/mygo/ui"
	"slices"
	"strings"
	"time"
)

const (
	uploadsTab = "视频"
	seriesTab  = "合集和系列"
	articleTab = "图文"
	musicTab   = "音频"
	foldersTab = "收藏夹"
	postsTab   = "动态"
)

type authorProfile struct {
	bili.SpaceProfile
	ready, changing bool
	failure         string
	estimated       int64
}
type creatorState struct {
	authorProfile
	page, parent       *creatorPage
	uploads            []item
	query              string
	listMode, expanded bool
}
type creatorPage struct {
	tab, keyword, order string
	shelf               *bili.Shelf
	cursor
	items               []item
	busy, more, preview bool
	err                 string
	list                ui.ListState
	cancel              context.CancelFunc
}

func totalViews(list []item) int64 {
	var total int64
	for _, it := range list {
		if it.Stat.View <= 0 {
			return 0
		}
		total += it.Stat.View
	}
	return total
}
func (a *app) loadAuthor(parent context.Context, u *authorProfile, owner bili.Author) {
	*u = authorProfile{SpaceProfile: bili.SpaceProfile{MID: owner.MID, Name: owner.Name, Avatar: owner.Avatar}}
	if owner.MID <= 0 || a.dispatch == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(parent, 15*time.Second)
		defer cancel()
		profile, err := a.api.SpaceProfile(ctx, owner.MID)
		a.post(func() {
			if parent.Err() != nil {
				return
			}
			if err != nil || profile.Name == "" {
				u.failure = "资料暂时不可用"
				return
			}
			profile.Avatar = cmp.Or(profile.Avatar, owner.Avatar)
			profile.Plays, profile.HasPlays = u.Plays, u.HasPlays
			if profile.Likes == 0 {
				profile.Likes = u.Likes
			}
			u.SpaceProfile = profile
			u.ready = true
		})
	}()
	go func() {
		ctx, cancel := context.WithTimeout(parent, 12*time.Second)
		defer cancel()
		views, likes, e := a.api.SpaceStats(ctx, owner.MID)
		if e == nil {
			a.post(func() {
				if parent.Err() == nil {
					u.Plays, u.HasPlays = views, true
					if likes > 0 {
						u.Likes = likes
					}
				}
			})
		}
	}()
}
func (a *app) follow(u *authorProfile) {
	if !a.api.LoggedIn() {
		a.login()
		return
	}
	if u.changing || !u.ready {
		return
	}
	mid, on := u.MID, !u.IsFollowing
	u.changing = true
	go func() {
		ctx, cancel := context.WithTimeout(a.ctx, 12*time.Second)
		defer cancel()
		err := a.api.FollowAuthor(ctx, mid, on)
		a.post(func() {
			u.changing = false
			if err != nil {
				a.notify(problem(err))
				return
			}
			update := func(p *authorProfile) {
				if p.MID == mid && p.IsFollowing != on {
					p.IsFollowing = on
					p.Fans = max(0, p.Fans+choose(on, int64(1), -1))
				}
			}
			update(u)
			for _, f := range append([]*feed{a.current}, a.stack...) {
				if f.creator != nil {
					update(&f.creator.authorProfile)
				}
			}
			a.forgetPeople()
			a.notify(choose(on, "已关注", "已取消关注"))
		})
	}()
}
func (a *app) startCreator(f *feed) {
	s := &creatorState{}
	f.creator = s
	a.loadAuthor(f.ctx, &s.authorProfile, bili.Author{MID: f.id, Name: f.label})
	a.selectCreator(f, uploadsTab, "pubdate", "", nil)
}
func (s *creatorState) back() {
	if s.page.cancel != nil {
		s.page.cancel()
	}
	s.page, s.parent = s.parent, nil
}
func (a *app) selectCreator(f *feed, tab, order, keyword string, shelf *bili.Shelf) {
	s := f.creator
	if s.page != nil && s.page.cancel != nil {
		s.page.cancel()
		s.page.busy = false
	}
	if shelf != nil {
		s.parent = s.page
	} else {
		s.parent = nil
	}
	s.page = &creatorPage{tab: tab, order: order, keyword: strings.TrimSpace(keyword), shelf: shelf, more: true}
	if tab == uploadsTab && len(s.uploads) > 0 && int64(len(s.uploads)) == s.ArchiveCount {
		p := s.page
		for _, it := range s.uploads {
			if strings.Contains(strings.ToLower(it.Title), strings.ToLower(p.keyword)) {
				p.items = append(p.items, it)
			}
		}
		p.more = false
		p.orderUploads()
		return
	}
	a.creatorMore(f, s.page)
}
func (p *creatorPage) orderUploads() {
	slices.SortStableFunc(p.items, func(a, b item) int {
		if p.order == "click" {
			return cmp.Compare(b.Stat.View, a.Stat.View)
		}
		return b.PubDate.Compare(a.PubDate)
	})
}
func (a *app) creatorMore(f *feed, p *creatorPage) {
	if p.busy || !p.more || f.ctx.Err() != nil || a.dispatch == nil {
		return
	}
	p.busy, p.err = true, ""
	next := p.cursor
	next.page++
	mid, name := f.id, cmp.Or(f.creator.Name, f.label)
	ctx, cancel := context.WithCancel(f.ctx)
	p.cancel = cancel
	go func() {
		call, done := context.WithTimeout(ctx, 28*time.Second)
		defer done()
		var batch []item
		var videos []bili.Video
		var err error
		var more, preview bool
		switch {
		case p.shelf != nil:
			videos, more, err = a.api.ShelfVideos(call, mid, *p.shelf, next.page)
		case p.tab == seriesTab || p.tab == foldersTab:
			var shelves []bili.Shelf
			shelves, more, err = a.api.SpaceShelves(call, mid, next.page, p.tab == foldersTab)
			for _, s := range shelves {
				badge := map[string]string{"season": "合集", "series": "系列", "folder": "收藏夹"}[s.Kind]
				batch = append(batch, item{Video: bili.Video{Title: s.Title, Cover: s.Cover}, shelf: &s, Badge: badge})
			}
		case p.tab == articleTab || p.tab == postsTab:
			var d bili.DynamicPage
			if p.tab == articleTab {
				d, err = a.api.SpaceArticles(call, mid, next.offset)
			} else {
				d, err = a.api.DynamicVideos(call, bili.DynamicQuery{MID: mid, Space: true, All: true, IncludeText: true, Offset: next.offset})
			}
			videos, next.offset, more = d.Items, d.NextOffset, d.HasMore
		case p.tab == musicTab:
			videos, more, err = a.api.SpaceAudio(call, mid, next.page)
		default:
			videos, more, preview, err = a.api.CreatorUploads(call, mid, next.page, p.order, name, p.keyword)
		}
		for _, v := range videos {
			if v.Invalid {
				continue
			}
			if v.Owner.Name == "" && (p.shelf == nil || p.shelf.Kind != "folder") {
				v.Owner.Name = name
			}
			if v.BVID == "" && v.EPID == 0 {
				if v.Dynamic != nil && v.Dynamic.ID != "" {
					v.Link = "https://t.bilibili.com/" + v.Dynamic.ID
				}
				if v.Link == "" {
					continue
				}
				v.PayBadge = p.tab + " ↗"
			}
			batch = append(batch, item{Video: v, Badge: v.PayBadge})
		}
		a.post(func() {
			defer cancel()
			if ctx.Err() != nil || f.creator.page != p {
				return
			}
			p.busy = false
			if err != nil {
				p.err = problem(err)
				return
			}
			seen := map[string]bool{}
			key := func(v item) string {
				if v.shelf != nil {
					return fmt.Sprint(v.shelf.Kind, v.shelf.ID)
				}
				if v.Dynamic != nil && v.Dynamic.ID != "" {
					return "post" + v.Dynamic.ID
				}
				return cmp.Or(v.key(), v.Link)
			}
			for _, v := range p.items {
				seen[key(v)] = true
			}
			n := len(p.items)
			for _, v := range batch {
				if k := key(v); !seen[k] {
					seen[k] = true
					p.items = append(p.items, v)
				}
			}
			p.cursor = next
			p.more = more && (len(p.items) > n || next.offset != "")
			p.preview = p.preview || preview
			if p.tab == uploadsTab {
				if p.preview {
					p.orderUploads()
				}
				if !p.more && p.keyword == "" && len(p.items) > 0 {
					f.creator.uploads = p.items
				}
			}
			if w := a.watch; w != nil && w.source == p {
				w.refreshEpisodes()
			}
		})
	}()
}
func (p *creatorPage) playlist() *bili.Season {
	list := &bili.Season{ID: p.shelf.ID, Title: p.shelf.Title}
	for _, v := range p.items {
		list.Episodes = append(list.Episodes, bili.SeasonEpisode{AID: v.AID, BVID: v.BVID, CID: v.CID, Title: v.Title, Cover: v.Cover, Duration: v.Duration})
	}
	return list
}
func (a *app) activateCard(c *ui.Context, it item) {
	f := a.current
	if f.kind == space && f.creator != nil {
		p := f.creator.page
		if it.shelf != nil {
			a.selectCreator(f, p.tab, "", "", it.shelf)
			return
		}
		if it.BVID == "" && it.EPID == 0 {
			if strings.HasPrefix(it.Link, "https://www.bilibili.com/") || strings.HasPrefix(it.Link, "https://t.bilibili.com/") {
				c.OpenURL(it.Link)
			}
			return
		}
		if p.shelf != nil && p.shelf.Kind != "folder" {
			it.source = p
			it.playlist = p.playlist()
		}
	}
	a.open(it)
}
