package app

import (
	"fmt"
	"strings"

	"douyin/internal/bili"
	"github.com/egoist/mygo/ui"
)

func (a *app) audioMenu(c *ui.Context, p *watch) {
	note := func(s string) { ui.Text(c, s).FontSize(12.5).LineHeight(1.5).TextColor(a.sub) }
	restart := func() {
		a.save()
		a.dismiss()
		if p != nil && p.vp != nil && a.watch == p {
			p.forceLegacy = false
			p.audioOverride = 0
			a.stream(p, p.pb.Quality, p.vp.live.Position())
		}
	}
	if p != nil && p.vp != nil {
		if player := p.vp.mp; player != nil {
			info := player.State().Info
			src := bili.QualityLabel(p.pb.Quality)
			if p.pb.Quality == 126 || info.Matrix == "dolbyvision" {
				src = choose(info.Matrix == "dolbyvision", "杜比视界（兼容解码）", "杜比视界（基础层）")
			}
			video := fmt.Sprintf("%s · %s → %s", src, strings.ToUpper(info.VideoCodec), outputLabel(info))
			ui.Text(c, video).FontSize(14.5).FontWeight(600).TextColor(a.ink)
			note(fmt.Sprintf("libmpv  ·  %s  ·  %s  ·  %s", choose(info.HWDec == "no", "软件解码", info.HWDec), info.SourceTransfer, info.Primaries))
			if info.AudioCodec != "" {
				note(fmt.Sprintf("%s   %s  →  %s   ·   WASAPI %s", strings.ToUpper(info.AudioCodec), hz(info.SampleRate), hz(info.OutputRate), choose(info.Exclusive, "独占", "共享")))
			}
			if p.pb.Quality == 125 || p.pb.Quality == 126 || info.SourceTransfer == "pq" {
				if outputLabel(info) == "SDR" {
					note("当前为 SDR 映射。使用 HDR 屏幕时，请在 Windows 显示设置中打开 HDR。")
				}
				if p.pb.Quality == 126 {
					note("按屏幕能力转换为 HDR 或 SDR，不输出原生杜比视界信号。")
				}
			}
		} else {
			note("系统播放器  ·  SDR  ·  " + p.pb.AudioQualityLabel)
			if p.fallbackMessage != "" {
				note(p.fallbackMessage)
			}
		}
	}
	ui.Row(c.Key("backend")).Gap(8).Children(func() {
		if a.pill(c, "libmpv", !a.pref.LegacyPlayer) {
			a.pref.LegacyPlayer = false
			restart()
		}
		if a.pill(c, "系统播放器", a.pref.LegacyPlayer) {
			a.pref.LegacyPlayer = true
			restart()
		}
	})
	if a.pref.LegacyPlayer {
		note("系统播放器使用 SDR 画面和兼容音轨。")
		return
	}
	ui.Text(c, "默认音质").FontWeight(600).FontSize(14)
	ui.Row(c.Key("audio-qn")).Wrap().Gap(7).Children(func() {
		for _, opt := range []struct {
			id   int
			name string
		}{{0, "Hi-Res 优先"}, {30280, "192K"}, {30232, "132K"}, {30216, "64K"}} {
			if a.pill(c, opt.name, a.pref.AudioQN == opt.id) {
				a.pref.AudioQN = opt.id
				restart()
			}
		}
	})
	if p != nil && p.vp != nil {
		has := false
		for i := range p.pb.AudioTracks {
			if isFLAC(&p.pb.AudioTracks[i]) {
				has = true
			}
		}
		if !has {
			note("当前视频或账号没有提供 Hi-Res 音轨。")
		}
	}
	ui.Row(c.Key("hdr-priority")).AlignItems(ui.Center).Children(func() {
		clicked := ui.Text(c, "自动画质优先 HDR").Grow(1).FontSize(14).Clicked()
		if clicked {
			a.pref.PreferHDR = !a.pref.PreferHDR
		}
		if ui.Switch(c.Key("preferHDR"), &a.pref.PreferHDR).Label("自动画质优先 HDR 开关").Changed() || clicked {
			a.save()
			a.dismiss()
			if p != nil && p.vp != nil {
				p.forceLegacy = false
				p.audioOverride = 0
				a.stream(p, 0, p.vp.live.Position())
			}
		}
	})
	ui.Row(c.Key("exclusive")).AlignItems(ui.Center).Children(func() {
		clicked := ui.Text(c, "WASAPI 独占模式").Grow(1).FontSize(14).Clicked()
		if clicked {
			a.pref.Exclusive = !a.pref.Exclusive
		}
		if ui.Switch(c.Key("wasapi"), &a.pref.Exclusive).Label("WASAPI 独占开关").Changed() || clicked {
			restart()
		}
	})
	note("独占播放可能会暂时占用音频设备，不可用时会自动回到共享模式。")
}
