package app

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"douyin/internal/bili"
	"github.com/egoist/mygo/ui"
)

type day struct {
	Local, Cloud      int
	First, CloudFirst string
}

func (d day) seconds() int {
	if d.Local >= 60 {
		return d.Local
	}
	return max(d.Local, d.Cloud)
}
func (d day) first() string {
	if d.First != "" {
		return d.First
	}
	return d.CloudFirst
}

type activity struct {
	Baseline string
	Days     map[string]day
	LastSync time.Time
}
type dashboard struct {
	messages, updates int
	nextPoll          time.Time
	activity
	account         int64
	file            string
	month           bool
	monthOffset     int
	lastInput, beat time.Time
	px, py          float32
	syncing         bool
	syncCancel      context.CancelFunc
	retry           time.Time
	climate         climate
}

const dateLayout = "2006-01-02"

func (a *app) startStats(now time.Time) {
	d := &a.dashboard
	if d.syncCancel != nil {
		d.syncCancel()
	}
	d.account = a.api.CurrentAccount().MID
	d.activity = activity{}
	d.nextPoll = time.Time{}
	d.messages, d.updates = 0, 0
	d.syncing = false
	d.retry = time.Time{}
	d.file = filepath.Join(filepath.Dir(a.config), fmt.Sprintf("activity-%d.json", d.account))
	if data, e := os.ReadFile(d.file); e == nil {
		_ = json.Unmarshal(data, &d.activity)
	}
	if d.Days == nil {
		d.Days = map[string]day{}
	}
	for k := range d.Days {
		if k < now.AddDate(-1, -1, 0).Format(dateLayout) {
			delete(d.Days, k)
		}
	}
	k := now.Format(dateLayout)
	v := d.Days[k]
	if v.First == "" {
		v.First = now.Format("15:04")
	}
	d.Days[k] = v
	d.lastInput = now
	d.beat = now
	d.store()
}
func (d *dashboard) store() {
	if d.file == "" {
		return
	}
	b, e := json.Marshal(d.activity)
	if e == nil && os.WriteFile(d.file+".tmp", b, 0600) == nil {
		_ = os.Rename(d.file+".tmp", d.file)
	}
}
func (a *app) tick(c *ui.Context, root ui.Element) {
	if a.win == nil {
		return
	}
	d := &a.dashboard
	now := time.Now()
	if d.file == "" || d.account != a.api.CurrentAccount().MID {
		a.startStats(now)
	}
	x, y, hover := root.PointerPosition()
	if hover && (x != d.px || y != d.py) || len(c.KeysDown()) > 0 || root.Pressed() {
		d.lastInput = now
		d.px = x
		d.py = y
	}
	if now.Sub(d.beat) >= 15*time.Second {
		a.flushStats(now, c.WindowActive())
	}
	c.After(max(100*time.Millisecond, 15*time.Second-now.Sub(d.beat)))
	if a.watch == nil && a.current.front() {
		if c.WindowActive() {
			a.pollCounts(now)
		}
		if !a.pref.HideStats && d.account > 0 && now.Sub(d.LastSync) > 6*time.Hour && now.After(d.retry) {
			a.syncStats(false)
		}
		if !a.pref.HideWeather {
			a.ensureWeather(now)
		}
	}
}
func (a *app) flushStats(now time.Time, active bool) {
	d := &a.dashboard
	if d.beat.IsZero() {
		return
	}
	from := d.beat
	d.beat = now
	playing := a.watch != nil && a.watch.vp != nil && !a.watch.paused && !a.watch.finished
	if !(active && now.Sub(d.lastInput) < 90*time.Second || playing && (active || a.pref.Volume > 0)) {
		return
	}
	if now.Sub(from) > 70*time.Second {
		from = now.Add(-15 * time.Second)
	}
	for from.Before(now) {
		k := from.Format(dateLayout)
		v := d.Days[k]
		if v.First == "" {
			v.First = from.Format("15:04")
		}
		y, m, dd := from.Date()
		end := time.Date(y, m, dd+1, 0, 0, 0, 0, from.Location())
		if end.After(now) {
			end = now
		}
		v.Local += int(end.Sub(from).Seconds())
		d.Days[k] = v
		from = end
	}
	d.store()
}
func (a *app) syncStats(manual bool) {
	d := &a.dashboard
	if !a.api.LoggedIn() {
		if manual {
			a.login()
		}
		return
	}
	if d.syncing {
		return
	}
	d.syncing = true
	account := d.account
	ctx, cancel := context.WithCancel(a.ctx)
	d.syncCancel = cancel
	go func() {
		defer cancel()
		sums, partial, err := historyDays(ctx, a.api, choose(manual, 200, 60))
		a.post(func() {
			if d.account != account || a.api.CurrentAccount().MID != account {
				return
			}
			d.syncing = false
			d.retry = time.Now().Add(30 * time.Minute)
			if err != nil && len(sums) == 0 {
				if manual {
					a.notify("同步历史失败，请稍后重试")
				}
				return
			}
			for k, v := range sums {
				r := d.Days[k]
				r.Cloud = v.Cloud
				r.CloudFirst = v.CloudFirst
				d.Days[k] = r
			}
			if err == nil {
				d.LastSync = time.Now()
			}
			d.store()
			if manual {
				a.notify(choose(partial, "已补全部分历史", "历史已同步"))
			}
		})
	}()
}
func historyDays(ctx context.Context, api *bili.Client, limit int) (map[string]day, bool, error) {
	days := map[string]day{}
	var cur bili.HistoryCursor
	seen := map[string]bool{}
	visited := map[bili.HistoryCursor]bool{}
	cutoff := time.Now().AddDate(-1, 0, -1)
	oldest := ""
	var err error
	for i := 0; i < limit; i++ {
		if visited[cur] {
			break
		}
		visited[cur] = true
		if i > 0 {
			select {
			case <-ctx.Done():
				return nil, true, ctx.Err()
			case <-time.After(250 * time.Millisecond):
			}
		}
		page, e := api.History(ctx, cur)
		if e != nil {
			err = e
			break
		}
		done := false
		for _, v := range page.Items {
			if v.ViewAt.IsZero() || v.ViewAt.After(time.Now().Add(5*time.Minute)) {
				continue
			}
			if v.ViewAt.Before(cutoff) {
				done = true
				continue
			}
			id := fmt.Sprintf("%s/%d/%d", v.Video.BVID, v.Video.CID, v.ViewAt.Unix())
			if seen[id] {
				continue
			}
			seen[id] = true
			k := v.ViewAt.Local().Format(dateLayout)
			if oldest == "" || k < oldest {
				oldest = k
			}
			d := days[k]
			clock := v.ViewAt.Local().Format("15:04")
			if d.CloudFirst == "" || clock < d.CloudFirst {
				d.CloudFirst = clock
			}
			dur := v.Progress
			if dur < 0 {
				dur = v.Video.Duration
			}
			if v.Video.Duration > 0 {
				dur = min(dur, v.Video.Duration)
			}
			d.Cloud += int(min(dur, 20*time.Minute) / time.Second)
			days[k] = d
		}
		if !page.HasMore || done {
			return days, false, nil
		}
		cur = page.Next
	}
	delete(days, oldest)
	return days, true, err
}

