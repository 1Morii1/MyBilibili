package app

import (
	"douyin/internal/ambience"
	"encoding/json"
	"fmt"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"os"
	"path/filepath"
	"slices"
	"time"
)

func (a *app) themeGallery(c *ui.Context, width float32) {
	p := &a.pref
	a.colorMode(c)
	modes := []string{"fixed", "random", "image", "video", "off"}
	mode := choose(p.Flat, "off", p.BackdropMode)
	a.options(c, "背景模式", []string{"固定", "随机", "图片", "视频壁纸", "关闭"}, max(0, slices.Index(modes, mode)), func(i int) {
		next := modes[i]
		if next == "image" || next == "video" {
			a.pickBackground(next)
			return
		}
		a.scene.close()
		p.BackdropMode = next
		p.Flat = next == "off"
		a.settings.note = ""
		if next == "random" {
			a.shuffleTheme()
		}
	})
	if mode == "image" || mode == "video" {
		a.setting(c, filepath.Base(choose(mode == "image", p.ImageFile, p.VideoFile)), "从本机读取，原文件需要保留", func() {
			if a.pill(c, "更换文件", false) {
				a.pickBackground(mode)
			}
		})
	}
	ui.Row(c.Key("gallery-top")).AlignItems(ui.Center).Children(func() {
		ui.Text(c, "内置主题  ·  13").FontSize(14).FontWeight(650)
		ui.Box(c).Grow(1)
		if mode == "random" {
			ui.Text(c, "右键缩略图设置随机范围").FontSize(11.5).TextColor(a.sub)
		}
		if a.pill(c, "换一款", false) {
			a.shuffleTheme()
			if mode != "random" {
				a.chooseTheme(p.Backdrop)
			} else {
				a.save()
			}
		}
	})
	cols := choose(width >= 690, 5, 4)
	for i := 0; i < len(ambience.All); i += cols {
		ui.Row(c.Key(i)).Gap(10).Children(func() {
			for j := range cols {
				if i+j >= len(ambience.All) {
					ui.Box(c).Basis(0).Grow(1)
					continue
				}
				t := ambience.All[i+j]
				selected := t.ID == p.Backdrop && (mode == "fixed" || mode == "random")
				skip := mode == "random" && a.excluded(t.ID)
				b := ui.ButtonBase(c.Key(t.ID)).Column().Grow(1).Basis(0).MinWidth(0).AlignItems(ui.Stretch).Gap(6).Label("使用主题 · " + t.Name).FocusRing(false)
				b.Children(func() {
					photo := ui.Box(c).Height(choose(width >= 690, float32(70), 58)).Radius(11).Clip().Background(a.well)
					photo.Children(func() {
						if img := a.thumb(t); img != nil {
							fill(ui.Image(c, img)).Fit(ui.Cover)
						}
						if skip {
							fill(ui.Box(c)).Background(a.panel.Alpha(.72)).Center().Children(func() { icon(c, "close", 18, a.sub) })
						}
						if selected {
							ui.Box(c).Absolute().Top(6).Right(6).Size(20, 20).Center().Radius(10).Background(a.accent).Children(func() { icon(c, "check", 13, white) })
						}
						fill(ui.Box(c)).Radius(11).Border(choose(selected, float32(2), 1), choose(selected || b.Hovered(), a.accent, a.well)).PassThrough()
					})
					ui.Text(c, t.Name).FontSize(12.5).FontWeight(choose(selected, 650, 450)).TextColor(choose(selected, a.blue, a.ink)).TextAlign(ui.Center)
				})
				if b.Clicked() {
					a.settings.note = ""
					if mode == "random" {
						p.Backdrop = t.ID
						p.RandomExclude = slices.DeleteFunc(p.RandomExclude, func(id string) bool { return id == t.ID })
						a.save()
					} else {
						a.chooseTheme(t.ID)
					}
				}
				if b.RightClicked() && mode == "random" {
					if skip {
						p.RandomExclude = slices.DeleteFunc(p.RandomExclude, func(id string) bool { return id == t.ID })
					} else if len(p.RandomExclude) < len(ambience.All)-1 {
						p.RandomExclude = append(p.RandomExclude, t.ID)
						if p.Backdrop == t.ID {
							a.shuffleTheme()
						}
					}
					a.save()
				}
			}
		})
	}
	a.group(c, "背景效果", func() {
		a.rangeSetting(c, "显示强度", &p.Intensity, 0, 1, .05, "%")
		a.setting(c, "开场动画", "启动时播放，按键或点击可跳过", func() {
			on := !p.SkipIntro
			if a.pill(c, "预览开场", false) {
				if p.Reduced || c.Preferences().ReduceMotion {
					a.settings.note = "关闭减少动画后可以预览开场"
				} else if a.watch != nil || !a.current.front() {
					a.settings.note = "请从首页预览开场动画"
				} else {
					a.dismiss()
					a.startIntro()
				}
			}
			if ui.Switch(c.Key("intro"), &on).Label("开场动画开关").Changed() {
				p.SkipIntro = !on
				a.save()
			}
		})
		a.flag(c, "动态背景", &p.Motion)
		if mode == "image" {
			a.rangeSetting(c, "图片模糊", &p.Blur, 0, 32, 1, "px")
		}
		if mode != "image" && mode != "off" {
			a.rangeSetting(c, "流动速度", &p.Rate, .25, 2, .25, "×", func() {
				if a.scene.video != nil {
					a.scene.video.SetRate(p.Rate)
				}
			})
		}
	})
	ui.Text(c, "视频播放期间背景暂停。随机模式每次启动换一款，左键可以立即试用。").TextColor(a.sub).FontSize(12)
}
func (a *app) visualSettings(c *ui.Context) {
	p := &a.pref
	a.group(c, "色彩与材质", func() {
		a.colorMode(c)
		accent := []string{"", "blue", "pink", "wallpaper"}
		a.options(c, "强调色", []string{"经典", "哔哩蓝", "哔哩粉", "随主题"}, max(0, slices.Index(accent, p.Accent)), func(i int) { p.Accent = accent[i] })
		styles := []string{"", "clear", "prism", "flat"}
		a.options(c, "界面质感", []string{"柔和磨砂", "极清", "棱镜", "平面"}, max(0, slices.Index(styles, p.Material)), func(i int) { p.Material = styles[i] })
		a.options(c, "卡片圆角", []string{"直角", "小", "标准", "大"}, max(0, slices.Index([]int{0, 6, 12, 18}, p.Radius)), func(i int) { p.Radius = []int{0, 6, 12, 18}[i] })
		a.flag(c, "减少动画", &p.Reduced)
	})
	a.group(c, "字体", func() {
		a.options(c, "标题字体", []string{"宋体", "黑体"}, choose(p.Sans, 1, 0), func(i int) { p.Sans = i == 1 })
		a.flag(c, "数字跟随正文字体", &p.NoNumbers)
	})
	a.material(ui.Row(c).Height(87).PaddingX(20).Gap(16).AlignItems(ui.Center), 14).Children(func() {
		icon(c, "brand", 32, a.accent)
		ui.Column(c).Gap(5).Children(func() {
			ui.Text(c, "我的哔哩哔哩").Font(a.titleFont()).FontSize(19)
			ui.Text(c, "2026   /   1080P   /   24:36").Font(a.numberFont()).FontSize(13).TextColor(a.sub)
		})
	})
}
func (a *app) homeSettings(c *ui.Context) {
	p := &a.pref
	a.group(c, "首页布局", func() {
		tabs := []string{home, hot, updates, classic}
		a.options(c, "启动分栏", tabs, max(0, slices.Index(tabs, p.FirstTab)), func(i int) { p.FirstTab = tabs[i] })
		a.options(c, "每行视频", []string{"自动", "4 列", "5 列", "6 列"}, max(0, slices.Index([]int{0, 4, 5, 6}, p.Columns)), func(i int) { p.Columns = []int{0, 4, 5, 6}[i]; p.Quiet = false })
		widths := []string{"", "compact", "fluid"}
		a.options(c, "内容宽度", []string{"标准", "紧凑", "自适应"}, max(0, slices.Index(widths, p.HomeWidth)), func(i int) { p.HomeWidth = widths[i] })
		a.flag(c, "点击当前分栏换一批", &p.RefreshTab)
		a.flag(c, "隐藏换一批按钮", &p.HideRefresh)
		a.flag(c, "隐藏日期栏", &p.HideDate)
		a.setting(c, "老片回顾来源", "至少保留一项", func() { ui.Row(c).Gap(4).Children(func() { a.classicSource(c) }) })
	})
	a.group(c, "足迹和天气", func() {
		a.flag(c, "隐藏足迹", &p.HideStats)
		a.flag(c, "隐藏天气", &p.HideWeather)
		a.setting(c, "天气城市", "按城市名或区县名选择", func() {
			if a.pill(c, choose(p.City != "", p.City, "南京")+"   ›", false) {
				a.dashboard.climate.query = ""
				a.present("更换城市")
			}
		})
		a.flag(c, "关闭未读角标", &p.NoBadges)
	})
	a.group(c, "视频卡片", func() {
		a.flag(c, "隐藏推荐理由", &p.HideReason)
		a.flag(c, "隐藏时长", &p.HideDuration)
		a.flag(c, "隐藏 UP 主", &p.HideOwner)
		a.flag(c, "隐藏播放量", &p.HideViews)
		a.flag(c, "隐藏发布时间", &p.HideDateOnCard)
	})
}
func (a *app) watchSettings(c *ui.Context) {
	p := &a.pref
	a.group(c, "播放行为", func() {
		a.flag(c, "自动连播", &p.AutoNext)
		a.flag(c, "打开后先暂停", &p.StartPaused)
		a.flag(c, "libmpv 多线程加速", &p.Accelerate, func() {
			if v := a.watch; v != nil && v.vp != nil && v.vp.mp != nil && v.pb.DASH != nil {
				a.stream(v, v.pb.Quality, v.vp.live.Position())
			}
		})
		a.flag(c, "打开后进入全屏", &p.StartFullscreen)
		a.flag(c, "总是从头播放", &p.NoResume)
		a.flag(c, "窗口失去焦点时暂停", &p.PauseBlur)
		a.options(c, "快退与快进", []string{"5 秒", "10 秒", "15 秒", "30 秒"}, max(0, slices.Index([]int{5, 10, 15, 30}, p.SeekStep)), func(i int) { p.SeekStep = []int{5, 10, 15, 30}[i] })
		a.rangeSetting(c, "音量", &p.Volume, 0, 1, .01, "%", func() {
			if a.watch != nil {
				a.sound(a.watch)
			}
		})
		a.options(c, "默认倍速", []string{"0.5×", "0.75×", "1×", "1.25×", "1.5×", "1.75×", "2×"}, slices.Index([]float64{.5, .75, 1, 1.25, 1.5, 1.75, 2}, p.Speed), func(i int) { a.setRate([]float64{.5, .75, 1, 1.25, 1.5, 1.75, 2}[i]) })
	})
	a.group(c, "观看布局", func() {
		a.options(c, "布局", []string{"经典宽屏", "沉浸"}, choose(p.Immersive, 1, 0), func(i int) { p.Immersive = i == 1 })
		a.options(c, "侧栏宽度", []string{"自动", "300", "360", "420", "510"}, max(0, slices.Index([]int{0, 300, 360, 420, 510}, p.SideWidth)), func(i int) { p.SideWidth = []int{0, 300, 360, 420, 510}[i] })
		sides := []string{"", "推荐", "选集", "评论"}
		a.options(c, "播放页默认定位", []string{"智能", "推荐", "选集", "评论"}, max(0, slices.Index(sides, p.FirstPanel)), func(i int) { p.FirstPanel = sides[i] })
		a.flag(c, "播放器使用直角", &p.SquareVideo)
	})
}
func (a *app) danmakuSettings(c *ui.Context) {
	p := &a.pref
	a.group(c, "弹幕", func() {
		a.flag(c, "隐藏弹幕", &p.NoDM)
		a.rangeSetting(c, "字号", &p.DanmakuScale, .6, 1.8, .1, "%")
		a.rangeSetting(c, "不透明度", &p.DanmakuAlpha, .1, 1, .05, "%")
		a.rangeSetting(c, "显示区域", &p.DanmakuArea, .15, 1, .05, "%")
		a.rangeSetting(c, "飞行速度", &p.DanmakuSpeed, .5, 2, .1, "×")
		a.flag(c, "统一白色弹幕", &p.HideColor)
		a.flag(c, "关闭文字描边", &p.NoShadow)
	})
	a.group(c, "字幕", func() {
		a.rangeSetting(c, "字幕字号", &p.SubtitleScale, .6, 1.8, .1, "%")
		a.rangeSetting(c, "距画面底部", &p.SubtitleBottom, 8, 120, 4, "px")
	})
	ui.Box(c).Height(93).Background(ui.Hex("#121520")).Clip().Radius(13).Children(func() {
		ui.Text(c, "一条友好的弹幕").Absolute().Left(27).Top(9).FontSize(float32(18 * p.DanmakuScale)).TextColor(choose(p.HideColor, white, a.accent).Alpha(float32(p.DanmakuAlpha)))
		ui.Text(c, "字幕预览").Absolute().Left(0).Right(0).Bottom(9).TextAlign(ui.Center).FontSize(float32(20 * p.SubtitleScale)).TextColor(white)
	})
}
func (a *app) profileSettings(c *ui.Context) {
	logged := a.api.LoggedIn()
	user := "未登录"
	if logged {
		user = a.api.CurrentAccount().Name
	}
	a.group(c, "哔哩哔哩", func() {
		a.setting(c, user, "账号会话保存在本机", func() {
			if a.pill(c, choose(logged, "账号管理", "扫码登录"), true) {
				if logged {
					a.present("我的账号")
				} else {
					a.login()
				}
			}
		})
		a.setting(c, "足迹同步", "每条云端历史最多估算 20 分钟", func() {
			if a.pill(c, "同步历史", false) {
				a.syncStats(true)
			}
		})
	})
	a.group(c, "本地数据", func() {
		a.setting(c, "数据文件夹", "含账号登录信息，请勿分享", func() {
			if a.pill(c, "打开目录", false) {
				go mygo.Shell.OpenPath(filepath.Dir(a.config))
			}
		})
		a.setting(c, "偏好备份", "只备份界面与播放偏好，不包含账号或观看记录", func() {
			if a.pill(c, "备份", false) {
				a.backupSettings(false)
			}
			if a.pill(c, "还原", false) {
				a.backupSettings(true)
			}
		})
		a.setting(c, "恢复默认设置", "保留登录状态、足迹和历史记录", func() {
			if a.pill(c, choose(a.settings.confirm, "确认恢复", "恢复默认"), false) {
				if a.settings.confirm {
					a.applyPreferences(defaultPreferences())
					a.settings.confirm = false
					a.settings.note = "已恢复默认设置"
				} else {
					a.settings.confirm = true
				}
			}
		})
	})
	ui.Text(c, "MyBilibili  1.3.0    ·    Windows x64").FontSize(13).FontWeight(600)
	ui.Text(c, "基于 MyDouyin 与 MARGIN。播放内核为 libmpv 和 Windows Media Foundation。").MaxLines(3).FontSize(12).TextColor(a.sub)
}
func (a *app) applyPreferences(p preferences) {
	p.History = a.pref.History
	a.scene.close()
	a.pref = p
	a.setScheme(choose(p.Scheme == "auto", "auto", choose(p.Dark, "dark", "light")))
	if a.win != nil {
		a.win.SetAlwaysOnTop(p.OnTop)
	}
	if a.watch != nil {
		a.sound(a.watch)
		a.setRate(p.Speed)
	}
	a.save()
}
func (a *app) backupSettings(restore bool) {
	file := filepath.Join(filepath.Dir(a.config), "preferences-backup.json")
	if restore {
		data, e := os.ReadFile(file)
		p := defaultPreferences()
		if e != nil || json.Unmarshal(data, &p) != nil || p.Volume < 0 || p.Volume > 1 || p.Speed < .5 || p.Speed > 2 || p.DanmakuSpeed <= 0 || p.DanmakuScale <= 0 {
			a.settings.note = "没有找到可用的偏好备份"
			return
		}
		a.applyPreferences(p)
		a.settings.note = "已还原上一次备份"
		return
	}
	p := a.pref
	p.History = nil
	data, e := json.MarshalIndent(p, "", "  ")
	if e == nil {
		e = os.WriteFile(file+".tmp", data, 0600)
	}
	if e == nil {
		e = os.Rename(file+".tmp", file)
	}
	if e != nil {
		a.settings.note = "无法写入偏好备份"
		return
	}
	a.settings.note = fmt.Sprintf("已于 %s 备份到 data / preferences-backup.json", time.Now().Format("15:04"))
}
