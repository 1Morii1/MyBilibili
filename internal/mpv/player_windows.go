package mpv

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

type Config struct {
	DLL                 string
	Window              uintptr
	Video, Audio        string
	Headless, Exclusive bool
	RequireFLAC         bool
}
type State struct {
	Position, Duration                              time.Duration
	W, H                                            int
	Frames                                          uint64
	Ready, Paused, Seeking, Buffering, Ended, Muted bool
	Err                                             error
	Info
}
type Info struct {
	Matrix, TargetPrimaries, SourceFormat, OutputFormat                                                    string
	Version, VO, AO, VideoCodec, AudioCodec, SourceTransfer, TargetTransfer, Primaries, PixelFormat, HWDec string
	SampleRate, OutputRate                                                                                 int
	Exclusive                                                                                              bool
}

// All libmpv calls, including teardown, run off the GUI thread. Window
// messages on that thread must continue to be pumped while the VO starts.
type Player struct {
	state     atomic.Pointer[State]
	mu        sync.Mutex
	pending   changes
	wake      chan struct{}
	stop      chan struct{}
	done      chan struct{}
	closeOnce sync.Once
}
type Overlay struct {
	Text          string
	Width, Height int
}
type changes struct {
	props   map[string]string
	seek    *time.Duration
	overlay *Overlay
}

func (p *Player) State() State            { return *p.state.Load() }
func (p *Player) Duration() time.Duration { return p.state.Load().Duration }
func (p *Player) Position() time.Duration { return p.state.Load().Position }
func (p *Player) Ended() bool             { return p.state.Load().Ended }
func (p *Player) Seeking() bool           { return p.state.Load().Seeking }
func (p *Player) Playing() bool           { s := p.state.Load(); return !s.Paused && !s.Ended && s.Err == nil }
func (p *Player) Size() (int, int)        { s := p.state.Load(); return s.W, s.H }
func (p *Player) Ready() bool             { return p.state.Load().Ready }
func (p *Player) Buffering() bool         { return p.state.Load().Buffering }
func (p *Player) Muted() bool             { return p.state.Load().Muted }
func (p *Player) Err() error              { return p.state.Load().Err }
func (p *Player) PictureCount() uint64    { return p.state.Load().Frames }
func (p *Player) Close()                  { p.closeOnce.Do(func() { close(p.stop) }) }
func (p *Player) Done() <-chan struct{}   { return p.done }
func (p *Player) send(f func(*changes)) {
	p.mu.Lock()
	f(&p.pending)
	p.mu.Unlock()
	select {
	case p.wake <- struct{}{}:
	default:
	}
}
func (p *Player) set(key, val string) {
	p.send(func(q *changes) {
		if q.props == nil {
			q.props = map[string]string{}
		}
		q.props[key] = val
	})
}
func (p *Player) Play()               { p.set("pause", "no") }
func (p *Player) Pause()              { p.set("pause", "yes") }
func (p *Player) SetVolume(v float64) { p.set("volume", fmt.Sprintf("%.3f", min(1, max(0, v))*100)) }
func (p *Player) SetMuted(b bool)     { p.set("mute", yn(b)) }
func (p *Player) SetAudioOnly(on bool) {
	if on {
		p.set("vid", "no")
	} else {
		p.set("vid", "auto")
	}
}
func (p *Player) SetSpeed(v float64)   { p.set("speed", fmt.Sprint(v)) }
func (p *Player) Seek(t time.Duration) { p.send(func(q *changes) { q.seek = &t }) }
func (p *Player) SetOverlay(o Overlay) { p.send(func(q *changes) { q.overlay = &o }) }
func (p *Player) apply(m core) {
	p.mu.Lock()
	q := p.pending
	p.pending = changes{}
	p.mu.Unlock()
	for _, k := range []string{"volume", "mute", "speed", "vid"} {
		if v, ok := q.props[k]; ok {
			m.set(m.h, k, v)
		}
	}
	if q.seek != nil {
		_ = m.cmd("seek", fmt.Sprintf("%.4f", q.seek.Seconds()), "absolute+exact")
	}
	if pause, ok := q.props["pause"]; ok {
		m.set(m.h, "pause", pause)
	}
	if o := q.overlay; o != nil {
		if o.Text == "" {
			_ = m.cmd("osd-overlay", "1", "none", "")
		} else {
			_ = m.cmd("osd-overlay", "1", "ass-events", o.Text, strconv.Itoa(o.Width), strconv.Itoa(o.Height), "1")
		}
	}
}
func (m core) metadata(cfg Config) Info {
	return Info{Matrix: m.prop("video-params/colormatrix"), TargetPrimaries: m.prop("video-target-params/primaries"), SourceFormat: m.prop("audio-params/format"), OutputFormat: m.prop("audio-out-params/format"), Version: m.prop("mpv-version"), VO: m.prop("current-vo"), AO: m.prop("current-ao"), VideoCodec: m.prop("video-format"),
		AudioCodec: m.prop("audio-codec-name"), SampleRate: int(m.number("audio-params/samplerate")), OutputRate: int(m.number("audio-out-params/samplerate")),
		SourceTransfer: m.prop("video-params/gamma"), Primaries: m.prop("video-params/primaries"), PixelFormat: m.prop("video-params/pixelformat"),
		TargetTransfer: m.prop("video-target-params/gamma"), HWDec: m.prop("hwdec-current"), Exclusive: cfg.Exclusive}
}
func (m core) poll(s State) State {
	for {
		e := m.wait(m.h, 0)
		if e == nil || e.ID == 0 {
			break
		}
		switch e.ID {
		case 1:
			s.Err = errors.New("libmpv 已停止")
		case 7:
			if e.Data != nil {
				end := (*endFile)(e.Data)
				if end.Reason == 4 {
					s.Err = m.check(end.Error, "打开媒体")
					if s.Err == nil {
						s.Err = errors.New("libmpv 播放失败")
					}
				}
			}
		case 8:
			s.Ready = true
		}
	}
	if !s.Ready || s.Err != nil {
		return s
	}
	s.Position = time.Duration(m.number("time-pos") * 1e9)
	s.Duration = time.Duration(m.number("duration") * 1e9)
	s.W = int(m.number("dwidth"))
	s.H = int(m.number("dheight"))
	s.Paused = m.prop("pause") == "yes"
	s.Buffering = m.prop("paused-for-cache") == "yes"
	s.Seeking = m.prop("seeking") == "yes"
	s.Ended = m.prop("eof-reached") == "yes"
	s.Muted = m.prop("mute") == "yes"
	s.Frames = uint64(max(0, m.number("estimated-frame-number")))
	return s
}

