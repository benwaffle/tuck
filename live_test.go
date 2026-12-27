package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	rt "github.com/MobilityData/gtfs-realtime-bindings/golang/gtfs"
	"google.golang.org/protobuf/proto"
)

// tiny builds a timetable by hand: one route per agency, stops A to D ten minutes apart, trips each half hour.
func tiny(ns string, base int64, ids ...string) *Timetable {
	tt := &Timetable{Base: base, ByID: map[string]int32{}, StopID: map[string]int32{}, RouteID: map[string]int32{ns + "|R": 0}, Routes: []Route{{NS: ns, ID: "R", Name: "R", Kind: Subway}}}
	for i, s := range []string{"A", "B", "C", "D"} {
		tt.StopID[ns+"|"+s] = int32(i)
		tt.Stops = append(tt.Stops, Stop{ID: s, Name: s})
	}
	pb := newPatBuilder()
	for i, id := range ids {
		t := int32(36000 + 1800*i)
		pb.add(0, []int32{0, 1, 2, 3}, []uint8{1, 3, 3, 2}, []int32{t, t, t + 600, t + 630, t + 1200, t + 1230, t + 1800, t + 1800}, int32(i))
		tt.Trips = append(tt.Trips, Trip{ID: id, Key: id, Route: 0, Shape: -1, Idx: int32(i)})
		tt.ByID[tripKey(ns, 0, id)] = int32(i)
	}
	tt.Pats = pb.build()
	return tt
}

func snap(ns string, at int64, es ...*rt.FeedEntity) *Snapshot {
	return &Snapshot{At: time.Unix(at, 0), Feeds: map[string]*rt.FeedMessage{"f": {Entity: es}}, NS: map[string]string{"f": ns}, States: map[string]FeedState{"f": {OK: true}}}
}

func ev(t int64) *rt.TripUpdate_StopTimeEvent { return &rt.TripUpdate_StopTimeEvent{Time: &t} }

func upd(id string, st ...*rt.TripUpdate_StopTimeUpdate) *rt.FeedEntity {
	return &rt.FeedEntity{Id: proto.String(id), TripUpdate: &rt.TripUpdate{Trip: &rt.TripDescriptor{TripId: &id, RouteId: proto.String("R")}, StopTimeUpdate: st}}
}

func stop(s string, arr, dep int64) *rt.TripUpdate_StopTimeUpdate {
	u := &rt.TripUpdate_StopTimeUpdate{StopId: &s}
	if arr != 0 {
		u.Arrival = ev(arr)
	}
	if dep != 0 {
		u.Departure = ev(dep)
	}
	return u
}

func times(l *Live, key string) (p *Pattern, i int) {
	x, ok := l.ByKey[key]
	if !ok {
		return nil, 0
	}
	return &l.Pats[x[0]-1], int(x[1])
}

func TestLiveDelay(t *testing.T) {
	const b = 1800000000
	tt := tiny("lirr", b, "x", "y")
	skipped := stop("C", 0, 0)
	skipped.ScheduleRelationship = rt.TripUpdate_StopTimeUpdate_SKIPPED.Enum()
	l := BuildLive(tt, snap("lirr", b+36500, upd("x", stop("B", b+36900, b+36930), skipped)))
	p, i := times(l, "lirr|0|x")
	if p == nil {
		t.Fatal("live trip missing")
	}
	if got := p.Dep(i, 1); got != 36930 {
		t.Errorf("B leaves at %d", got)
	}
	if got := p.Arr(i, 3); got != 38100 {
		t.Errorf("D: %d, want the five minutes' delay carried on (38100)", got)
	}
	if p.Flags[0] != 0 || p.Flags[1] == 0 || p.Flags[2] != 0 {
		t.Errorf("flags %v: A has gone, C is skipped", p.Flags)
	}
	if !l.hides(0) || l.hides(1) {
		t.Error("only x should be replaced")
	}
	if d := l.Trips[p.Trips[i]].Delay; d != 300 {
		t.Errorf("delay %d", d)
	}
}

