package app

import (
	"context"
	"douyin/internal/bili"
	"douyin/internal/media"
	"errors"
	"fmt"
	"github.com/egoist/mygo/ui"
	"slices"
	"strings"
	"time"
)

type watch struct {
	page, rail               ui.ScrollState
	reply                    replyEditor
	expandDesc, jumpComments bool
	liveRoom                 int64
	author                   authorProfile
	recent                   []item
	recentBusy               bool
	recentErr                string
	episodes                 []item
	hoverAt                  time.Time
	hoverCard                bool
	leaveAt                  time.Time
	chat                     discussion
	bar                      playerBar
	audioOverride            int
	forceLegacy              bool
	fallbackMessage          string
	item
	ctx                        context.Context
	cancel                     context.CancelFunc
	streamCancel               context.CancelFunc
	generation                 int
	vp                         *streamPlayer
	pb                         bili.Playback
	loading, paused, finished  bool
	err                        string
	parts, related             []item
	side                       string
	info                       bili.PlayerInfo
	rel                        bili.VideoRelation
	comments                   []bili.Comment
	nextComment                string
	commentsBusy, moreComments bool
	commentErr                 string
	subs                       []bili.SubtitleCue
	sub                        int
	segment                    int
	bullets                    []bili.Danmaku

	lastSaved          time.Time
	lastShow           time.Time
	pointerX, pointerY float32
	list               ui.ListState
}

