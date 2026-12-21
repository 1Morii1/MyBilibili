package app

import (
	"context"
	"douyin/internal/bili"
	"fmt"
	"github.com/egoist/mygo/ui"
	"strings"
	"time"
)

const (
	livePage   = "直播"
	liveFollow = "关注的直播"
	home       = "推荐"
	region     = "分区"
	hot        = "热门"
	anime      = "番剧"
	updates    = "关注"
	classic    = "老片回顾"
	later      = "稍后再看"
	history    = "历史"
	cloud      = "云端历史"
	fav        = "收藏"
	search     = "搜索"
	space      = "空间"
)

type route struct {
	kind, term, label string
	id                int64
}
type item struct {
	tags     []string
	room     int64
	shelf    *bili.Shelf
	playlist *bili.Season
	source   *creatorPage
	bili.Video
	Season int64
	Badge  string
}
type cursor struct {
	page    int
	offset  string
	history bili.HistoryCursor
}
type feed struct {
	creator *creatorState
	route
	ctx    context.Context
	cancel context.CancelFunc
	items  []item
	seen   map[string]bool
	cursor
	list       ui.ListState
	busy, more bool
	err        string
	cols       int
	swap       bool
	previous   *feed
	old        bili.ClassicRound
	pending    context.CancelFunc
	gen        int
	repeats    int
	nextTry    time.Time
}

func (a *app) goTo(r route, push bool) {
	a.dismiss()
	a.closeVideo()
	if a.current != nil {
		if !push {
			a.current.cancel()
			for _, f := range a.stack {
				f.cancel()
			}
			a.stack = nil
		} else if a.current.route != r {
			a.stack = append(a.stack, a.current)
			if len(a.stack) > 6 {
				a.stack[0].cancel()
				a.stack = a.stack[1:]
			}
		} else {
			a.current.cancel()
		}
	}
	ctx, cancel := context.WithCancel(a.ctx)
	f := &feed{route: r, ctx: ctx, cancel: cancel, more: true, seen: map[string]bool{}}
	a.current = f
	if r.kind == updates && a.dashboard.account > 0 {
		a.dashboard.Baseline = ""
		a.dashboard.updates = 0
		a.dashboard.nextPoll = time.Time{}
		a.dashboard.store()
	}
	a.query = r.term
	if r.kind == space {
		a.startCreator(f)
		return
	}
	if !f.front() {
		a.more(f)
	}
}
func (a *app) reload() {
	if a.current != nil {
		if a.current.front() && len(a.current.items) > 0 && !a.current.swap {
			a.pull(a.current, true)
			return
		}
		a.goTo(a.current.route, true)
	}
}
func (a *app) more(f *feed) {
	if f.busy || !f.more || f.ctx.Err() != nil {
		return
	}
	f.err = ""
	if f.kind == history {
		for _, v := range a.pref.History {
			f.items = append(f.items, v.Item)
		}
		f.more = false
		return
	}
	if (f.kind == liveFollow || f.kind == later || f.kind == classic || f.kind == updates || f.kind == cloud || f.kind == fav) && !a.api.LoggedIn() {
		f.err = "登录后即可查看" + f.kind
		return
	}
	if f.front() {
		a.pull(f, false)
		return
	}
	f.busy = true
	r, next := f.route, f.cursor
	next.page++
	go func() {
		ctx, cancel := context.WithTimeout(f.ctx, 25*time.Second)
		defer cancel()
		var videos []bili.Video
		var items []item
		var err error
		var more bool

		switch r.kind {

		case livePage, liveFollow:
			var rooms []bili.LiveRoom
			if r.kind == liveFollow {
				rooms, more, err = a.api.LiveFollowing(ctx, next.page)
			} else if r.term != "" {
				rooms, more, err = a.api.SearchLive(ctx, r.term, next.page)
			} else {
				rooms, more, err = a.api.LiveRecommend(ctx, next.page)
			}
			for _, room := range rooms {
				if room.RoomID > 0 {
					items = append(items, liveItem(room))
				}
			}
		case region:
			videos, more, err = a.api.RegionFeed(ctx, int(r.id), next.page)
		case search:
			videos, more, err = a.api.Search(ctx, r.term, next.page)
			// The guest endpoint occasionally returns an empty first page during cold start.
			if err == nil && len(videos) == 0 && next.page == 1 {
				select {
				case <-ctx.Done():
					return
				case <-time.After(1200 * time.Millisecond):
				}
				videos, more, err = a.api.Search(ctx, r.term, next.page)
			}
		case later:
			videos, err = a.api.WatchLater(ctx)
		case fav:
			videos, more, err = a.api.FavResources(ctx, r.id, next.page)
		case cloud:
			var p bili.HistoryPage
			p, err = a.api.History(ctx, next.history)
			next.history = p.Next
			more = p.HasMore
			for _, v := range p.Items {
				it := item{Video: v.Video, Season: v.SeasonID}
				it.EPID = v.EPID
				items = append(items, it)
			}

		case anime:
			var p []bili.PGCSeason
			if r.term != "" {
				p, more, err = a.api.SearchPGC(ctx, r.term, next.page)
			} else {
				p, more, err = a.api.PGCIndex(ctx, 1, next.page)
			}
			for _, s := range p {
				items = append(items, item{Season: s.SeasonID, Badge: s.Badge, Video: bili.Video{Title: s.Title, Cover: s.Cover, Owner: bili.Author{Name: s.IndexShow}}})
			}

		}
		for _, v := range videos {
			items = append(items, item{Video: v, Badge: v.PayBadge})
		}
		a.post(func() {
			if f.ctx.Err() != nil {
				return
			}
			f.busy = false
			if err != nil {
				f.err = problem(err)
				return
			}

			before := len(f.items)
			for _, it := range items {
				if it.Invalid || it.BVID == "" && it.Season == 0 && it.EPID == 0 && it.room == 0 {
					continue
				}
				key := it.key()
				if !f.seen[key] {
					f.items = append(f.items, it)
					f.seen[key] = true
				}
			}
			f.cursor = next
			f.more = more && len(f.items) > before
		})
	}()
}
func (it item) key() string {
	if it.room > 0 {
		return fmt.Sprint("live", it.room)
	}
	if it.Season != 0 {
		return fmt.Sprint("ss", it.Season)
	}
	if it.EPID != 0 {
		return fmt.Sprint("ep", it.EPID)
	}
	return it.BVID
}
func (it item) caption() string {
	parts := []string{}
	if it.Owner.Name != "" {
		parts = append(parts, it.Owner.Name)
	}
	if it.room > 0 {
		return fmt.Sprintf("%s  ·  %s 人气", it.Owner.Name, count(it.Stat.View))
	}
	if it.Stat.View > 0 {
		parts = append(parts, count(it.Stat.View)+" 播放")
	}
	if !it.PubDate.IsZero() {
		parts = append(parts, it.PubDate.Local().Format("2006-01-02"))
	} else if it.PubText != "" {
		parts = append(parts, it.PubText)
	}
	return strings.Join(parts, "   ·   ")
}

