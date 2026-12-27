package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
)

type Leg struct {
	Mode  string    `json:"m"` // walk, bike or ride
	St    int64     `json:"st"`
	En    int64     `json:"en"`
	Len   int       `json:"len,omitempty"` // metres
	Up    int       `json:"up,omitempty"`
	Lane  float64   `json:"lane,omitempty"` // share on bike paths and lanes
	Via   string    `json:"via,omitempty"`
	Geo   []float32 `json:"g"`
	Kind  string    `json:"kind,omitempty"`
	Route string    `json:"route,omitempty"`
	Color string    `json:"color,omitempty"`
	By    string    `json:"by,omitempty"` // the agency, where the number alone would not say
	Head  string    `json:"head,omitempty"`
	From  string    `json:"from,omitempty"`
	To    string    `json:"to,omitempty"`
	Stops []RunStop `json:"stops,omitempty"` // those it passes on the way
	FromS string    `json:"froms,omitempty"` // stop ids, for later updates
	ToS   string    `json:"tos,omitempty"`
	Trip  string    `json:"trip,omitempty"`
	Live  bool      `json:"live,omitempty"`
	Delay int       `json:"delay,omitempty"` // seconds, against the timetable
	Next  []Next    `json:"next,omitempty"`
	Alert []string  `json:"alerts,omitempty"`

	pat, trip, on, off int32
	slack              int32 // seconds to spare before boarding
}

type Next struct {
	T     int64  `json:"t"`
	Route string `json:"route"`
	Color string `json:"color,omitempty"`
	Live  bool   `json:"live,omitempty"`
	Head  string `json:"head,omitempty"`
	Arr   int64  `json:"arr,omitempty"`
	Trip  string `json:"trip,omitempty"`
}

type Journey struct {
	Tags  []string `json:"tags"`
	Leave int64    `json:"leave"`
	Arr   int64    `json:"arr"`
	Bike  int      `json:"bike"` // seconds
	Rides int      `json:"rides"`
	Legs  []Leg    `json:"legs"`
}

