package bili

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// CreatorUploads supplements a restricted preview with the public collections
// visible on the creator's space. Keep the request budget bounded, including
// for channels with thousands of uploads. Large collections have their own pager.
func (c *Client) CreatorUploads(ctx context.Context, mid int64, page int, order, name, keyword string) ([]Video, bool, bool, error) {
	videos, more, preview, err := c.spaceSearch(ctx, mid, page, order, name, keyword, true)
	if !preview || err != nil {
		return videos, more, preview, err
	}
	shelves, _, _ := c.SpaceShelves(ctx, mid, 1, false)
	seen := map[string]int{}
	for idx, v := range videos {
		seen[v.BVID] = idx
	}
	budget := 6
	for _, s := range shelves {
		for n := 1; budget > 0 && ctx.Err() == nil; n++ {
			budget--
			batch, next, e := c.ShelfVideos(ctx, mid, s, n)
			if e != nil || len(batch) == 0 {
				break
			}
			for _, v := range batch {
				if v.Owner.MID != mid || !strings.Contains(strings.ToLower(v.Title), strings.ToLower(keyword)) {
					continue
				}
				v.Owner.Name = cmp.Or(v.Owner.Name, name)
				if idx, ok := seen[v.BVID]; ok {
					videos[idx].Stat.Danmaku = max(videos[idx].Stat.Danmaku, v.Stat.Danmaku)
					continue
				}
				seen[v.BVID] = len(videos)
				videos = append(videos, v)
			}
			if !next {
				break
			}
		}
	}
	slices.SortStableFunc(videos, func(a, b Video) int {
		if order == "click" {
			return cmp.Compare(b.Stat.View, a.Stat.View)
		}
		return b.PubDate.Compare(a.PubDate)
	})
	return videos, false, true, nil
}

type Shelf struct {
	Kind         string // season, series or folder
	ID           int64
	Title, Cover string
	Count        int
}

func (c *Client) spaceData(ctx context.Context, mid int64, path string, args map[string]string, dst any) error {
	if mid <= 0 {
		return errors.New("无效的 UP 主")
	}
	raw, _, err := c.getAPI(ctx, path, args, false, fmt.Sprintf("https://space.bilibili.com/%d/", mid))
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, dst)
}

// Keep optional statistics independent of the profile card. Some accounts
// return the public card but restrict this endpoint.
func (c *Client) SpaceStats(ctx context.Context, mid int64) (plays, likes int64, err error) {
	var d struct {
		Archive struct{ View *flexInt64 }
		Likes   flexInt64
	}
	err = c.spaceData(ctx, mid, "/x/space/upstat", map[string]string{"mid": strconv.FormatInt(mid, 10)}, &d)
	if err != nil {
		return
	}
	if d.Archive.View == nil {
		return 0, 0, errors.New("播放统计暂不可用")
	}
	return int64(*d.Archive.View), int64(d.Likes), nil
}

type shelfEntry struct {
	Meta struct {
		Season      flexInt64 `json:"season_id"`
		Series      flexInt64 `json:"series_id"`
		Name, Cover string
		Total       flexInt64
	}
	Archives []struct{ Pic string }
}

