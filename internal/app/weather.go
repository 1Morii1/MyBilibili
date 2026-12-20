package app

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// City name, administrative division and coordinate data from the local
// MARGIN distribution (weather-cities.ts, QWeather LocationList v202506200).
//
//go:embed cities.txt
var cities string

type city struct{ Name, Province, Region, Lat, Lon string }

func findCities(q string) []city {
	q = strings.TrimSuffix(strings.TrimSpace(q), "市")
	if q == "" {
		q = "南京"
	}
	var out []city
	for row := range strings.Lines(cities) {
		if !strings.HasPrefix(row, q) {
			continue
		}
		p := strings.Split(strings.TrimSpace(row), "|")
		if len(p) != 5 {
			continue
		}
		v := city{p[0], p[1], p[2], p[3], p[4]}
		if p[0] == q {
			out = append([]city{v}, out...)
		} else if len(out) < 6 {
			out = append(out, v)
		}
	}
	return out[:min(6, len(out))]
}

type forecast struct {
	Date   string
	Lo, Hi int
	Sky    string
}
type weather struct {
	Place             city
	At                time.Time
	Temp, Feels, Wind string
	Sky, Source       string
	Days              []forecast
}
type climate struct {
	weather
	loaded, busy, failed bool
	next                 time.Time
	query                string
}