func (s *search) journey(id int32) Journey {
	w, g, tt := s.w, s.w.G, s.w.TT
	base := tt.Base
	var ch []int32
	for i := id; i >= 0; i = s.at(i).par {
		ch = append(ch, i)
	}
	var legs []Leg
	names := []map[int32]float64{} // metres on each street
	first := map[[2]int32]int{}    // where along the leg each street comes in
	fine := func(t int32) int64 { return base + int64((t+5)/10) }
	var lane float64
	up := 0.0
	for k := len(ch) - 1; k >= 0; k-- {
		l := s.at(ch[k])
		switch l.kind {
		case kWalk, kBike:
			m := "walk"
			if l.kind == kBike {
				m = "bike"
			}
			if n := len(legs); n == 0 || legs[n-1].Mode != m {
				legs = append(legs, Leg{Mode: m, St: fine(s.at(l.par).arr)})
				names = append(names, map[int32]float64{})
				lane, up = 0, 0
			}
			x := &legs[len(legs)-1]
			e := g.Ref[l.a] >> 1
			rev := g.Ref[l.a]&1 == 1
			x.En = fine(l.arr)
			x.Len += int(g.Len[e] + .5)
			if k := [2]int32{int32(len(names)), g.Name[e]}; names[len(names)-1][g.Name[e]] == 0 {
				first[k] = x.Len
			}
			names[len(names)-1][g.Name[e]] += float64(g.Len[e])
			if g.Lane[e] {
				lane += float64(g.Len[e])
			}
			up += math.Max(0, float64(g.El[l.at]-g.El[s.at(l.par).at]))
			x.Up = int(up)
			if x.Len > 0 {
				x.Lane = math.Round(100*lane/float64(x.Len)) / 100
			}
			a, b := g.G0[e], g.G0[e+1]
			for i := a; i < b; i++ {
				j := i
				if rev {
					j = b - 1 - (i - a)
				}
				if i > a || len(x.Geo) == 0 {
					x.Geo = append(x.Geo, g.Geo[2*j], g.Geo[2*j+1])
				}
			}
		case kRide:
			x := s.R[l.a]
			legs = append(legs, Leg{Mode: "ride", pat: x.pat, trip: x.trip, on: x.on, off: x.off, slack: s.at(l.par).arr})
			names = append(names, nil)
		}
	}
	for i := range legs {
		if m := names[i]; m != nil {
			type nl struct {
				n  string
				l  float64
				at int
			}
			var v []nl
			for n, l := range m {
				if g.Names[n] != "" && g.Names[n] != "path" && l > 40 {
					v = append(v, nl{g.Names[n], l, first[[2]int32{int32(i + 1), n}]})
				}
			}
			sort.Slice(v, func(a, b int) bool { return v[a].l > v[b].l || v[a].l == v[b].l && v[a].n < v[b].n })
			v = v[:min(3, len(v))] // the main streets, in the order they are ridden
			sort.SliceStable(v, func(a, b int) bool { return v[a].at < v[b].at })
			var o []string
			for _, x := range v {
				o = append(o, x.n)
			}
			legs[i].Via = strings.Join(o, ", ")
			legs[i].Geo = simplify(legs[i].Geo, 2)
		}
	}
	// Take a later first ride where it costs nothing: wait at home, not on the platform.
	// Keep three minutes in hand at the change.
	var rides []int
	for i := range legs {
		if legs[i].Mode == "ride" {
			rides = append(rides, i)
		}
	}
	need := make([]int32, len(rides)) // seconds from getting off the previous ride until ready for this one
	margin := func(l *Leg) int32 { return boardSlack(tt.Routes[w.pat(l.pat).Route].Kind) }
	for k, i := range rides {
		l := &legs[i]
		rdy := (l.slack + 9) / 10
		if k > 0 {
			p := &legs[rides[k-1]]
			need[k] = rdy - w.pat(p.pat).Arr(int(p.trip), int(p.off))
		} else {
			need[k] = rdy - s.dep/10
		}
	}
	orig := make([]int32, len(rides))
	for k, i := range rides {
		orig[k] = w.pat(legs[i].pat).Arr(int(legs[i].trip), int(legs[i].off))
	}
	for k := len(rides) - 2; k >= 0; k-- {
		l, n := &legs[rides[k]], &legs[rides[k+1]]
		p := w.pat(l.pat)
		dep := w.pat(n.pat).Dep(int(n.trip), int(n.on))
		for t := int(l.trip) + 1; t < len(p.Trips); t++ {
			if w.hidden(l.pat, t) {
				continue
			}
			if p.Arr(t, int(l.off))+need[k+1]+margin(n)+180 > dep {
				break
			}
			l.trip = int32(t)
		}
	}
	leave := base + int64(s.dep/10)
	shift := int64(0)
	if len(rides) > 0 {
		l := &legs[rides[0]]
		shift = int64(w.pat(l.pat).Dep(int(l.trip), int(l.on)) - s.dep/10 - need[0] - margin(l))
		if shift > 60 {
			shift -= 60 // a minute to find your keys
		}
		leave += shift
	}
	k := 0
	for i := range legs {
		l := &legs[i]
		if l.Mode == "ride" {
			w.describe(l)
			k++
			continue
		}
		d := shift
		if k > 0 {
			p := &legs[rides[k-1]]
			d = int64(w.pat(p.pat).Arr(int(p.trip), int(p.off)) - orig[k-1])
		}
		l.St += d
		l.En += d
	}
	t := s.at(id)
	// the stretch between the exact points and the mapped streets
	q := &s.q
	if s.pre > 300 && len(legs) > 0 {
		a := []float32{q.From[0], q.From[1], g.Lat[s.src], g.Lon[s.src]}
		legs = append([]Leg{{Mode: "walk", St: leave, En: leave + int64(s.pre/10), Len: int(s.pre) * 13 / 100, Geo: a}}, legs...)
	}
	if s.end > 300 && len(legs) > 0 {
		a := []float32{g.Lat[s.dst], g.Lon[s.dst], q.To[0], q.To[1]}
		e := base + int64((t.arr+9)/10)
		legs = append(legs, Leg{Mode: "walk", St: e - int64(s.end/10), En: e, Len: int(s.end) * 13 / 100, Geo: a})
	}
	return Journey{Leave: leave, Arr: base + int64((t.arr+9)/10), Bike: int(t.bike / 10), Rides: len(rides), Legs: legs}
}

