package media

import (
	"context"
	"errors"
	"strings"
)

// ExposeDASHFiles keeps DASH video and audio separate for libmpv. It uses
// the same range accelerator and backup URLs as the native DASH player.
func ExposeDASHFiles(ctx context.Context, opts StreamOptions) (video, audio string, release func(), err error) {
	if opts.DASH == nil || opts.DASH.Accel == nil || len(opts.DASH.Video.URLs) == 0 {
		return "", "", nil, errors.New("缺少 DASH 轨道")
	}
	d := *opts.DASH
	d.externalSplit = true
	d.ForceMuxedFMP4 = false
	opts.DASH = &d
	opts.passthrough = true
	u, done, e := localProxy.registerOptions(ctx, d.Video.URLs[0], opts, true)
	if e != nil {
		return "", "", nil, e
	}
	prefix, ok := strings.CutSuffix(u, "stream.m3u8")
	if !ok {
		done()
		return "", "", nil, errors.New("无法识别媒体路径")
	}
	if d.Audio != nil {
		audio = prefix + dashAudioFile
	}
	return prefix + dashVideoFile, audio, done, nil
}
