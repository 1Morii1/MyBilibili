package app

import (
	"context"
	"douyin/internal/bili"
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/skip2/go-qrcode"
	"time"
)

func (a *app) dismiss() {
	if a.modalCancel != nil {
		a.modalCancel()
		a.modalCancel = nil
	}
	if p := a.watch; p != nil && p.vp != nil && p.vp.host != nil {
		p.vp.host.Exclude(0, 0, 0, 0)
	}
	if a.modal == "偏好设置" {
		a.save()
	}
	a.commentImage = nil
	a.inbox = nil
	a.modal = ""
	a.qr = nil
	a.status = ""
	a.folders = nil
}
func (a *app) present(name string) context.Context {
	a.dismiss()
	ctx, cancel := context.WithCancel(a.ctx)
	if a.watch != nil {
		a.watch.closeBar()
	}
	a.modal = name
	a.modalCancel = cancel
	return ctx
}
func (a *app) login() {
	ctx := a.present("扫码登录")
	a.status = "二维码加载中…"
	go func() {
		update := func(msg string) {
			a.post(func() {
				if ctx.Err() == nil {
					a.status = msg
				}
			})
		}
		q, err := a.api.QRGenerate(ctx)
		if err != nil {
			update(problem(err))
			return
		}
		data, err := qrcode.Encode(q.URL, qrcode.Medium, 420)
		if err != nil {
			update("二维码生成失败")
			return
		}
		img, err := ui.DecodeBitmap(data)
		if err != nil {
			update("二维码加载失败")
			return
		}
		a.post(func() {
			if ctx.Err() == nil {
				a.qr = img
				a.status = "请用哔哩哔哩客户端扫码"
			}
		})
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				r, err := a.api.QRPoll(ctx, q.Key)
				if err != nil {
					update(problem(err))
					return
				}
				switch r.Status {
				case bili.QRScanned:
					update("已扫码，请在手机上确认")
				case bili.QRExpired:
					update("二维码已过期，请刷新")
					return
				case bili.QRSuccess:
					a.post(func() {
						if ctx.Err() != nil {
							return
						}
						a.dismiss()
						a.forgetPeople()
						a.recommend = &bili.HomeSession{}
						a.hidden = nil
						a.notify("登录成功")
						if a.watch == nil {
							a.reload()
						}
					})
					return
				}
			}
		}
	}()
}
func (a *app) folderDialog(save bool) {
	if !a.api.LoggedIn() {
		a.login()
		return
	}
	var aid int64
	if save {
		if a.watch == nil || a.watch.AID == 0 {
			return
		}
		aid = a.watch.AID
	}
	ctx := a.present(choose(save, "收藏到", "我的收藏"))
	a.status = "正在读取收藏夹…"
	go func() {
		fs, e := a.api.FavFolders(ctx, aid)
		a.post(func() {
			if ctx.Err() != nil {
				return
			}
			a.status = ""
			if e != nil {
				a.status = problem(e)
			} else if len(fs) == 0 {
				a.status = "暂无收藏夹"
			}
			a.folders = fs
		})
	}()
}
func (a *app) change(fn func(context.Context) error, done func()) {
	if a.busy {
		return
	}
	a.busy = true
	go func() {
		ctx, cancel := context.WithTimeout(a.ctx, 15*time.Second)
		defer cancel()
		err := fn(ctx)
		a.post(func() {
			a.busy = false
			if err != nil {
				a.notify(problem(err))
				return
			}
			done()
		})
	}()
}
func (a *app) interact(p *watch, action string) {
	if !a.api.LoggedIn() {
		a.login()
		return
	}
	if p.BVID == "" {
		a.notify("当前视频不支持此操作")
		return
	}
	switch action {
	case "赞":
		target := !p.rel.Liked
		a.change(func(ctx context.Context) error { return a.api.LikeVideo(ctx, p.BVID, target) }, func() {
			p.rel.Liked = target
			p.Stat.Like = max(0, p.Stat.Like+choose(target, int64(1), -1))
			a.notify(choose(target, "已点赞", "已取消点赞"))
		})
	case "投币":
		a.change(func(ctx context.Context) error { return a.api.CoinVideo(ctx, p.BVID, 1, false) }, func() { p.rel.Coins++; p.Stat.Coin++; a.notify("已投 1 枚硬币") })
	case later:
		remove := a.current.kind == later
		a.change(func(ctx context.Context) error {
			if remove {
				return a.api.RemoveWatchLater(ctx, p.AID)
			}
			return a.api.AddWatchLater(ctx, p.BVID)
		}, func() {
			a.notify(choose(remove, "已从稍后再看移除", "已加入稍后再看"))
			if remove && a.current.kind == later {
				for i, v := range a.current.items {
					if v.BVID == p.BVID {
						a.current.items = append(a.current.items[:i], a.current.items[i+1:]...)
						break
					}
				}
			}
		})
	}
}
func (a *app) chooseFolder(p *watch, f bili.FavFolder) {
	if a.modal == "我的收藏" {
		a.goTo(route{kind: fav, id: f.ID, label: f.Title}, true)
		return
	}
	if p == nil {
		return
	}
	var add, del []int64
	kept := false
	for _, other := range a.folders {
		if other.ID != f.ID && other.Contains {
			kept = true
		}
	}
	if f.Contains {
		del = []int64{f.ID}
	} else {
		add = []int64{f.ID}
	}
	a.dismiss()
	a.change(func(ctx context.Context) error { return a.api.FavoriteVideo(ctx, p.AID, add, del) }, func() {
		p.rel.Favorited = kept || !f.Contains
		a.notify(choose(f.Contains, "已移出收藏夹", "已收藏"))
	})
}
func (a *app) dialog(c *ui.Context) {
	p := a.watch
	open := true
	ui.DialogBase(c.Key("dialog"), &open, func(back, panel ui.Element) {
		back.Background(ui.RGBA(8, 14, 27, .34))
		panel.Label(a.modal)
		if p != nil && p.vp != nil && p.vp.host != nil {
			host := p.vp.host
			panel.Draw(func(_ *ui.Painter, r ui.Rect) {
				if a.modal != "" {
					host.Exclude(r.X, r.Y, r.W, r.H)
				}
			})
		}
		if a.modal == "偏好设置" {
			a.settingsView(c)
			return
		}
		if a.modal == "评论图片" {
			a.showCommentPicture(c)
			return
		}
		if a.modal == "消息中心" && a.inbox != nil {
			a.inboxView(c, a.inbox)
			return
		}
		if a.modal == "全部关注" {
			a.peopleDialog(c)
			return
		}
		_, height := c.Size()
		gap := float32(15)
		if a.modal == "音质与输出" {
			gap = choose(height < 720, float32(7), 11)
		}
		ui.Column(c.Key("sheet")).ZIndex(1).Width(388).Padding(20, 24, 24, 24).Radius(23).Shadow(0, 16, 40, -8, a.shade).Background(a.panel).Gap(gap).AlignItems(ui.Stretch).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Children(func() {
				ui.Text(c, a.modal).FontSize(19).FontWeight(650).TextColor(a.ink)
				ui.Box(c).Grow(1)
				if a.button(c, "close", "关闭", false) {
					a.dismiss()
				}
			})
			if a.modal == "扫码登录" {
				ui.Box(c).Height(212).Center().Children(func() {
					if a.qr != nil {
						ui.Image(c, a.qr).Size(212, 212).Fit(ui.Contain).Radius(10)
					} else {
						icon(c, "brand", 42, a.accent)
					}
				})
			}
			if a.status != "" {
				ui.Text(c, a.status).TextColor(a.sub).FontSize(14).TextAlign(ui.Center)
			}
			switch a.modal {
			case "扫码登录":
				if a.pill(c, "刷新二维码", false) {
					a.login()
				}
			case "推荐反馈":
				a.feedbackDialog(c)
			case "更换城市":
				a.cityChooser(c)
			case "分区":
				ui.Row(c).Wrap().Gap(8).Children(func() {
					for _, p := range bili.HomePartitions {
						if a.pill(c, p.Name, false) {
							if p.ID == 0 {
								a.goTo(route{kind: home}, false)
							} else {
								a.goTo(route{kind: region, id: int64(p.ID), label: p.Name}, true)
							}
						}
					}
				})
			case "更多导航":
				if a.pill(c, "分区", false) {
					a.present("分区")
				}
				if a.pill(c, "直播", false) {
					a.goTo(route{kind: livePage}, true)
				}
				if a.pill(c, "大会员", false) {
					a.present("大会员")
				}
				if a.pill(c, "消息中心", false) {
					a.openInbox("回复我的", 0, "")
				}
				if a.pill(c, "关注动态", false) {
					a.goTo(route{kind: updates}, true)
				}
				if a.pill(c, "创作中心", false) {
					a.openStudio()
				}
			case "大会员", "创作中心":
				a.accountTools(c)
			case "我的账号":
				ac := a.api.CurrentAccount()
				ui.Text(c, fmt.Sprintf("%s   ·   Lv.%d", ac.Name, ac.Level)).FontSize(16)
				if a.pill(c, "我的关注", false) {
					a.allPeople()
				}
				if a.pill(c, "我的空间", true) {
					a.goTo(route{kind: space, id: ac.MID, label: ac.Name}, true)
				}
				if a.pill(c, "退出登录", false) {
					a.present("退出登录")
				}
			case "退出登录":
				ui.Text(c, "确认在本机退出 B 站账号？")
				if a.pill(c, "确认退出", true) {
					a.dismiss()
					a.change(a.api.Logout, func() {
						a.forgetPeople()
						a.recommend = &bili.HomeSession{}
						a.hidden = nil
						a.goTo(route{kind: home}, false)
						a.notify("已退出登录")
					})
				}
			case "清空本地历史":
				ui.Text(c, "将删除本机续播记录，保留 B 站云端历史。")
				if a.pill(c, "确认清空", true) {
					a.pref.History = nil
					a.save()
					a.reload()
				}
			case "投币":
				ui.Text(c, "为当前视频投 1 枚硬币？")
				if a.pill(c, "确认投币", true) {
					a.dismiss()
					a.interact(p, "投币")
				}
			case "我的收藏", "收藏到":
				if len(a.folders) > 0 {
					ui.Scroll(c.Key("folders")).Height(min(320, float32(len(a.folders))*51)).Children(func() {
						for _, f := range a.folders {
							b := ui.ButtonBase(c.Key(f.ID)).Height(47).Radius(12).PaddingX(11).Gap(12).AlignItems(ui.Center).Label(f.Title)
							if b.Hovered() || f.Contains {
								b.Background(a.well)
							}
							b.Children(func() {
								icon(c, choose(f.Contains, "check", "folder"), 22, a.blue)
								ui.Text(c, f.Title).SingleLine().Grow(1).MinWidth(0)
								ui.Text(c, fmt.Sprint(f.Count)).TextColor(a.sub)
							})
							if b.Clicked() {
								a.chooseFolder(p, f)
							}
						}
					})
				}
			case "音质与输出":
				a.audioMenu(c, p)
			case "清晰度":
				if p == nil {
					return
				}
				ui.Row(c).Wrap().Gap(8).Children(func() {
					if a.pill(c, "自动", false) {
						a.selectQuality(p, 0)
					}
					for _, q := range p.pb.AcceptQualities {
						label := q.Label
						if q.QN == 125 {
							label = "HDR"
						} else if q.QN == 126 {
							label = "杜比视界 · 兼容"
						}
						if label == "" {
							label = bili.QualityLabel(q.QN)
						}
						if q.NeedVIP {
							label += " · 大会员"
						} else if q.NeedLogin {
							label += " · 登录"
						}
						if a.pill(c, label, p.pb.Quality == q.QN) {
							if q.NeedLogin {
								a.login()
							} else if q.NeedVIP {
								a.notify("需要大会员权限")
							} else {
								a.selectQuality(p, q.QN)
							}
						}
					}
				})
			case "倍速":
				ui.Row(c).Wrap().Gap(9).Children(func() {
					for _, speed := range []float64{.5, .75, 1, 1.25, 1.5, 1.75, 2} {
						if a.pill(c, fmt.Sprintf("%g×", speed), a.pref.Speed == speed) {
							a.pref.Speed = speed
							if p != nil && p.vp != nil {
								p.vp.live.SetSpeed(speed)
							}
							a.save()
							a.dismiss()
						}
					}
				})
			case "字幕":
				if p == nil {
					return
				}
				if a.pill(c, "关闭字幕", p.sub < 0) {
					p.sub = -1
					p.subs = nil
					a.dismiss()
				}
				ui.Scroll(c.Key("tracks")).Height(min(260, float32(len(p.info.Subtitles))*38)).Children(func() {
					for i, s := range p.info.Subtitles {
						if a.pill(c, s.Label, p.sub == i) {
							a.dismiss()
							p.sub = i
							p.subs = nil
							go func() {
								subs, err := a.api.FetchSubtitle(p.ctx, s.URL)
								a.post(func() {
									if a.watch != p || p.sub != i {
										return
									}
									if err != nil {
										p.sub = -1
										a.notify(problem(err))
									} else {
										p.subs = subs
									}
								})
							}()
						}
					}
				})
			}
		})
	})
	if !open {
		a.dismiss()
	}
}
func (a *app) selectQuality(p *watch, qn int) {
	a.dismiss()
	at := time.Duration(0)
	if p.vp != nil {
		at = p.vp.live.Position()
	}
	a.stream(p, qn, at)
}
