package bili

// Four independent pools and quotas follow MARGIN api/space.ts.
import (
	"context"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"strconv"
	"sync"
	"time"
)

const (
	OldFollowing = 1 << iota
	Liked
	Coined
	Saved
	AllClassics = OldFollowing | Liked | Coined | Saved
)

type favPick struct {
	folder int64
	page   int
}
type ClassicRound struct {
	started                 bool
	mids                    []int64
	likes, coins, favorites []Video
	pages                   []favPick
}

func shuffled[T any](s []T) []T {
	rand.Shuffle(len(s), func(i, j int) { s[i], s[j] = s[j], s[i] })
	return s
}
func (c *Client) oldSubscriptions(ctx context.Context, mid string) []int64 {
	var mids []int64
	seen := map[int64]bool{}
	for pn := 1; pn <= 5 && ctx.Err() == nil; pn++ {
		data, _, err := c.getAPI(ctx, "/x/relation/followings", map[string]string{"vmid": mid, "pn": itoa(pn), "ps": "50", "order": "desc"}, false, defaultReferer)
		var out struct {
			List []struct {
				MID flexInt64 `json:"mid"`
			} `json:"list"`
		}
		if err != nil || json.Unmarshal(data, &out) != nil {
			break
		}
		for _, v := range out.List {
			id := int64(v.MID)
			if id > 0 && !seen[id] {
				seen[id] = true
				mids = append(mids, id)
			}
		}
		if len(out.List) < 50 {
			break
		}
	}
	return shuffled(mids)
}
func (c *Client) recentClassics(ctx context.Context, mid, kind string) []Video {
	data, _, err := c.getAPI(ctx, "/x/space/"+kind+"/video", map[string]string{"vmid": mid}, false, defaultReferer)
	if err != nil {
		return nil
	}
	var r struct {
		List []rawVideo `json:"list"`
	}
	if json.Unmarshal(data, &r.List) != nil && json.Unmarshal(data, &r) != nil {
		return nil
	}
	var videos []Video
	for _, row := range r.List {
		v := row.toVideo()
		if v.BVID != "" {
			videos = append(videos, v)
		}
	}
	return shuffled(videos)
}
func (c *Client) classicFolders(ctx context.Context, mid string) []favPick {
	var picks []favPick
	data, _, err := c.getAPI(ctx, "/x/v3/fav/folder/created/list", map[string]string{"up_mid": mid, "pn": "1", "ps": "50"}, false, defaultReferer)
	var r struct {
		List []struct {
			ID    flexInt64 `json:"id"`
			Count int       `json:"media_count"`
		} `json:"list"`
	}
	add := func(id int64, n int) {
		for p := 1; p <= min(10, (n+19)/20); p++ {
			picks = append(picks, favPick{id, p})
		}
	}
	if err == nil && json.Unmarshal(data, &r) == nil && len(r.List) > 0 {
		for _, f := range r.List {
			add(int64(f.ID), f.Count)
		}
	} else {
		fs, _ := c.FavFolders(ctx, 0)
		for _, f := range fs {
			add(f.ID, f.Count)
		}
	}
	return shuffled(picks)[:min(60, len(picks))]
}
func takeClassic(pool *[]Video, limit int, reason string) []Video {
	n := min(limit, len(*pool))
	v := append([]Video(nil), (*pool)[:n]...)
	*pool = (*pool)[n:]
	for i := range v {
		v[i].RcmdReason = reason
	}
	return v
}
func (r *ClassicRound) Next(ctx context.Context, c *Client, mask int) ([]Video, bool, error) {
	if !c.LoggedIn() {
		return nil, false, errors.New("登录后才能看老片回顾")
	}
	mid := strconv.FormatInt(c.CurrentAccount().MID, 10)
	if mask == 0 {
		mask = AllClassics
	}
	quota, authors := 4, 2
	if mask&(mask-1) == 0 {
		quota, authors = 12, 4
	}
	first := !r.started
	var batch [4][]Video
	var group sync.WaitGroup
	if mask&OldFollowing != 0 {
		group.Go(func() {
			if first {
				r.mids = c.oldSubscriptions(ctx, mid)
			}
			selected := r.mids[:min(authors, len(r.mids))]
			r.mids = r.mids[len(selected):]
			cutoff := time.Now().Add(-90 * 24 * time.Hour)
			for i, id := range selected {
				if i > 0 {
					select {
					case <-ctx.Done():
						return
					case <-time.After(100 * time.Millisecond):
					}
				}
				vs, _, _, _ := c.SpaceVideos(ctx, id, 1, "click", "")
				n := 0
				for _, v := range vs {
					if !v.PubDate.IsZero() && v.PubDate.Before(cutoff) {
						v.RcmdReason = "关注老片"
						batch[0] = append(batch[0], v)
						n++
						if n == 3 {
							break
						}
					}
				}
			}
		})
	}
	if mask&Liked != 0 {
		group.Go(func() {
			if first {
				r.likes = c.recentClassics(ctx, mid, "like")
			}
			batch[1] = takeClassic(&r.likes, quota, "赞过")
		})
	}
	if mask&Coined != 0 {
		group.Go(func() {
			if first {
				r.coins = c.recentClassics(ctx, mid, "coin")
			}
			batch[2] = takeClassic(&r.coins, quota, "投币过")
		})
	}
	if mask&Saved != 0 {
		group.Go(func() {
			if first {
				r.pages = c.classicFolders(ctx, mid)
			}
			if len(r.favorites) < quota {
				n := 1
				if len(r.favorites) == 0 {
					n = 2
				}
				n = min(n, len(r.pages))
				var next []Video
				for _, pick := range r.pages[:n] {
					vs, _, _ := c.FavResources(ctx, pick.folder, pick.page)
					for _, v := range vs {
						if !v.Invalid && v.BVID != "" {
							next = append(next, v)
						}
					}
				}
				r.pages = r.pages[n:]
				r.favorites = append(r.favorites, shuffled(next)...)
			}
			batch[3] = takeClassic(&r.favorites, quota, "收藏过")
		})
	}
	group.Wait()
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	r.started = true
	var out []Video
	seen := map[string]bool{}
	for _, b := range batch {
		for _, v := range b {
			if !seen[v.BVID] {
				seen[v.BVID] = true
				out = append(out, v)
			}
		}
	}
	more := len(r.pages)+len(r.mids)+len(r.coins)+len(r.likes)+len(r.favorites) > 0
	if first && !more && len(out) == 0 {
		return nil, false, errors.New("所选来源暂时没有可回顾的视频")
	}
	return shuffled(out), more, nil
}
