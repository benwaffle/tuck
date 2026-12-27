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
