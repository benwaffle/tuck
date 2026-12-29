package main

import (
	"archive/zip"
	"bytes"
	"math"
	"os"
	"testing"
	"time"
)

func TestRun(t *testing.T) {
	dir := t.TempDir()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for n, s := range map[string]string{
		"calendar.txt":   "service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date\nx,1,1,1,1,1,1,1,20260101,20271231\n",
		"routes.txt":     "route_id,route_short_name,route_type\nr,1,3\n",
		"trips.txt":      "route_id,service_id,trip_id,trip_headsign\nr,x,t,Loop\nr,x,u,Loop\n",
		"stops.txt":      "stop_id,stop_name,stop_lat,stop_lon\na,A,40.70,-74\nb,B,40.71,-74\nc,C,40.72,-74\n",
		"stop_times.txt": "trip_id,arrival_time,departure_time,stop_id,stop_sequence\nt,8:00:00,8:00:00,a,1\nt,8:10:00,8:10:00,b,2\nt,8:20:00,8:20:00,c,3\nt,8:30:00,8:30:00,a,4\nu,9:00:00,9:00:00,a,1\nu,9:10:00,9:10:00,b,2\nu,9:20:00,9:20:00,c,3\nu,9:30:00,9:30:00,a,4\n",
	} {
		w, _ := z.Create(n)
		w.Write([]byte(s))
	}
	z.Close()
	os.WriteFile(dir+"/lakeland.zip", b.Bytes(), 0o644)
	tt, err := LoadTimetable(dir, time.Date(2026, 12, 28, 12, 0, 0, 0, nyc), t.Logf)
	if err != nil {
		t.Fatal(err)
	}
	at := func(h, m int) int64 { return tt.Base + int64(h*3600+m*60) }
	key := tripKey("lakeland", 0, "t")
	w := &World{TT: tt}
	r := w.runOf(tt.Date+"/"+key, "lakeland|a", at(8, 30), at(8, 12))
	if r == nil || r.State != "scheduled" || len(r.Stops) != 4 || r.Next != 2 || r.At != nil {
		t.Fatalf("scheduled run: %+v", r)
	}
	if r.Here != 3 {
		t.Errorf("a loop calls at A twice; at 8:30 it is stop 3, not %d", r.Here)
	}
	if w.runOf(tt.Date+"/lakeland|0|none", "", 0, at(8, 0)) != nil || w.runOf("junk", "", 0, 0) != nil {
		t.Error("found a trip that is not there")
	}
	// five minutes late, and followed by its times alone
	id := tt.ByID[key]
	p := tt.Pats[tt.Trips[id].Pat]
	tm := append([]int32(nil), p.Times[2*int(tt.Trips[id].Idx)*4:2*int(tt.Trips[id].Idx+1)*4]...)
	for i := range tm {
		tm[i] += 300
	}
	l := &Live{Hidden: make([]uint64, 1), Trips: []LiveTrip{{Key: key, Head: "Loop", Shape: -1, Delay: 300}}, ByKey: map[string][2]int32{key: {int32(len(tt.Pats)), 0}}}
	l.Pats = []Pattern{{Route: p.Route, Stops: p.Stops, Flags: p.Flags, Times: tm, Trips: []int32{0}}}
	l.Hidden[id>>6] |= 1 << (id & 63)
	w.Live = l
	r = w.runOf(tt.Date+"/"+key, "lakeland|c", at(8, 25), at(8, 20))
	if r == nil || r.State != "live" || r.Delay != 300 || r.Next != 2 || r.Here != 2 || !r.Guess {
		t.Fatalf("live run: %+v", r)
	}
	if math.Abs(float64(r.At.Lat)-40.715) > .0005 {
		t.Errorf("halfway from B to C is not %v", r.At.Lat)
	}
}