// describe fills in the public details of a ride.
func (w *World) describe(l *Leg) {
	tt := w.TT
	p := w.pat(l.pat)
	r := &tt.Routes[p.Route]
	t := w.trip(l.pat, int(l.trip))
	l.St, l.En = tt.Base+int64(p.Dep(int(l.trip), int(l.on))), tt.Base+int64(p.Arr(int(l.trip), int(l.off)))
	l.Kind, l.Route, l.Color, l.Head, l.By = r.Kind, r.Name, r.Color, t.head, feedDefs[r.Feed].Agency
	a, b := &tt.Stops[p.Stops[l.on]], &tt.Stops[p.Stops[l.off]]
	l.From, l.To, l.FromS, l.ToS = a.Name, b.Name, r.NS+"|"+a.ID, r.NS+"|"+b.ID
	l.Trip, l.Live, l.Delay = t.key, t.live, t.delay
	l.Geo = nil
	if t.shape >= 0 {
		l.Geo = clip(tt.Shapes[t.shape], a, b)
	}
	for i := l.on; i <= l.off; i++ {
		s := &tt.Stops[p.Stops[i]]
		if i > l.on && i < l.off {
			x := RunStop{ID: r.NS + "|" + s.ID, Name: s.Name, Lat: s.Lat, Lon: s.Lon, T: tt.Base + int64(p.Arr(int(l.trip), int(i)))}
			if s.Station >= 0 {
				x.ID = tt.Stations[s.Station].ID
			}
			l.Stops = append(l.Stops, x)
		}
		if t.shape < 0 || len(l.Geo) < 4 {
			if i == l.on {
				l.Geo = nil
			}
		}
	}
	if len(l.Geo) < 4 {
		l.Geo = nil
		for i := l.on; i <= l.off; i++ {
			s := &tt.Stops[p.Stops[i]]
			l.Geo = append(l.Geo, s.Lat, s.Lon)
		}
	}
	l.Next = w.direct(p.Stops[l.on], p.Stops[l.off], p.Dep(int(l.trip), int(l.on))+1, 3)
	if w.Live != nil {
		l.Alert = w.Live.Alerts[r.NS+"|"+r.ID]
	}
}

type tripInfo struct {
	head, key string
	shape     int32
	live      bool
	delay     int
}

func (w *World) trip(pi int32, i int) tripInfo {
	id := w.pat(pi).Trips[i]
	if pi >= int32(len(w.TT.Pats)) {
		t := &w.Live.Trips[id]
		return tripInfo{t.Head, t.Key, t.Shape, true, int(t.Delay)}
	}
	t := &w.TT.Trips[id]
	ns := w.TT.Routes[t.Route].NS
	return tripInfo{head: t.Head, key: tripKey(ns, t.Off, t.Key), shape: t.Shape}
}

