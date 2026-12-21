package app

import (
	"context"
	"douyin/internal/bili"
	"douyin/internal/media"
	"errors"
	"github.com/egoist/mygo/ui"
	"time"
)

func liveItem(room bili.LiveRoom) item {
	return item{room: room.RoomID, Badge: "直播中", Video: bili.Video{Title: room.Title, Cover: room.Cover, Owner: bili.Author{MID: room.UID, Name: room.UName, Avatar: room.Face}, Stat: bili.Stat{View: room.Online}, TName: room.AreaName}}
}

func openRoomStream(parent context.Context, api *bili.Client, id int64) (*streamPlayer, error) {
	ctx, cancel := context.WithTimeout(parent, 42*time.Second)
	defer cancel()
	pb, err := api.LivePlayURL(ctx, id, 0)
	if err != nil {
		return nil, err
	}
	for _, url := range pb.URLs {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		call, end := context.WithTimeout(ctx, 12*time.Second)
		live, e := media.OpenLiveWithOptions(call, url, media.StreamOptions{Headers: pb.MediaHeaders, Client: api.MediaClient()})
		if e != nil {
			end()
			continue
		}
		stop := context.AfterFunc(call, func() { live.Close() })
		vp, e := newStreamPlayer(live, false)
		stop()
		failed := e != nil || call.Err() != nil
		end()
		if failed {
			live.Close()
			continue
		}
		vp.room = true
		vp.live.SetMuted(true)
		vp.Pause()
		vp.live.Pause()
		return vp, nil
	}
	return nil, errors.New("暂无可播放的直播线路，请稍后重试")
}

func (a *app) startRoom(p *watch) {
	p.liveRoom = p.room
	a.loadAuthor(p.ctx, &p.author, p.Owner)
	for _, it := range a.current.items {
		if it.room > 0 && it.room != p.room {
			p.related = append(p.related, it)
		}
	}
	go func() {
		vp, err := openRoomStream(p.ctx, a.api, p.room)
		if p.ctx.Err() != nil {
			if vp != nil {
				vp.Close()
			}
			return
		}
		a.post(func() {
			if a.watch != p {
				if vp != nil {
					vp.Close()
				}
				return
			}
			p.loading = false
			if err != nil {
				p.err = problem(err)
				return
			}
			p.vp = vp
			a.sound(p)
			p.lastSaved = time.Now()
			vp.Play()
			vp.live.Play()
		})
	}()
}
func (a *app) roomControls(c *ui.Context, p *watch) {
	ui.Row(c.Key("room-controls")).Absolute().Bottom(0).Left(0).Right(0).Height(48).PaddingX(12).Gap(10).AlignItems(ui.Center).Gradient(ui.RGBA(0, 0, 0, 0), ui.RGBA(0, 0, 0, .86), 180).Children(func() {
		if barIcon(c, choose(p.paused, "barPlay", "barPause"), "播放 / 暂停  Space", true, false, 1).Clicked() {
			p.toggle()
		}
		ui.Text(c, "●  直播中").FontSize(13).TextColor(white)
		ui.Box(c).Grow(1)
		if barIcon(c, "refresh", "重新连接", true, false, 1).Clicked() {
			a.open(p.item)
			return
		}
		a.volumeButton(c, p, 1)
		if barIcon(c, choose(a.theater, "unfill", "theater"), "网页全屏", true, false, 1).Clicked() {
			a.toggleTheater()
		}
		if barIcon(c, choose(a.full, "exit", "full"), "全屏  F", true, false, 1).Clicked() {
			a.fullscreen(!a.full)
		}
	})
}