func (a *app) resume(it item) time.Duration {
	for _, r := range a.pref.History {
		if r.Item.key() == it.key() && (it.CID == 0 || it.CID == r.Item.CID) {
			return r.At
		}
	}
	return 0
}
func (a *app) checkpoint(p *watch) {
	if p.vp == nil || p.liveRoom > 0 {
		return
	}
	pos := p.vp.live.Position()
	if pos < time.Second && !p.finished {
		return
	}
	dur := p.duration()
	if p.finished || dur > 0 && pos >= dur-time.Second {
		pos = 0
	}
	it := p.item
	it.playlist = nil
	it.tags = nil
	it.source = nil
	it.Dynamic = nil
	it.Desc = ""
	it.DislikeReasons = nil
	idx := slices.IndexFunc(a.pref.History, func(r record) bool { return r.Item.key() == it.key() })
	if idx >= 0 {
		a.pref.History = slices.Delete(a.pref.History, idx, idx+1)
	}
	a.pref.History = append([]record{{it, pos}}, a.pref.History...)
	a.pref.History = a.pref.History[:min(200, len(a.pref.History))]
	p.lastSaved = time.Now()
	a.save()
	if a.api.LoggedIn() && p.AID > 0 && p.CID > 0 {
		progress := bili.WatchProgress{AID: p.AID, CID: p.CID, EPID: p.EPID, SeasonID: p.Season, Progress: pos, Duration: dur}
		if p.Season != 0 {
			progress.Kind = 1
		}
		if p.finished {
			progress.Progress = dur
		}
		go func() {
			ctx, cancel := context.WithTimeout(a.ctx, 6*time.Second)
			defer cancel()
			_ = a.api.ReportProgress(ctx, progress)
		}()
	}
}
func (a *app) closeVideo() {
	p := a.watch
	if p == nil {
		return
	}
	if a.full {
		a.fullscreen(false)
	}
	if a.mini {
		a.toggleMini()
	}
	a.theater = false
	a.checkpoint(p)
	p.cancel()
	if p.vp != nil {
		p.vp.Close()
		p.vp = nil
	}
	a.watch = nil
}
func (p *watch) duration() time.Duration {
	if p.vp != nil {
		if d := p.vp.live.Duration(); d > 0 {
			return d
		}
	}
	if p.pb.Duration > 0 {
		return p.pb.Duration
	}
	return p.Duration
}
func (a *app) open(it item) {
	a.dismiss()
	wasFull, wasTheater := a.full, a.theater
	a.full = false
	a.closeVideo()
	a.full, a.theater = wasFull, wasTheater
	ctx, cancel := context.WithCancel(a.ctx)
	p := &watch{ctx: ctx, cancel: cancel, item: it, loading: true, side: "推荐", sub: -1}
	a.watch = p
	if it.room > 0 {
		a.startRoom(p)
		return
	}
	p.paused = a.pref.StartPaused
	if a.pref.StartFullscreen && !a.full {
		a.fullscreen(true)
	}
	if !a.pref.NoResume && it.Season > 0 && it.EPID == 0 {
		for _, r := range a.pref.History {
			if r.Item.Season == it.Season && r.At > 0 {
				it.EPID = r.Item.EPID
				break
			}
		}
	}
	if !a.pref.NoResume && it.Season == 0 && it.EPID == 0 && it.CID == 0 {
		for _, r := range a.pref.History {
			if r.Item.BVID == it.BVID && r.At > 0 {
				it.CID = r.Item.CID
				break
			}
		}
	}
	go func() {
		v, parts, err := details(ctx, a.api, it)
		a.post(func() {
			if a.watch != p {
				return
			}
			if err != nil {
				p.loading = false
				p.err = problem(err)
				return
			}
			p.item = v
			p.parts = parts
			a.loadAuthor(ctx, &p.author, v.Owner)
			p.episodes = seasonItems(v)
			p.refreshEpisodes()
			if len(p.episodes) > 0 {
				p.side = "合集"
			} else if len(parts) > 1 {
				p.side = "选集"
			}
			if side := a.pref.FirstPanel; side != "" {
				p.side = side
				if side == "选集" && len(p.episodes) > 0 && len(parts) <= 1 {
					p.side = "合集"
				}

			}
			if p.side == "评论" {
				p.jumpComments = true
				p.side = "推荐"
			}
			if !p.commentsBusy && p.AID > 0 {
				a.comments(p)
			}
			p.scrollEpisode()
			a.stream(p, 0, choose(a.pref.NoResume, time.Duration(0), a.resume(v)))
			if v.BVID != "" {
				go func() {
					videos, _ := a.api.Related(ctx, v.BVID)
					a.post(func() {
						for _, v := range videos {
							if v.BVID != "" {
								p.related = append(p.related, item{Video: v})
							}
						}
					})
				}()
				go func() { info, _ := a.api.PlayerInfo(ctx, v.BVID, v.CID); a.post(func() { p.info = info }) }()
				if a.api.LoggedIn() {
					go func() { rel, _ := a.api.VideoRelation(ctx, v.BVID); a.post(func() { p.rel = rel }) }()
				}
			}
		})
	}()
}
func details(ctx context.Context, svc bili.Service, it item) (item, []item, error) {
	var parts []item
	if it.Season == 0 && it.EPID == 0 {
		d, err := svc.VideoDetail(ctx, it.BVID)
		if err != nil {
			return it, nil, err
		}
		src := it
		it.Video = d.Video
		it.tags = d.Tags
		if it.EPID == 0 {
			for _, pg := range d.Pages {
				part := item{Video: d.Video}
				part.CID = pg.CID
				part.Duration = pg.Duration
				if len(d.Pages) > 1 {
					part.Title = fmt.Sprintf("P%d  %s", pg.Index, pg.Part)
				}
				parts = append(parts, part)
				if pg.CID == src.CID || it.CID == 0 {
					it.CID = pg.CID
					it.Duration = pg.Duration
				}
			}
			if d.Season != nil && (it.playlist == nil || it.playlist.ID == d.Season.ID && len(d.Season.Episodes) >= len(it.playlist.Episodes)) {
				it.playlist = d.Season
			}
			for i := range parts {
				parts[i].playlist = it.playlist
				parts[i].source = it.source
			}
			if it.CID <= 0 {
				return it, nil, errors.New("没有可播放的分 P")
			}
			return it, parts, nil
		}
	}
	s, err := svc.PGCSeasonDetail(ctx, it.Season, it.EPID)
	if err != nil {
		return it, nil, err
	}
	var chosen item
	for _, ep := range s.Episodes {
		title := strings.TrimSpace(ep.Title + "  " + ep.LongTitle)
		v := item{Season: s.SeasonID, Badge: ep.Badge, Video: bili.Video{BVID: ep.BVID, AID: ep.AID, CID: ep.CID, EPID: ep.EPID, Cover: ep.Cover, Duration: ep.Duration, Title: title, Desc: s.Evaluate, Owner: bili.Author{Name: s.Title}}}
		if v.Cover == "" {
			v.Cover = s.Cover
		}
		parts = append(parts, v)
		if chosen.EPID == 0 || v.EPID == it.EPID {
			chosen = v
		}
	}
	if chosen.EPID == 0 {
		return it, nil, errors.New("暂无可播放的剧集")
	}
	chosen.Title = s.Title + "  " + chosen.Title
	return chosen, parts, nil
}
func (a *app) stream(p *watch, qn int, at time.Duration) {
	p.closeBar()
	p.bar.listening = false
	p.bar.dragging = false
	if p.streamCancel != nil {
		p.streamCancel()
	}
	if p.vp != nil {
		p.vp.Close()
		p.vp = nil
	}
	ctx, cancel := context.WithTimeout(p.ctx, 65*time.Second)
	p.streamCancel = cancel
	p.generation++
	gen := p.generation
	p.loading = true
	p.err = ""
	p.finished = false
	v := p.item
	previous := p.pb
	opts := a.playbackOptions(p)
	if p.audioOverride > 0 {
		opts.audio = p.audioOverride
	}
	p.fallbackMessage = ""
	go func() {
		defer cancel()
		pb, vp, reason, err := a.chooseEngine(ctx, v, previous, qn, opts)
		if opts.host != nil && (vp == nil || vp.mp == nil) {
			a.post(opts.host.Destroy)
		}
		if p.ctx.Err() != nil {
			if vp != nil {
				vp.Close()
			}
			return
		}
		a.post(func() {
			if a.watch != p || p.generation != gen {
				if vp != nil {
					vp.Close()
				}
				return
			}
			p.loading = false
			p.pb = pb
			if err != nil {
				p.err = problem(err)
				return
			}
			if qn > 0 && pb.Quality > 0 && qn != pb.Quality {
				a.notify("所选画质暂不可用，已切换到 " + pb.QualityLabel)
			}
			if reason != "" {
				p.fallbackMessage = reason
				a.notify(reason)
			}
			p.vp = vp
			p.lastSaved = time.Now()
			vp.live.SetSpeed(a.pref.Speed)
			vp.live.SetVolume(a.pref.Volume)
			vp.live.SetMuted(a.pref.Volume == 0)
			if at > 0 && at < p.duration()-time.Second {
				vp.live.Seek(at)
			}
			if !p.paused {
				vp.Play()
				vp.live.Play()
			}
		})
	}()
}

