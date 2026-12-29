package main

import (
	"compress/gzip"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

//go:embed web
var webFS embed.FS

func reply(w http.ResponseWriter, r *http.Request, v any) {
	w.Header().Set("Content-Type", "application/json")
	if w.Header().Get("Cache-Control") == "" {
		w.Header().Set("Cache-Control", "no-store")
	}
	if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		w.Header().Set("Content-Encoding", "gzip")
		z := gzip.NewWriter(w)
		defer z.Close()
		json.NewEncoder(z).Encode(v)
		return
	}
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func point2(s string) (p [2]float32, err error) {
	a, b, ok := strings.Cut(s, ",")
	x, e1 := strconv.ParseFloat(a, 32)
	y, e2 := strconv.ParseFloat(b, 32)
	if !ok || e1 != nil || e2 != nil || !(x > -90 && x < 90 && y > -180 && y < 180) {
		return p, fmt.Errorf("bad position")
	}
	return [2]float32{float32(x), float32(y)}, nil
}

func number(s string, def, lo, hi float64) float64 {
	x, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(x) {
		return def
	}
	return max(lo, min(hi, x))
}

func (a *App) plan(w http.ResponseWriter, r *http.Request) {
	v := r.URL.Query()
	from, e1 := point2(v.Get("from"))
	to, e2 := point2(v.Get("to"))
	if e1 != nil || e2 != nil {
		fail(w, 400, "bad start or destination")
		return
	}
	a.used()
	when, by := today(), false
	if s := v.Get("time"); s != "" && s != "0" {
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			fail(w, 400, "bad time")
			return
		}
		when, by = time.Unix(n, 0).In(nyc), v.Get("by") == "arr"
	}
	day := when
	if by && when.Hour() < 5 { // the trip may begin the evening before
		day = when.AddDate(0, 0, -1)
	}
	wd, err := a.on(day)
	if err != nil {
		fail(w, 422, err.Error())
		return
	}
	q := Query{From: from, To: to, MaxBike: int32(number(v.Get("maxbike"), 40, 5, 120) * 60), MaxWalk: 420, // beyond that riding is quicker, even with the folding
		Fold: int32(number(v.Get("fold"), 60, 0, 300)), Pace: float32(number(v.Get("pace"), 1, .6, 1.8)), Without: map[string]bool{}}
	for _, k := range strings.Split(v.Get("without"), ",") {
		q.Without[k] = true
	}
	sec := int32(when.Unix() - wd.TT.Base)
	deadline := int32(0)
	if by {
		deadline = sec
	} else {
		q.Dep = sec
	}
	t0 := time.Now()
	p, err := wd.Plan(q, deadline)
	if err != nil {
		fail(w, 422, err.Error())
		return
	}
	stale := []string{}
	for _, s := range wd.TT.Stale {
		if s != "path" || wd.Live == nil || !wd.Live.Feeds["PATH"].OK {
			stale = append(stale, s)
		}
	}
	for _, j := range [][]Journey{p.Options, one(p.Transit), one(p.Bike)} {
		for i := range j {
			for k := range j[i].Legs {
				if l := &j[i].Legs[k]; l.Trip != "" {
					l.Trip = wd.TT.Date + "/" + l.Trip
				}
			}
		}
	}
	reply(w, r, struct {
		*Plan
		Now   int64    `json:"now"`
		MS    int64    `json:"ms"`
		Stale []string `json:"stale"`
	}{p, time.Now().Unix(), time.Since(t0).Milliseconds(), stale})
}

// one shares the journey's legs, so changes to them reach the original.
func one(j *Journey) []Journey {
	if j == nil {
		return nil
	}
	return []Journey{*j}
}

type Line struct {
	Route string `json:"route"`
	Kind  string `json:"kind"`
	By    string `json:"by,omitempty"`
	Color string `json:"color,omitempty"`
	Head  string `json:"head"`
	Times []When `json:"times"`
}

type When struct {
	T    int64  `json:"t"`
	Live bool   `json:"live,omitempty"`
	Trip string `json:"trip,omitempty"`
}

type Board struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Kind   string   `json:"kind"`
	Lat    float32  `json:"lat"`
	Lon    float32  `json:"lon"`
	Dist   int      `json:"dist"`
	Lines  []Line   `json:"lines"`
	Dir    int      `json:"dir,omitempty"`   // the compass bearing buses leave in, 1 to 360
	Quiet  bool     `json:"quiet,omitempty"` // nothing for two hours; Lines has the first after that, if any
	Alerts []string `json:"alerts,omitempty"`
}

