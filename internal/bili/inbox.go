package bili

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

type Notice struct {
	Title, Text, Quote, Avatar, BVID, When string
	Talker                                 int64
	Unread                                 int
}
type NoticeCursor struct{ ID, Time string }

type noticeUser struct {
	Nickname, Name, Avatar, Face string
	Pic                          string `json:"pic_url"`
}
type msgData struct {
	Content   string
	Sender    flexInt64 `json:"sender_uid"`
	Status    flexInt64 `json:"msg_status"`
	Type      flexInt64 `json:"msg_type"`
	Timestamp flexInt64
}

func (m msgData) preview() string {
	if m.Status == 1 || m.Type == 5 {
		return "消息已撤回"
	}
	var p struct{ Content, Text, Title string }
	if json.Unmarshal([]byte(m.Content), &p) == nil {
		return cmp.Or(p.Content, p.Text, p.Title, "[图片或卡片]")
	}
	return m.Content
}
func noticeTime(t int64) string {
	if t <= 0 {
		return ""
	}
	return time.Unix(t, 0).Format("2006-01-02 15:04")
}

type noticeGroup struct {
	Items []struct {
		User  noticeUser
		Users []noticeUser
		Item  struct {
			Title, URI string
			Source     string `json:"source_content"`
			Reply      string `json:"target_reply_content"`
			Root       string `json:"root_reply_content"`
		}
		Reply flexInt64 `json:"reply_time"`
		At    flexInt64 `json:"at_time"`
		Like  flexInt64 `json:"like_time"`
	}
	Cursor struct {
		ID, Time flexString
		End      flexBool `json:"is_end"`
	}
}

// Inbox only reads data. Loading previews does not acknowledge private conversations.
func (c *Client) Inbox(ctx context.Context, kind string, peer int64, after NoticeCursor) ([]Notice, NoticeCursor, error) {
	var list []Notice
	var next NoticeCursor
	if err := c.requireLogin(); err != nil {
		return nil, next, err
	}
	get := func(host, path string, q map[string]string, dest any) error {
		if host == "" || c.baseURL != defaultBaseURL {
			host = c.baseURL
		}
		raw, _, e := c.getAPIAt(ctx, host, path, q, false, "https://message.bilibili.com/")
		if e != nil {
			return e
		}
		return json.Unmarshal(raw, dest)
	}
	const vc = "https://api.vc.bilibili.com"
	switch kind {
	case "私信":
		if peer > 0 {
			var d struct{ Messages []msgData }
			err := get(vc, "/svr_sync/v1/svr_sync/fetch_session_msgs", map[string]string{"talker_id": strconv.FormatInt(peer, 10), "session_type": "1", "size": "30"}, &d)
			if err != nil {
				return nil, next, err
			}
			for _, m := range d.Messages {
				name := "对方"
				if int64(m.Sender) == c.CurrentAccount().MID {
					name = "我"
				}
				list = append(list, Notice{Title: name, Text: m.preview(), When: noticeTime(int64(m.Timestamp))})
			}
			return list, next, nil
		}
		var d struct {
			Sessions []struct {
				Peer    flexInt64  `json:"talker_id"`
				TS      flexInt64  `json:"session_ts"`
				Unread  flexInt64  `json:"unread_count"`
				Account noticeUser `json:"account_info"`
				Msg     msgData    `json:"last_msg"`
			} `json:"session_list"`
			More flexBool `json:"has_more"`
		}
		q := map[string]string{"session_type": "1", "group_fold": "1", "unfollow_fold": "0", "sort_rule": "2"}
		if after.Time != "" {
			q["end_ts"] = after.Time
		}
		if err := get(vc, "/session_svr/v1/session_svr/get_sessions", q, &d); err != nil {
			return nil, next, err
		}
		for _, v := range d.Sessions {
			if v.Peer <= 0 {
				continue
			}
			list = append(list, Notice{Title: cmp.Or(v.Account.Name, fmt.Sprintf("UID %d", v.Peer)), Text: v.Msg.preview(), Avatar: NormalizeImageURL(v.Account.Pic), Talker: int64(v.Peer), When: noticeTime(int64(v.Msg.Timestamp)), Unread: int(v.Unread)})
			if d.More && v.TS > 0 {
				next.Time = fmt.Sprint(v.TS)
			}
		}
	case "系统通知":
		var d struct {
			Messages []struct {
				Title, Content string
				Time           string `json:"time_at"`
				Cursor         flexString
			} `json:"system_notify_list"`
		}
		q := map[string]string{"csrf": c.csrfToken(), "page_size": "20"}
		if after.ID != "" {
			q["cursor"] = after.ID
		}
		if err := get("https://message.bilibili.com", "/x/sys-msg/query_user_notify", q, &d); err != nil {
			return nil, next, err
		}
		for _, v := range d.Messages {
			list = append(list, Notice{Title: cmp.Or(v.Title, kind), Text: cleanHTMLText(v.Content), When: v.Time})
			if len(d.Messages) >= 20 {
				next.ID = string(v.Cursor)
			}
		}
	default:
		key := map[string]string{"回复我的": "reply", "收到的赞": "like", "@我": "at"}[kind]
		if key == "" {
			return nil, next, fmt.Errorf("未知消息类型")
		}
		q := map[string]string{"platform": "web"}
		if after.ID != "" {
			q["id"] = after.ID
			q[key+"_time"] = after.Time
		}
		var d struct {
			noticeGroup
			Total noticeGroup
		}
		if err := get("", "/x/msgfeed/"+key, q, &d); err != nil {
			return nil, next, err
		}
		page := d.noticeGroup
		if key == "like" {
			page = d.Total
		}
		for _, v := range page.Items {
			user := v.User
			if len(v.Users) > 0 {
				user = v.Users[0]
			}
			list = append(list, Notice{Title: cmp.Or(user.Nickname, user.Name, kind), Text: cleanHTMLText(cmp.Or(v.Item.Source, v.Item.Title)), Quote: cleanHTMLText(cmp.Or(v.Item.Reply, v.Item.Root)), BVID: ExtractBVID(v.Item.URI), Avatar: NormalizeImageURL(cmp.Or(user.Avatar, user.Face)), When: noticeTime(int64(cmp.Or(v.Reply, v.At, v.Like)))})
		}
		if !page.Cursor.End && page.Cursor.ID != "" {
			next = NoticeCursor{string(page.Cursor.ID), string(page.Cursor.Time)}
		}
	}
	if next == after || len(list) == 0 {
		next = NoticeCursor{}
	}
	return list, next, nil
}
