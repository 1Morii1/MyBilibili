package app

import (
	"context"
	"douyin/internal/bili"
	"github.com/egoist/mygo/ui"
	"maps"
	"time"
)

func (f *feed) front() bool {
	return f.kind == home || f.kind == hot || f.kind == updates || f.kind == classic
}
func (f *feed) snapshot() *feed {
	return &feed{items: f.items, seen: f.seen, cursor: f.cursor, old: f.old, more: f.more}
}
func (f *feed) restore(b *feed) {
	f.items, f.seen, f.cursor, f.old, f.more = b.items, b.seen, b.cursor, b.old, b.more
	f.err = ""
	f.repeats = 0
	f.nextTry = time.Time{}
	first, _ := f.list.Visible()
	f.list = ui.ListState{}
	if first > 0 {
		f.list.ScrollTo(1, ui.Start)
	}
}
func (f *feed) previousBatch() {
	if f.previous == nil || f.swap {
		return
	}
	if f.pending != nil {
		f.pending()
	}
	f.gen++
	f.busy = false
	next := f.snapshot()
	f.restore(f.previous)
	f.previous = next
}
func (a *app) pull(f *feed, refresh bool) {
	if f.pending != nil {
		f.pending()
	}
	f.gen++
	gen := f.gen
	f.busy = true
	f.swap = refresh
	f.err = ""
	cols := max(1, f.cols)
	source := a.pref.ClassicMask
	rec := a.recommend
	ctx, cancel := context.WithCancel(f.ctx)
	f.pending = cancel
	next, old := f.cursor, f.old
	if refresh {
		old = bili.ClassicRound{}
		next.offset = ""
		if f.kind != hot || !f.more {
			next.page = 0
		}
	}
	// Snapshot the previous batch while the existing list remains interactive.
	prior := maps.Clone(f.seen)
	hidden := maps.Clone(a.hidden)
	kind := f.kind
	mid, author := f.id, f.label
	go func() {
		defer cancel()
		var err error
		var result []item
		more := true
		seen := map[string]bool{}
		for round := 0; round < 5; round++ {
			var list []bili.Video
			for attempt := 0; attempt < 3; attempt++ {
				if attempt > 0 {
					select {
					case <-ctx.Done():
						return
					case <-time.After(time.Duration(attempt) * 800 * time.Millisecond):
					}
				}
				call, stop := context.WithTimeout(ctx, 30*time.Second)
				switch kind {
				case home:
					list, err = rec.Batch(call, a.api, refresh && round == 0, cols)
				case hot:
					list, more, err = a.api.Popular(call, next.page+1)
					if err == nil {
						next.page++
					}
				case updates:
					if mid > 0 {
						list, more, _, err = a.api.SpaceVideos(call, mid, next.page+1, "pubdate", author)
						if err == nil {
							next.page++
						}
						break
					}
					var d bili.DynamicPage
					d, err = a.api.FollowedSubmissions(call, next.offset)
					if err == nil {
						list = d.Items
						next.offset = d.NextOffset
						more = d.HasMore
					}
				case classic:
					trial := old
					list, more, err = trial.Next(call, a.api, source)
					if err == nil {
						old = trial
					}
				}
				stop()
				if ctx.Err() != nil {
					return
				}
				if err == nil {
					break
				}
			}
			if err != nil {
				break
			}
			before := len(result)
			for _, v := range list {
				if v.Invalid || v.BVID == "" || kind == home && hidden[v.BVID] || seen[v.BVID] || prior[v.BVID] && (!refresh || kind == home || kind == hot) {
					continue
				}
				seen[v.BVID] = true
				result = append(result, item{Video: v, Badge: v.PayBadge})
			}
			if !more {
				break
			}
			if refresh {
				if len(result) > 0 || round >= 3 {
					break
				}
				continue
			}
			if len(result)-before >= 6 || len(result)-before == 0 && kind == home || kind == updates && round >= 3 {
				break
			}
		}
		a.post(func() {
			if f.ctx.Err() != nil || f.gen != gen {
				return
			}
			f.busy = false
			f.swap = false
			if err != nil {
				if refresh {
					a.notify("换一批失败，" + problem(err))
				} else {
					f.err = problem(err)
				}
				return
			}
			if refresh {
				if len(result) == 0 {
					a.notify("暂时没有新的" + kind + "视频")
					return
				}
				f.previous = f.snapshot()
				f.restore(&feed{items: result, seen: seen, cursor: next, old: old, more: more})
				return
			}
			f.cursor = next
			f.old = old
			f.more = more
			if len(result) == 0 && more {
				f.nextTry = time.Now().Add(1500 * time.Millisecond * time.Duration(1+f.repeats))
				if kind == home {
					f.repeats = min(2, f.repeats+1)
				}
			} else {
				f.repeats = 0
				f.nextTry = time.Time{}
			}
			for _, v := range result {
				f.seen[v.BVID] = true
			}
			f.items = append(f.items, result...)
		})
	}()
}
func (a *app) classicSource(c *ui.Context) {
	mask := a.pref.ClassicMask
	if mask == 0 {
		mask = bili.AllClassics
	}
	for i, label := range []string{"关注", "点赞", "投币", "收藏"} {
		bit := 1 << i
		b := ui.ButtonBase(c.Key("source-" + label)).Height(27).PaddingX(9).Radius(14).Center().Label("来源 · " + label)
		active := mask&bit != 0
		if active {
			b.Background(a.accent.Alpha(.13))
		} else {
			b.Background(a.well)
		}
		b.Children(func() { ui.Text(c, label).FontSize(12).TextColor(choose(active, a.blue, a.sub)) })
		if b.Clicked() {
			if mask == bit {
				a.notify("至少保留一个回顾来源")
			} else {
				a.pref.ClassicMask = mask ^ bit
				a.save()
				if a.modal != "偏好设置" {
					a.goTo(route{kind: classic}, false)
				} else if a.current.kind == classic && a.watch == nil {
					a.reload()
				}
			}
		}
	}
}
