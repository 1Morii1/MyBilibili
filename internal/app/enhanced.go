package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"douyin/internal/bili"
	"douyin/internal/media"
	"douyin/internal/mpv"
)

// Both engines share the transport used by controls, history and playlists.
type watchClock interface {
	Position() time.Duration
	Duration() time.Duration
	Ended() bool
	Seeking() bool
	Play()
	Pause()
	Seek(time.Duration)
	SetSpeed(float64)
	SetVolume(float64)
	SetMuted(bool)
}
type playbackOptions struct {
	dll        string
	host       *mpv.Host
	exclusive  bool
	preferHDR  bool
	accelerate bool
	audio      int
	reason     string
}

func (a *app) playbackOptions(p *watch) playbackOptions {
	var o playbackOptions
	if a.win == nil || a.pref.LegacyPlayer || p.forceLegacy {
		if p.forceLegacy {
			o.reason = "增强播放异常，已切换到系统播放器"
		}
		return o
	}
	if _, err := os.Stat(a.mpvDLL); err != nil {
		o.reason = "libmpv 不可用，请检查程序目录的写入权限和剩余空间。已切换系统播放器"
		return o
	}
	h, e := mpv.NewHost(a.win.NativeHandle())
	if e != nil {
		o.reason = "视频窗口不可用，使用系统播放器"
		return o
	}
	return playbackOptions{dll: a.mpvDLL, host: h, exclusive: a.pref.Exclusive, preferHDR: a.pref.PreferHDR, accelerate: a.pref.Accelerate, audio: a.pref.AudioQN}
}

func isFLAC(track *bili.DASHMedia) bool {
	return track != nil && (track.ID == 30251 || strings.HasPrefix(strings.ToLower(track.Codecs), "flac"))
}
func chooseTrack(pb bili.Playback, qn int) (bili.Playback, bool) {
	if pb.DASH == nil || qn <= 0 {
		return pb, false
	}
	var best *bili.DASHMedia
	for i := range pb.VideoTracks {
		v := &pb.VideoTracks[i]
		if v.ID != qn || len(v.URLs) == 0 {
			continue
		}
		if best == nil || (v.CodecID == 7 && qn < 125) || (v.CodecID == 12 && qn >= 125) {
			best = v
		}
	}
	if best == nil {
		return pb, false
	}
	pb.DASH = &bili.DASHStream{Video: *best, Audio: pb.DASH.Audio}
	pb.Quality = qn
	pb.QualityLabel = bili.QualityLabel(qn)
	pb.URL = best.URLs[0]
	pb.BackupURLs = best.URLs[1:]
	return pb, true
}
func (a *app) enhancedTracks(ctx context.Context, v item, prev bili.Playback, qn, audio int) (bili.Playback, error) {
	pb, found := chooseTrack(prev, qn)
	if !found {
		var e error
		pb, e = a.api.EnhancedPlayURL(ctx, v.BVID, v.EPID, v.CID, qn)
		if e != nil {
			return pb, e
		}
		if selected, ok := chooseTrack(pb, qn); ok {
			pb = selected
		}
	}
	if pb.Quality == 126 {
		pb.QualityLabel = "杜比视界 · 兼容"
	}
	if pb.Quality == 125 {
		pb.QualityLabel = "HDR"
	}
	// Bilibili can return a fallback without the selected audio option.
	if audio == 0 || audio == 30251 {
		audio = 0
		for i := range pb.AudioTracks {
			if isFLAC(&pb.AudioTracks[i]) {
				audio = pb.AudioTracks[i].ID
				break
			}
		}
	}
	pb = pb.WithAudio(audio, bili.AudioTierFLAC)
	return pb, nil
}

