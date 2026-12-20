package bili

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestMarginRecommendationProtocol(t *testing.T) {
	var s HomeSession
	now := time.Unix(10000, 0)
	check := func(refresh bool, expected map[string]string) {
		t.Helper()
		got := s.params(now, refresh, 7)
		if got["y_num"] != "7" || got["device"] != "win" || got["web_location"] != "1430650" {
			t.Fatal(got)
		}
		for k, v := range expected {
			if got[k] != v {
				t.Fatalf("%s = %q want %q", k, got[k], v)
			}
		}
	}
	check(false, map[string]string{"ps": "10", "fresh_idx": "0", "fresh_idx_1h": "0", "fetch_row": "1", "fresh_type": "0", "brush": "0", "last_showlist": ""})
	v, e := s.accept([]byte(`{"item":[{"goto":"av","id":8,"bvid":"BVtest","track_id":"test"},{"goto":"ad","business_info":{"src_id":45,"archive":{"aid":79}}},{"goto":"av","id":11,"bvid":"BV11","is_ad":true},{"goto":"live","id":42}]}`))
	if e != nil || len(v) != 1 || v[0].Exposure.track != "test" {
		t.Fatal(v, e)
	}
	check(false, map[string]string{"ps": "12", "fresh_type": "4", "fetch_row": "4", "brush": "1", "last_showlist": "av_n_8,ad_n_45_79,av_n_11,live_n_42"})
	more, e := s.accept([]byte(`{"item":[{"goto":"av","aid":13,"bvid":"BV13"}]}`))
	if e != nil {
		t.Fatal(e)
	}
	s.Observe(v[0].Exposure, false)
	s.Observe(more[0].Exposure, true)
	check(true, map[string]string{"fresh_type": "5", "brush": "0", "ps": "10", "fetch_row": "1", "fresh_idx": "2", "last_clicklist": "av_13", "last_showlist": "av_8,ad_n_45_79,av_n_11,live_n_42;av_13"})
	now = now.Add(61 * time.Minute)
	check(false, map[string]string{"fresh_type": "4", "brush": "2", "ps": "12", "fetch_row": "4", "fresh_idx_1h": "1", "fresh_idx": "3"})
	for i := range 58 {
		list, err := s.accept([]byte(fmt.Sprintf(`{"item":[{"goto":"av","id":%d,"bvid":"BVtest"}]}`, i+100)))
		if err != nil {
			t.Fatal(err)
		}
		s.Observe(list[0].Exposure, true)
	}
	q := s.params(now, true, 6)
	if len(strings.Split(q["last_showlist"], ";")) != 50 || len(strings.Split(q["last_clicklist"], ",")) != 50 {
		t.Fatal("unexpected history length")
	}
}
