package main

import (
	"math"
	"slices"
	"sync"
)

// The router is a multi-criteria RAPTOR. Between rounds of riding it searches the whole
// street network on foot and by bike, so a bike leg can start and end anywhere.
// A label is one way to be somewhere: arrival time, bike time so far, rides so far.
// Times inside the search are tenths of a second after the timetable's zero.

const (
	ModeAny  = "any"
	ModeWalk = "walk" // transit and walking only
	ModeBike = "bike" // no transit

	maxRounds = 5
	inf       = int32(math.MaxInt32 / 2)
)

type Query struct {
	From, To [2]float32 // lat, lon
	Dep      int32      // seconds
	Mode     string
	MaxBike  int32   // seconds per bike leg
	MaxWalk  int32   // seconds per walk
	Fold     int32   // seconds to fold or unfold
	Pace     float32 // 1 = about 10 mph in traffic; 2 = twice as slow
	Without  map[string]bool
	exact    bool // no rounding of trade-offs; for tests
}

const (
	kStart = iota
	kWalk
	kBike
	kRide
	kMove  // change platform
	kStand // at a platform, or on the street outside it
)

type label struct {
	arr, bike, leg int32
	at, par        int32
	a              int32 // street: adjacency index. ride: index into R
	next           int32
	kind, rides    uint8
	dead           bool
}

// World is everything a search reads. It is replaced, never changed.
type World struct {
	G    *Graph
	TT   *Timetable
	Live *Live
}

func (w *World) pat(i int32) *Pattern {
	if n := int32(len(w.TT.Pats)); i >= n {
		return &w.Live.Pats[i-n]
	}
	return &w.TT.Pats[i]
}

func (w *World) hidden(p int32, t int) bool {
	return w.Live != nil && p < int32(len(w.TT.Pats)) && w.Live.hides(w.TT.Pats[p].Trips[t])
}

// eachPat visits the patterns calling at a stop, scheduled and live.
func (w *World) eachPat(s int32, f func(StopPat)) {
	for _, x := range w.TT.StopPats[s] {
		f(x)
	}
	if w.Live != nil {
		for _, x := range w.Live.StopPats[s] {
			f(x)
		}
	}
}

// next returns the first trip of a pattern leaving position i at or after sec, or -1.
func (w *World) next(pi int32, i int, sec int32) int {
	p := w.pat(pi)
	lo, hi := 0, len(p.Trips)
	for lo < hi {
		m := (lo + hi) / 2
		if p.Dep(m, i) >= sec {
			hi = m
		} else {
			lo = m + 1
		}
	}
	for lo < len(p.Trips) && w.hidden(pi, lo) {
		lo++
	}
	if lo == len(p.Trips) {
		return -1
	}
	return lo
}

type ride struct{ pat, trip, on, off int32 }

const blockBits = 16

func (s *scratch) at(i int32) *label { return &s.L[i>>blockBits][i&(1<<blockBits-1)] }

type scratch struct {
	L          [][]label // in blocks, so growing neither copies nor doubles the memory
	n          int32
	R          []ride
	walk, bike []int32 // bag heads per node
	tw, tb     []int32 // touched nodes
	al, rd     []int32 // bag heads per stop: after a ride, ready to board
	lb, lbs    []int32
	buckets    [][]int32
	qpos       []int32
	fresh      []int32
	isFresh    []bool
	newAt      [][]int32
}

var pool = sync.Pool{New: func() any { return &scratch{} }}

func fill(a []int32, n int, v int32) []int32 {
	if cap(a) < n {
		a = make([]int32, n)
	}
	a = a[:n]
	for i := range a {
		a[i] = v
	}
	return a
}

type search struct {
	*scratch
	w        *World
	q        Query
	src, dst int32
	dep      int32
	pre, end int32 // walking from the exact point to the network, tenths
	target   int32 // bag head
	best     int32
	slack    int32
	eps      int32 // bike time differences too small to matter
	legEps   int32
	trade    int32 // tenths: riding a later option must save, per unit of delay
	speedy   bool  // arrival time only
	horizon  int32
	inner    []int32 // the dead ends that lead to the target
}

