package bili

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
)

// Following lists accounts independently of the activity feed, including
// creators who haven't posted a recent video. Search is server-paginated.
func (c *Client) Following(ctx context.Context, page int, query string) ([]Author, int, bool, error) {
	if e := c.requireLogin(); e != nil {
		return nil, 0, false, e
	}
	mid, e := c.signedInMID(ctx)
	if e != nil {
		return nil, 0, false, e
	}
	const size = 30
	page = max(1, page)
	key := strconv.FormatInt(mid, 10)
	path := "/x/relation/followings"
	q := map[string]string{"vmid": key, "pn": itoa(page), "ps": itoa(size)}
	if name := strings.TrimSpace(query); name != "" {
		path += "/search"
		q["name"] = name
	} else {
		q["order"] = "mtime"
	}
	data, _, e := c.getAPI(ctx, path, q, false, "https://space.bilibili.com/"+key+"/relation/follow")
	if e != nil {
		return nil, 0, false, e
	}
	var r struct {
		Total flexInt64
		List  []struct {
			MID         flexInt64
			Uname, Face string
		}
	}
	if e = json.Unmarshal(data, &r); e != nil {
		return nil, 0, false, e
	}
	var items []Author
	for _, u := range r.List {
		if u.MID > 0 {
			items = append(items, Author{MID: int64(u.MID), Name: u.Uname, Avatar: NormalizeImageURL(u.Face)})
		}
	}
	return items, int(r.Total), len(r.List) >= size && (r.Total <= 0 || page*size < int(r.Total)), nil
}
