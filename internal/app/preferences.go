package app

import (
	"douyin/internal/ambience"
	"fmt"
	"github.com/egoist/mygo/ui"
	"math"
	"strings"
)

type settingsState struct {
	note, query string
	page        int
	confirm     bool
}

const (
	quickPage = iota
	themesPage
	lookPage
	homePage
	playerPage
	dmPage
	outputPage
	keysPage
	profilePage
)

var pages = []struct{ name, icon, description, keywords string }{
	{"常用设置", "settings", "常用偏好与快捷入口", "自动连播 大封面模式 窗口置顶"},
	{"主题与背景", "palette", "选中的背景同时应用到首页、搜索和播放页", "开场动画 启动动画 深色 浅色 随机 壁纸 图片 视频 强度 动效 烟霞 汇流 流光 极光 天光 流沙 颗粒 冰蓝 丝缎 丝绸 弥散 流萤 网格渐变"},
	{"界面与字体", "layers", "配色、玻璃质感与排版", "强调色 哔哩粉 哔哩蓝 玻璃 圆角 字体 等宽 磨砂 减少动画"},
	{"首页与导航", "zone", "调整首页布局和卡片内容", "天气 城市 足迹 日期 列数 推荐 关注 老片回顾 视图 封面 角标"},
	{"播放器", "play", "控制起播、续播和窗口布局", "画质 加速 倍速 音量 快进 后退 自动连播 暂停 续播 全屏 宽屏 清屏 侧栏 右栏 评论 选集"},
	{"弹幕与字幕", "dm", "调整字号、速度、显示范围与字幕位置", "透明度 颜色 阴影 字号 范围 速度 位置"},
	{"音质与输出", "volume", "播放内核、音轨和 HDR 显示", "Hi-Res FLAC 无损 mpv HDR 杜比 独占 音频 音质 系统播放器"},
	{"快捷键", "keyboard", "键盘与鼠标操作", "音量 搜索 全屏 快退 暂停 快进"},
	{"账号与数据", "folder", "登录、本地资料和偏好备份", "登录 退出 文件夹 恢复默认 清空历史 备份 导出 导入 关于 版本"},
}

