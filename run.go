package main

import (
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Run is one bus, train or boat on its way: every stop, and where it is now.
type Run struct {
	Route string    `json:"route"`
	Kind  string    `json:"kind"`
	By    string    `json:"by,omitempty"`
	Color string    `json:"color,omitempty"`
	Head  string    `json:"head"`
	State string    `json:"state"` // live, scheduled, cancelled or gone
	Delay int       `json:"delay,omitempty"`
	Stops []RunStop `json:"stops"`
	Next  int       `json:"next"` // the stop it comes to next; len(stops) when it is done
	Here  int       `json:"here"` // the stop asked about, or -1
	At    *Vehicle  `json:"at,omitempty"`
	Guess bool      `json:"guess,omitempty"` // At is worked out from the times
	Geo   []float32 `json:"g"`
	Alert []string  `json:"alerts,omitempty"`
	Later []When    `json:"later,omitempty"` // departures on the same line from that stop, this one included
}

type RunStop struct {
	ID   string  `json:"id"`
	Name string  `json:"name"`
	Lat  float32 `json:"lat"`
	Lon  float32 `json:"lon"`
	T    int64   `json:"t,omitempty"`
	Skip bool    `json:"skip,omitempty"`
}

func (a *App) runInfo(w http.ResponseWriter, r *http.Request) {
	a.used()
	v := r.URL.Query()
	now, trip := time.Now(), v.Get("trip")
	wd := a.world.Load()
	when, _ := strconv.ParseInt(v.Get("time"), 10, 64)
	out := wd.runOf(trip, v.Get("at"), when, now.Unix())
	if out == nil { // perhaps on a day that is not loaded
		date, _, _ := strings.Cut(trip, "/")
		if d, err := time.ParseInLocation("2006-01-02", date, nyc); err == nil && date != wd.TT.Date && d.After(now) {
			if wd, err = a.on(d); err == nil {
				out = wd.runOf(trip, v.Get("at"), when, now.Unix())
			}
		}
	}
	if out == nil {
		fail(w, 404, "this trip has ended, or is no longer listed")
		return
	}
	reply(w, r, map[string]any{"now": now.Unix(), "run": out})
}

// runOf describes one trip. at is a station, or "ns|stop"; when is the time there, for lines that call twice.
func (w *World) runOf(trip, at string, when, unix int64) *Run {
	tt := w.TT
	key, ok := w.key(trip)
	if !ok {
		return nil
	}
	now := int32(unix - tt.Base)
	out := &Run{State: "scheduled", Here: -1}
	base, listed := tt.ByID[key]
	x := [2]int32{-1, 0}
	if listed {
		x = [2]int32{tt.Trips[base].Pat, tt.Trips[base].Idx}
	}
	if w.Live != nil {
		if y, ok := w.Live.ByKey[key]; ok {
			x, out.State = y, "live"
		} else if w.Live.Gone[key] {
			out.State = "cancelled"
		}
	}
	if x[0] < 0 {
		return nil
	}
	p, t, info := w.pat(x[0]), int(x[1]), w.trip(x[0], int(x[1]))
	rt := &tt.Routes[p.Route]
	out.Route, out.Kind, out.Color, out.By, out.Head, out.Delay = rt.Name, rt.Kind, rt.Color, feedDefs[rt.Feed].Agency, info.head, info.delay
	if out.Head == "" {
		out.Head = tt.Stops[p.Stops[p.N()-1]].Name
	}
	live := out.State == "live"
	// The subway feed forgets the stops already made; the timetable remembers them.
	var bp *Pattern
	bt, gap := 0, 0
	if listed {
		bp, bt = &tt.Pats[tt.Trips[base].Pat], int(tt.Trips[base].Idx)
		for gap < bp.N() && bp.Stops[gap] != p.Stops[0] {
			gap++
		}
		if gap == bp.N() {
			bp, gap = nil, 0
		}
	}
	stop := func(s int32, t int32) {
		x := &tt.Stops[s]
		r := RunStop{ID: tt.Stations[x.Station].ID, Name: x.Name, Lat: x.Lat, Lon: x.Lon}
		if t >= 0 {
			r.T = tt.Base + int64(t)
		}
		if n := len(out.Stops); at != "" && (r.ID == at || rt.NS+"|"+x.ID == at) {
			if h := out.Here; h < 0 || max(r.T-when, when-r.T) < max(out.Stops[h].T-when, when-out.Stops[h].T) {
				out.Here = n
			}
		}
		out.Stops = append(out.Stops, r)
	}
	for i := range gap {
		stop(bp.Stops[i], -1)
	}
	whole := bp != nil && gap == 0 && p.N() == bp.N()
	first := 0
	if live && whole {
		for first < p.N()-1 && p.Flags[first] == 0 {
			first++
		}
	}
	out.Next = gap + p.N()
	for i := range p.N() {
		c := p.Dep(t, i)
		if i == p.N()-1 {
			c = p.Arr(t, i)
		}
		passed := c < now || i < first
		if !passed && out.Next == gap+p.N() {
			out.Next = gap + i
		}
		if i < first {
			c = -1 // the feed no longer says
		}
		stop(p.Stops[i], c)
		out.Stops[gap+i].Skip = live && !passed && whole && p.Flags[i] == 0 && bp.Flags[i] != 0
	}
	if info.shape >= 0 {
		out.Geo = tt.Shapes[info.shape]
	}
	if len(out.Geo) < 4 {
		out.Geo = nil
		for _, s := range out.Stops {
			out.Geo = append(out.Geo, s.Lat, s.Lon)
		}
	}
	if w.Live != nil {
		out.Alert = w.Live.Alerts[rt.NS+"|"+rt.ID]
		if v, ok := w.Live.Vehicles[key]; ok && unix-v.At < 300 {
			out.At = &v
		} else if k := out.Next; live && k > 0 && k < len(out.Stops) {
			// between two stops, by the time left and the time the stretch takes
			i, a, b := k-gap, &out.Stops[k-1], &out.Stops[k]
			var run int32
			if bp != nil && k < bp.N() && bp.Stops[k] == p.Stops[i] {
				run = bp.Arr(bt, k) - bp.Dep(bt, k-1)
			} else if i > 0 {
				run = p.Arr(t, i) - p.Dep(t, i-1)
			}
			f := 1.0
			if run > 0 {
				f = 1 - min(1, max(0, float64(p.Arr(t, i)-now)/float64(run)))
			}
			g := clip(out.Geo, &Stop{Lat: a.Lat, Lon: a.Lon}, &Stop{Lat: b.Lat, Lon: b.Lon})
			if len(g) < 4 {
				g = []float32{a.Lat, a.Lon, b.Lat, b.Lon}
			}
			la, lo := along(g, f)
			out.At, out.Guess = &Vehicle{Lat: la, Lon: lo, At: unix}, true
		}
	}
	if out.Here >= 0 {
		id := out.Stops[out.Here].ID
		for si := range tt.Stations {
			if tt.Stations[si].ID != id {
				continue
			}
			for _, l := range w.board(int32(si), max(now, int32(when-tt.Base)-1800), 6).Lines {
				if l.Route == out.Route && l.Head == out.Head {
					out.Later = l.Times
				}
			}
		}
	}
	return out
}

// along finds the point a share of the way down a line.
func along(g []float32, f float64) (float32, float32) {
	n := len(g) / 2
	all := 0.0
	for i := 1; i < n; i++ {
		all += metres(g[2*i-2], g[2*i-1], g[2*i], g[2*i+1])
	}
	left := all * f
	for i := 1; i < n; i++ {
		d := metres(g[2*i-2], g[2*i-1], g[2*i], g[2*i+1])
		if d > 0 && left <= d {
			k := float32(math.Max(0, left/d))
			return g[2*i-2] + k*(g[2*i]-g[2*i-2]), g[2*i-1] + k*(g[2*i+1]-g[2*i-1])
		}
		left -= d
	}
	return g[2*n-2], g[2*n-1]
}