type picture struct {
	bmp     *ui.Bitmap
	touched time.Time
	pending bool
}

func (a *app) picture(url string, w int) *ui.Bitmap {
	if url == "" {
		return nil
	}
	h := w * 9 / 16
	if w < 120 {
		h = w
	}
	key := bili.ResizeImageURL(url, w, h)
	now := time.Now()
	if p := a.cache[key]; p != nil {
		if p.bmp != nil || p.pending || now.Sub(p.touched) < 25*time.Second {
			if p.bmp != nil {
				p.touched = now
			}
			return p.bmp
		}
	}
	if a.dispatch == nil {
		return nil
	}
	if len(a.cache) >= 100 {
		oldest := now
		var old string
		for k, p := range a.cache {
			if !p.pending && p.touched.Before(oldest) {
				oldest = p.touched
				old = k
			}
		}
		if old == "" {
			return nil
		}
		delete(a.cache, old)
	}
	p := &picture{touched: now, pending: true}
	a.cache[key] = p
	go func() {
		select {
		case a.imageSlots <- struct{}{}:
		case <-a.ctx.Done():
			return
		}
		defer func() { <-a.imageSlots }()
		ctx, cancel := context.WithTimeout(a.ctx, 12*time.Second)
		defer cancel()
		data, e := a.api.FetchImage(ctx, key)
		if e != nil && key != url {
			data, e = a.api.FetchImage(ctx, url)
		}
		var bmp *ui.Bitmap
		if e == nil {
			bmp, _ = ui.DecodeBitmapScaled(data, w)
		}
		a.post(func() { p.pending = false; p.bmp = bmp; p.touched = time.Now() })
	}()
	return nil
}
