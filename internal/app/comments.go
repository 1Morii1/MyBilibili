package app

import (
	"context"
	"douyin/internal/bili"
	"fmt"
	"github.com/egoist/mygo/ui"
	"strings"

	"unicode/utf8"
)

type replyThread struct {
	open, busy, more bool
	err              string
	page             int
	items            []bili.Comment
}
type discussion struct {
	total     int64
	sort, gen int
	guest     bool
	threads   map[int64]*replyThread
	expanded  map[int64]bool
}

func appendDistinct(dst, src []bili.Comment) []bili.Comment {
	ids := map[int64]bool{}
	for _, v := range dst {
		ids[v.RPID] = true
	}
	for _, v := range src {
		if v.RPID != 0 && ids[v.RPID] {
			continue
		}
		ids[v.RPID] = true
		dst = append(dst, v)
	}
	return dst
}
func (a *app) sortComments(p *watch, mode int) {
	p.chat = discussion{sort: mode, gen: p.chat.gen + 1}
	p.commentsBusy = false
	p.moreComments = false
	p.comments = nil
	p.nextComment = ""
	a.comments(p)
}
func (a *app) comments(p *watch) {
	if p.commentsBusy || p.AID == 0 {
		return
	}
	p.commentsBusy = true
	p.commentErr = ""
	offset, mode, generation := p.nextComment, p.chat.sort, p.chat.gen
	if mode == 0 {
		mode = 3
	}
	go func() {
		page, err := a.api.Comments(p.ctx, p.AID, offset, mode)
		a.post(func() {
			if p != a.watch || p.chat.gen != generation {
				return
			}
			p.commentsBusy = false
			if err != nil {
				p.commentErr = problem(err)
				return
			}
			before := len(p.comments)
			p.comments = appendDistinct(p.comments, page.Items)
			p.chat.total = max(p.chat.total, page.Total)
			p.chat.guest = page.GuestLimited && !a.api.LoggedIn()
			p.nextComment = page.NextOffset
			p.moreComments = len(p.comments) > before && page.HasMore && offset != page.NextOffset && page.NextOffset != ""
		})
	}()
}
func (a *app) loadReplies(p *watch, root int64, thread *replyThread) {
	if thread.busy {
		return
	}
	thread.busy = true
	thread.err = ""
	n := thread.page + 1
	go func() {
		result, e := a.api.Replies(p.ctx, p.AID, root, n)
		a.post(func() {
			if a.watch != p || p.chat.threads[root] != thread {
				return
			}
			thread.busy = false
			if e != nil {
				thread.err = problem(e)
				return
			}
			old := len(thread.items)
			if n == 1 && len(result.Items) > 0 {
				thread.items = nil
			}
			thread.items = appendDistinct(thread.items, result.Items)
			thread.page = n
			thread.more = result.HasMore && (n == 1 || len(thread.items) > old)
		})
	}()
}

type replyRow struct {
	root, child int
	footer      bool
}

