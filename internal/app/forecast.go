package app

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

func (a *app) weatherView(c *ui.Context, w, h float32) {
	wx := &a.dashboard.climate
	now := time.Now()
	small := w < 489
	pad := choose(small, float32(11), 16)
	gap := choose(small, float32(11), 17)
	skyW := min(w*.432, w-2*pad-gap-choose(small, float32(196), 259))
	cityName := wx.Place.Name
	if cityName == "" {
		cityName = "南京"
	}
	if strings.TrimSuffix(wx.Place.Region, "市") == cityName || cityName == "南京" {
		cityName += "市"
	}
	a.pane(ui.Row(c.Key("weather")).Width(w).Padding(pad).Gap(gap).AlignItems(ui.Stretch), 16).Children(func() {
		if skyW >= 93 {
			ui.Box(c.Key("sky")).Width(skyW).Radius(8).Clip().Background(ui.RGBA(0, 0, 0, .12)).Children(func() {
				fill(ui.Box(c)).Draw(func(p *ui.Painter, r ui.Rect) { a.sky(p, r, wx.Sky, now.Hour()) })
				ui.Row(c).Absolute().Bottom(9).Left(10).Right(10).AlignItems(ui.Center).Children(func() {
					ui.Text(c, wx.Temp).Font("Consolas").FontSize(choose(small, float32(19), 26)).FontWeight(700).TextColor(a.ink)
					ui.Box(c).Grow(1)
					ui.Text(c, wx.Sky).FontSize(choose(small, float32(11), 13)).TextColor(a.ink).SingleLine()
				})
			})
		}
		ui.Column(c).Grow(1).MinWidth(0).Gap(5).AlignItems(ui.Stretch).Children(func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				b := ui.ButtonBase(c.Key("city")).Height(21).Label("更换城市").Tooltip("点击更换城市")
				b.Children(func() {
					ui.Text(c, cityName).FontSize(14).FontWeight(600).TextColor(choose(b.Hovered(), a.accent, a.ink))
				})
				if b.Clicked() {
					wx.query = ""
					a.present("更换城市")
				}
				ui.Box(c).Grow(1)
				if wx.Source != "" {
					ui.Box(c).Size(6, 6).Radius(3).Background(choose(wx.failed, ui.Hex("#dfaa5c"), ui.Hex("#36b37c")))
					source := wx.Source
					if !small {
						source += "  " + choose(wx.failed, "本地缓存", "实况") + "  ·  " + wx.At.Local().Format("01/02 15:04")
					}
					ui.Text(c, source).FontSize(10.5).TextColor(a.sub).SingleLine()
				}
			})
			ui.Row(c).AlignItems(ui.Center).Children(func() {
				info := ""
				if wx.Feels != "" {
					info = "体感 " + wx.Feels
				}
				if wx.Wind != "" {
					if info != "" {
						info += " · "
					}
					info += wx.Wind
				}
				if skyW < 93 {
					info = wx.Temp + " " + wx.Sky + "  " + info
				}
				ui.Text(c, info).FontSize(11.5).TextColor(a.sub).SingleLine().Grow(1).MinWidth(0)
				ui.Text(c, now.Format("15:04")).Font("Consolas").FontWeight(650).FontSize(12.5).TextColor(a.ink)
			})
			ui.Box(c).Grow(1)
			if len(wx.Days) == 0 {
				switch {
				case wx.busy:
					ui.Text(c, "正在更新天气…").FontSize(12).TextColor(a.sub)
				case wx.failed:
					if a.pill(c, "天气暂不可用 · 重试", false) {
						wx.next = time.Time{}
					}
				default:
					ui.Text(c, "点击城市查看天气").FontSize(12).TextColor(a.sub)
				}
			}
			lo, hi := 100, -100
			for _, f := range wx.Days {
				lo = min(lo, f.Lo)
				hi = max(hi, f.Hi)
			}
			for i, f := range wx.Days {
				date, _ := time.Parse(dateLayout, f.Date)
				name := "周" + string([]rune("日一二三四五六")[date.Weekday()])
				if f.Date == now.Format(dateLayout) {
					name = "今天"
				} else if f.Date == now.AddDate(0, 0, 1).Format(dateLayout) {
					name = "明天"
				}
				col := ui.Hex("#c3d3ec")
				key := "cloud"
				switch {
				case strings.ContainsAny(f.Sky, "雪雨雷"):
					col = ui.Hex("#2cc1ff")
					key = "rain"
				case strings.Contains(f.Sky, "晴"):
					col = ui.Hex("#f6ae3e")
					key = "sun"
				}
				ui.Row(c.Key(i)).Gap(choose(small, float32(5), 10)).Height(20).AlignItems(ui.Center).Children(func() {
					ui.Text(c, name).FontSize(12).TextColor(a.ink)
					ui.Icon(c, icons[key]).Size(16, 16).TextColor(col).Tooltip(f.Sky)
					ui.Text(c, fmt.Sprintf("%d°", f.Lo)).FontSize(12).Width(28).TextAlign(ui.End).TextColor(a.sub)
					ui.Box(c).Grow(1).Height(6).Draw(func(p *ui.Painter, r ui.Rect) {
						n := float32(min(21, max(3, hi-lo+1)))
						step := r.W / n
						for j := float32(0); j < n; j++ {
							value := lo + int(math.Round(float64(j/(n-1)*float32(hi-lo))))
							ink := a.well
							if value >= f.Lo && value <= f.Hi {
								ink = col
							}
							p.Fill(ui.Rect{X: r.X + j*step, Y: r.Y, W: step * .78, H: 6}, ink, 0)
						}
					})
					ui.Text(c, fmt.Sprintf("%d°", f.Hi)).FontSize(12).Width(27).TextColor(a.ink)
				})
			}
		})
	})
}

// The 30-column dot matrix is redrawn in the native scene with a sun or
// crescent, a low skyline, and precipitation when the observation calls for it.
func (a *app) sky(p *ui.Painter, r ui.Rect, sky string, hour int) {
	step := r.W / 30
	rows := max(10, int(r.H/step))
	if step < 5 {
		step = 5
	}
	night := hour < 6 || hour >= 18
	rain := strings.ContainsAny(sky, "雨雪雷")
	for y := 0; y < rows; y++ {
		for x := range 30 {
			u, v := float64(x), float64(y)
			horizon := int(float64(rows)*.62 + math.Sin(u*.36)*.52)
			cloud := math.Hypot((u-21)/1.7, v-float64(horizon)+1.2) < 2.1 || math.Hypot(u-22, v-float64(horizon)+1.8) < 2.15 || math.Hypot(u-24, v-float64(horizon)+.75) < 1.55
			sun := math.Hypot(u-2.7, v-3.2) < 2.75 && (!night || math.Hypot(u-3.9, v-2.3) > 2.2)
			col := a.ink.Alpha(.066)
			if y == horizon || cloud || sun {
				col = choose(a.pref.Dark, ui.Hex("#b6a699"), ui.Hex("#92777e"))
			}
			if rain && x >= 17 && x <= 26 && y > horizon && y < horizon+4 && (x+y)%4 == 0 {
				col = a.accent.Alpha(.8)
			}
			p.Fill(ui.Rect{X: r.X + float32(x)*step + 1, Y: r.Y + float32(y)*step + 1, W: step * .77, H: step * .77}, col, .4)
		}
	}
}