func (a *app) ensureWeather(now time.Time) {
	d := &a.dashboard.climate
	file := filepath.Join(filepath.Dir(a.config), "weather.json")
	if !d.loaded {
		d.loaded = true
		loc := findCities("南京")[0]
		for _, v := range findCities(a.pref.City) {
			if v.Province == a.pref.Station && v.Name == a.pref.City {
				loc = v
				break
			}
		}
		var old weather
		if data, e := os.ReadFile(file); e == nil && json.Unmarshal(data, &old) == nil && old.Place == loc && now.Sub(old.At) < 24*time.Hour {
			d.weather = old
			d.next = old.At.Add(30 * time.Minute)
		}
		d.Place = loc
	}
	if d.busy || now.Before(d.next) {
		return
	}
	d.busy = true
	loc := d.Place
	go func() {
		wx, e := loadWeather(a.ctx, loc)
		a.post(func() {
			if d.Place != loc {
				return
			}
			d.busy = false
			d.failed = e != nil
			d.next = time.Now().Add(5 * time.Minute)
			if e != nil {
				return
			}
			d.weather = wx
			d.next = wx.At.Add(30 * time.Minute)
			if b, err := json.Marshal(wx); err == nil {
				_ = os.WriteFile(file, b, 0600)
			}
		})
	}()
}
func wxRead(ctx context.Context, url string, out any) error {
	req, e := http.NewRequestWithContext(ctx, "GET", url, nil)
	if e != nil {
		return e
	}
	client := http.Client{Timeout: 7 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, e := client.Do(req)
	if e != nil {
		return e
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return errors.New("天气暂不可用")
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(out)
}
func deg(t float64) string { return fmt.Sprintf("%d°", int(math.Round(t))) }
func numeric(n json.Number) (float64, bool) {
	v, e := n.Float64()
	return v, e == nil && v >= -100 && v <= 70
}
func condition(s string) string {
	if s == "-" || s == "9999" || s == "" {
		return "天气实况"
	}
	return s
}
func loadWeather(ctx context.Context, loc city) (weather, error) {
	if w, e := nmc(ctx, loc); e == nil {
		return w, nil
	}
	var r struct {
		Current struct {
			Temp  *float64 `json:"temperature_2m"`
			Feels float64  `json:"apparent_temperature"`
			Wind  float64  `json:"wind_speed_10m"`
			Code  int      `json:"weather_code"`
		}
		Daily struct {
			Time []string
			Min  []float64 `json:"temperature_2m_min"`
			Max  []float64 `json:"temperature_2m_max"`
			Code []int     `json:"weather_code"`
		}
	}
	url := "https://api.open-meteo.com/v1/forecast?latitude=" + loc.Lat + "&longitude=" + loc.Lon + "&timezone=auto&forecast_days=3&current=temperature_2m,apparent_temperature,weather_code,wind_speed_10m&daily=weather_code,temperature_2m_max,temperature_2m_min"
	if e := wxRead(ctx, url, &r); e != nil {
		return weather{}, e
	}
	if r.Current.Temp == nil || min(len(r.Daily.Code), len(r.Daily.Time), len(r.Daily.Min), len(r.Daily.Max)) < 3 {
		return weather{}, errors.New("预报缺失")
	}
	sky := func(code int) string {
		switch {
		case code == 0:
			return "晴"
		case code <= 2:
			return "多云"
		case code == 3:
			return "阴"
		case code <= 48:
			return "雾"
		case code >= 95:
			return "雷雨"
		case code >= 71 && code <= 77 || code >= 85:
			return "雪"
		default:
			return "雨"
		}
	}
	w := weather{Place: loc, At: time.Now(), Source: "Open-Meteo", Temp: deg(*r.Current.Temp), Feels: deg(r.Current.Feels), Wind: fmt.Sprintf("%.0f km/h", r.Current.Wind), Sky: sky(r.Current.Code)}
	for i := range 3 {
		w.Days = append(w.Days, forecast{r.Daily.Time[i], int(math.Round(r.Daily.Min[i])), int(math.Round(r.Daily.Max[i])), sky(r.Daily.Code[i])})
	}
	return w, nil
}
func nmc(parent context.Context, loc city) (weather, error) {
	ctx, cancel := context.WithTimeout(parent, 10*time.Second)
	defer cancel()
	const base = "https://www.nmc.cn/rest/"
	var provinces []struct{ Name, Code string }
	var stations []struct{ City, Code, Province string }
	if e := wxRead(ctx, base+"province", &provinces); e != nil {
		return weather{}, e
	}
	var id string
	for _, p := range provinces {
		if p.Name == loc.Province && len(p.Code) == 3 {
			if e := wxRead(ctx, base+"province/"+p.Code, &stations); e != nil {
				return weather{}, e
			}
			for _, s := range stations {
				if strings.TrimSuffix(s.City, "市") == loc.Name && len(s.Code) == 5 {
					id = s.Code
					break
				}
			}
			break
		}
	}
	bad := errors.New("气象台数据不可用")
	if id == "" {
		return weather{}, bad
	}
	type obs struct {
		Temperature, Feelst json.Number
		Info                string
	}
	type period struct{ Weather obs }
	var r struct {
		Code int
		Data struct {
			Real struct {
				Station   struct{ Code, City string }
				Weather   obs
				Wind      struct{ Speed json.Number }
				Published string `json:"publish_time"`
			}
			Predict struct {
				Detail []struct {
					Date       string
					Day, Night period
				}
			}
		}
	}
	if e := wxRead(ctx, base+"weather?stationid="+id, &r); e != nil {
		return weather{}, e
	}
	real := r.Data.Real
	t, ok := numeric(real.Weather.Temperature)
	if r.Code != 0 || !ok || real.Station.Code != id {
		return weather{}, bad
	}
	zone := time.FixedZone("CST", 8*3600)
	stamp, e := time.ParseInLocation("2006-01-02 15:04", real.Published, zone)
	if e != nil || time.Since(stamp) > 6*time.Hour || time.Since(stamp) < -5*time.Minute {
		return weather{}, bad
	}
	w := weather{Place: loc, At: time.Now(), Source: "中央气象台", Temp: deg(t), Sky: condition(real.Weather.Info)}
	if v, ok := numeric(real.Weather.Feelst); ok {
		w.Feels = deg(v)
	}
	if v, e := strconv.ParseFloat(string(real.Wind.Speed), 64); e == nil && v >= 0 && v < 150 {
		w.Wind = fmt.Sprintf("%.0f km/h", v*3.6)
	}
	for _, p := range r.Data.Predict.Detail {
		if p.Date < time.Now().In(zone).Format(dateLayout) {
			continue
		}
		a, ok1 := numeric(p.Day.Weather.Temperature)
		b, ok2 := numeric(p.Night.Weather.Temperature)
		if !ok1 || !ok2 {
			continue
		}
		w.Days = append(w.Days, forecast{p.Date, int(math.Round(min(a, b))), int(math.Round(max(a, b))), condition(p.Day.Weather.Info)})
		if len(w.Days) == 3 {
			break
		}
	}
	if len(w.Days) == 0 {
		return weather{}, bad
	}
	return w, nil
}