// Prefer the already authorised DASH tracks when switching. A separate
// low-resolution MP4 request may only return a 360p fallback.
func switchStream(ctx context.Context, svc bili.Service, v item, previous bili.Playback, qn int) (bili.Playback, *streamPlayer, error) {
	if previous.DASH != nil && qn > 0 {
		candidates := append([]*bili.DASHStream{previous.DASH}, previous.FallbackDASH...)
		for i, d := range candidates {
			if d == nil || d.Video.ID != qn || len(d.Video.URLs) == 0 {
				continue
			}
			opts := media.StreamOptions{Headers: previous.MediaHeaders, Client: svc.MediaClient(), Loudness: previous.Loudness, SplitAudio: true, DASH: toMediaDASH(d)}
			vp, err := openMedia(ctx, d.Video.URLs[0], opts)
			if err == nil {
				candidates[0], candidates[i] = candidates[i], candidates[0]
				previous.DASH = d
				previous.FallbackDASH = candidates[1:]
				previous.Quality = qn
				previous.QualityLabel = bili.QualityLabel(qn)
				previous.URL = d.Video.URLs[0]
				previous.BackupURLs = d.Video.URLs[1:]
				return previous, vp, nil
			}
			if ctx.Err() != nil {
				return previous, nil, ctx.Err()
			}
		}
	}
	return resolve(ctx, svc, v, qn)
}
func resolve(ctx context.Context, svc bili.Service, v item, qn int) (bili.Playback, *streamPlayer, error) {
	var pb bili.Playback
	var err error
	if v.EPID > 0 {
		pb, err = svc.PGCPlayURL(ctx, v.EPID, v.CID, qn)
	} else {
		pb, err = svc.PlayURL(ctx, v.BVID, v.CID, qn)
	}
	if err != nil {
		return pb, nil, err
	}
	pb = pb.WithAudio(0, bili.AudioTier192K)
	opts := media.StreamOptions{Headers: pb.MediaHeaders, Client: svc.MediaClient(), Loudness: pb.Loudness, SplitAudio: true}
	err = errors.New("暂无可用播放源，请登录或调整清晰度")
	for _, track := range append([]*bili.DASHStream{pb.DASH}, pb.FallbackDASH...) {
		if ctx.Err() != nil {
			return pb, nil, ctx.Err()
		}
		opts.DASH = toMediaDASH(track)
		if opts.DASH == nil {
			continue
		}
		var vp *streamPlayer
		vp, err = openMedia(ctx, track.Video.URLs[0], opts)
		if err == nil {
			pb.DASH = track
			pb.Quality = track.Video.ID
			pb.QualityLabel = bili.QualityLabel(pb.Quality)
			return pb, vp, nil
		}
	}
	opts.DASH = nil
	opts.SplitAudio = false
	opts.SplitMP4Audio = true
	raw, backup := pb.URL, pb.BackupURLs
	if pb.DASH != nil {
		raw, backup = pb.DurlURL, pb.DurlBackupURLs
	}
	for _, u := range bili.OrderMediaURLs(raw, backup) {
		if ctx.Err() != nil {
			return pb, nil, ctx.Err()
		}
		var vp *streamPlayer
		vp, err = openMedia(ctx, u, opts)
		if err == nil {
			pb.DASH = nil
			return pb, vp, nil
		}
	}
	return pb, nil, err
}
func openMedia(parent context.Context, url string, opts media.StreamOptions) (*streamPlayer, error) {
	ctx, cancel := context.WithTimeout(parent, 20*time.Second)
	defer cancel()
	live, err := media.OpenVideoWithOptions(ctx, url, opts)
	if err != nil {
		return nil, err
	}
	stop := context.AfterFunc(ctx, func() { live.Close() })
	vp, err := newStreamPlayer(live, false)
	stop()
	if err == nil {
		err = ctx.Err()
	}
	if err != nil {
		live.Close()
		return nil, err
	}
	vp.Pause()
	live.Pause()
	return vp, nil
}
func (p *watch) toggle() {
	if p.vp == nil {
		return
	}
	if p.finished {
		p.finished = false
		p.vp.live.Seek(0)
		p.paused = true
	}
	p.paused = !p.paused
	if p.paused {
		p.vp.Pause()
		p.vp.live.Pause()
	} else {
		p.vp.Play()
		p.vp.live.Play()
	}
}
func (p *watch) seek(at time.Duration) {
	if p.vp != nil {
		p.finished = false
		p.vp.live.Seek(min(max(0, at), p.duration()))
	}
}
func (p *watch) next() (item, bool) {
	for i, v := range p.parts {
		if v.CID == p.CID && i+1 < len(p.parts) {
			return p.parts[i+1], true
		}
	}
	if i := p.episodeIndex(); i >= 0 && i+1 < len(p.episodes) {
		return p.episodes[i+1], true
	}
	if len(p.related) > 0 {
		return p.related[0], true
	}
	return item{}, false
}
func toMediaDASH(ds *bili.DASHStream) *media.DASHSource {
	if ds == nil || len(ds.Video.URLs) == 0 {
		return nil
	}
	src := &media.DASHSource{
		Video: media.DASHTrack{
			URLs:       append([]string(nil), ds.Video.URLs...),
			InitRange:  ds.Video.InitRange,
			IndexRange: ds.Video.IndexRange,
			Bandwidth:  ds.Video.Bandwidth,
			Codecs:     ds.Video.Codecs,
			Width:      ds.Video.Width,
			Height:     ds.Video.Height,
			FrameRate:  ds.Video.FrameRate,
		},
	}
	if ds.Audio != nil && len(ds.Audio.URLs) > 0 {
		src.Audio = &media.DASHTrack{
			URLs:       append([]string(nil), ds.Audio.URLs...),
			InitRange:  ds.Audio.InitRange,
			IndexRange: ds.Audio.IndexRange,
			Bandwidth:  ds.Audio.Bandwidth,
			Codecs:     ds.Audio.Codecs,
		}
	}
	return src
}
func (a *app) setRate(v float64) {
	a.pref.Speed = v
	if a.watch != nil && a.watch.vp != nil {
		a.watch.vp.live.SetSpeed(v)
	}
}
