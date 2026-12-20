package app

import (
	"context"
	"fmt"
	"github.com/egoist/mygo/ui"
	"slices"
	"strings"
	"time"
)

func (a *app) pollCounts(now time.Time) {
	d := &a.dashboard
	if d.account == 0 || now.Before(d.nextPoll) || a.pref.NoBadges {
		return
	}
	d.nextPoll = now.Add(2 * time.Minute)
	account, base := d.account, d.Baseline
	go func() {
		ctx, cancel := context.WithTimeout(a.ctx, 15*time.Second)
		defer cancel()
		msg, dyn, next := a.api.HomeCounts(ctx, base)
		a.post(func() {
			if d.account != account || d.Baseline != base {
				return
			}
			d.messages, d.updates = msg, dyn
			if next != base {
				d.Baseline = next
				d.store()
			}
		})
	}()
}
func (a *app) feedbackDialog(c *ui.Context) {
	it := a.feedback
	ui.Text(c, it.Title).FontSize(14).MaxLines(2)
	for _, label := range []string{"不感兴趣", "不想看此 UP 主"} {
		if a.pill(c, label, false) {
			a.dismiss()
			if !a.api.LoggedIn() {
				a.login()
				return
			}
			author := label == "不想看此 UP 主"
			f := a.current
			a.change(func(ctx context.Context) error { return a.api.HomeDislike(ctx, it.Video, author, false) }, func() {
				if a.current != f {
					return
				}
				if a.hidden == nil {
					a.hidden = map[string]bool{}
				}
				a.hidden[it.BVID] = true
				f.items = slices.DeleteFunc(f.items, func(x item) bool { return x.BVID == it.BVID })
				a.notify("已向 B 站反馈")
			})
		}
	}
}
func ageOf(it item) string {
	if it.PubDate.IsZero() {
		return it.PubText
	}
	hours := int(time.Since(it.PubDate).Hours())
	switch {
	case hours < 1:
		return "刚刚"
	case hours < 24:
		return fmt.Sprintf("%d 小时前", hours)
	case hours < 24*30:
		return fmt.Sprintf("%d 天前", hours/24)
	default:
		return it.PubDate.Format("2006-01-02")
	}
}
func (a *app) cardInfo(c *ui.Context, it item) ui.Element {
	if a.current.kind == space {
		if it.shelf != nil {
			return ui.Text(c, fmt.Sprintf("%s   ·   %d 个视频", it.Badge, it.shelf.Count)).TextColor(a.sub).FontSize(12)
		}
		return ui.Column(c).Gap(3).Children(func() {
			if !a.pref.HideOwner && it.Owner.Name != "" {
				ui.Text(c, it.Owner.Name).FontSize(12).SingleLine().TextColor(a.sub)
			}
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				if !a.pref.HideViews && (it.BVID != "" || it.Stat.View > 0) {
					icon(c, "play", 12, a.sub)
					ui.Text(c, count(it.Stat.View)).TextColor(a.sub).FontSize(12)
					if it.BVID != "" {
						icon(c, "dm", 12, a.sub)
						ui.Text(c, count(it.Stat.Danmaku)).TextColor(a.sub).FontSize(12)
					}
				}
				if !a.pref.HideDateOnCard && !it.PubDate.IsZero() {
					ui.Text(c, it.PubDate.Format("2006-01-02")).Font("Consolas").FontSize(11.5).TextColor(a.sub).SingleLine().Shrink(1)
				}
			})
		})
	}
	if !a.current.front() {
		return ui.Text(c, it.caption()).FontSize(12).SingleLine().TextColor(a.sub)
	}
	meta := ui.Row(c).Height(17).Gap(5).AlignItems(ui.Center).Clip()
	meta.Children(func() {
		if !a.pref.HideOwner && it.Owner.Name != "" {
			ui.Text(c, it.Owner.Name).SingleLine().Shrink(1).MinWidth(18).MaxWidth(99).FontSize(12).TextColor(a.sub)
		}
		if !a.pref.HideViews && it.Stat.View > 0 {
			icon(c, "play", 12, a.sub)
			ui.Text(c, count(it.Stat.View)).FontSize(11.8).TextColor(a.sub).SingleLine()
		}
		if w, _ := c.Size(); !a.pref.HideViews && w >= 1720 && it.Stat.Danmaku > 0 {
			icon(c, "dm", 13, a.sub)
			ui.Text(c, count(it.Stat.Danmaku)).TextColor(a.sub).FontSize(11.5).SingleLine()
		}
		if text := strings.TrimSpace(ageOf(it)); !a.pref.HideDateOnCard && text != "" {
			ui.Text(c, "· "+text).SingleLine().FontSize(11.5).TextColor(a.sub)
		}
	})
	return meta
}