// Publish two untouched, ephemeral loopback routes instead of remuxing to
// an AAC-only HLS stream. libmpv never gets cookies or the signed CDN URLs.
func openTracks(ctx context.Context, client *http.Client, pb bili.Playback, cfg mpv.Config) (*mpv.Player, error) {
	var cleanup []func()
	release := func() {
		for _, fn := range cleanup {
			fn()
		}
	}
	add := func(urls []string) (string, error) {
		if len(urls) == 0 {
			return "", errors.New("缺少播放地址")
		}
		local, done, e := media.ExposeProxy(ctx, urls[0], media.StreamOptions{Client: client, Headers: pb.MediaHeaders, FallbackSources: urls[1:]}, true)
		if e == nil {
			cleanup = append(cleanup, done)
		}
		return local, e
	}
	var err error
	if ds := pb.DASH; ds != nil {
		cfg.Video, err = add(ds.Video.URLs)
		if err == nil && ds.Audio != nil {
			cfg.Audio, err = add(ds.Audio.URLs)
			cfg.RequireFLAC = isFLAC(ds.Audio)
		}
	} else if pb.URL != "" {
		cfg.Video, err = add(append([]string{pb.URL}, pb.BackupURLs...))
	} else {
		err = errors.New("没有可用的音视频轨道")
	}
	if err != nil {
		release()
		return nil, err
	}
	player, err := mpv.Open(ctx, cfg)
	if err != nil {
		release()
		return nil, err
	}
	go func() { <-player.Done(); release() }()
	return player, nil
}
func (a *app) chooseEngine(ctx context.Context, v item, prev bili.Playback, qn int, o playbackOptions) (bili.Playback, *streamPlayer, string, error) {
	reason := o.reason
	if o.host != nil {
		attempt, stop := context.WithTimeout(ctx, 38*time.Second)
		defer stop()
		request := qn
		if request == 0 && o.preferHDR {
			request = 125
		}
		pb, err := a.enhancedTracks(attempt, v, prev, request, o.audio)
		if err != nil && request != qn && attempt.Err() == nil {
			pb, err = a.enhancedTracks(attempt, v, prev, qn, o.audio)
		}
		if err == nil {
			cfg := mpv.Config{Window: o.host.Handle, DLL: o.dll, Exclusive: o.exclusive}
			var player *mpv.Player
			var accel *media.DASHAccel
			open := func() {
				if o.accelerate && pb.DASH != nil {
					trial, cancel := context.WithTimeout(attempt, 12*time.Second)
					player, accel, err = openAccelerated(trial, a.api.MediaClient(), pb, cfg)
					cancel()
					if err == nil {
						return
					}
					o.accelerate = false
					reason = "加速暂不可用，已改用普通连接"
				}
				player, err = openTracks(attempt, a.api.MediaClient(), pb, cfg)
			}
			open()
			if err != nil && cfg.Exclusive && attempt.Err() == nil {
				cfg.Exclusive = false
				open()
				reason = "独占模式不可用，已改用 WASAPI 共享模式"
			}
			if err != nil && attempt.Err() == nil && pb.DASH != nil && isFLAC(pb.DASH.Audio) {
				alt := pb.WithAudio(0, bili.AudioTier192K)
				if !isFLAC(alt.DASH.Audio) {
					pb = alt
					open()
					reason = "无损音轨无法播放，已回退到 AAC"
				}
			}
			if err == nil {
				if o.audio == 30251 && pb.AudioQuality != 30251 {
					reason = "片源未提供 Hi-Res，已使用可用音轨"
				}
				if o.exclusive && !cfg.Exclusive {
					reason = "独占模式不可用，已改用 WASAPI 共享模式"
				}
				go func() { <-player.Done(); a.post(o.host.Destroy) }()
				return pb, &streamPlayer{mp: player, accel: accel, host: o.host, live: player, engine: player, paused: true}, reason, nil
			}
		}
		if ctx.Err() != nil {
			return pb, nil, "", ctx.Err()
		}
		reason = "libmpv 未能播放，已切换到系统播放器"
	}
	// Never pass PQ, Dolby Vision or a FLAC track to the 8-bit native path.
	if qn == 125 || qn == 126 {
		qn = 0
	}
	if len(prev.VideoTracks) > 0 || prev.Quality == 125 || prev.Quality == 126 || prev.AudioQuality == 30251 || prev.AudioQuality == 30250 {
		prev = bili.Playback{}
	}
	pb, legacy, e := switchStream(ctx, a.api, v, prev, qn)
	if e == nil && (pb.Quality == 125 || pb.Quality == 126) {
		legacy.Close()
		return pb, nil, reason, errors.New("该片源需要增强播放器")
	}
	return pb, legacy, reason, e
}

func audioLabel(pb bili.Playback) string {
	switch pb.AudioQuality {
	case 30251:
		return "Hi-Res"
	case 30250:
		return "E-AC-3"
	case 30280:
		return "192K"
	case 30232:
		return "132K"
	case 30216:
		return "64K"
	}
	return "自动"
}
func hz(rate int) string {
	if rate <= 0 {
		return "待检测"
	}
	return fmt.Sprintf("%g kHz", float64(rate)/1000)
}
func outputLabel(info mpv.Info) string {
	switch info.TargetTransfer {
	case "pq", "smpte2084":
		if info.TargetPrimaries == "bt.2020" {
			return "HDR10 / PQ"
		}
		return "PQ"
	case "hlg":
		return "HDR / HLG"
	case "", "unknown":
		return "输出待检测"
	default:
		return "SDR"
	}
}