func (a *app) commentPanel(c *ui.Context, p *watch, width float32) {
	chat := &p.chat
	if chat.expanded == nil {
		chat.expanded = map[int64]bool{}
	}
	if chat.threads == nil {
		chat.threads = map[int64]*replyThread{}
	}
	if width == 0 {
		w, _ := c.Size()
		width = w - 50
	}
	panel := ui.Column(c.Key("discussion")).Shrink(0).Padding(12, 14, 18, 14).AlignItems(ui.Stretch).Background(a.watchSurface()).Border(1, a.rim).Radius(13)
	if p.jumpComments || p.side == "评论" {
		panel.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollStart})
		p.jumpComments = false
		if p.side == "评论" {
			p.side = "推荐"
		}
	}
	panel.Children(func() {
		ui.Row(c.Key("order")).Height(42).PaddingX(11).AlignItems(ui.Center).Gap(4).Children(func() {
			total := max(p.Stat.Reply, chat.total, int64(len(p.comments)))
			ui.Text(c, "评论").Font(a.titleFont()).FontWeight(600).FontSize(22).TextColor(a.ink)
			ui.Text(c, count(total)).FontSize(13).TextColor(a.sub).Margin(2, 15, 0, 4)
			for i, name := range []string{"最热", "最新"} {
				active := (chat.sort == 2) == (i == 1)
				b := ui.ButtonBase(c.Key(i)).Height(26).Radius(8).PaddingX(8).Center().Label(name)
				if active {
					b.Background(a.accent.Alpha(.13))
				} else if b.Hovered() {
					b.Background(a.well)
				}
				b.Children(func() { ui.Text(c, name).FontSize(12).FontWeight(550).TextColor(choose(active, a.blue, a.sub)) })
				if b.Clicked() && !active {
					a.sortComments(p, 3-i)
				}
			}
			ui.Box(c).Grow(1)
			if a.button(c, "refresh", "刷新评论", false) {
				a.sortComments(p, chat.sort)
			}
		})
		a.commentEditor(c, p)
		rows := make([]replyRow, 0, len(p.comments)*2)
		for i := range p.comments {
			cm := &p.comments[i]
			rows = append(rows, replyRow{i, -1, false})
			thread := chat.threads[cm.RPID]
			n := min(2, len(cm.PreviewReplies))
			if thread != nil && thread.open {
				n = len(thread.items)
			}
			for j := range n {
				rows = append(rows, replyRow{i, j, false})
			}
			if cm.ReplyCount > int64(n) || len(cm.PreviewReplies) > n || thread != nil && thread.open {
				rows = append(rows, replyRow{i, -1, true})
			}
		}
		render := func(i int) {
			if i >= len(rows) {
				a.commentFooter(c, p)
				return
			}
			r := rows[i]
			cm := &p.comments[r.root]
			th := chat.threads[cm.RPID]
			if r.footer {
				ui.Row(c.Key(fmt.Sprintf("thread-btns-%d", cm.RPID))).Height(36).PaddingX(68).Gap(15).AlignItems(ui.Center).Children(func() {
					if th == nil || !th.open {
						if a.actionText(c, fmt.Sprintf("查看 %d 条回复  ›", max(cm.ReplyCount, int64(len(cm.PreviewReplies)))), a.blue) {
							if th == nil {
								th = &replyThread{items: append([]bili.Comment(nil), cm.PreviewReplies...)}
								chat.threads[cm.RPID] = th
							}
							th.open = true
							if th.page == 0 && cm.ReplyCount > int64(len(th.items)) {
								a.loadReplies(p, cm.RPID, th)
							}
						}
					} else {
						if a.actionText(c, "收起回复", a.blue) {
							th.open = false
						}
						if th.busy {
							ui.Spinner(c).Size(15, 15).TextColor(a.accent)
						} else if th.err != "" || th.more {
							if a.actionText(c, choose(th.err != "", "重试", "更多回复"), a.blue) {
								a.loadReplies(p, cm.RPID, th)
							}
						}
					}
				})
				return
			}
			if r.child >= 0 {
				if th != nil && th.open {
					cm = &th.items[r.child]
				} else {
					cm = &cm.PreviewReplies[r.child]
				}
			}
			a.commentEntry(c.Key(i), p, cm, r.child >= 0, width, p.comments[r.root].RPID)
		}
		for i := range len(rows) + 1 {
			render(i)
		}
	})
}
func (a *app) actionText(c *ui.Context, label string, col ui.Color) bool {
	btn := ui.ButtonBase(c.Key(label)).Height(24).Center().Label(label).FocusRing(false)
	btn.Children(func() { ui.Text(c, label).FontSize(12).TextColor(choose(btn.Hovered(), a.accent, col)).SingleLine() })
	return btn.Clicked()
}
func (a *app) commentFooter(c *ui.Context, p *watch) {
	ui.Column(c).Padding(16, 12).Gap(8).Center().Children(func() {
		switch {
		case p.commentsBusy:
			ui.Spinner(c).Size(20, 20).TextColor(a.accent)
		case p.commentErr != "":
			ui.Text(c, p.commentErr).MaxLines(3).TextColor(a.sub).FontSize(12)
			if a.pill(c, "重新加载评论", false) {
				a.comments(p)
			}
		case p.moreComments:
			sentinel := ui.Box(c.Key("auto-page")).Height(1).Width(20)
			if sentinel.InView() && a.dispatch != nil && !p.commentsBusy && p.commentErr == "" {
				a.comments(p)
			}
			if a.actionText(c, "加载更多", a.blue) {
				a.comments(p)
			}
		case p.chat.guest:
			if a.actionText(c, "登录查看更多评论", a.blue) {
				a.login()
			}
		case len(p.comments) == 0:
			ui.Text(c, "暂无评论").TextColor(a.sub).FontSize(13)
		default:
			ui.Text(c, "已显示全部评论").TextColor(a.sub).FontSize(11)
		}
	})
}
func (a *app) commentEntry(c *ui.Context, p *watch, cm *bili.Comment, nested bool, width float32, root int64) {
	compact := width < 330
	indent := float32(0)
	if nested {
		indent = choose(compact, float32(18), 58)
	}
	size := choose(nested, float32(12.8), 14)
	ui.Column(c).Padding(0, 11, 0, 11+indent).Children(func() {
		if !nested {
			ui.Box(c).Height(1).Background(a.well)
		}
		row := ui.Column(c).Gap(5).Padding(choose(nested, float32(7), 12), choose(nested, float32(8), 1), 7, choose(nested, float32(8), 1))
		if nested {
			row.Padding(9, 8, 10, 8)
		}
		row.Children(func() {
			sizeFace := choose(nested, float32(28), 42)
			ui.Box(c).Absolute().Left(3).Top(12).Children(func() { a.face(c, cm.Author, cm.Avatar, sizeFace) })
			ui.Column(c).Margin(0, 0, 0, sizeFace+16).Gap(7).Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
					user := ui.Text(c, cm.Author).FontSize(size - 1).TextColor(choose(cm.VIP, ui.Hex("#fb7299"), a.ink)).FontWeight(600).Shrink(1).MinWidth(0).SingleLine().Tooltip(cm.Author)
					if cm.MID > 0 && user.Cursor(ui.CursorPointer).Clicked() {
						a.goTo(route{kind: space, id: cm.MID, label: cm.Author}, true)
					}
					badge := func(text string, color ui.Color) {
						ui.Text(c, text).FontSize(10).FontWeight(600).TextColor(color).Padding(2, 4).Radius(4).Background(color.Alpha(.13))
					}
					if cm.MID > 0 && cm.MID == p.Owner.MID {
						badge("UP", a.blue)
					}
					if cm.Pinned {
						badge("置顶", a.blue)
					}
					if cm.Level > 0 && !nested {
						badge(fmt.Sprintf("LV%d", cm.Level), choose(cm.Level >= 5, ui.Hex("#f58547"), a.sub))
					}
				})
				long := utf8.RuneCountInString(cm.Content) > 95 || strings.Count(cm.Content, "\n") >= 4
				maxLines := 0
				if long && !p.chat.expanded[cm.RPID] {
					maxLines = 5
				}
				a.commentBody(c, *cm, size, maxLines)
				if long && a.actionText(c, choose(maxLines > 0, "展开全文", "收起全文"), a.blue) {
					p.chat.expanded[cm.RPID] = maxLines > 0
				}
				if len(cm.Pictures) > 0 {
					ui.Row(c.Key("pictures")).Gap(4).Wrap().Children(func() {
						for i, pic := range cm.Pictures {
							side := min(146, (width-indent-120)/3)
							b := ui.ButtonBase(c.Key(i)).Size(side, side).Clip().Radius(7).Background(a.well).Label("查看评论图片")
							b.Children(func() {
								if img := a.picture(pic.URL, 256); img != nil {
									fill(ui.Image(c, img)).Fit(ui.Cover)
								}
							})
							if b.Clicked() {
								a.openCommentImage(pic.URL)
							}
						}
					})
				}
				ui.Row(c).Gap(6).AlignItems(ui.Center).Height(21).Children(func() {
					text := cm.Location
					if !cm.Created.IsZero() {
						text = strings.TrimSpace(cm.Created.Format("2006-01-02 15:04") + "  " + text)
					}
					ui.Text(c, text).FontSize(11).TextColor(a.sub).SingleLine().MinWidth(0).Shrink(1).Margin(0, 12)
					like := ui.ButtonBase(c.Key("like")).AlignItems(ui.Center).Height(21).Gap(4).Label(choose(cm.Liked, "取消点赞评论", "点赞评论"))
					col := choose(cm.Liked || like.Hovered(), a.blue, a.sub)
					like.Children(func() { icon(c, "thumb", 14, col); ui.Text(c, count(cm.Likes)).FontSize(11.5).TextColor(col) })
					if like.Clicked() {
						if !a.api.LoggedIn() {
							a.login()
							return
						}
						liked, id := !cm.Liked, cm.RPID
						a.change(func(ctx context.Context) error { return a.api.LikeComment(ctx, p.AID, id, liked) }, func() { p.setLiked(id, liked) })
					}
					if a.actionText(c, "回复", a.sub) {
						p.reply.target = cm.Author
						p.reply.root = root
						p.reply.parent = cm.RPID
						p.reply.focus = true
						p.jumpComments = true
						c.After(0)
					}
				})
			})
		})
	})
}
func (p *watch) setLiked(id int64, liked bool) {
	update := func(c *bili.Comment) {
		if c.RPID == id && c.Liked != liked {
			c.Liked = liked
			c.Likes = max(0, c.Likes+choose(liked, int64(1), -1))
		}
	}
	for i := range p.comments {
		c := &p.comments[i]
		update(c)
		for j := range c.PreviewReplies {
			update(&c.PreviewReplies[j])
		}
	}
	for _, th := range p.chat.threads {
		for i := range th.items {
			update(&th.items[i])
		}
	}
}
func (a *app) commentBody(c *ui.Context, cm bili.Comment, size float32, limit int) {
	if len(cm.Segments) == 0 && cm.ReplyTo == "" {
		ui.Text(c, cm.Content).FontSize(size).LineHeight(1.55).TextColor(a.ink).MaxLines(limit).Selectable()
		return
	}
	var spans []ui.Span
	pos := 0
	images := map[int]*ui.Bitmap{}
	add := func(text string, col ui.Color) {
		spans = append(spans, ui.Span{Text: text, Color: col})
		pos += utf8.RuneCountInString(text)
	}
	if cm.ReplyTo != "" {
		add("回复 @"+cm.ReplyTo+"  ", a.blue)
	}
	if len(cm.Segments) == 0 {
		add(cm.Content, a.ink)
	}
	for _, s := range cm.Segments {
		if s.Kind == bili.SegmentEmote && s.URL != "" {
			if bmp := a.picture(s.URL, 80); bmp != nil {
				images[pos] = bmp
				pos++
				d := size * choose(s.Size == 2, float32(2.1), 1.35)
				spans = append(spans, ui.Span{Text: "\uFFFC", ObjectWidth: d, ObjectHeight: d, ObjectDescent: size * .3})
				continue
			}
		}
		add(s.Text, choose(s.Kind == bili.SegmentText || s.Kind == bili.SegmentEmote, a.ink, a.blue))
	}
	ui.RichText(c, spans...).FontSize(size).TextColor(a.ink).LineHeight(1.55).MaxLines(limit).Selectable().Label(cm.Content).DrawObjects(func(g *ui.Painter, i int, r ui.Rect) {
		if bmp := images[i]; bmp != nil {
			g.Image(bmp, r, ui.Contain)
		}
	})
}

