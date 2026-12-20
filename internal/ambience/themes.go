// Package ambience ports MARGIN's 13 presets to MyGo's native scene.
// Palettes and procedural fields adapted from MARGIN (see LICENSE-MARGIN).
package ambience

import (
	"embed"
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
	"math"
	"sync"
)

//go:embed shaders previews
var files embed.FS

type Swatch [4]string
type Theme struct {
	ID, Name    string
	Dark, Light Swatch
	once        sync.Once
	fx          *shader.Shader
	err         error
}

var All = []*Theme{
	{ID: "veil", Name: "丝缎", Dark: Swatch{"#0b0a10", "#2a2352", "#6f5ad6", "#f3dbe9"}, Light: Swatch{"#f6f3ee", "#e9e0f5", "#c3b2f0", "#ffffff"}},
	{ID: "smoke", Name: "烟霞", Dark: Swatch{"#0a090c", "#3a1230", "#b02a5e", "#f2a483"}, Light: Swatch{"#f7f2ee", "#f3d6dd", "#e7a5bb", "#fbe6d6"}},
	{ID: "neuro", Name: "流萤", Dark: Swatch{"#09090b", "#3a2a12", "#d6a14c", "#fff2d2"}, Light: Swatch{"#f6f3ec", "#e3cfa2", "#b98a3c", "#7a5418"}},
	{ID: "flow", Name: "流沙", Dark: Swatch{"#0d0c12", "#22396a", "#d97659", "#f4d8b6"}, Light: Swatch{"#f5efe6", "#d0dcf2", "#f0b9a2", "#fff6ea"}},
	{ID: "rays", Name: "天光", Dark: Swatch{"#07070a", "#3a1a2a", "#e0765a", "#ffe3b2"}, Light: Swatch{"#f7f3ee", "#f6dccb", "#eea88a", "#fff2dc"}},
	{ID: "blend", Name: "弥散", Dark: Swatch{"#120d31", "#6c4cf1", "#ef5da8", "#ffd166"}, Light: Swatch{"#f6f2ee", "#cbc2ff", "#ffc4dc", "#ffe3a8"}},
	{ID: "aurora", Name: "极光", Dark: Swatch{"#0d0e12", "#1fd1a5", "#2b6cff", "#b44cff"}, Light: Swatch{"#f5f4f1", "#9de8d2", "#a9c4ff", "#e0b8ff"}},
	{ID: "silk", Name: "丝绸", Dark: Swatch{"#0f0f13", "#2a2440", "#123a52", "#8fb6d9"}, Light: Swatch{"#f4f2ee", "#e8e1f2", "#d4e8f2", "#ffffff"}},
	{ID: "mesh", Name: "网格渐变", Dark: Swatch{"#101015", "#173b6b", "#5b2a6e", "#0e5a5a"}, Light: Swatch{"#f5f4f1", "#bfe0ff", "#ffd1e3", "#c9f2e3"}},
	{ID: "grain", Name: "颗粒", Dark: Swatch{"#0e0e10", "#3a1f2b", "#1c3350", "#c06a3c"}, Light: Swatch{"#f3f1ec", "#f7d9c4", "#cfdcf2", "#f2b48f"}},
	{ID: "ice", Name: "冰蓝", Dark: Swatch{"#0f1014", "#2b5fd9", "#1b2f5e", "#1a1d26"}, Light: Swatch{"#f5f4f1", "#6f9cf2", "#c3d6fb", "#e9eef8"}},
	{ID: "flux", Name: "流光", Dark: Swatch{"#0c0d11", "#3d7bff", "#a35cff", "#5ff0d0"}, Light: Swatch{"#f4f3ef", "#7d9ff5", "#e59bc4", "#4fbfa8"}},
	{ID: "gate", Name: "汇流", Dark: Swatch{"#000000", "#ffffff", "#ffffff", "#ffffff"}, Light: Swatch{"#eef1f6", "#1a1f2a", "#1a1f2a", "#1a1f2a"}},
}

func ByID(id string) *Theme {
	for _, t := range All {
		if id == t.ID {
			return t
		}
	}
	return All[1]
}
func (t *Theme) Colors(dark bool) Swatch {
	if dark {
		return t.Dark
	}
	return t.Light
}
func (t *Theme) compile() {
	t.once.Do(func() {
		if t.ID == "gate" {
			return
		}
		common, _ := files.ReadFile("shaders/common.kage")
		src, e := files.ReadFile("shaders/" + t.ID + ".kage")
		if e != nil {
			t.err = e
			return
		}
		t.fx, t.err = shader.Compile(string(common) + "\n" + string(src))
	})
}
func (t *Theme) render(p *ui.Painter, r ui.Rect, dark bool, time float32) {
	t.compile()
	s := t.Colors(dark)
	if t.ID == "gate" {
		gate(p, r, dark, time)
		return
	}
	if t.fx == nil {
		p.Fill(r, ui.Hex(s[0]), 0)
		return
	}
	t.fx.Draw(p, r, shader.Options{Uniforms: map[string]any{"Paper": ui.Hex(s[0]), "A": ui.Hex(s[1]), "B": ui.Hex(s[2]), "C": ui.Hex(s[3]), "Time": time}})
}
func (t *Theme) asset(dark bool) string { return fmt.Sprintf("previews/%s-%t.jpg", t.ID, dark) }
func (t *Theme) Preview(dark bool) *ui.Bitmap {
	data, _ := files.ReadFile(t.asset(dark))
	im, _ := ui.DecodeBitmap(data)
	return im
}
func (t *Theme) Paint(p *ui.Painter, r ui.Rect, dark bool, seconds float32, motion bool, preview *ui.Bitmap) {
	// Keep the full-resolution shader off the player and other stationary
	// pages. A cached rendering also avoids re-running a shader during readback.
	if motion && p.Accelerated() {
		t.render(p, r, dark, seconds)
		if motion {
			p.AnimationFrameRate(24)
		}
	} else if preview != nil {
		p.Image(preview, r, ui.Cover)
	} else {
		p.Fill(r, ui.Hex(t.Colors(dark)[0]), 0)
	}
}
func gate(p *ui.Painter, r ui.Rect, dark bool, t float32) {
	paper, ink := ui.Hex("#eef1f6"), ui.Hex("#1a1f2a")
	if dark {
		paper, ink = ui.Hex("#000000"), ui.Hex("#ffffff")
	}
	p.Fill(r, paper, 0)
	cy := r.Y + r.H*.34
	cx := r.X + r.W*.5
	step := float32(1) / float32(max(32, min(210, int(r.W/8))))
	p.Clip(r, 0, func() {
		for i := range 80 {
			x0 := r.X
			if i%2 == 1 {
				x0 += r.W
			}
			y0 := r.Y + r.H*(float32(i)*1.4/80-.2)
			point := func(k float32) (float32, float32) {
				m := 1 - k
				return x0 + (cx-x0)*(1.5*m*m*k+2.4*m*k*k+k*k*k), y0 + (cy-y0)*(3-2*k)*k*k
			}
			for j := float32(0); j < .992; j += step {
				x, y := point(j)
				p.Fill(ui.Rect{X: x, Y: y, W: 1, H: 1}, ink.Alpha(.33), .5)
			}
			x, y := point(float32(math.Mod(float64(t)*(.09+float64(i%11)*.012)+float64(i)*.618, 1)))
			p.Fill(ui.Rect{X: x - 1, Y: y - 1, W: 2.4, H: 2.4}, ink.Alpha(.78), 1.2)
		}
	})
}