func TestQuietStop(t *testing.T) {
	tt := &Timetable{Base: 0, Date: "2026-12-28", Routes: []Route{{Name: "1", Kind: Bus}},
		Stops:    []Stop{{ID: "a", Name: "A"}, {ID: "b", Name: "B"}},
		Stations: []Station{{ID: "x:a", Name: "A", Kind: Bus, Stops: []int32{0}}},
		Trips:    []Trip{{Key: "k", Head: "B", Shape: -1}},
		Pats:     []Pattern{{Stops: []int32{0, 1}, Flags: []uint8{3, 3}, Times: []int32{36000, 36000, 36600, 36600}, Trips: []int32{0}}},
		StopPats: [][]StopPat{{{0, 0}}, {{0, 1}}}}
	tt.Stations = append(tt.Stations, Station{ID: "x:b", Name: "B", Kind: Bus, Stops: []int32{1}})
	if !tt.boards(0) || tt.boards(1) {
		t.Error("the last stop takes nobody on, the first does")
	}
	w := &World{TT: tt}
	for _, c := range []struct {
		at, lines int
		quiet     bool
	}{{35000, 1, false}, {20000, 1, true}, {40000, 0, true}} {
		b := w.board(0, int32(c.at), 3)
		if b.Quiet != c.quiet || len(b.Lines) != c.lines || b.Lines == nil {
			t.Errorf("at %d: %+v", c.at, b)
		}
	}
}

func TestTracks(t *testing.T) {
	// two colours share the middle; one of them also runs it backwards
	tt := &Timetable{Routes: []Route{{Kind: Subway, Color: "A"}, {Kind: Subway, Color: "B"}, {Kind: Bus, Color: "C"}},
		Shapes: [][]float32{{40, -74, 40.1, -74, 40.2, -74.1, 40.3, -74}, {40, -74.1, 40.1, -74, 40.2, -74.1}, {40.3, -74, 40.2, -74.1, 40.1, -74, 40, -74}, {41, -74, 42, -74}},
		Trips:  []Trip{{Route: 0, Shape: 0}, {Route: 1, Shape: 1}, {Route: 0, Shape: 2}, {Route: 2, Shape: 3}}}
	got := map[string]int{}
	for _, x := range tt.tracks() {
		got[x.Color]++
		if shared := x.Geo[0] == 40.1 && x.Geo[2] == 40.2; shared != (x.Off != 0) {
			t.Errorf("%+v", x)
		}
	}
	if got["A"] != 3 || got["B"] != 2 || len(got) != 2 {
		t.Error(got)
	}
	if g := thin([]float32{40, -74, 40.1, -74, 40.2, -74}, 4); len(g) != 4 {
		t.Error("a straight line kept its middle", g)
	}
}

func TestBearing(t *testing.T) {
	tt := &Timetable{Stops: []Stop{{Lat: 40.70, Lon: -74}, {Lat: 40.7001, Lon: -74}, {Lat: 40.71, Lon: -74}, {Lat: 40.70, Lon: -74.01}},
		Stations: []Station{{Stops: []int32{0}}, {Stops: []int32{2}}, {Stops: []int32{3}}},
		Pats:     []Pattern{{Stops: []int32{0, 1, 2, 3}, Trips: []int32{0, 1}}, {Stops: []int32{3, 0, 2}, Trips: []int32{2}}, {Stops: []int32{2, 0}, Trips: []int32{3}}, {Stops: []int32{3, 2}, Trips: []int32{4}}},
		StopPats: [][]StopPat{{{0, 0}, {1, 1}, {2, 1}}, {{0, 1}}, {{0, 2}, {1, 2}, {2, 0}, {3, 1}}, {{0, 3}, {1, 0}, {3, 0}}}}
	// past the pole across the street to the stop up the road; ends do not count
	if got := tt.bearing(0); got != 360 {
		t.Error("north is", got)
	}
	if got := bearing4(tt.bearing(1)); got != "S" {
		t.Error("two ways, both southerly:", got)
	}
	if got := bearing4(tt.bearing(2)); got != "" && got != "E" && got != "N" {
		t.Error(got)
	}
}

func bearing4(d int) string {
	if d == 0 {
		return ""
	}
	return []string{"N", "E", "S", "W"}[(d+45)/90%4]
}
