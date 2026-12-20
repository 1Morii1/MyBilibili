package bili

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
)

func (c *Client) HomeDislike(ctx context.Context, v Video, author, undo bool) error {
	if err := c.requireLogin(); err != nil {
		return err
	}
	if v.AID <= 0 || v.Exposure == nil {
		return errors.New("这条视频不支持反馈")
	}
	path := "/x/web-interface/feedback/dislike"
	if undo {
		path += "/cancel"
	}
	reason := "1"
	if author {
		reason = "4"
	}
	_, _, err := c.postAPI(ctx, path, url.Values{
		"app_id": {"100"}, "platform": {"5"}, "from_spmid": {""}, "spmid": {"333.1007.0.0"}, "goto": {"av"},
		"id": {strconv.FormatInt(v.AID, 10)}, "mid": {strconv.FormatInt(v.Owner.MID, 10)},
		"track_id": {v.Exposure.track}, "feedback_page": {"1"}, "reason_id": {reason},
	}, defaultReferer)
	return err
}

// Fetch counters only, without fetching messages or marking anything as read.
func (c *Client) HomeCounts(ctx context.Context, baseline string) (messages, updates int, base string) {
	if !c.LoggedIn() {
		return
	}
	const vc = "https://api.vc.bilibili.com"
	data, _, err := c.getAPIAt(ctx, vc, "/x/im/web/msgfeed/unread", map[string]string{"build": "0", "mobi_app": "web"}, false, defaultReferer)
	if err != nil {
		data, _, _ = c.getAPI(ctx, "/x/msgfeed/unread", nil, false, defaultReferer)
	}
	var counts map[string]flexInt64
	if json.Unmarshal(data, &counts) == nil {
		for _, key := range []string{"reply", "at", "like", "sys_msg"} {
			messages += int(counts[key])
		}
	}
	data, _, _ = c.getAPIAt(ctx, vc, "/session_svr/v1/session_svr/single_unread", map[string]string{"unread_type": "0", "show_unfollow_list": "1", "show_dustbin": "1"}, false, defaultReferer)
	var chats map[string]flexInt64
	if json.Unmarshal(data, &chats) == nil {
		messages += int(chats["follow_unread"] + chats["unfollow_unread"])
	}
	if baseline == "" {
		data, _, _ = c.getAPI(ctx, "/x/polymer/web-dynamic/v1/feed/all", map[string]string{"type": "all", "page": "1", "timezone_offset": "-480"}, true, defaultReferer)
	} else {
		data, _, _ = c.getAPI(ctx, "/x/polymer/web-dynamic/v1/feed/all/update", map[string]string{"type": "all", "update_baseline": baseline}, false, defaultReferer)
	}
	var r struct {
		Baseline flexString `json:"update_baseline"`
		Count    flexInt64  `json:"update_num"`
	}
	if json.Unmarshal(data, &r) == nil && baseline == "" {
		baseline = string(r.Baseline)
	}
	return messages, int(r.Count), baseline
}
