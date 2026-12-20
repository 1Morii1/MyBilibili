package bili

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreatorPaging(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		var data string
		switch r.URL.Path {
		case "/x/web-interface/nav":
			data = `{"wbi_img":{"img_url":"https://i.example/12345678901234567890123456789012.png","sub_url":"https://i.example/12345678901234567890123456789012.png"}}`
		case "/x/space/upstat":
			data = `{"archive":{"view":8088},"likes":567}`
		case "/x/space/wbi/arc/search":
			if q.Get("keyword") != "课" || q.Get("order") != "click" {
				t.Error("missing search parameters")
			}
			if q.Get("pn") == "2" {
				fmt.Fprint(w, `{"code":-352}`)
				return
			}
			data = `{"list":{"vlist":[{"bvid":"BV1","title":"第一课"}]},"page":{"ps":20,"count":21}}`
		case "/x/polymer/web-space/seasons_series_list":
			data = `{"items_lists":{"page":{"total":2},"seasons_list":[{"meta":{"season_id":7,"name":"合集","total":31},"archives":[{"pic":"//i0.hdslb.com/a.jpg"}]}],"series_list":[{"meta":{"series_id":7,"name":"系列","total":1}}]}}`
		case "/x/polymer/web-space/seasons_archives_list":
			if q.Get("season_id") != "7" || q.Get("page_size") != "30" {
				t.Error("season query")
			}
			if q.Get("page_num") == "1" {
				data = `{"archives":[{"bvid":"BV1","title":"第一课","stat":{"view":25}},{"bvid":"BV2","title":"第二课","stat":{"view":50}}],"page":{"total":31}}`
			} else {
				data = `{"archives":[{"bvid":"BV3","title":"第三课","stat":{"view":60}},{"bvid":"BV4","title":"无关视频"}],"page":{"total":31}}`
			}
		case "/x/series/archives":
			if q.Get("series_id") != "7" || q.Get("pn") != "1" {
				t.Error("series query")
			}
			data = `{"archives":[{"bvid":"BV1","title":"第一课"},{"bvid":"BV8","title":"别人的课","owner":{"mid":44}}]}`
		case "/x/v3/fav/folder/created/list":
			if q.Get("up_mid") != "99" {
				t.Error("wrong owner")
			}
			data = `{"list":[{"id":11,"title":"书签","media_count":12}],"count":1}`
		case "/x/polymer/web-dynamic/v1/opus/feed/space":
			data = `{"items":[{"opus_id":"1555677889922233445","content":"图文测试"}],"offset":"next","has_more":true}`
		case "/audio/music-service/web/song/upper":
			data = `{"data":[{"id":77,"title":"音乐测试","duration":200}],"pageCount":1}`
		default:
			data = "{}"
		}
		fmt.Fprintf(w, `{"code":0,"data":%s}`, data)
	}))
	defer server.Close()
	c := New(Config{ProfileDir: t.TempDir(), BaseURL: server.URL, WebURL: server.URL})
	ctx := t.Context()
	v, l, e := c.SpaceStats(ctx, 99)
	if e != nil || v != 8088 || l != 567 {
		t.Fatal(v, l, e)
	}
	sets, more, e := c.SpaceShelves(ctx, 99, 1, false)
	if e != nil || more || len(sets) != 2 || sets[0].Cover == "" || sets[1].Kind != "series" {
		t.Fatal(sets, e)
	}
	folders, _, e := c.SpaceShelves(ctx, 99, 1, true)
	if e != nil || len(folders) != 1 || folders[0].ID != 11 {
		t.Fatal(folders, e)
	}
	one, more, preview, e := c.CreatorUploads(ctx, 99, 1, "click", "", "课")
	if e != nil || !more || preview || len(one) != 1 {
		t.Fatal(e, more, preview)
	}
	two, more, preview, e := c.CreatorUploads(ctx, 99, 2, "click", "", "课")
	if e != nil || more || !preview || len(two) != 3 || two[0].BVID != "BV3" {
		t.Fatal(two, e, more, preview)
	}
	articles, e := c.SpaceArticles(ctx, 99, "")
	if e != nil || !articles.HasMore || len(articles.Items) != 1 || articles.Items[0].Link != "https://www.bilibili.com/opus/1555677889922233445" {
		t.Fatal(articles, e)
	}
	songs, more, e := c.SpaceAudio(ctx, 99, 1)
	if e != nil || more || len(songs) != 1 || songs[0].Link != "https://www.bilibili.com/audio/au77" {
		t.Fatal(songs, e)
	}
}
