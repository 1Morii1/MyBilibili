package bili

// Homepage protocol adapted from MARGIN src/content/api/feed.ts (MIT).
// A session belongs to one account in one window. Display and click records
// are short-lived and are only included on subsequent homepage requests.
import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Exposure struct {
	shown, clicked string
	visible        bool
	track          string
}
type HomeSession struct {
	queue                               sync.Mutex
	mu                                  sync.Mutex
	initialized                         bool
	start                               time.Time
	index, hourly, row, scroll, refresh int
	groups                              [][]*Exposure
	clicks                              []string
}

func (s *HomeSession) Observe(r *Exposure, click bool) {
	if r == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r.visible = true
	if click {
		s.clicks = append(s.clicks, r.clicked)
		if len(s.clicks) > 50 {
			s.clicks = s.clicks[1:]
		}
	}
}
func (s *HomeSession) params(now time.Time, refresh bool, cols int) map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.start.IsZero() {
		s.start = now
	}
	typ, size := 4, 12
	if !s.initialized {
		typ, size = 0, 10
	} else if refresh {
		typ, size = 5, 10
	}
	if now.Sub(s.start) > time.Hour {
		s.hourly = 1
		s.start = now
	}
	if typ != 4 {
		s.row = -2
	}
	s.row += 3
	brush := s.scroll
	if typ == 5 {
		brush = s.refresh
		s.refresh++
	} else {
		s.scroll++
	}
	groups := make([]string, len(s.groups))
	for i, g := range s.groups {
		records := make([]string, len(g))
		for j, r := range g {
			records[j] = r.shown
			if r.visible {
				records[j] = strings.Replace(r.shown, "_n_", "_", 1)
			}
		}
		groups[i] = strings.Join(records, ",")
	}
	q := map[string]string{
		"web_location": "1430650", "feed_version": "V8", "homepage_ver": "1", "fresh_type": itoa(typ),
		"y_num": itoa(cols), "last_y_num": "0", "screen": "", "device": "win",
		"ps": itoa(size), "domestic_zh_ps": itoa(size), "domestic_other_ps": itoa(size), "overseas_zh_ps": itoa(size), "overseas_other_ps": "15",
		"fresh_idx": itoa(s.index), "fresh_idx_1h": itoa(s.hourly), "fetch_row": itoa(s.row), "brush": itoa(brush),
		"last_showlist": strings.Join(groups, ";"), "last_clicklist": strings.Join(s.clicks, ","),
	}
	s.index++
	s.hourly++
	return q
}

type rawHomeRow struct {
	rawVideo
	Track    string          `json:"track_id"`
	Ad       flexBool        `json:"is_ad"`
	CardType string          `json:"card_type"`
	AdInfo   json.RawMessage `json:"ad_info"`
	Business struct {
		Src     flexString `json:"src_id"`
		Archive struct {
			AID flexInt64 `json:"aid"`
		} `json:"archive"`
	} `json:"business_info"`
}

func (s *HomeSession) accept(data []byte) ([]Video, error) {
	var p struct {
		Items []rawHomeRow `json:"item"`
	}
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, err
	}
	if p.Items == nil {
		return nil, errors.New("推荐内容暂时不可用")
	}
	var group []*Exposure
	var vs []Video
	for _, it := range p.Items {
		id := string(it.Business.Src)
		if it.AID > 0 {
			id = strconv.FormatInt(int64(it.AID), 10)
		}
		if it.ID > 0 {
			id = strconv.FormatInt(int64(it.ID), 10)
		}
		var rec *Exposure
		if id != "" && it.Goto != "" {
			rec = &Exposure{track: it.Track, shown: it.Goto + "_n_" + id, clicked: it.Goto + "_" + id}
			if it.Goto == "ad" && it.Business.Archive.AID > 0 {
				rec.shown += "_" + strconv.FormatInt(int64(it.Business.Archive.AID), 10)
			}
			group = append(group, rec)
		}
		if it.Goto != "av" || it.BVID == "" || bool(it.Ad) || it.CardType == "ad" || len(it.AdInfo) > 0 && string(it.AdInfo) != "null" && string(it.AdInfo) != "false" {
			continue
		}
		v := it.toVideo()
		v.Exposure = rec
		vs = append(vs, v)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.initialized = true
	if len(group) > 0 {
		s.groups = append(s.groups, group)
	}
	n := 0
	for i := len(s.groups) - 1; i >= 0; i-- {
		n += len(s.groups[i])
		if n >= 50 {
			s.groups = s.groups[i:]
			break
		}
	}
	return vs, nil
}
func (s *HomeSession) Batch(ctx context.Context, c *Client, refresh bool, cols int) ([]Video, error) {
	s.queue.Lock()
	defer s.queue.Unlock()
	var out []Video
	for i := 0; i < 2; i++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		q := s.params(c.now(), refresh && i == 0, cols)
		data, _, err := c.getAPI(ctx, "/x/web-interface/wbi/index/top/feed/rcmd", q, true, defaultReferer)
		if err != nil {
			return nil, err
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		vs, err := s.accept(data)
		if err != nil {
			return nil, err
		}
		out = append(out, vs...)
	}
	return out, nil
}

// FollowedSubmissions excludes forwarded posts, paid placements, series and live notices.
func (c *Client) FollowedSubmissions(ctx context.Context, offset string) (DynamicPage, error) {
	if err := c.requireLogin(); err != nil {
		return DynamicPage{}, err
	}
	data, _, err := c.getAPI(ctx, "/x/polymer/web-dynamic/v1/feed/all", map[string]string{"type": "video", "offset": offset, "timezone_offset": "-480", "features": "itemOpusStyle,listOnlyfans,onlyfansVote,onlyfansAssetsV2"}, false, "https://t.bilibili.com/")
	if err != nil {
		return DynamicPage{}, err
	}
	var r struct {
		Items []struct {
			rawDynamicItem
			Ad     flexBool        `json:"is_ad"`
			AdInfo json.RawMessage `json:"ad_info"`
		} `json:"items"`
		Offset string `json:"offset"`
		More   bool   `json:"has_more"`
	}
	if err = json.Unmarshal(data, &r); err != nil {
		return DynamicPage{}, err
	}
	p := DynamicPage{NextOffset: r.Offset, HasMore: r.More && r.Offset != "" && r.Offset != offset}
	for _, row := range r.Items {
		if row.Type != "DYNAMIC_TYPE_AV" || bool(row.Ad) || len(row.AdInfo) > 0 && string(row.AdInfo) != "null" {
			continue
		}
		if v, ok := row.card(false); ok && v.Title != "" && v.BVID != "" {
			p.Items = append(p.Items, v)
		}
	}
	return p, nil
}