// board lists the next departures from a station.
func (w *World) board(si int32, sec int32, each int) Board {
	b := w.boardFor(si, sec, each, 2*3600)
	if len(b.Lines) == 0 {
		b = w.boardFor(si, sec, 1, 48*3600)
		b.Quiet = true
	}
	if b.Kind == Bus {
		b.Dir = w.TT.bearing(si)
	}
	return b
}

// boards says whether anyone can ever get on at a station: some stops only let people off, or guide the driver.
func (tt *Timetable) boards(si int32) bool {
	for _, s := range tt.Stations[si].Stops {
		for _, x := range tt.StopPats[s] {
			if p := &tt.Pats[x.Pat]; int(x.Pos) < p.N()-1 && p.Flags[x.Pos]&1 != 0 {
				return true
			}
		}
	}
	return false
}

// bearing is the way buses leave a stop, or 0 where they go every which way.
func (tt *Timetable) bearing(si int32) int {
	var x, y, n float64
	for _, s := range tt.Stations[si].Stops {
		a := &tt.Stops[s]
		for _, sp := range tt.StopPats[s] {
			p := &tt.Pats[sp.Pat]
			for i := int(sp.Pos) + 1; i < p.N(); i++ {
				b := &tt.Stops[p.Stops[i]]
				d := metres(a.Lat, a.Lon, b.Lat, b.Lon)
				if d < 50 {
					continue
				}
				k := float64(len(p.Trips)) / d
				x += k * float64(b.Lon-a.Lon) * mLat * math.Cos(float64(a.Lat)*math.Pi/180)
				y += k * float64(b.Lat-a.Lat) * mLat
				n += float64(len(p.Trips))
				break
			}
		}
	}
	if n == 0 || math.Hypot(x, y) < .8*n {
		return 0
	}
	return (int(math.Round(math.Atan2(x, y)*180/math.Pi))+719)%360 + 1
}

func (w *World) boardFor(si int32, sec int32, each int, span int32) Board {
	tt := w.TT
	st := &tt.Stations[si]
	b := Board{ID: st.ID, Name: st.Name, Kind: st.Kind, Lat: st.Lat, Lon: st.Lon, Lines: []Line{}}
	at := map[string]int{}
	seen := map[string]bool{}
	for _, s := range st.Stops {
		w.eachPat(s, func(x StopPat) {
			p := w.pat(x.Pat)
			if int(x.Pos) == p.N()-1 || p.Flags[x.Pos]&1 == 0 {
				return
			}
			r := &tt.Routes[p.Route]
			from := sec
			for range each {
				t := w.next(x.Pat, int(x.Pos), from)
				if t < 0 || p.Dep(t, int(x.Pos)) > sec+span {
					break
				}
				i := w.trip(x.Pat, t)
				head := i.head
				if head == "" {
					head = tt.Stops[p.Stops[p.N()-1]].Name
				}
				k := r.Name + "|" + head
				n, ok := at[k]
				if !ok {
					n = len(b.Lines)
					at[k] = n
					b.Lines = append(b.Lines, Line{Route: r.Name, Kind: r.Kind, Color: r.Color, Head: head, By: feedDefs[r.Feed].Agency})
				}
				d := p.Dep(t, int(x.Pos))
				b.Lines[n].Times = append(b.Lines[n].Times, When{tt.Base + int64(d), i.live, tt.Date + "/" + i.key})
				from = d + 1
			}
			if w.Live != nil && !seen[r.ID] {
				seen[r.ID] = true
				b.Alerts = append(b.Alerts, w.Live.Alerts[r.NS+"|"+r.ID]...)
			}
		})
	}
	for i := range b.Lines {
		l := &b.Lines[i]
		sort.Slice(l.Times, func(x, y int) bool { return l.Times[x].T < l.Times[y].T })
		l.Times = l.Times[:min(each, len(l.Times))]
	}
	sort.Slice(b.Lines, func(i, j int) bool {
		x, y := b.Lines[i], b.Lines[j]
		if x.Route != y.Route {
			return x.Route < y.Route
		}
		return x.Head < y.Head
	})
	return b
}

