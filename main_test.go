package main

import (
	"runtime"
	"testing"
	"time"
)

func TestLoadReal(t *testing.T) {
	t0 := time.Now()
	g, err := LoadGraph("data/graph.bin")
	if err != nil {
		t.Skip(err)
	}
	t.Log("graph", time.Since(t0))
	t0 = time.Now()
	tt, err := LoadTimetable("data/gtfs", time.Now().In(nyc), t.Logf)
	if err != nil {
		t.Fatal(err)
	}
	t.Log("tt", time.Since(t0), "trips", len(tt.Trips), "pats", len(tt.Pats), "stops", len(tt.Stops), "stale", tt.Stale, "unlinked", tt.Link(g))
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	t.Log("heap MB", m.HeapAlloc>>20)
	runtime.KeepAlive(g)
	runtime.KeepAlive(tt)
}