func TestLiveCancelled(t *testing.T) {
	const b = 1800000000
	tt := tiny("lirr", b, "x", "y")
	e := upd("x")
	e.TripUpdate.Trip.ScheduleRelationship = rt.TripDescriptor_CANCELED.Enum()
	l := BuildLive(tt, snap("lirr", b+36000, e))
	if !l.hides(0) || l.hides(1) || !l.Gone["lirr|0|x"] || len(l.Pats) != 0 {
		t.Error("x should be gone and y untouched")
	}
}

func TestLiveSubwayAbsentAndAdded(t *testing.T) {
	const b = 1800000000
	// trains at 10:00, 10:30 and 11:00; the feed at 10:20 knows the first, and one that is not in the timetable
	tt := tiny("subway", b, "060000_R..N", "063000_R..N", "066000_R..N")
	l := BuildLive(tt, snap("subway", b+37200, upd("060000_R..N", stop("C", b+37300, b+37330), stop("D", b+37900, 0)), upd("061500_R..N", stop("B", b+37500, b+37500), stop("D", b+38000, 0))))
	if !l.hides(0) || !l.hides(1) || l.hides(2) {
		t.Errorf("hidden %v %v %v: the 10:30 is missing from the feed, the 11:00 is too far off to say", l.hides(0), l.hides(1), l.hides(2))
	}
	if len(l.Trips) != 2 {
		t.Errorf("%d live trains, want 2", len(l.Trips))
	}
}

func TestOldFeedIsIgnored(t *testing.T) {
	const b = 1800000000
	tt := tiny("lirr", b, "x")
	s := snap("lirr", b+36000, upd("x", stop("B", b+36900, 0)))
	s.States["f"] = FeedState{OK: false, Age: 5000}
	if l := BuildLive(tt, s); l.hides(0) || len(l.Pats) != 0 {
		t.Error("a stale feed changed the timetable")
	}
}

func TestNJT(t *testing.T) {
	logins := 0
	feed, _ := proto.Marshal(&rt.FeedMessage{Header: &rt.FeedHeader{GtfsRealtimeVersion: proto.String("2.0")}})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseMultipartForm(1 << 20)
		switch {
		case r.URL.Path == "/getToken" && r.FormValue("username") == "u" && r.FormValue("password") == "p":
			logins++
			w.Write([]byte(`{"Authenticated":"True","UserToken":"tok"}`))
		case r.URL.Path == "/getTripUpdates" && r.FormValue("token") == "tok":
			w.Write(feed)
		case r.URL.Path == "/getToken":
			logins++
			w.Write([]byte(`{"Authenticated":"False","UserToken":""}`))
		default:
			w.Write([]byte(`{"errorMessage":"Invalid token."}`))
		}
	}))
	defer srv.Close()
	dir := t.TempDir()
	for range 2 { // the second run is a restart: the saved token must do
		n := newNJT("u", "p", dir)
		n.railBase = srv.URL + "/"
		for range 3 {
			if b, err := n.call(context.Background(), "rail", "getTripUpdates"); err != nil || len(b) != len(feed) {
				t.Fatal(err)
			}
		}
		if _, err := n.call(context.Background(), "rail", "getAlerts"); err == nil {
			t.Error("an error message passed as data")
		}
	}
	if logins != 1 {
		t.Errorf("%d logins, want 1", logins)
	}
	bad := newNJT("u", "wrong", t.TempDir())
	bad.railBase = srv.URL + "/"
	for range 5 {
		bad.call(context.Background(), "rail", "getTripUpdates")
	}
	if logins != 2 {
		t.Errorf("a refused login was tried %d times", logins-1)
	}
	if st, _ := os.Stat(dir + "/njt-tokens.json"); st.Mode().Perm() != 0o600 {
		t.Error("token file is readable by others")
	}
}

