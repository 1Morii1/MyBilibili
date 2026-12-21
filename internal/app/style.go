package app

import (
	"fmt"
	"github.com/egoist/mygo/ui"
)

var white = ui.Hex("#ffffff")

type palette struct {
	bg, ink, sub, panel, glass, rim, shade, well, accent, blue ui.Color
}

func fill(e ui.Element) ui.Element                         { return e.Absolute().Top(0).Bottom(0).Left(0).Right(0) }
func (a *app) glassBox(e ui.Element, r float32) ui.Element { return a.material(e, r) }
func glyph(path string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><path d="` + path + `"/></svg>`))
}

func barSymbol(path string, solid bool) *ui.SVG {
	paint := `fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"`
	if solid {
		paint = `fill="currentColor"`
	}
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" ` + paint + `>` + path + `</svg>`))
}

var icons = map[string]*ui.SVG{
	"coin":       glyph("M22 12A10 10 0 1 1 2 12a10 10 0 1 1 20 0ZM7 8h10m-5 0v10m-4-3v-4h8v4"),
	"share":      glyph("M13 4l9 8-9 8v-5c-5 0-8 2-11 5 1-8 4-11 11-11z"),
	"thumb":      glyph("M8 20H3V10h5zm0-10 5-8q3 0 2 5l-.5 2H20q2 0 1.5 3L20 19q-.3 2-3 2H8Z"),
	"barPlay":    barSymbol(`<path d="M7 4.6v14.8c0 .8.9 1.3 1.6.9l12-7.4c.6-.4.6-1.3 0-1.7l-12-7.4C7.9 3.3 7 3.8 7 4.6z"/>`, true),
	"barPause":   barSymbol(`<rect x="5.5" y="4" width="4.5" height="16" rx="1.4"/><rect x="14" y="4" width="4.5" height="16" rx="1.4"/>`, true),
	"theater":    barSymbol(`<rect x="3" y="5" width="18" height="14" rx="2"/><path d="M8 10V8h2"/><path d="M16 14v2h-2"/>`, false),
	"unfill":     barSymbol(`<rect x="3" y="5" width="18" height="14" rx="2"/><path d="M10 8v2H8"/><path d="M14 16v-2h2"/>`, false),
	"pip":        barSymbol(`<rect x="3" y="5" width="18" height="14" rx="2"/><rect x="12" y="12" width="7" height="5" rx="1"/>`, false),
	"headphones": glyph("M3 14v-2a9 9 0 0 1 18 0v2M3 14q0-2 2-2h2v9H5q-2 0-2-2ZM21 14q0-2-2-2h-2v9h2q2 0 2-2Z"),
	"dmAdjust":   glyph("M2 17V5h19v5M6 9h8M6 13h3M2 17h4l3 3v-3h1M13 17h2m4 0h3m-5-4v2m0 4v2M19 17a2 2 0 1 1-4 0 2 2 0 1 1 4 0Z"),
	"palette":    glyph("M12 3a9 9 0 1 0 0 18c4 0-1-5 3-5h2c6.5 0 5.5-13-5-13ZM7 11h1m2-4h1m4 1h1m1 4h1"),
	"layers":     glyph("M2 8l10-5 10 5-10 5zM2 12l10 5 10-5M2 16l10 5 10-5"),
	"keyboard":   glyph("M2 5h20v14H2zM5 9h1m3 0h1m3 0h1m3 0h1M5 12h1m3 0h1m3 0h1m3 0h1M8 15h8"),
	"dm":         glyph("M3 4h18v14h-6l-3 3-3-3H3ZM6 9h7m-4 4h8"),
	"dots":       glyph("M5 12h1m5 0h1m5 0h1"),
	"forward":    glyph("m10 6 6 6-6 6"),
	"rain":       glyph("M6 15a4 4 0 1 1 0-8 6 6 0 0 1 11 1 3.5 3.5 0 0 1 1 7M9 15l-1 3m5-2-1 4m5-4-1 2"),
	"cloud":      glyph("M6 18a5 5 0 1 1 .6-10 6 6 0 0 1 11.4 2 4 4 0 1 1 0 8Z"),
	"zone":       glyph("M3 3h7v7H3ZM14 3h7v7h-7ZM3 14h7v7H3ZM14 14h7v7h-7Z"),
	"tv":         glyph("M8 3l4 4 4-4M5 7h14q3 0 3 3v8q0 3-3 3H5q-3 0-3-3v-8q0-3 3-3Z"),
	"vip":        glyph("M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0ZM7 10h10m-5-3q0 7-5 10m5-7 5 7"),
	"mail":       glyph("M5 5h14q2 0 2 2v10q0 2-2 2H5q-2 0-2-2V7q0-2 2-2Zm-1 2 8 6 8-6"),
	"moments":    glyph("M12 12Q5 10 6 5q1-4 5-1l1 8Q13 5 18 6q4 1 2 5l-8 1q7 1 6 6-1 4-5 2l-1-8q-2 7-7 6-4-1-1-5Z"),
	"creator":    glyph("M8 17h8M9 21h6m-7-4c0-4-3-4-3-8a7 7 0 1 1 14 0c0 4-3 4-3 8M13 6l-3 4h4l-3 4"),
	"star":       glyph("m12 2.5 3 6 6.6 1-4.8 4.7 1.1 6.6-5.9-3.2-5.9 3.2 1.1-6.6-4.8-4.7 6.6-1Z"),
	"anime":      glyph("M4 5h16q2 0 2 2v12H2V7q0-2 2-2Zm3-3v5m10-5v5M2 10h20M7 14v1m5-1v1m5-1v1"),
	"upload":     glyph("M12 16V3m-5 5 5-5 5 5M4 14v5q0 2 2 2h12q2 0 2-2v-5"),
	"brand":      glyph("M8 6 5 2m11 4 3-4M5 6h14q3 0 3 3v9q0 3-3 3H5q-3 0-3-3V9q0-3 3-3ZM8 12v3m8-3v3"),
	"back":       glyph("m14 6-6 6 6 6"), "search": glyph("M17.5 10.5a7 7 0 1 1-14 0 7 7 0 1 1 14 0Zm-2 5 5 5"),
	"history":  glyph("M4 5v5h5M4 10a8.5 8.5 0 1 1 1.5 7M12 7v5l3 2"),
	"later":    glyph("M4 5h16M4 10h16M4 15h7M4 20h7m4-6 6 3-6 3Z"),
	"fav":      glyph("M6 4a1 1 0 0 1 1-1h10a1 1 0 0 1 1 1v17l-6-4.5L6 21Z"),
	"moon":     glyph("M20.7 13A9 9 0 0 1 11 3a9 9 0 1 0 9.7 10Z"),
	"sun":      glyph("M16 12a4 4 0 1 1-8 0 4 4 0 1 1 8 0ZM12 2v2m0 16v2M2 12h2m16 0h2M5 5l1.5 1.5m11 11L19 19M5 19l1.5-1.5m11-11L19 5"),
	"settings": glyph("M3 6h3m4 0h11M3 18h3m4 0h11M3 12h11m4 0h3M10 6a2 2 0 1 1-4 0 2 2 0 1 1 4 0ZM18 12a2 2 0 1 1-4 0 2 2 0 1 1 4 0Zm-8 6a2 2 0 1 1-4 0 2 2 0 1 1 4 0Z"),
	"refresh":  glyph("M20 5v5h-5M4 19v-5h5M4.5 9a8 8 0 0 1 15.25 1M19.5 15a8 8 0 0 1-15.25-1"),
	"close":    glyph("M6 6l12 12M6 18 18 6"), "play": glyph("M6 4v16l14-8Z"),
	"pause": glyph("M8 5v14M16 5v14"), "full": glyph("M4 9V4h5m6 0h5v5m0 6v5h-5m-6 0H4v-5"),
	"exit": glyph("M9 4v5H4m16 0h-5V4M4 15h5v5m6 0v-5h5"), "mute": glyph("M11 4 5 9H2v6h3l6 5ZM16 9l6 6m-6 0 6-6"),
	"volume": glyph("M11 4 5 9H2v6h3l6 5ZM15 8q4 4 0 8m3-11q7 7 0 14"),
	"next":   glyph("M5 5v14l11-7ZM19 5v14"), "check": glyph("m4 13 5 5L20 6"),
	"folder": glyph("M3 7q0-3 2-3h5l2 3h7q2 0 2 2v9q0 2-2 2H5q-2 0-2-2Z"),
}

