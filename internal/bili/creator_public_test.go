package bili

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestCreatorPublic(t *testing.T) {
	if os.Getenv("BILI_SPACE_TEST") != "1" {
		t.Skip("public data")
	}
	c := New(Config{ProfileDir: t.TempDir(), Direct: true})
	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
	defer cancel()
	const mid = 650459184
	p, err := c.SpaceProfile(ctx, mid)
	t.Log("profile", p.Name, p.Level, p.Fans, p.ArchiveCount, p.Banner != "", err)
	v, l, e := c.SpaceStats(ctx, mid)
	t.Log("stats", v, l, e)
	vids, more, fallback, e := c.CreatorUploads(ctx, mid, 1, "pubdate", p.Name, "")
	t.Log("uploads", len(vids), more, fallback, e)
	if len(vids) > 0 {
		d, err := c.VideoDetail(ctx, vids[0].BVID)
		t.Log("season", d.Season != nil, err)
	}
	s, m, e := c.SpaceShelves(ctx, mid, 1, false)
	t.Log("shelves", len(s), m, e)
	if len(s) > 0 {
		vv, mm, ee := c.ShelfVideos(ctx, mid, s[0], 1)
		t.Log(s[0].Kind, s[0].Count, len(vv), mm, ee)
	}
	f, _, e := c.SpaceShelves(ctx, mid, 1, true)
	t.Log("folders", len(f), e)
	arts, e := c.SpaceArticles(ctx, mid, "")
	t.Log("articles", len(arts.Items), e)
	songs, _, e := c.SpaceAudio(ctx, mid, 1)
	t.Log("audio", len(songs), e)
	dyn, e := c.DynamicVideos(ctx, DynamicQuery{MID: mid, Space: true, All: true, IncludeText: true})
	t.Log("dyn", len(dyn.Items), e)
	if err != nil || len(s) == 0 || len(vids) == 0 {
		t.Fail()
	}
}