func newSearch(w *World, q Query) *search {
	if q.Pace == 0 {
		q.Pace = 1
	}
	s := &search{scratch: pool.Get().(*scratch), w: w, q: q}
	var d1, d2 float64
	s.src, d1 = w.nearest(q.From[0], q.From[1])
	s.dst, d2 = w.nearest(q.To[0], q.To[1])
	if s.src < 0 || s.dst < 0 {
		return s
	}
	for n := s.dst; n >= 0; n = w.TT.out[n] {
		s.inner = append(s.inner, n)
	}
	s.pre, s.end = int32(d1/.13), int32(d2/.13)
	s.dep = q.Dep * 10
	n, m := len(w.G.Lat), len(w.TT.Stops)
	s.walk, s.bike = fill(s.walk, n, -1), fill(s.bike, n, -1)
	s.tw, s.tb = s.tw[:0], s.tb[:0]
	s.al, s.rd = fill(s.al, m, -1), fill(s.rd, m, -1)
	np := len(w.TT.Pats)
	if w.Live != nil {
		np += len(w.Live.Pats)
	}
	s.qpos = fill(s.qpos, np, -1)
	if len(s.isFresh) != m {
		s.isFresh, s.newAt = make([]bool, m), make([][]int32, m)
	}
	s.bounds()
	return s
}

func (s *search) close() {
	if len(s.L) > 24 {
		clear(s.L[24:]) // do not keep the memory of a rare huge search
		s.L = s.L[:24]
	}
	pool.Put(s.scratch)
}

func (s *search) cost(z int32, bike bool) int32 {
	g := s.w.G
	if !bike {
		return g.Walk[z]
	}
	return paced(g.Bike[z], g.Walk[z], s.q.Pace)
}

func paced(b, w int32, pace float32) int32 {
	if b < 0 || pace == 1 || b == w {
		return b
	}
	b = int32(float32(b) * pace)
	if w > 0 && w < b {
		return w // quicker to walk it
	}
	return b
}

func (s *search) push(t, id int32) {
	b := int(t)
	for b >= len(s.buckets) {
		s.buckets = append(s.buckets, nil)
	}
	s.buckets[b] = append(s.buckets[b], id)
}

// bounds finds, for every node and stop, a time to the target nothing can beat:
// no waiting, no folding, every vehicle there when needed.
func (s *search) bounds() {
	g, tt := s.w.G, s.w.TT
	n := int32(len(g.Lat))
	s.lb, s.lbs = fill(s.lb, len(g.Lat), inf), fill(s.lbs, len(tt.Stops), inf)
	for i := range s.buckets {
		s.buckets[i] = s.buckets[i][:0]
	}
	bike, transit := s.q.Mode != ModeWalk, s.q.Mode != ModeBike
	s.lb[s.dst] = s.end
	s.push(s.end/10, s.dst)
	limit := int32(6 * 36000)
	relax := func(id, t int32) {
		if t > limit {
			return
		}
		p := &s.lb
		i := id
		if id >= n {
			p, i = &s.lbs, id-n
		}
		if t < (*p)[i] {
			(*p)[i] = t
			s.push(t/10, id)
		}
	}
	found := false
	for b := int32(0); b < int32(len(s.buckets)) && b*10 <= limit; b++ {
		for k := 0; k < len(s.buckets[b]); k++ {
			id := s.buckets[b][k]
			if id >= n {
				i := id - n
				t := s.lbs[i]
				if t/10 != b {
					continue
				}
				if st := &tt.Stops[i]; st.Node >= 0 {
					relax(st.Node, t+10*st.Link)
				}
				for _, e := range tt.Into[i] {
					relax(n+e.From, t+8*e.Secs) // live trains may beat the timetable a little
				}
				for _, e := range tt.Xfers[i] { // changes are symmetric enough for a bound of zero
					relax(n+e.To, t)
				}
				continue
			}
			t := s.lb[id]
			if t/10 != b {
				continue
			}
			if id == s.src && !found {
				found = true
				limit = min(limit, 2*t+18000)
			}
			for z := g.Off[id]; z < g.Off[id+1]; z++ {
				c := g.Walk[z]
				if bike {
					c = paced(g.Back[z], g.Walk[z], s.q.Pace)
				}
				if c >= 0 {
					relax(g.To[z], t+c)
				}
			}
			if transit {
				for st := tt.NodeStop[id]; st >= 0; st = tt.nextStop[st] {
					relax(n+st, t+10*tt.Stops[st].Link)
				}
			}
		}
	}
	for i, v := range s.lb {
		if v == inf {
			s.lb[i] = limit
		}
	}
	for i, v := range s.lbs {
		if v == inf {
			s.lbs[i] = limit
		}
	}
}

