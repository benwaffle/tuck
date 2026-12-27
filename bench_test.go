package main

import (
	"math/rand"
	"sort"
	"testing"
	"time"
)

func TestReal(t *testing.T) {
	g, err := LoadGraph("data/graph.bin")
	if err != nil {
		t.Skip(err)
	}
	day := time.Date(2027, 1, 6, 0, 0, 0, 0, nyc)
	tt, err := LoadTimetable("data/gtfs", day, func(string, ...any) {})
	if err != nil {
		t.Fatal(err)
	}
	tt.Link(g)
	w := &World{G: g, TT: tt}
	r := rand.New(rand.NewSource(1))
	var ms []float64
	pts := [][2]float32{{40.7359, -73.9911}, {40.7357, -74.1724}, {40.7175, -73.9570}, {40.7454, -74.0279}, {40.6665, -73.9820}, {40.75, -74.048}, {40.7663, -73.921}, {40.8135, -74.217}, {40.6767, -74.012}, {40.777, -74.015}}
	for i := 0; i < 24; i++ {
		a, b := pts[r.Intn(len(pts))], pts[r.Intn(len(pts))]
		if a == b {
			continue
		}
		t0 := time.Now()
		s := newSearch(w, Query{From: a, To: b, Dep: 8*3600 + 1800, Mode: ModeAny, MaxBike: 2400, MaxWalk: 900, Fold: 60, Pace: 1})
		t1 := time.Now()
		x := s.arrival()
		t2 := time.Now()
		n1 := s.n
		o := s.solve()
		t3 := time.Now()
		ms = append(ms, t3.Sub(t0).Seconds()*1000)
		if i < 8 {
			t.Logf("bounds %v arrival %v (%d labels) %d min; full %v (%d labels, %d options)", t1.Sub(t0).Round(1e6), t2.Sub(t1).Round(1e6), n1, (x-30600)/60, t3.Sub(t2).Round(1e6), s.n, len(o))
		}
		s.close()
	}
	sort.Float64s(ms)
	t.Log("median ms", ms[len(ms)/2], "max", ms[len(ms)-1])
}
