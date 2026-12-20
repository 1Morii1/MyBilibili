package app

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"time"
)

func (a *app) footprint(c *ui.Context, w, h float32) {
	d := &a.dashboard
	now := time.Now()
	s := d.summary(now)
	today := d.Days[now.Format(dateLayout)]
	narrow := w < 670
	small := w < 900
	pad := choose(small, float32(17), 28)
	gap := choose(small, float32(15), 36)
	stats := choose(narrow, float32(150), choose(small, float32(200), 240))
	if w < 470 {
		stats = 133
		gap = 8
		pad = 12
	}
	bw := w - 2*pad - gap - stats
	a.pane(ui.Row(c.Key("footprint")).Width(w).Padding(0, pad).Gap(gap).AlignItems(ui.Center), 16).Children(func() {
		ui.Column(c.Key("stats")).Width(stats).Gap(choose(h < 210, float32(7), 12)).Children(func() {
			ui.Row(c).Gap(choose(narrow, float32(4), 11)).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "FOOTPRINT").LetterSpacing(.85).Font(a.numberFont()).FontSize(choose(narrow, float32(10), 12)).TextColor(a.sub)
				if !small {
					ui.Text(c, choose(d.month, "按月", "近一年")).FontSize(11).TextColor(a.sub)
				}
				ui.Row(c).Padding(3).Radius(7).Background(ui.RGBA(0, 0, 0, .16)).Children(func() {
					for _, name := range []string{"年", "月"} {
						active := (name == "月") == d.month
						b := ui.ButtonBase(c.Key(name)).Height(23).Width(choose(narrow, float32(25), choose(small, float32(38), 46))).Radius(5).Center().Label("足迹" + name + "视图")
						if active {
							b.Background(a.well)
						}
						b.Children(func() { ui.Text(c, name).FontSize(12).FontWeight(550).TextColor(choose(active, a.ink, a.sub)) })
						if b.Clicked() {
							d.month = name == "月"
							d.monthOffset = 0
						}
					}
				})
			})
			ui.Text(c, fmt.Sprintf("%d 天打开过 B 站", s.days)).Font(a.titleFont()).FontSize(choose(narrow, float32(15), choose(small, float32(19), 22))).TextColor(a.ink).SingleLine()
			data := [][2]string{{choose(today.first() == "", "--:--", today.first()), "今日首次打开"}, {humanDuration(today.seconds()), "今日时长"}, {humanDuration(s.total), choose(d.month, "本月累计", "近一年累计")}, {fmt.Sprintf("%d 天", s.streak), fmt.Sprintf("当前连续 · 最长 %d 天", s.longest)}}
			for i := range 2 {
				ui.Row(c.Key(i)).Gap(choose(narrow, float32(4), 10)).Children(func() {
					for j := range 2 {
						info := data[i*2+j]
						if s.total >= 3600 && i == 1 && j == 0 {
							info[0] = fmt.Sprintf("%d 小时 %d 分", s.total/3600, s.total%3600/60)
						}
						if i == 0 && j == 1 && today.seconds() >= 3600 && small {
							info[0] = fmt.Sprintf("%dh %02dm", today.seconds()/3600, today.seconds()%3600/60)
						}
						if i == 1 && j == 1 && small {
							info[1] = fmt.Sprintf("连续 · 最长 %d 天", s.longest)
						}
						if i == 1 && j == 0 && s.total >= 3600 && (small || s.total >= 360000) {
							info[0] = fmt.Sprintf("%dh %02dm", s.total/3600, s.total%3600/60)
							if !narrow && s.total < 3600000 {
								info[0] = fmt.Sprintf("%d时%02d分", s.total/3600, s.total%3600/60)
							}
						}
						ui.Column(c.Key(j)).Grow(choose(j == 0 && !small, float32(1.2), 1)).Basis(0).MinWidth(0).Gap(3).Children(func() {
							ui.Text(c, info[0]).FontSize(choose(narrow, float32(13), choose(small, float32(16), 19))).FontWeight(600).TextColor(a.ink).SingleLine().Tooltip(info[0])
							ui.Text(c, info[1]).FontSize(choose(narrow, float32(10), 11)).TextColor(a.sub).SingleLine().Tooltip(info[1])
						})
					}
				})
			}
		})
		ui.Column(c.Key("chart")).Width(bw).Gap(choose(h > 210, float32(14), 8)).Children(func() {
			if d.month {
				a.monthly(c, s, bw)
			} else {
				a.annual(c, s, bw)
			}
			ui.Row(c).Height(30).Gap(8).AlignItems(ui.Center).Children(func() {
				label := "登录后可用观看历史补全过去的天数"
				if a.api.LoggedIn() {
					label = "本机记录优先，历史每条最多估算 20 分钟"
					if !d.LastSync.IsZero() {
						label = "已补全观看历史，" + label
					}
				}
				if bw > 400 {
					ui.Text(c, label).SingleLine().Grow(1).MinWidth(0).FontSize(11).TextColor(a.sub).Tooltip(label)
				} else {
					ui.Box(c).Grow(1)
				}
				b := ui.ButtonBase(c.Key("sync")).Height(29).PaddingX(11).Center().Radius(15).Border(1, a.ink.Alpha(.2)).Label("同步历史").Disabled(d.syncing)
				if b.Hovered() {
					b.Background(a.well)
				}
				b.Children(func() { ui.Text(c, choose(d.syncing, "同步中…", "同步历史")).FontSize(11.5).TextColor(a.ink) })
				if b.Clicked() {
					a.syncStats(true)
				}
				if bw >= 240 {
					ui.Text(c, "少").FontSize(11).TextColor(a.sub)
					ui.Row(c).Gap(3).Children(func() {
						for _, alpha := range []float32{.3, .55, .78, 1} {
							ui.Box(c).Size(11, 11).Radius(1).Background(a.accent.Alpha(alpha))
						}
					})
					ui.Text(c, "多").FontSize(11).TextColor(a.sub)
					if bw >= 645 {
						ui.Text(c, "▣  ≥ 3 小时").FontSize(11).TextColor(a.sub)
					}
				}
			})
		})
	})
}
func (a *app) level(seconds int, s statSummary) ui.Color {
	if seconds < 60 {
		return a.ink.Alpha(.075)
	}
	alpha := float32(.3)
	for i, limit := range s.levels {
		if seconds > limit {
			alpha = []float32{.55, .78, 1}[i]
		}
	}
	return a.accent.Alpha(alpha)
}
func (a *app) annual(c *ui.Context, s statSummary, w float32) {
	offset := (int(s.first.Weekday()) + 6) % 7
	labels := choose(w > 450, float32(30), 16)
	step := min(16, (w-labels)/53)
	gap := min(3, step*.22)
	box := ui.Box(c.Key("year")).Height(23 + 7*step).Width(w)
	box.Children(func() {
		for i, label := range []string{"一", "三", "五"} {
			ui.Text(c, label).Absolute().Left(0).Top(23 + float32(i*2)*step).FontSize(min(11, step)).TextColor(a.sub)
		}
		prev := float32(-100)
		for i, n := range s.cells {
			date := s.first.AddDate(0, 0, i)
			x := labels + float32((i+offset)/7)*step
			y := 23 + float32((i+offset)%7)*step
			if date.Day() == 1 && x-prev > 30 && x < w-21 {
				ui.Text(c, date.Format("1月")).Absolute().Left(x).Top(0).Font(a.numberFont()).FontSize(11).TextColor(a.sub)
				prev = x
			}
			size := step - gap
			cell := ui.Box(c.Key(i)).Absolute().Left(x).Top(y).Size(size, size).Radius(min(2, size/5)).Background(a.level(n, s))
			if i == len(s.cells)-1 {
				cell.Border(1, a.ink.Alpha(.84))
			}
			if n >= 10800 {
				cell.Border(1, a.accent).Shadow(0, 0, 5, 0, a.accent.Alpha(.54))
			}
			if cell.Hovered() {
				cell.Tooltip(date.Format("2006 年 1 月 2 日")+"  ·  "+humanDuration(n)).Border(1, a.ink)
			}
		}
	})
}
func (a *app) monthly(c *ui.Context, s statSummary, w float32) {
	d := &a.dashboard
	ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
		if a.button(c, "back", "上个月", false) && d.monthOffset > -11 {
			d.monthOffset--
		}
		ui.Text(c, s.first.Format("2006 年 1 月")).FontSize(13).TextColor(a.ink)
		if a.button(c, "forward", "下个月", false) && d.monthOffset < 0 {
			d.monthOffset++
		}
	})
	ui.Box(c.Key("month")).Height(88).Width(w).Children(func() {
		step := w / float32((s.first.AddDate(0, 1, 0).AddDate(0, 0, -1)).Day())
		for i, n := range s.cells {
			bh := max(3, min(67, float32(n)/10800*67))
			bar := ui.Box(c.Key(i)).Absolute().Left(float32(i) * step).Bottom(18).Height(bh).Width(max(2, step-3)).Radius(2).Background(a.level(n, s))
			if bar.Hovered() {
				bar.Tooltip(fmt.Sprintf("%d 日 · %s", i+1, humanDuration(n)))
			}
			if i%5 == 0 {
				ui.Text(c, fmt.Sprint(i+1)).Absolute().Bottom(0).Left(float32(i) * step).FontSize(10).TextColor(a.sub)
			}
		}
	})
}