type statSummary struct {
	days, total, longest, streak int
	levels                       [3]int
	first                        time.Time
	cells                        []int
}

func (d *dashboard) summary(now time.Time) statSummary {
	start := now.AddDate(0, 0, -364)
	if d.month {
		start = time.Date(now.Year(), now.Month()+time.Month(d.monthOffset), 1, 12, 0, 0, 0, now.Location())
	}
	s := statSummary{first: start, levels: [3]int{900, 2700, 5400}}
	var active []int
	for date := start; date.Format(dateLayout) <= now.Format(dateLayout); date = date.AddDate(0, 0, 1) {
		if d.month && date.Month() != start.Month() {
			break
		}
		n := d.Days[date.Format(dateLayout)].seconds()
		s.cells = append(s.cells, n)
		s.total += n
		if n >= 60 {
			active = append(active, n)
			s.days++
			s.streak++
			s.longest = max(s.longest, s.streak)
		} else if date.Format(dateLayout) != now.Format(dateLayout) {
			s.streak = 0
		}
	}
	if len(active) >= 14 {
		sort.Ints(active)
		for i := range 3 {
			v := (len(active) - 1) * (i + 1)
			lo := v / 4
			s.levels[i] = active[lo] + (active[lo+1]-active[lo])*(v%4)/4
			if i > 0 {
				s.levels[i] = max(s.levels[i], s.levels[i-1]+1)
			}
		}
	}
	return s
}
func humanDuration(seconds int) string {
	if seconds < 3600 {
		return fmt.Sprintf("%d 分钟", seconds/60)
	}
	return fmt.Sprintf("%d 小时 %d 分", seconds/3600, seconds%3600/60)
}