// Real feeds, saved in data/rt: every time they give for a coming stop must come out unchanged.
func TestLiveSamples(t *testing.T) {
	s := &Snapshot{Feeds: map[string]*rt.FeedMessage{}, NS: map[string]string{}, States: map[string]FeedState{}}
	for f, ns := range map[string]string{"sub_num": "subway", "sub_ace": "subway", "sub_bdfm": "subway", "sub_g": "subway", "sub_jz": "subway", "sub_l": "subway", "sub_nqrw": "subway",
		"lirr": "lirr", "mnr": "mnr", "bus_tu": "mtabus", "ferry_tu": "ferry", "ww_tu": "waterway"} {
		b, err := os.ReadFile("data/rt/" + f)
		if err != nil {
			t.Skip(err)
		}
		m := &rt.FeedMessage{}
		if err := proto.Unmarshal(b, m); err != nil {
			t.Fatal(f, err)
		}
		s.Feeds[f], s.NS[f], s.States[f] = m, ns, FeedState{OK: true}
		s.At = time.Unix(int64(m.Header.GetTimestamp()), 0)
	}
	tt, err := LoadTimetable("data/gtfs", s.At.In(nyc), func(string, ...any) {})
	if err != nil {
		t.Skip(err)
	}
	l := BuildLive(tt, s)
	byStop := map[string]map[int64]bool{}
	for i := range l.Pats {
		p := &l.Pats[i]
		ns := tt.Routes[p.Route].NS
		for k := range p.Trips {
			for j, st := range p.Stops {
				if j > 0 && (p.Arr(k, j) < p.Dep(k, j-1) || p.Dep(k, j) < p.Arr(k, j)) {
					t.Errorf("%s runs backwards", l.Trips[p.Trips[k]].Key)
				}
				id := ns + "|" + tt.Stops[st].ID
				if byStop[id] == nil {
					byStop[id] = map[int64]bool{}
				}
				byStop[id][tt.Base+int64(p.Arr(k, j))] = true
				byStop[id][tt.Base+int64(p.Dep(k, j))] = true
			}
		}
	}
	good, bad := map[string]int{}, map[string]int{}
	seen := map[string]bool{}
	for f, m := range s.Feeds {
		for _, e := range m.Entity {
			u := e.TripUpdate
			if u == nil || u.Trip.GetScheduleRelationship() != 0 || seen[f+u.Trip.GetTripId()+u.Trip.GetStartDate()+u.Trip.GetRouteId()] && s.NS[f] != "mnr" {
				continue // a second vehicle on the same trip: the first counts
			}
			seen[f+u.Trip.GetTripId()+u.Trip.GetStartDate()+u.Trip.GetRouteId()] = true
			for _, x := range u.StopTimeUpdate {
				at := x.Departure.GetTime()
				if at == 0 {
					at = x.Arrival.GetTime()
				}
				if _, ok := tt.StopID[s.NS[f]+"|"+x.GetStopId()]; !ok || at < s.At.Unix() || len(u.StopTimeUpdate) < 2 {
					continue // off the map, gone, or about to terminate
				}
				if byStop[s.NS[f]+"|"+x.GetStopId()][at] {
					good[f]++
				} else {
					bad[f]++
					if bad[f] < 3 {
						t.Logf("%s: %s at %s, %d not found", f, u.Trip.GetTripId(), x.GetStopId(), at)
					}
				}
			}
		}
	}
	t.Log("found", good, "not found", bad)
	for f, n := range bad {
		if n*50 > good[f] {
			t.Errorf("%s: %d of %d times lost", f, n, n+good[f])
		}
	}
}

func TestMidnight(t *testing.T) {
	v := [][2]int32{{86100, 86100}, {86390, 10}, {-1, -1}, {372, 390}}
	unwrap(len(v), func(i int) (*int32, *int32) { return &v[i][0], &v[i][1] })
	if want := [][2]int32{{86100, 86100}, {86390, 86410}, {-1, -1}, {86772, 86790}}; v[1] != want[1] || v[2] != want[2] || v[3] != want[3] {
		t.Error(v)
	}
}

func TestCalm(t *testing.T) {
	for in, want := range map[string]string{"42ND ST/8TH AV via MAIN ST": "42nd St/8th Av via Main St", "14 St-Union Sq": "14 St-Union Sq", "M14A NYU HOSPITAL": "M14A NYU Hospital", "O'NEILL PL": "O'neill Pl", "207": "207"} {
		if got := calm(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
	if got := headsign("158 FORT LEE MED WEST", "158"); got != "Fort Lee Med West" {
		t.Error(got)
	}
}
