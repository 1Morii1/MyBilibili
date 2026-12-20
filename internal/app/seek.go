package app

import (
	"douyin/internal/bili"
	"github.com/egoist/mygo/ui"
	"time"
)

func (a *app) progressBar(c *ui.Context, p *watch, at, duration time.Duration, z float32) {
	b := ui.Box(c.Key("progress")).Height(18*z).Margin(0, 12*z).Cursor(ui.CursorPointer).Label("播放进度")
	w := b.Bounds().W
	fraction := func(x float32) float32 { return max(0, min(1, x/max(w, 1))) }
	b.HandleInput(func(e ui.InputEvent) bool {
		switch {
		case e.Kind == ui.InputPointerDown && e.Button == 0 && duration > 0:
			p.bar.dragging = true
			p.bar.fraction = fraction(e.X)
			return true
		case e.Kind == ui.InputPointerMove && p.bar.dragging:
			p.bar.fraction = fraction(e.X)
			return true
		case e.Kind == ui.InputPointerUp && p.bar.dragging:
			p.bar.dragging = false
			if !e.Canceled {
				p.seek(time.Duration(float64(duration) * float64(fraction(e.X))))
			}
			return true
		}
		return false
	})
	frac := float32(0)
	if duration > 0 {
		frac = min(1, max(0, float32(at)/float32(duration)))
	}
	px, _, hover := b.PointerPosition()
	pointer := fraction(px)
	if p.bar.dragging {
		frac = p.bar.fraction
		pointer = frac
	}
	hot := hover || p.bar.dragging
	b.Draw(func(g *ui.Painter, r ui.Rect) {
		h := choose(hot, float32(5), 3) * z
		y := r.Y + (r.H-h)/2
		g.Fill(ui.Rect{X: r.X - 1, Y: y - 1, W: r.W + 2, H: h + 2}, ui.RGBA(0, 0, 0, .25), h/2+1)
		g.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: h}, white.Alpha(.30), h/2)
		if hot && pointer > frac {
			g.Fill(ui.Rect{X: r.X, Y: y, W: r.W * pointer, H: h}, white.Alpha(.42), h/2)
		}
		g.Fill(ui.Rect{X: r.X, Y: y, W: r.W * frac, H: h}, a.accent, h/2)
		if duration > 0 {
			for _, chapter := range p.info.Chapters {
				if chapter.From > 0 && chapter.From < duration {
					x := r.X + r.W*float32(chapter.From)/float32(duration)
					g.Fill(ui.Rect{X: x - 1, Y: y - 1, W: 2, H: h + 2}, white.Alpha(.9), 1)
				}
			}
		}
		if hot {
			k := 13 * z
			g.Fill(ui.Rect{X: r.X + frac*r.W - k/2, Y: y + (h-k)/2, W: k, H: k}, white, k/2)
		}
	})
	if !hot || duration <= 0 || w <= 0 || p.bar.menu != "" || a.modal != "" {
		if p.bar.tip && p.bar.menu == "" && a.modal == "" {
			p.bar.tip = false
			p.unmask()
		}
		return
	}
	p.bar.tip = true
	t := time.Duration(float64(duration) * float64(pointer))
	a.requestThumbnail(p, t)
	var src ui.Rect
	text := clock(t)
	if ch, ok := bili.ActiveChapter(p.info.Chapters, t); ok && ch.Title != "" {
		text += " · " + ch.Title
	}
	tw := min(w, max(76, float32(len([]rune(text)))*12+16))
	th := float32(0)
	bitmap := p.bar.sheet
	if url, x, y, fw, fh, ok := p.bar.frames.At(t); ok && url == p.bar.sheetURL && bitmap != nil {
		bw, bh := bitmap.Size()
		k := float32(bw) / float32(p.bar.frames.Cols*fw)
		src = ui.Rect{X: float32(x) * k, Y: float32(y) * k, W: float32(fw) * k, H: float32(fh) * k}
		if src.Y+src.H <= float32(bh)+1 {
			tw = min(w, max(tw, min(190, 110*float32(fw)/float32(fh))))
			th = min(110, tw*float32(fh)/float32(fw))
		}
	}
	b.Children(func() {
		tip := ui.Column(c.Key("seek-preview")).Absolute().Bottom(22*z).Left(max(0, min(w-tw, pointer*w-tw/2))).Width(tw).Height(th+28).Radius(8).Clip().Background(ui.Hex("#202126")).Border(1, white.Alpha(.3)).ZIndex(100).PassThrough()
		p.cutout(tip, 8)
		tip.Children(func() {
			if th > 0 {
				ui.Box(c).Height(th).FillWidth().Draw(func(g *ui.Painter, r ui.Rect) { g.ImageRegion(bitmap, src, r, ui.ImageOptions{}) })
			}
			ui.Text(c, text).SingleLine().TextColor(white).AlignSelf(ui.Center).FontSize(12).Padding(5, 6)
		})
	})
}
func (a *app) requestThumbnail(p *watch, t time.Duration) {
	if p.ctx == nil || a.dispatch == nil || p.BVID == "" || p.CID <= 0 {
		return
	}
	if !p.bar.requested {
		p.bar.requested = true
		go func() {
			f, _ := a.api.VideoShot(p.ctx, p.BVID, p.CID)
			a.post(func() {
				if p == a.watch {
					p.bar.frames = f
				}
			})
		}()
	}
	url, _, _, _, _, ok := p.bar.frames.At(t)
	if !ok || url == p.bar.sheetURL {
		return
	}
	p.bar.sheetURL = url
	p.bar.sheet = nil
	go func() {
		data, err := a.api.FetchImage(p.ctx, url)
		if err != nil {
			return
		}
		bmp, err := ui.DecodeBitmapScaled(data, 1920)
		if err != nil {
			return
		}
		a.post(func() {
			if a.watch == p && p.bar.sheetURL == url {
				p.bar.sheet = bmp
			}
		})
	}()
}
