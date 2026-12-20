package app

import (
	"context"
	"douyin/internal/bili"
	"douyin/internal/media"
	"douyin/internal/mpv"
	"fmt"
	"github.com/egoist/mygo/ui"
	"net/http"
	"time"
)

func openAccelerated(ctx context.Context, client *http.Client, pb bili.Playback, cfg mpv.Config) (*mpv.Player, *media.DASHAccel, error) {
	source := toMediaDASH(pb.DASH)
	if source == nil {
		return nil, nil, fmt.Errorf("视频没有可用的 DASH 流")
	}
	accel := media.NewDASHAccel(media.DASHAccelConfig{})
	source.Accel = accel
	video, audio, release, e := media.ExposeDASHFiles(ctx, media.StreamOptions{Client: client, Headers: pb.MediaHeaders, DASH: source})
	if e != nil {
		accel.Close()
		return nil, nil, e
	}
	cfg.Video = video
	cfg.Audio = audio
	cfg.RequireFLAC = isFLAC(pb.DASH.Audio)
	player, e := mpv.Open(ctx, cfg)
	cleanup := func() { release(); accel.Close() }
	if e != nil {
		cleanup()
		return nil, nil, e
	}
	go func() { <-player.Done(); cleanup() }()
	return player, accel, nil
}
func (a *app) accelMenu(c *ui.Context, p *watch) {
	if p.vp == nil {
		return
	}
	enabled := p.vp.accel != nil
	detail := "使用视频提供的多个节点并行加载"
	if enabled {
		stats := p.vp.accel.Stats()
		detail = fmt.Sprintf("%d 路连接   ·   %.1f Mbps", stats.Conns, stats.Mbps)
		c.After(500 * time.Millisecond)
	}
	ui.Column(c).Padding(6, 9).Gap(9).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "多线程加速").FontSize(13).TextColor(white).Grow(1)
			if ui.Switch(c.Key("accel"), &enabled).Label("多线程加速开关").Changed() {
				a.pref.Accelerate = enabled
				a.save()
				p.closeBar()
				a.stream(p, p.pb.Quality, p.vp.live.Position())
			}
		})
		ui.Text(c, detail).FontSize(11.5).TextColor(white.Alpha(.7)).MaxLines(2)
	})
}