// direct lists later departures that go from one station to another without a change.
func (w *World) direct(from, to, after int32, n int) []Next {
	tt := w.TT
	fs, ts := tt.Stops[from].Station, tt.Stops[to].Station
	var out []Next
	for _, s := range tt.Stations[fs].Stops {
		w.eachPat(s, func(x StopPat) {
			p := w.pat(x.Pat)
			if p.Flags[x.Pos]&1 == 0 {
				return
			}
			off := -1
			for j := int(x.Pos) + 1; j < len(p.Stops); j++ {
				if tt.Stops[p.Stops[j]].Station == ts && p.Flags[j]&2 != 0 {
					off = j
					break
				}
			}
			if off < 0 {
				return
			}
			r := &tt.Routes[p.Route]
			sec := after
			for k := 0; k < n; k++ {
				t := w.next(x.Pat, int(x.Pos), sec)
				if t < 0 {
					break
				}
				d := p.Dep(t, int(x.Pos))
				i := w.trip(x.Pat, t)
				out = append(out, Next{tt.Base + int64(d), r.Name, r.Color, i.live, i.head, tt.Base + int64(p.Arr(t, off)), tt.Date + "/" + i.key})
				sec = d + 1
			}
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].T < out[j].T })
	return out[:min(n, len(out))]
}

// clip cuts the part of a route's line between two stops.
func clip(g []float32, a, b *Stop) []float32 {
	n := len(g) / 2
	if n < 2 {
		return nil
	}
	near := func(s *Stop, from int) (int, float32, float32, float64) {
		best, bi := math.MaxFloat64, from
		var ba, bo float32
		k := math.Cos(float64(s.Lat) * math.Pi / 180)
		for i := from; i < n-1; i++ {
			x1, y1 := float64(g[2*i+1]-s.Lon)*k, float64(g[2*i]-s.Lat)
			dx, dy := float64(g[2*i+3]-g[2*i+1])*k, float64(g[2*i+2]-g[2*i])
			t := 0.0
			if q := dx*dx + dy*dy; q > 0 {
				t = max(0, min(1, -(x1*dx+y1*dy)/q))
			}
			if d := math.Hypot(x1+t*dx, y1+t*dy) * mLat; d < best-1 {
				best, bi = d, i
				ba, bo = g[2*i]+float32(t)*(g[2*i+2]-g[2*i]), g[2*i+1]+float32(t)*(g[2*i+3]-g[2*i+1])
			}
		}
		return bi, ba, bo, best
	}
	i, a1, o1, d1 := near(a, 0)
	j, a2, o2, d2 := near(b, i)
	if d1 > 500 || d2 > 500 {
		return nil
	}
	out := []float32{a1, o1}
	if j > i {
		out = append(out, g[2*(i+1):2*(j+1)]...)
	}
	return append(out, a2, o2)
}

// effort is what a trip feels like, in minutes. Lower is better.
func (j *Journey) effort(from int64) float64 {
	e := float64(j.Arr-from)/60 + .3*float64(j.Bike)/60 + 4*float64(j.Rides)
	for i := range j.Legs {
		if l := &j.Legs[i]; l.Mode == "bike" {
			e += 3 + float64(l.Up)/20
			if l.En-l.St < 240 {
				e += 5 // hardly worth unfolding
			}
		} else if l.Mode == "walk" && l.En-l.St > 480 {
			e += float64(l.En-l.St-480) / 60 // a folded bike gets heavy
		}
	}
	return e
}

// choose keeps the few options worth showing.
func choose(js []Journey, from int64) []Journey {
	if len(js) == 0 {
		return nil
	}
	sort.SliceStable(js, func(a, b int) bool { return js[a].effort(from) < js[b].effort(from) })
	var out []Journey
	at := map[int]int{}
	pick := func(tag string, less func(a, b *Journey) bool) {
		k := 0
		for i := range js {
			if less(&js[i], &js[k]) {
				k = i
			}
		}
		if tag == "Fewest transfers" && js[k].Rides == 0 {
			return // no ride at all is not a transfer saved
		}
		if i, ok := at[k]; ok {
			out[i].Tags = append(out[i].Tags, tag)
			return
		}
		at[k] = len(out)
		j := js[k]
		j.Tags = []string{tag}
		out = append(out, j)
	}
	pick("Best", func(a, b *Journey) bool { return false })
	pick("Fastest", func(a, b *Journey) bool { return a.Arr < b.Arr-60 })
	pick("Fewest transfers", func(a, b *Journey) bool { return a.Rides > 0 && (b.Rides == 0 || a.Rides < b.Rides) })
	pick("Least biking", func(a, b *Journey) bool { return a.Bike < b.Bike-180 })
	return out
}