func (s *search) reset(speedy bool, best, slack int32) {
	for _, n := range s.tw {
		s.walk[n] = -1
	}
	for _, n := range s.tb {
		s.bike[n] = -1
	}
	s.tw, s.tb = s.tw[:0], s.tb[:0]
	for i := range s.al {
		s.al[i], s.rd[i] = -1, -1
	}
	for _, st := range s.fresh {
		s.isFresh[st], s.newAt[st] = false, s.newAt[st][:0]
	}
	s.fresh = s.fresh[:0]
	s.n, s.R = 0, s.R[:0]
	s.target, s.best, s.slack, s.speedy = -1, best, slack, speedy
	s.eps, s.legEps, s.trade = 2100, 3000, 5
	if s.q.exact {
		s.eps, s.legEps, s.trade = 0, 0, 0
	}
	if speedy {
		s.eps, s.trade = inf, 0
	}
}

func (s *search) dom(head, arr, bike int32) bool {
	for i := head; i >= 0; i = s.at(i).next {
		if l := s.at(i); l.arr <= arr && l.bike-s.eps-(arr-l.arr)/10*s.trade <= bike {
			return true
		}
	}
	return false
}

// domStreet also compares how much of the leg's allowance is used: a later label with
// a fresher leg can reach places the earlier one cannot.
func (s *search) domStreet(head, arr, bike, leg int32) bool {
	for i := head; i >= 0; i = s.at(i).next {
		if l := s.at(i); l.arr <= arr && l.leg-s.legEps <= leg && l.bike-s.eps-(arr-l.arr)/10*s.trade <= bike {
			return true
		}
	}
	return false
}

func (s *search) prune(arr, bike, h int32) bool {
	arr += h
	return arr > s.best+s.slack || s.dom(s.target, arr, bike)
}

// put adds a label to a bag and drops the ones it beats. what: 0 stop, 1 street, 2 target.
func (s *search) put(head *int32, id int32, what int) {
	n := s.at(id)
	p := head
	for *p >= 0 {
		l := s.at(*p)
		if l.arr >= n.arr && (s.speedy || l.bike >= n.bike) && (what != 1 || l.leg >= n.leg) && (what != 2 || l.rides >= n.rides) {
			l.dead = true
			*p = l.next
		} else {
			p = &l.next
		}
	}
	n.next = -1
	*p = id
}

func (s *search) add(l label) int32 {
	if int(s.n>>blockBits) == len(s.L) {
		s.L = append(s.L, make([]label, 1<<blockBits))
	}
	*s.at(s.n) = l
	s.n++
	return s.n - 1
}

func (s *search) ready(st, arr, bike, par int32, kind uint8, rides uint8) {
	if s.prune(arr, bike, s.lbs[st]) || s.dom(s.rd[st], arr, bike) {
		return
	}
	id := s.add(label{arr: arr, bike: bike, at: st, par: par, kind: kind, rides: rides})
	s.put(&s.rd[st], id, 0)
	s.newAt[st] = append(s.newAt[st], id)
	if !s.isFresh[st] {
		s.isFresh[st] = true
		s.fresh = append(s.fresh, st)
	}
}