func icon(c *ui.Context, key string, size float32, col ui.Color) {
	ui.Icon(c, icons[key]).Size(size, size).TextColor(col)
}
func (a *app) button(c *ui.Context, key, name string, active bool) bool {
	b := ui.ButtonBase(c.Key(key)).Size(34, 34).Radius(17).Label(name).Tooltip(name).Center().FocusRing(false)
	col := a.sub
	if active {
		b.Background(a.accent.Alpha(.15))
		col = a.blue
	} else if b.Hovered() {
		b.Background(a.well)
		col = a.ink
	}
	b.Children(func() {
		icon(c, key, 18, col)
		n := 0
		if key == "mail" {
			n = a.dashboard.messages
		} else if key == "moments" {
			n = a.dashboard.updates
		}
		if n > 0 && !a.pref.NoBadges {
			ui.Text(c, choose(n > 99, "99+", fmt.Sprint(n))).Absolute().Top(-1).Right(-4).FontSize(10).FontWeight(650).Padding(1, 4).Radius(8).TextColor(white).Background(ui.Hex("#c42a17")).PassThrough()
		}
	})
	return b.Clicked()
}
func (a *app) pill(c *ui.Context, name string, active bool) bool {
	b := ui.ButtonBase(c.Key(name)).Height(32).Radius(16).PaddingX(14).Center().Label(name).FocusRing(false)
	col, bg := a.ink, a.glass
	if active {
		col, bg = white, a.accent
	} else if b.Hovered() {
		col, bg = a.blue, a.panel
	}
	b.Background(bg).Children(func() { ui.Text(c, name).SingleLine().TextColor(col).FontSize(13).FontWeight(550) })
	return b.Clicked()
}