func (a *app) openPrefs(page int) {
	a.present("偏好设置")
	a.settings = settingsState{page: page}
}
func (a *app) settingsView(c *ui.Context) {
	w, h := c.Size()
	width, height := min(992, w-44), min(748, h-38)
	nav := choose(width < 850, float32(170), 202)
	s := &a.settings
	ui.Row(c.Key("preferences")).Size(width, height).Radius(23).Background(a.panel).Shadow(0, 23, 68, -10, a.shade).Border(1, a.rim).Clip().AlignItems(ui.Stretch).Children(func() {
		ui.Column(c.Key("preference-nav")).Width(nav).Background(blendColor(a.panel, a.accent, choose(a.pref.Dark, .048, .039))).Padding(21, 13, 13, 13).Gap(10).Children(func() {
			ui.Row(c).Gap(7).Height(29).PaddingX(7).AlignItems(ui.Center).Children(func() {
				icon(c, "brand", 23, a.accent)
				ui.Text(c, "偏好设置").FontSize(17).FontWeight(650)
			})
			ui.Row(c).Height(34).Radius(10).Background(a.well).PaddingX(12).Gap(11).AlignItems(ui.Center).Children(func() {
				icon(c, "search", 14, a.sub)
				field := ui.TextInputBase(c.Key("filter"), &s.query).Grow(1).MinWidth(0).Placeholder("搜索设置").FontSize(12.5).Label("搜索设置")
				if field.Changed() {
					s.confirm = false
				}
				if s.query != "" {
					b := ui.ButtonBase(c.Key("clear-query")).Size(16, 22).Label("清空设置搜索").Center()
					b.Children(func() { icon(c, "close", 14, a.sub) })
					if b.Clicked() {
						s.query = ""
					}
				}
			})
			filter := strings.TrimSpace(strings.ToLower(s.query))
			match := func(i int) bool {
				v := pages[i]
				return filter == "" || strings.Contains(strings.ToLower(v.name+v.description+v.keywords), filter)
			}
			if s.page < 0 || !match(s.page) {
				s.page = -1
				for i := range pages {
					if match(i) {
						s.page = i
						break
					}
				}
			}
			ui.Scroll(c.Key("categories")).Grow(1).MinHeight(0).Children(func() {
				for i, g := range pages {
					if !match(i) {
						continue
					}
					if filter == "" && (i == 1 || i == 4 || i == 7) {
						ui.Box(c.Key(fmt.Sprint("sep", i))).Height(1).Background(a.well).Margin(7, 6)
					}
					active := s.page == i
					b := ui.ButtonBase(c.Key(i)).Height(choose(h < 661, float32(34), 41)).Gap(9).Radius(10).PaddingX(10).Justify(ui.Start).AlignItems(ui.Center).Label("设置分类 · " + g.name).FocusRing(false)
					if active {
						b.Background(a.accent.Alpha(.15))
					} else if b.Hovered() {
						b.Background(a.well)
					}
					fg := choose(active, a.blue, a.ink)
					b.Children(func() {
						ui.Box(c).Size(18, 18).Center().Children(func() { icon(c, g.icon, 16, fg) })
						ui.Text(c, g.name).FontSize(13.5).FontWeight(choose(active, 650, 450)).TextColor(fg)
					})
					if b.Clicked() {
						s.page = i
						s.confirm = false
						s.note = ""
					}
				}
			})
			if h > 610 {
				ui.Text(c, "MyBilibili   /   1.5.0").Font("Segoe UI").FontSize(11.5).TextColor(a.sub).Padding(3, 10)
			}
		})
		ui.Box(c).Width(1).Background(a.well)
		ui.Column(c.Key("preference-body")).Grow(1).MinWidth(0).AlignItems(ui.Stretch).Children(func() {
			title, desc := "没有匹配项", "换个词试试，例如“画质”或“背景”"
			if s.page >= 0 {
				title = pages[s.page].name
				desc = pages[s.page].description
			}
			ui.Row(c).Height(82).Padding(0, 21, 0, 26).Gap(10).AlignItems(ui.Center).Children(func() {
				ui.Column(c).Grow(1).Gap(3).MinWidth(0).Children(func() {
					ui.Text(c, title).FontSize(21).FontWeight(650)
					ui.Text(c, desc).FontSize(12.5).SingleLine().TextColor(a.sub)
				})
				if a.button(c, "close", "关闭设置", false) {
					a.dismiss()
				}
			})
			ui.Box(c).Height(1).Background(a.well)
			ui.Scroll(c.Key(fmt.Sprint("settings-body", s.page))).Grow(1).MinHeight(0).Children(func() {
				ui.Column(c).Padding(18, 26, 24, 26).Gap(14).AlignItems(ui.Stretch).Children(func() {
					if s.note != "" {
						ui.Text(c, s.note).FontSize(13).TextColor(a.blue).MaxLines(2)
					}
					switch s.page {
					case quickPage:
						a.quickSettings(c)
					case themesPage:
						a.themeGallery(c, width-nav)
					case lookPage:
						a.visualSettings(c)
					case homePage:
						a.homeSettings(c)
					case playerPage:
						a.watchSettings(c)
					case dmPage:
						a.danmakuSettings(c)
					case outputPage:
						a.group(c, "", func() { ui.Column(c).Padding(15, 0).Gap(15).Children(func() { a.audioMenu(c, a.watch) }) })
					case keysPage:
						a.keySettings(c)
					case profilePage:
						a.profileSettings(c)
					}
				})
			})
		})
	})
}