func (s *search) street(src []int32, bike bool, rides uint8) {
	g, tt := s.w.G, s.w.TT
	bag, touched, kind, limit, fold := s.walk, &s.tw, uint8(kWalk), s.q.MaxWalk*10, int32(0)
	if bike {
		bag, touched, kind, limit, fold = s.bike, &s.tb, kBike, s.q.MaxBike*10, s.q.Fold*10
	}
	for i := range s.buckets {
		s.buckets[i] = s.buckets[i][:0]
	}
	set := func(n, id int32) {
		if bag[n] < 0 {
			*touched = append(*touched, n)
		}
		s.put(&bag[n], id, 1)
		s.push((s.at(id).arr-s.dep)/10, id)
	}
	for _, id := range src {
		l := s.at(id)
		if !s.domStreet(bag[l.at], l.arr, l.bike, l.leg) {
			set(l.at, id)
		}
	}
	for b := 0; b < len(s.buckets); b++ {
		for k := 0; k < len(s.buckets[b]); k++ {
			id := s.buckets[b][k]
			l := *s.at(id)
			if l.dead {
				continue
			}
			if l.at == s.dst {
				if a := l.arr + s.end; !s.dom(s.target, a, l.bike) {
					t := s.add(label{arr: a, bike: l.bike, at: l.at, par: id, kind: kStand, rides: rides})
					s.put(&s.target, t, 2)
					s.best = min(s.best, a)
				}
				continue
			}
			if s.prune(l.arr, l.bike, s.lb[l.at]) {
				continue
			}
			if s.q.Mode != ModeBike {
				for st := tt.NodeStop[l.at]; st >= 0; st = tt.nextStop[st] {
					s.ready(st, l.arr+10*tt.Stops[st].Link+fold, l.bike, id, kStand, rides)
				}
			}
			for z := g.Off[l.at]; z < g.Off[l.at+1]; z++ {
				c := s.cost(z, bike)
				if c < 0 || l.leg+c > limit {
					continue
				}
				to, arr, bk, leg := g.To[z], l.arr+c, l.bike, l.leg+c
				if tt.out[to] == l.at && !slices.Contains(s.inner, to) {
					continue
				}
				if bike {
					bk += c
				}
				if s.prune(arr, bk, s.lb[to]) || s.domStreet(bag[to], arr, bk, leg) {
					continue
				}
				set(to, s.add(label{arr: arr, bike: bk, leg: leg, at: to, par: id, a: z, kind: kind, rides: rides}))
			}
		}
	}
}

type onboard struct {
	trip      int
	bike, par int32
	pos       int32
}

func (s *search) allowed(r *Route) bool {
	return !s.q.Without[r.Kind] && !(r.Express && s.q.Without["express"])
}

