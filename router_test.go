package main

import (
	"fmt"
	"math/rand"
	"sort"
	"testing"
)

// The oracle below shares no code with the router. It keeps every label that differs in
// arrival, bike time, leg time or rides, and tries every trip, with no pruning.

type point struct{ arr, bike, rides int32 }

type world struct {
	w *World
	q Query
}

func randomWorld(r *rand.Rand) world {
	n := 8 + r.Intn(10)
	g := &Graph{Off: make([]int32, n+1), Names: []string{""}}
	for i := 0; i < n; i++ {
		g.Lat = append(g.Lat, 40.7+float32(r.Intn(100))/1000)
		g.Lon = append(g.Lon, -74+float32(r.Intn(100))/1000)
		g.Main = append(g.Main, true)
	}
	type e struct{ a, b, f, k, w int32 }
	var es []e
	for i := 1; i < n; i++ { // a connected tree, plus extras
		es = append(es, e{int32(r.Intn(i)), int32(i), 0, 0, 0})
	}
	for i := 0; i < n/2; i++ {
		if a, b := int32(r.Intn(n)), int32(r.Intn(n)); a != b {
			es = append(es, e{a, b, 0, 0, 0})
		}
	}
	for i := range es {
		w := int32(300 + r.Intn(9000))
		es[i].w = w
		es[i].f, es[i].k = w/int32(1+r.Intn(4)), w/int32(1+r.Intn(4))
		g.Off[es[i].a+1]++
		g.Off[es[i].b+1]++
	}
	for i := 0; i < n; i++ {
		g.Off[i+1] += g.Off[i]
	}
	m := 2 * len(es)
	g.To, g.Bike, g.Back, g.Walk, g.Ref = make([]int32, m), make([]int32, m), make([]int32, m), make([]int32, m), make([]int32, m)
	at := append([]int32(nil), g.Off...)
	for i, x := range es {
		p := at[x.a]
		at[x.a]++
		g.To[p], g.Bike[p], g.Back[p], g.Walk[p], g.Ref[p] = x.b, x.f, x.k, x.w, int32(i)<<1
		p = at[x.b]
		at[x.b]++
		g.To[p], g.Bike[p], g.Back[p], g.Walk[p], g.Ref[p] = x.a, x.k, x.f, x.w, int32(i)<<1|1
	}
	g.index()
	tt := &Timetable{}
	ns := 4 + r.Intn(6)
	for i := 0; i < ns; i++ {
		tt.Stops = append(tt.Stops, Stop{Node: int32(r.Intn(n)), Link: int32(r.Intn(120)), Kind: Subway})
	}
	tt.Xfers = make([][]Xfer, ns)
	if r.Intn(2) == 0 {
		a, b := int32(r.Intn(ns)), int32(r.Intn(ns))
		if a != b {
			x := int32(60 + r.Intn(200))
			tt.Xfers[a], tt.Xfers[b] = []Xfer{{b, x}}, []Xfer{{a, x}}
		}
	}
	tt.Routes = []Route{{Kind: Subway}, {Kind: Bus}, {Kind: Ferry}}
	b := newPatBuilder()
	for i := 0; i < 2+r.Intn(4); i++ {
		perm := r.Perm(ns)[:2+r.Intn(min(4, ns-1))]
		st, fl := make([]int32, len(perm)), make([]uint8, len(perm))
		for j, p := range perm {
			st[j], fl[j] = int32(p), 3
			if r.Intn(8) == 0 {
				fl[j] = uint8(r.Intn(4))
			}
		}
		for k := 0; k < 1+r.Intn(5); k++ {
			t := int32(r.Intn(5000))
			var tm []int32
			for range perm {
				a := t
				t += int32(r.Intn(60))
				tm = append(tm, a, t)
				t += int32(60 + r.Intn(900))
			}
			id := int32(len(tt.Trips))
			tt.Trips = append(tt.Trips, Trip{Route: int32(i % 3)})
			b.add(int32(i%3), st, fl, tm, id)
		}
	}
	tt.Pats = b.build()
	tt.StopPats, tt.Into = make([][]StopPat, ns), make([][]Seg, ns)
	for pi := range tt.Pats {
		p := &tt.Pats[pi]
		for i, s := range p.Stops {
			tt.StopPats[s] = append(tt.StopPats[s], StopPat{int32(pi), int32(i)})
			if i > 0 {
				m := inf
				for t := range p.Trips {
					m = min(m, p.Arr(t, i)-p.Dep(t, i-1))
				}
				tt.Into[s] = append(tt.Into[s], Seg{p.Stops[i-1], m})
			}
		}
	}
	tt.chain(n)
	tt.deadEnds(g)
	live := &Live{Hidden: make([]uint64, len(tt.Trips)/64+1)}
	for i := range tt.Trips {
		if r.Intn(10) == 0 {
			live.Hidden[i>>6] |= 1 << (i & 63)
		}
	}
	x, y := r.Intn(n), r.Intn(n)
	mode := []string{ModeAny, ModeAny, ModeAny, ModeWalk}[r.Intn(4)]
	return world{&World{g, tt, live}, Query{From: [2]float32{g.Lat[x], g.Lon[x]}, To: [2]float32{g.Lat[y], g.Lon[y]}, Dep: int32(r.Intn(1500)),
		Mode: mode, MaxBike: int32(300 + r.Intn(1500)), MaxWalk: int32(300 + r.Intn(1500)), Fold: int32(r.Intn(90)), Pace: 1, exact: true}}
}