func (a *App) nearby(w http.ResponseWriter, r *http.Request) {
	p, err := point2(r.URL.Query().Get("at"))
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	a.used()
	wd := a.world.Load()
	sec := int32(time.Now().Unix() - wd.TT.Base)
	type near struct {
		i int32
		d float64
	}
	var rail, bus []near
	for i := range wd.TT.Stations {
		s := &wd.TT.Stations[i]
		if s.Kind == "" {
			continue
		}
		d := metres(p[0], p[1], s.Lat, s.Lon)
		if s.Kind == Bus && d < 600 {
			bus = append(bus, near{int32(i), d})
		} else if s.Kind != Bus && d < 3500 {
			rail = append(rail, near{int32(i), d})
		}
	}
	out := []Board{}
	take := func(l []near, n int) {
		sort.Slice(l, func(i, j int) bool { return l[i].d < l[j].d })
		quiet := n
		for _, x := range l {
			if n == 0 {
				break
			}
			if !wd.TT.boards(x.i) {
				continue
			}
			b := wd.board(x.i, sec, 3)
			b.Dist = int(x.d)
			if !b.Quiet {
				n--
			} else if quiet--; quiet < 0 {
				continue
			}
			out = append(out, b)
		}
	}
	take(rail, 8)
	take(bus, 14)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Dist < out[j].Dist })
	reply(w, r, map[string]any{"now": time.Now().Unix(), "stations": out})
}

func (a *App) station(w http.ResponseWriter, r *http.Request) {
	a.used()
	wd := a.world.Load()
	id := r.URL.Query().Get("id")
	for i := range wd.TT.Stations {
		if wd.TT.Stations[i].ID == id {
			reply(w, r, map[string]any{"now": time.Now().Unix(), "station": wd.board(int32(i), int32(time.Now().Unix()-wd.TT.Base), 8)})
			return
		}
	}
	fail(w, 404, "no such station")
}

func (a *App) search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	if len(q) > 120 {
		q = q[:120]
	}
	p, err := point2(r.URL.Query().Get("at"))
	if err != nil {
		p = [2]float32{40.7359, -73.9911}
	}
	f := a.places.Search(q, a.world.Load().TT, p[0], p[1], 8)
	if f == nil {
		f = []Found{}
	}
	reply(w, r, f)
}

// next lists the coming departures from one stop to another.
func (a *App) next(w http.ResponseWriter, r *http.Request) {
	v := r.URL.Query()
	a.used()
	now := time.Now()
	when := now
	if n, err := strconv.ParseInt(v.Get("time"), 10, 64); err == nil && n > now.Unix()+6*3600 {
		when = time.Unix(n-600, 0) // a trip planned for later
	}
	wd, err := a.on(when.In(nyc))
	if err != nil {
		fail(w, 422, err.Error())
		return
	}
	f, ok1 := wd.TT.StopID[v.Get("from")]
	t, ok2 := wd.TT.StopID[v.Get("to")]
	if !ok1 || !ok2 {
		fail(w, 404, "no such stop")
		return
	}
	reply(w, r, map[string]any{"now": now.Unix(), "next": wd.direct(f, t, int32(when.Unix()-wd.TT.Base), 15)})
}

type Status struct {
	State string   `json:"state"` // live, scheduled, gone or cancelled
	St    int64    `json:"st,omitempty"`
	En    int64    `json:"en,omitempty"`
	Delay int      `json:"delay,omitempty"`
	At    *Vehicle `json:"at,omitempty"`
	Next  []Next   `json:"next,omitempty"`
}

// status brings the rides of a planned trip up to date.
func (a *App) status(w http.ResponseWriter, r *http.Request) {
	var in []struct{ Trip, FromS, ToS string }
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in); err != nil || len(in) > 12 {
		fail(w, 400, "bad request")
		return
	}
	a.used()
	wd := a.world.Load()
	out := make([]Status, len(in))
	for i, x := range in {
		out[i] = wd.follow(x.Trip, x.FromS, x.ToS)
	}
	reply(w, r, map[string]any{"now": time.Now().Unix(), "rides": out})
}

// key turns the public name of a trip, "date/key", into its key in this timetable.
func (w *World) key(trip string) (string, bool) {
	date, key, _ := strings.Cut(trip, "/")
	if date == w.TT.Date {
		return key, true
	}
	// named before midnight, or for another day
	d, err := time.ParseInLocation("2006-01-02", date, nyc)
	p := strings.SplitN(key, "|", 3)
	if err != nil || len(p) != 3 {
		return "", false
	}
	off, _ := strconv.Atoi(p[1])
	return p[0] + tripKey("", int32(off*43200)+int32(dayBase(d)-w.TT.Base), "") + p[2], true
}