func (s *search) run(speedy bool, best, slack int32) {
	s.reset(speedy, best, slack)
	w, tt := s.w, s.w.TT
	bike, transit := s.q.Mode != ModeWalk, s.q.Mode != ModeBike
	start := func() []int32 {
		return []int32{s.add(label{arr: s.dep + s.pre, at: s.src, par: -1, kind: kStart})}
	}
	if bike {
		s.street(start(), true, 0)
	}
	if transit {
		s.street(start(), false, 0)
	}
	var on []onboard
	for k := uint8(1); transit && k <= maxRounds && len(s.fresh) > 0; k++ {
		var queue []int32
		for _, st := range s.fresh {
			w.eachPat(st, func(x StopPat) {
				if s.qpos[x.Pat] < 0 {
					if !s.allowed(&tt.Routes[w.pat(x.Pat).Route]) {
						return
					}
					queue = append(queue, x.Pat)
					s.qpos[x.Pat] = x.Pos
				} else {
					s.qpos[x.Pat] = min(s.qpos[x.Pat], x.Pos)
				}
			})
		}
		var off []int32
		for _, pi := range queue {
			p := w.pat(pi)
			margin := boardSlack(tt.Routes[p.Route].Kind)
			on = on[:0]
			first := int(s.qpos[pi])
			s.qpos[pi] = -1
			for i := first; i < len(p.Stops); i++ {
				st := p.Stops[i]
				if p.Flags[i]&2 != 0 {
					for _, o := range on {
						a := 10 * p.Arr(o.trip, i)
						if s.prune(a, o.bike, s.lbs[st]) || s.dom(s.al[st], a, o.bike) {
							continue
						}
						id := s.add(label{arr: a, bike: o.bike, at: st, par: o.par, a: int32(len(s.R)), kind: kRide, rides: k})
						s.R = append(s.R, ride{pi, int32(o.trip), o.pos, int32(i)})
						s.put(&s.al[st], id, 0)
						off = append(off, id)
					}
				}
				if p.Flags[i]&1 == 0 || !s.isFresh[st] || i == len(p.Stops)-1 {
					continue
				}
			board:
				for _, id := range s.newAt[st] {
					l := s.at(id)
					if l.dead {
						continue
					}
					t := w.next(pi, i, (l.arr+9)/10+margin)
					if t < 0 {
						continue
					}
					bk := l.bike
					keep := on[:0]
					for _, o := range on {
						if o.trip <= t && (s.speedy || o.bike <= bk) {
							continue board
						}
					}
					for _, o := range on {
						if !(o.trip >= t && (s.speedy || o.bike >= bk)) {
							keep = append(keep, o)
						}
					}
					on = append(keep, onboard{t, bk, id, int32(i)})
				}
			}
		}
		for _, st := range s.fresh {
			s.isFresh[st], s.newAt[st] = false, s.newAt[st][:0]
		}
		s.fresh = s.fresh[:0]
		var ws, bs []int32
		for _, id := range off {
			l := *s.at(id)
			if l.dead || s.prune(l.arr, l.bike, s.lbs[l.at]) {
				continue
			}
			s.ready(l.at, l.arr+400, l.bike, id, kMove, k)
			for _, x := range tt.Xfers[l.at] {
				s.ready(x.To, l.arr+10*x.Secs, l.bike, id, kMove, k)
			}
			st := &tt.Stops[l.at]
			if st.Node < 0 {
				continue
			}
			a := l.arr + 10*st.Link
			ws = append(ws, s.add(label{arr: a, bike: l.bike, at: st.Node, par: id, kind: kStand, rides: k}))
			if bike {
				bs = append(bs, s.add(label{arr: a + 10*s.q.Fold, bike: l.bike, at: st.Node, par: id, kind: kStand, rides: k}))
			}
		}
		if bike {
			s.street(bs, true, k)
		}
		s.street(ws, false, k)
	}
}

// arrival is the earliest arrival in seconds, or -1.
func (s *search) arrival() int32 {
	if s.src < 0 || s.dst < 0 {
		return -1
	}
	// Try a tight limit first; most trips take less than twice the time nothing can beat.
	for limit := s.lb[s.src]*3/2 + 12000; ; limit += limit / 4 {
		s.run(true, s.dep+min(limit, 6*36000), 0)
		if s.target >= 0 {
			break
		}
		if limit >= 6*36000 {
			return -1
		}
	}
	return (s.best + 9) / 10
}

// solve fills the target bag with the useful trade-offs and returns their labels.
func (s *search) solve() []int32 {
	if s.arrival() < 0 {
		return nil
	}
	slack := min(int32(12000), max(6000, (s.best-s.dep)/4))
	if s.best-s.dep > 5400*10 {
		slack = 9000 // long trips cost the most to search, and gain the least from it
	}
	if s.q.exact {
		slack = 6 * 36000
	}
	s.run(false, s.best, slack)
	var out []int32
	for i := s.target; i >= 0; i = s.at(i).next {
		out = append(out, i)
	}
	return out
}