// Open returns after preroll. The caller's context only governs opening;
// an active player remains alive until Close.
func Open(ctx context.Context, cfg Config) (*Player, error) {
	p := &Player{wake: make(chan struct{}, 1), stop: make(chan struct{}), done: make(chan struct{})}
	p.state.Store(&State{Paused: true, Muted: true})
	ready := make(chan error, 1)
	go p.run(cfg, ready)
	select {
	case <-ctx.Done():
		p.Close()
		return nil, ctx.Err()
	case err := <-ready:
		if err != nil {
			return nil, err
		}
		return p, nil
	}
}
func (p *Player) run(cfg Config, ready chan<- error) {
	defer close(p.done)
	m, e := newCore(cfg)
	if e != nil {
		ready <- e
		return
	}
	defer m.destroy(m.h)
	if e = m.cmd("loadfile", cfg.Video, "replace"); e != nil {
		ready <- e
		return
	}
	t := time.NewTicker(33 * time.Millisecond)
	defer t.Stop()
	var s State
	var checked time.Time
	opened := false
	begin := time.Now()
	for {
		select {
		case <-p.stop:
			return
		case <-p.wake:
			p.apply(m)
		case <-t.C:
			s = m.poll(s)
			if s.Ready && s.Err == nil && (!opened || time.Since(checked) > time.Second) {
				s.Info = m.metadata(cfg)
				checked = time.Now()
			}
			if !opened && s.Err == nil {
				valid := s.Ready && s.W > 0 && s.H > 0 && s.VO != "" && !s.Seeking
				if cfg.Audio != "" {
					valid = valid && s.AudioCodec != "" && s.AO != "" && s.OutputRate > 0
				}
				if valid && cfg.RequireFLAC && s.AudioCodec != "flac" {
					s.Err = errors.New("未能解码 FLAC 音轨")
				}
				if !valid && time.Since(begin) > 14*time.Second {
					s.Err = fmt.Errorf("libmpv 载入超时（视频 %s，音频 %s）", s.VO, s.AO)
				}
				if !valid && s.Err == nil {
					continue
				}
			}
			if opened && cfg.Audio != "" && s.AO == "" && !s.Ended {
				s.Err = errors.New("音频设备已断开")
			}
			snap := s
			p.state.Store(&snap)
			if !opened {
				ready <- s.Err
				opened = true
			}
			if s.Err != nil {
				return
			}
		}
	}
}