type Plan struct {
	Options []Journey `json:"options"`
	Transit *Journey  `json:"transit"` // without the bike
	Bike    *Journey  `json:"bike"`    // without transit
	From    int64     `json:"from"`    // when the traveller is ready to go
}

var busy = make(chan struct{}, 2) // searches at once: a long one can take 250 MB

func (w *World) solve(q Query) []Journey {
	busy <- struct{}{}
	defer func() { <-busy }()
	s := newSearch(w, q)
	defer s.close()
	var out []Journey
	for _, id := range s.solve() {
		out = append(out, s.journey(id))
	}
	return out
}

// departBy finds the latest departure that still arrives by the deadline.
func (w *World) departBy(q Query, by int32) (int32, bool) {
	busy <- struct{}{}
	defer func() { <-busy }()
	q.Dep = max(0, by-3600)
	s := newSearch(w, q)
	defer s.close()
	try := func(dep int32) (int32, bool) {
		if dep < 0 {
			return 0, false
		}
		s.dep = dep * 10
		a := s.arrival()
		return a, a >= 0 && a <= by
	}
	a, ok := try(q.Dep)
	lo, hi := q.Dep, by // lo works, hi does not
	for !ok {
		if lo < 0 || by-lo > 9*3600 {
			return 0, false
		}
		back := int32(1800) // nothing runs this late: try earlier
		if a >= 0 {
			back = max(900, a-by+300)
		}
		hi, lo = lo, lo-back
		a, ok = try(lo)
	}
	for hi-lo > 60 {
		m := (lo + hi) / 2
		if _, ok := try(m); ok {
			lo = m
		} else {
			hi = m
		}
	}
	return lo, true
}

func (w *World) Plan(q Query, by int32) (*Plan, error) {
	if n, d := w.nearest(q.From[0], q.From[1]); n < 0 || d > 1500 {
		return nil, fmt.Errorf("the start is outside the area covered")
	}
	if n, d := w.nearest(q.To[0], q.To[1]); n < 0 || d > 1500 {
		return nil, fmt.Errorf("the destination is outside the area covered")
	}
	q.Mode = ModeAny
	if by > 0 {
		d, ok := w.departBy(q, by)
		if !ok {
			return nil, fmt.Errorf("no way to arrive by then")
		}
		q.Dep = d
	}
	out := &Plan{From: w.TT.Base + int64(q.Dep)}
	var any, walk, bike []Journey
	var wg sync.WaitGroup
	run := func(p *[]Journey, f func(*Query)) {
		q := q
		f(&q)
		wg.Go(func() { *p = w.solve(q) })
	}
	run(&any, func(*Query) {})
	run(&walk, func(q *Query) { q.Mode, q.MaxWalk = ModeWalk, 1800 })
	run(&bike, func(q *Query) { q.Mode, q.MaxBike = ModeBike, 6*3600 })
	wg.Wait()
	out.Options = choose(any, out.From)
	if out.Options == nil {
		out.Options = []Journey{} // not null, for the app
	}
	best := func(js []Journey) *Journey {
		var b *Journey
		for i := range js {
			// the fastest; between near ties, the easier one
			if b == nil || js[i].Arr < b.Arr-60 || js[i].Arr <= b.Arr+60 && js[i].effort(out.From) < b.effort(out.From) {
				b = &js[i]
			}
		}
		return b
	}
	out.Transit, out.Bike = best(walk), best(bike)
	if len(out.Options) == 0 && out.Transit == nil && out.Bike == nil {
		return nil, fmt.Errorf("no route found")
	}
	return out, nil
}