func (w *World) follow(trip, from, to string) Status {
	tt := w.TT
	key, ok := w.key(trip)
	f, ok1 := tt.StopID[from]
	t, ok2 := tt.StopID[to]
	if !ok || !ok1 || !ok2 {
		return Status{State: "gone"}
	}
	now := int32(time.Now().Unix() - tt.Base)
	out := Status{State: "scheduled", Next: w.direct(f, t, now, 4)}
	at := [2]int32{-1, 0}
	if w.Live != nil {
		if x, ok := w.Live.ByKey[key]; ok {
			at = x
			out.State = "live"
			out.Delay = int(w.Live.Trips[w.pat(x[0]).Trips[x[1]]].Delay)
		} else if w.Live.Gone[key] {
			out.State = "cancelled"
			return out
		}
		if v, ok := w.Live.Vehicles[key]; ok && time.Now().Unix()-v.At < 300 {
			out.At = &v
		}
	}
	if at[0] < 0 {
		i, ok := tt.ByID[key]
		if !ok {
			out.State = "gone"
			return out
		}
		at = [2]int32{tt.Trips[i].Pat, tt.Trips[i].Idx}
	}
	p := w.pat(at[0])
	for i, s := range p.Stops {
		if out.St == 0 && s == f {
			out.St = tt.Base + int64(p.Dep(int(at[1]), i))
		} else if s == t && (out.St != 0 || out.State == "live") {
			out.En = tt.Base + int64(p.Arr(int(at[1]), i))
			break
		}
	}
	return out
}

func (a *App) health(w http.ResponseWriter, r *http.Request) {
	wd := a.world.Load()
	if wd == nil {
		http.Error(w, "starting", 503)
		return
	}
	v := map[string]any{"date": wd.TT.Date, "trips": len(wd.TT.Trips), "expired": wd.TT.Stale}
	if wd.Live != nil {
		v["feeds"], v["live"] = wd.Live.Feeds, len(wd.Live.Trips)
	}
	reply(w, r, v)
}

func (a *App) routes() http.Handler {
	m := http.NewServeMux()
	ready := func(f http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if a.world.Load() == nil {
				fail(w, 503, "Starting up. Try again in a minute.")
				return
			}
			f(w, r)
		}
	}
	m.HandleFunc("GET /api/plan", ready(a.plan))
	m.HandleFunc("GET /api/nearby", ready(a.nearby))
	m.HandleFunc("GET /api/lines", ready(a.lines))
	m.HandleFunc("GET /api/station", ready(a.station))
	m.HandleFunc("GET /api/search", ready(a.search))
	m.HandleFunc("GET /api/next", ready(a.next))
	m.HandleFunc("GET /api/run", ready(a.runInfo))
	m.HandleFunc("GET /api/where", ready(func(w http.ResponseWriter, r *http.Request) {
		p, err := point2(r.URL.Query().Get("at"))
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		f, _ := a.places.Near(p[0], p[1])
		reply(w, r, f)
	}))
	m.HandleFunc("POST /api/status", ready(a.status))
	m.HandleFunc("GET /healthz", a.health)
	sub, _ := fs.Sub(webFS, "web")
	files := http.FileServerFS(sub)
	m.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		if strings.HasPrefix(r.URL.Path, "/vendor/") {
			w.Header().Set("Cache-Control", "public, max-age=604800")
		}
		w.Header().Set("ETag", `"`+version+`"`)
		files.ServeHTTP(w, r)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Permissions-Policy", "geolocation=(self), screen-wake-lock=(self)")
		h.Set("Content-Security-Policy", "default-src 'self'; connect-src 'self' https://tiles.openfreemap.org; img-src 'self' data: blob: https://tiles.openfreemap.org; style-src 'self' 'unsafe-inline'; worker-src 'self' blob:; frame-ancestors 'none'")
		defer func() {
			if e := recover(); e != nil {
				log.Printf("panic: %s: %v", r.URL.Path, e) // the path only: queries hold locations
				panic(http.ErrAbortHandler)
			}
		}()
		m.ServeHTTP(w, r)
	})
}
