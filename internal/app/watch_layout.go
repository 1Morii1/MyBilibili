package app

import "github.com/egoist/mygo/ui"

// Sizes are logical pixels, including when the window moves between monitors.
const (
	watchHeader    = 60
	watchTop       = 12
	watchBottom    = 22
	watchTitle     = 30
	watchCaption   = 18
	watchGap       = 11
	watchActions   = 37
	controlsHeight = 62
	watchChrome    = watchHeader + watchTop + watchBottom + watchTitle + watchCaption + 3*watchGap + watchActions
)

type watchLayout struct {
	padding, gap, sidebar, description, below float32
}

// Prefer the decoder's display size, then the selected track while it opens.
func (p *watch) displayAspect() float32 {
	if p.vp != nil {
		if w, h := p.vp.Size(); w > 0 && h > 0 {
			return float32(w) / float32(h)
		}
	}
	if p.pb.DASH != nil {
		v := p.pb.DASH.Video
		if v.Width > 0 && v.Height > 0 {
			return float32(v.Width) / float32(v.Height)
		}
	}
	return 16.0 / 9
}

func layoutForWatch(w, h, aspect float32, hasDesc bool) watchLayout {
	l := watchLayout{padding: min(36, max(14, w*.0125)), gap: min(24, max(14, w*.013))}
	inner := w - 2*l.padding
	pictureH := h - watchChrome
	// In a tall window a landscape video can use the whole width and still
	// leave room for the tabs and a scrollable list underneath.
	if free := pictureH - inner/aspect - l.gap; free >= 268 {
		l.below = free
		return l
	}
	minSide := min(480, max(252, w*.185))
	maxSide := min(510, max(270, w*.24))
	// Budget space for the inline description only when it will fit under
	// the picture. The full text is always available through 简介.
	if hasDesc && h >= 730 {
		slack := pictureH - (inner-l.gap-maxSide)/aspect - watchGap
		if slack >= 34 {
			l.description = min(64, slack)
			pictureH -= l.description + watchGap
		}
	}
	l.sidebar = min(maxSide, max(minSide, inner-l.gap-pictureH*aspect))
	return l
}

// Keep subtitles and timed comments in the same rectangle as ui.Contain.
// Parent coordinates include the title and the sidebar, but this rectangle
// is local to the picture's hit target.
func containedFrame(w, h, aspect float32) ui.Rect {
	if w <= 0 || h <= 0 || aspect <= 0 {
		return ui.Rect{}
	}
	vw, vh := min(w, h*aspect), min(h, w/aspect)
	return ui.Rect{X: (w - vw) / 2, Y: (h - vh) / 2, W: vw, H: vh}
}

func playerScale(w, h float32) float32 {
	return min(1.6, max(1, min(w/1500, h/850)))
}