func (a *app) group(c *ui.Context, title string, content func()) {
	ui.Column(c.Key(title)).Gap(7).AlignItems(ui.Stretch).Children(func() {
		if title != "" {
			ui.Text(c, title).FontSize(13).FontWeight(600).TextColor(a.sub).PaddingX(3)
		}
		ui.Column(c).Padding(1, 15).Gap(1).Radius(14).Border(1, a.well).Background(a.ink.Alpha(.026)).AlignItems(ui.Stretch).Children(content)
	})
}
func (a *app) setting(c *ui.Context, label, hint string, content func()) {
	ui.Row(c.Key(label)).MinHeight(49).PaddingY(9).Gap(9).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
			ui.Text(c, label).FontSize(13.5).FontWeight(550).TextColor(a.ink)
			if hint != "" {
				ui.Text(c, hint).FontSize(11.5).TextColor(a.sub).MaxLines(2)
			}
		})
		content()
	})
}
func (a *app) flag(c *ui.Context, label string, on *bool, apply ...func()) {
	ui.Row(c.Key(label)).Height(47).Gap(8).AlignItems(ui.Center).Children(func() {
		changed := ui.Text(c, label).Grow(1).FontSize(13.5).TextColor(a.ink).Cursor(ui.CursorPointer).Clicked()
		if changed {
			*on = !*on
		}
		sw := ui.Switch(c.Key("toggle"), on).Label(label + "开关")
		if sw.Changed() || changed {
			for _, f := range apply {
				f()
			}
			a.save()
		}
	})
}
func (a *app) options(c *ui.Context, label string, opts []string, index int, set func(int)) {
	a.setting(c, label, "", func() {
		ui.Row(c.Key("segments")).Radius(10).Background(a.well).Padding(3).Gap(2).AlignItems(ui.Center).Children(func() {
			for i, v := range opts {
				b := ui.ButtonBase(c.Key(i)).Height(28).Radius(8).PaddingX(10).Center().Label(label + " · " + v).FocusRing(false)
				if i == index {
					b.Background(a.panel).Shadow(0, 2, 5, 0, a.shade)
				} else if b.Hovered() {
					b.Background(a.well)
				}
				b.Children(func() {
					ui.Text(c, v).FontSize(12.5).FontWeight(choose(i == index, 650, 450)).SingleLine().TextColor(choose(i == index, a.blue, a.sub))
				})
				if b.Clicked() {
					set(i)
					a.save()
				}
			}
		})
	})
}
func (a *app) rangeSetting(c *ui.Context, name string, v *float64, lo, hi, step float64, unit string, apply ...func()) {
	a.setting(c, name, "", func() {
		sl := ui.Slider(c.Key(name), v, lo, hi).Width(180).Step(step).Label(name)
		if sl.Changed() {
			for _, f := range apply {
				f()
			}
			if !sl.Dragging() {
				a.save()
			}
		}
		text := fmt.Sprintf("%g%s", *v, unit)
		switch unit {
		case "%":
			text = fmt.Sprintf("%.0f%%", *v*100)
		case "×":
			text = fmt.Sprintf("%g×", math.Round(*v*100)/100)
		case "px":
			text = fmt.Sprintf("%.0f px", *v)
		}
		ui.Text(c, text).Font(a.numberFont()).Width(61).TextAlign(ui.End).FontSize(12.5).TextColor(a.blue)
	})
}
func (a *app) quickSettings(c *ui.Context) {
	t := ambience.ByID(a.pref.Backdrop)
	hero := ui.ButtonBase(c.Key("theme-banner")).Height(117).Radius(16).Clip().Label("浏览全部主题").Background(a.bg).FocusRing(false)
	hero.Children(func() {
		if img := a.thumb(t); img != nil {
			fill(ui.Image(c, img)).Fit(ui.Cover)
		}
		fill(ui.Box(c)).Gradient(ui.RGBA(8, 12, 26, .82), ui.RGBA(8, 12, 26, .07), 90)
		ui.Column(c).Absolute().Left(21).Top(18).Gap(6).Children(func() {
			label := t.Name
			if a.pref.Flat {
				label = "纯色背景"
			} else if a.pref.BackdropMode == "image" {
				label = "自定义图片"
			} else if a.pref.BackdropMode == "video" {
				label = "视频壁纸"
			}
			ui.Text(c, "当前主题   /   "+choose(a.pref.Dark, "暗色", "亮色")).FontSize(12).TextColor(white.Alpha(.8))
			ui.Text(c, label).Font(a.titleFont()).FontWeight(650).FontSize(25).TextColor(white)
			ui.Text(c, "查看全部 13 款主题   →").FontSize(12.5).TextColor(white)
		})
	})
	if hero.Clicked() {
		a.settings.page = themesPage
		a.settings.query = ""
	}
	a.group(c, "快捷偏好", func() {
		a.colorMode(c)
		a.flag(c, "大封面模式", &a.pref.Quiet, func() { a.pref.Columns = 0 })
		a.flag(c, "自动连播", &a.pref.AutoNext)
		a.flag(c, "窗口置顶", &a.pref.OnTop, func() {
			if a.win != nil {
				a.win.SetAlwaysOnTop(a.pref.OnTop)
			}
		})
	})
	a.group(c, "播放", func() {
		a.setting(c, "播放内核", choose(a.pref.LegacyPlayer, "Windows 系统播放器", "libmpv  ·  D3D11  ·  WASAPI"), func() {
			if a.pill(c, "配置音视频", false) {
				a.settings.page = outputPage
				a.settings.query = ""
			}
		})
		a.flag(c, "隐藏弹幕", &a.pref.NoDM)
	})
}
func (a *app) colorMode(c *ui.Context) {
	a.options(c, "明暗模式", []string{"跟随系统", "亮色", "暗色"}, choose(a.pref.Scheme == "auto", 0, choose(a.pref.Dark, 2, 1)), func(i int) { a.setScheme([]string{"auto", "light", "dark"}[i]) })
}
func (a *app) keySettings(c *ui.Context) {
	a.group(c, "操作指南", func() {
		for _, k := range [][2]string{{"搜索", "Ctrl + K"}, {"刷新列表", "F5"}, {"播放或暂停", "Space"}, {"快退 / 快进", fmt.Sprintf("← / →    %d 秒", a.pref.SeekStep)}, {"弹幕", "B"}, {"静音", "M"}, {"网页全屏", "T"}, {"全屏", "F / 双击画面"}, {"退出或返回", "Esc / Alt + ←"}, {"调节音量", "音量图标上滚轮"}, {"预览 / 定位", "悬停或拖动进度条"}} {
			a.setting(c, k[0], "", func() { ui.Text(c, k[1]).Padding(5, 10).Radius(6).Background(a.well).TextColor(a.sub).FontSize(12.5) })
		}
	})
}