func (a *app) showCommentPicture(c *ui.Context) {
	w, h := c.Size()
	ui.Box(c).Size(min(w-72, 960), min(h-80, 750)).Center().Radius(18).Background(ui.Hex("#101014")).Clip().Children(func() {
		if bmp := a.commentImage; bmp != nil {
			fill(ui.Image(c, bmp)).Fit(ui.Contain)
		} else {
			ui.Text(c, a.status).TextColor(white)
		}
		b := ui.ButtonBase(c.Key("close-picture")).Absolute().Top(12).Right(12).Center().Radius(18).Size(36, 36).Background(ui.RGBA(0, 0, 0, .6)).Label("关闭图片")
		b.Children(func() { icon(c, "close", 18, white) })
		if b.Clicked() {
			a.dismiss()
		}
	})
}

func (a *app) openCommentImage(url string) {
	ctx := a.present("评论图片")
	a.status = "正在载入图片…"
	go func() {
		data, e := a.api.FetchImage(ctx, url)
		var bmp *ui.Bitmap
		if e == nil {
			bmp, e = ui.DecodeBitmapScaled(data, 2048)
		}
		if ctx.Err() != nil {
			return
		}
		a.post(func() {
			if ctx.Err() != nil {
				return
			}
			if e != nil {
				a.status = "图片暂时无法加载"
				return
			}
			a.commentImage = bmp
		})
	}()
}