func oracle(x world) []point {
	g, tt, q := x.w.G, x.w.TT, x.q
	src, _ := g.Nearest(q.From[0], q.From[1])
	dst, _ := g.Nearest(q.To[0], q.To[1])
	type state struct {
		where     byte // w walking at a node, b biking at a node, s ready at a stop, a just got off at a stop
		at        int32
		arr, bike int32
		leg       int32
		rides     int32
	}
	type key struct {
		where byte
		at    int32
	}
	seen := map[key][]state{}
	var todo []state
	push := func(s state) {
		if s.arr > (q.Dep+6*3600)*10 || s.rides > maxRounds {
			return
		}
		k := key{s.where, s.at}
		for _, o := range seen[k] {
			if o.arr <= s.arr && o.bike <= s.bike && o.leg <= s.leg && o.rides <= s.rides {
				return
			}
		}
		seen[k] = append(seen[k], s)
		todo = append(todo, s)
	}
	push(state{'w', src, q.Dep * 10, 0, 0, 0})
	if q.Mode != ModeWalk {
		push(state{'b', src, q.Dep * 10, 0, 0, 0})
	}
	var out []point
	for len(todo) > 0 {
		s := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		switch s.where {
		case 'w', 'b':
			if s.at == dst {
				out = append(out, point{s.arr, s.bike, s.rides})
				continue
			}
			for z := g.Off[s.at]; z < g.Off[s.at+1]; z++ {
				n := s
				n.at = g.To[z]
				c, lim := g.Walk[z], q.MaxWalk*10
				if s.where == 'b' {
					c, lim = g.Bike[z], q.MaxBike*10
					n.bike += c
				}
				n.arr += c
				n.leg += c
				if n.leg <= lim {
					push(n)
				}
			}
			for i, st := range tt.Stops {
				if st.Node == s.at {
					a := s.arr + st.Link*10
					if s.where == 'b' {
						a += q.Fold * 10
					}
					push(state{'s', int32(i), a, s.bike, 0, s.rides})
				}
			}
		case 's':
			for pi := range tt.Pats {
				p := &tt.Pats[pi]
				wait := map[string]int32{Subway: 20, Bus: 60, Ferry: 120}[tt.Routes[p.Route].Kind]
				for t := range p.Trips {
					if x.w.Live.Hidden[p.Trips[t]>>6]>>(p.Trips[t]&63)&1 == 1 {
						continue
					}
					for i := range p.Stops {
						if p.Stops[i] != s.at || p.Flags[i]&1 == 0 || p.Times[2*(t*len(p.Stops)+i)+1]*10 < s.arr+wait*10 {
							continue
						}
						for j := i + 1; j < len(p.Stops); j++ {
							if p.Flags[j]&2 != 0 {
								push(state{'a', p.Stops[j], p.Times[2*(t*len(p.Stops)+j)] * 10, s.bike, 0, s.rides + 1})
							}
						}
					}
				}
			}
		case 'a':
			push(state{'s', s.at, s.arr + 400, s.bike, 0, s.rides})
			for _, e := range tt.Xfers[s.at] {
				push(state{'s', e.To, s.arr + e.Secs*10, s.bike, 0, s.rides})
			}
			st := tt.Stops[s.at]
			push(state{'w', st.Node, s.arr + st.Link*10, s.bike, 0, s.rides})
			if q.Mode != ModeWalk {
				push(state{'b', st.Node, s.arr + (st.Link+q.Fold)*10, s.bike, 0, s.rides})
			}
		}
	}
	return frontier(out)
}

func frontier(ps []point) []point {
	var out []point
	seen := map[point]bool{}
	for _, p := range ps {
		ok := !seen[p]
		for _, o := range ps {
			if o != p && o.arr <= p.arr && o.bike <= p.bike && o.rides <= p.rides {
				ok = false
				break
			}
		}
		if ok {
			seen[p] = true
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return fmt.Sprint(out[i]) < fmt.Sprint(out[j]) })
	return out
}

func TestAgainstOracle(t *testing.T) {
	n, rides, multi := 30000, 0, 0
	for seed := 0; seed < n; seed++ {
		x := randomWorld(rand.New(rand.NewSource(int64(seed))))
		want := oracle(x)
		s := newSearch(x.w, x.q)
		var got []point
		for _, i := range s.solve() {
			got = append(got, point{s.at(i).arr, s.at(i).bike, int32(s.at(i).rides)})
		}
		got = frontier(got)
		s.close()
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Fatalf("seed %d: router %v, oracle %v (%+v)", seed, got, want, x.q)
		}
		if len(want) > 1 {
			multi++
		}
		for _, p := range want {
			if p.rides > 0 {
				rides++
				break
			}
		}
	}
	t.Logf("%d random networks agree; %d used transit, %d had trade-offs", n, rides, multi)
}