func (c *Client) SpaceShelves(ctx context.Context, mid int64, page int, folders bool) ([]Shelf, bool, error) {
	var list []Shelf
	id := strconv.FormatInt(mid, 10)
	if folders {
		var d struct {
			List  []rawCollection
			Count flexInt64
			More  *flexBool `json:"has_more"`
		}
		err := c.spaceData(ctx, mid, "/x/v3/fav/folder/created/list", map[string]string{"up_mid": id, "pn": itoa(page), "ps": "20"}, &d)
		if err != nil {
			return nil, false, err
		}
		for _, entry := range d.List {
			f := entry.collection()
			if f.ID > 0 {
				list = append(list, Shelf{"folder", f.ID, f.Title, f.Cover, f.Count})
			}
		}
		more := page*20 < int(d.Count)
		if d.More != nil {
			more = bool(*d.More)
		}
		return list, more, nil
	}
	var d struct {
		Items struct {
			Seasons []shelfEntry `json:"seasons_list"`
			Series  []shelfEntry `json:"series_list"`
			Page    struct{ Total flexInt64 }
		} `json:"items_lists"`
	}
	args := map[string]string{"mid": id, "page_num": itoa(page), "page_size": "20"}
	err := c.spaceData(ctx, mid, "/x/polymer/web-space/seasons_series_list", args, &d)
	if err != nil {
		return nil, false, err
	}
	add := func(entries []shelfEntry, kind string) {
		for _, entry := range entries {
			m := entry.Meta
			key := m.Season
			if kind == "series" {
				key = m.Series
			}
			if key <= 0 {
				continue
			}
			if m.Cover == "" && len(entry.Archives) > 0 {
				m.Cover = entry.Archives[0].Pic
			}
			list = append(list, Shelf{kind, int64(key), cleanHTMLText(m.Name), NormalizeImageURL(m.Cover), int(m.Total)})
		}
	}
	add(d.Items.Seasons, "season")
	add(d.Items.Series, "series")
	return list, page*20 < int(d.Items.Page.Total), nil
}
func (c *Client) ShelfVideos(ctx context.Context, mid int64, s Shelf, page int) ([]Video, bool, error) {
	if s.ID <= 0 {
		return nil, false, errors.New("无效的合集")
	}
	id, key := strconv.FormatInt(mid, 10), strconv.FormatInt(s.ID, 10)
	path := "/x/polymer/web-space/seasons_archives_list"
	args := map[string]string{"mid": id, "season_id": key, "page_num": itoa(page), "page_size": "30", "sort_reverse": "false"}
	switch s.Kind {
	case "folder":
		p, err := c.collectionPage(ctx, Collection{ID: s.ID}, mid, page)
		return p.videos(), p.more((page-1)*20 + len(p.Medias)), err
	case "series":
		path = "/x/series/archives"
		args = map[string]string{"mid": id, "series_id": key, "pn": itoa(page), "ps": "30", "only_normal": "true", "sort": "desc"}
	}
	var d struct {
		Archives   []rawVideo
		Page, Meta struct{ Total flexInt64 }
	}
	if err := c.spaceData(ctx, mid, path, args, &d); err != nil {
		return nil, false, err
	}
	out := make([]Video, 0, len(d.Archives))
	for _, r := range d.Archives {
		v := r.toVideo()
		if v.Owner.MID == 0 {
			v.Owner.MID = mid
		}
		if v.BVID != "" {
			out = append(out, v)
		}
	}
	total := cmp.Or(int(d.Page.Total), int(d.Meta.Total), s.Count)
	return out, page*30 < total || total == 0 && len(out) == 30, nil
}

func (c *Client) SpaceArticles(ctx context.Context, mid int64, offset string) (DynamicPage, error) {
	var d struct {
		Items []struct {
			ID      flexString `json:"opus_id"`
			Content string
			Cover   struct{ URL string }
		}
		Offset flexString
		More   flexBool `json:"has_more"`
	}
	err := c.spaceData(ctx, mid, "/x/polymer/web-dynamic/v1/opus/feed/space", map[string]string{"host_mid": strconv.FormatInt(mid, 10), "offset": offset, "type": "all"}, &d)
	if err != nil {
		return DynamicPage{}, err
	}
	p := DynamicPage{NextOffset: string(d.Offset), HasMore: bool(d.More) && d.Offset != "" && string(d.Offset) != offset}
	for _, i := range d.Items {
		if _, e := strconv.ParseUint(string(i.ID), 10, 64); e != nil {
			continue
		}
		p.Items = append(p.Items, Video{Title: cmp.Or(i.Content, "查看图文"), Cover: NormalizeImageURL(i.Cover.URL), Link: "https://www.bilibili.com/opus/" + string(i.ID)})
	}
	return p, nil
}
func (c *Client) SpaceAudio(ctx context.Context, mid int64, page int) ([]Video, bool, error) {
	var d struct {
		Data []struct {
			ID, Duration, Passtime      flexInt64
			Title, Cover, Author, Uname string
			Statistic                   struct{ Play flexInt64 }
		}
		PageCount flexInt64
	}
	err := c.spaceData(ctx, mid, "/audio/music-service/web/song/upper", map[string]string{"uid": strconv.FormatInt(mid, 10), "pn": itoa(page), "ps": "30", "order": "1"}, &d)
	if err != nil {
		return nil, false, err
	}
	var out []Video
	for _, r := range d.Data {
		if r.ID <= 0 {
			continue
		}
		v := Video{Title: cmp.Or(r.Title, "音频"), Cover: NormalizeImageURL(r.Cover), Link: fmt.Sprintf("https://www.bilibili.com/audio/au%d", r.ID), Owner: Author{MID: mid, Name: cmp.Or(r.Author, r.Uname)}, Duration: time.Duration(r.Duration) * time.Second}
		v.Stat.View = int64(r.Statistic.Play)
		if r.Passtime > 0 {
			v.PubDate = time.Unix(int64(r.Passtime), 0)
		}
		out = append(out, v)
	}
	return out, page < int(d.PageCount), nil
}
