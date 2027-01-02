package main

import (
	"archive/zip"
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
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
	for _, c := range [][3]string{{"158 FORT LEE MED WEST", "158", "Fort Lee Med West"}, {"156R NEW YORK VIA RIVER ROAD", "156", "New York via River Road (156R)"},
		{"181 NEW YORK GW BRIDGE BUS STATION", "181", "New York GW Bridge Bus Station"}, {"1 NEWARK-IVY HILL VIA RIVER TERM-Exact Fa", "1", "Newark-Ivy Hill via River Term"},
		{"SELECT BUS ABINGDON SQ via 14 ST", "M14A-SBS", "Abingdon Sq via 14 St"}, {"16TH ST LOOP", "16", "16th St Loop"}, {"96 St", "Q", "96 St"}} {
		if got := headsign(c[0], c[1]); got != c[2] {
			t.Errorf("%q: %q, want %q", c[0], got, c[2])
		}
	}
}

// Terminals often have paths of their own that the street map does not join to anything.
func TestIsland(t *testing.T) {
	g := &Graph{Off: []int32{0}}
	node := func(la, lo float32, main bool, to ...int32) {
		g.Lat, g.Lon, g.Main = append(g.Lat, la), append(g.Lon, lo), append(g.Main, main)
		for _, x := range to {
			g.To, g.Walk = append(g.To, x), append(g.Walk, 100)
		}
		g.Off = append(g.Off, int32(len(g.To)))
	}
	node(40.70, -73.90, true, 1)
	node(40.7001, -73.90, true, 0)
	for i := int32(0); i < 30; i++ {
		var to []int32
		if i > 0 {
			to = append(to, 1+i)
		}
		if i < 29 {
			to = append(to, 3+i)
		}
		node(40.71+float32(i)*.0001, -73.90, false, to...)
	}
	g.index()
	tt := &Timetable{Stops: []Stop{{Kind: Light, Lat: 40.711, Lon: -73.9}, {Kind: Bus, Lat: 40.70, Lon: -73.9}}}
	w := &World{G: g, TT: tt}
	if n, _ := w.nearest(40.711, -73.9); n > 1 {
		t.Error("an island without a stop was used")
	}
	tt.Link(g)
	if tt.Stops[0].Node != 12 || tt.Stops[1].Node != 0 {
		t.Errorf("stops at %d and %d", tt.Stops[0].Node, tt.Stops[1].Node)
	}
	if n, _ := w.nearest(40.711, -73.9); n != 12 {
		t.Errorf("trip ends at %d", n)
	}
}

func TestZipFolder(t *testing.T) {
	for in, want := range map[string]string{"a_2026/stops.txt": "stops.txt", "stops.txt": "stops.txt", "__MACOSX/._stops.txt": ""} {
		if got := gtfsFile(in); got != want {
			t.Errorf("%s: %q", in, got)
		}
	}
	if got := headsign("1 PENN STATION-Exact Fare", "1"); got != "Penn Station" {
		t.Error(got)
	}
}

func TestAirTrainNewark(t *testing.T) {
	dir := t.TempDir()
	os.Mkdir(dir+"/gtfs", 0o755)
	if err := checkSchedule(airTrainNewark()); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(dir+"/airtrain_ewr.zip", airTrainNewark(), 0o644)
	tt, err := LoadTimetable(dir, time.Date(2026, 12, 28, 12, 0, 0, 0, nyc), t.Logf)
	if err != nil || len(tt.Stops) != 6 || len(tt.Stale) != 0 {
		t.Fatal(err, len(tt.Stops), tt.Stale)
	}
	w := &World{TT: tt}
	n := w.direct(tt.StopID["airewr|rail"], tt.StopID["airewr|a"], 9*3600, 5)
	if len(n) != 5 || n[0].Arr-n[0].T != 20*60 || n[1].T-n[0].T != 5*60 {
		t.Errorf("%+v", n)
	}
	n = w.direct(tt.StopID["airewr|b"], tt.StopID["airewr|rail"], 9*3600, 1)
	if len(n) != 1 || n[0].Arr-n[0].T != 11*60 {
		t.Errorf("back: %+v", n)
	}
}

// An agency may put its next schedule up before the old one ends.
func TestScheduleNotBegunYet(t *testing.T) {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	w, _ := z.Create("calendar.txt")
	w.Write([]byte("service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date\nwd,1,1,1,1,1,0,0,20270103,20271231\nsa,0,0,0,0,0,1,0,20270103,20271231\n"))
	z.Close()
	r, _ := zip.NewReader(bytes.NewReader(b.Bytes()), int64(b.Len()))
	for day, want := range map[int]string{26: "sa", 28: "wd"} {
		if s, stale := services(r, time.Date(2026, 12, day, 0, 0, 0, 0, nyc)); !s[want] || len(s) != 1 || !stale {
			t.Errorf("Dec %d: %v %v", day, s, stale)
		}
	}
	if s, stale := services(r, time.Date(2027, 1, 4, 0, 0, 0, 0, nyc)); !s["wd"] || stale {
		t.Error("the schedule in force was not used", s, stale)
	}
}

func TestState(t *testing.T) {
	for _, x := range []struct {
		n, want string
		la, lo  float32
	}{{"Stamford", "CT", 41.0534, -73.5387}, {"Greenwich", "CT", 41.0262, -73.6282}, {"Port Chester", "", 41.0018, -73.6657}, {"Ridgefield", "CT", 41.2815, -73.4982}, {"Brewster", "", 41.3976, -73.6171},
		{"Danbury", "CT", 41.3948, -73.454}, {"New Haven", "CT", 41.3083, -72.9279}, {"Port Jefferson", "", 40.9465, -73.0693}, {"Glen Cove", "", 40.8623, -73.6337}, {"Tottenville", "", 40.5083, -74.2355}, {"Perth Amboy", "NJ", 40.5067, -74.2654},
		{"St George", "", 40.6437, -74.0739}, {"Bayonne", "NJ", 40.6687, -74.1143}, {"Elizabeth", "NJ", 40.664, -74.2107}, {"Mariners Harbor", "", 40.635, -74.16}, {"Battery Park", "", 40.7033, -74.017}, {"Exchange Place", "NJ", 40.7163, -74.0329}, {"Hoboken Terminal", "NJ", 40.7349, -74.0291},
		{"Inwood Hill", "", 40.8725, -73.9255}, {"Fort Lee", "NJ", 40.8509, -73.9701}, {"Alpine", "NJ", 40.9557, -73.9312}, {"Piermont", "", 41.042, -73.9182}, {"Suffern", "", 41.1148, -74.1496}, {"Mahwah", "NJ", 41.0887, -74.1438}, {"Warwick", "", 41.2565, -74.3599}, {"Sandy Hook", "NJ", 40.45, -73.995}, {"Rockaway", "", 40.58, -73.83}, {"Coney Island", "", 40.575, -73.98}} {
		if got := state(x.la, x.lo); got != x.want {
			t.Errorf("%s is in %q", x.n, got)
		}
	}
}

func TestUntimedStops(t *testing.T) {
	dir := t.TempDir()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for n, s := range map[string]string{
		"calendar.txt":   "service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date\nx,1,1,1,1,1,1,1,20260101,20271231\n",
		"routes.txt":     "route_id,route_short_name,route_type\nr,1,3\n",
		"trips.txt":      "route_id,service_id,trip_id\nr,x,t\n",
		"stops.txt":      "stop_id,stop_name,stop_lat,stop_lon\na,A,40.7,-74\nb,B,40.79,-74\nc,C,40.8,-74\n",
		"stop_times.txt": "trip_id,arrival_time,departure_time,stop_id,stop_sequence\nt,8:00:00,8:00:00,a,1\nt,,,b,2\nt,8:20:00,8:20:00,c,3\n",
	} {
		w, _ := z.Create(n)
		w.Write([]byte(s))
	}
	z.Close()
	os.WriteFile(dir+"/lakeland.zip", b.Bytes(), 0o644)
	tt, err := LoadTimetable(dir, time.Date(2026, 12, 28, 12, 0, 0, 0, nyc), t.Logf)
	if err != nil || len(tt.Pats) != 1 {
		t.Fatal(err)
	}
	if got := tt.Pats[0].Arr(0, 1) - 8*3600; got < 17*60 || got > 19*60 {
		t.Errorf("B, nine tenths of the way, is reached after %d s of 1200", got)
	}
}

func TestScheduleSourceChanged(t *testing.T) {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, n := range []string{"stops.txt", "trips.txt", "stop_times.txt"} {
		z.Create(n)
	}
	z.Close()
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits++; w.Write(b.Bytes()) }))
	defer srv.Close()
	a := &App{dir: t.TempDir(), retry: map[string]time.Time{}}
	os.Mkdir(a.dir+"/gtfs", 0o755)
	os.WriteFile(a.dir+"/gtfs/x.zip", []byte("fresh, but from who knows where"), 0o644)
	for i, c := range []struct {
		url  string
		want int
	}{{"/old", 1}, {"/old", 1}, {"/new", 2}, {"/new", 2}} {
		a.download(t.Context(), []FeedDef{{Name: "x", NS: "x", URLs: []string{srv.URL + c.url}}})
		if hits != c.want {
			t.Errorf("step %d: %d downloads, want %d", i, hits, c.want)
		}
	}
}

func TestNJTExpiredToken(t *testing.T) {
	logins, sick := 0, `null`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseMultipartForm(1 << 20)
		switch {
		case r.URL.Path == "/authenticateUser":
			logins++
			w.Write([]byte(`{"Authenticated":"True","UserToken":"new"}`))
		case r.FormValue("token") == "new" && r.URL.Path == "/getTripUpdates":
			w.Write([]byte("data"))
		case r.URL.Path == "/broken":
			w.WriteHeader(500)
			w.Write([]byte(`{"errorMessage":"GTFS error"}`))
		default:
			w.WriteHeader(500)
			w.Write([]byte(sick))
		}
	}))
	defer srv.Close()
	n := newNJT("u", "p", t.TempDir())
	n.busBase = srv.URL + "/"
	for i, s := range []string{`null`, `{"errorMessage":"Invalid token."}`} {
		sick = s
		n.token["bus"] = njtToken{"old", time.Now()}
		if _, err := n.call(t.Context(), "bus", "getTripUpdates"); err == nil || logins != i {
			t.Error("a token just given was thrown away", err, logins)
		}
		// issued long enough ago, yet today by the clock
		n.token["bus"] = njtToken{"old", time.Now().Add(-4 * time.Hour)}
		if b, err := n.call(t.Context(), "bus", "getTripUpdates"); err != nil || string(b) != "data" || logins != i+1 {
			t.Error(string(b), err, logins)
		}
	}
	if _, err := n.call(t.Context(), "bus", "broken"); err == nil || !strings.Contains(err.Error(), "GTFS error") {
		t.Error("the reason was lost:", err)
	}
}

func TestNJTScheduleSource(t *testing.T) {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, n := range []string{"stops.txt", "trips.txt", "stop_times.txt"} {
		z.Create(n)
	}
	z.Close()
	api, public, down := 0, 0, true
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/getToken":
			w.Write([]byte(`{"Authenticated":"True","UserToken":"tok"}`))
		case "/getGTFS":
			api++
			if down {
				w.Write([]byte(`{"errorMessage":"GTFS error"}`))
				return
			}
			w.Write(b.Bytes())
		default:
			public++
			w.Write(b.Bytes())
		}
	}))
	defer srv.Close()
	a := &App{dir: t.TempDir(), retry: map[string]time.Time{}}
	os.Mkdir(a.dir+"/gtfs", 0o755)
	f := []FeedDef{{Name: "njt_rail", NS: "njr", URLs: []string{srv.URL + "/public"}}}
	get := func(step string, wantAPI, wantPublic int) {
		a.download(t.Context(), f)
		a.download(t.Context(), f)
		if api != wantAPI || public != wantPublic {
			t.Errorf("%s: %d from the API and %d public, want %d and %d", step, api, public, wantAPI, wantPublic)
		}
	}
	get("no account", 0, 1)
	a.njt = newNJT("u", "p", a.dir)
	a.njt.railBase = srv.URL + "/"
	get("API down", 1, 2)
	clear(a.retry)
	down = false
	get("API back", 2, 2)
}

func TestLinkIn(t *testing.T) {
	page := []byte(`<a href="/terms">x</a><a href="https://evil.test/X_GTFS.zip"></a><a href="https://a.test/f/9.zip?a=1&amp;dn=X_GTFS.zip">`)
	if u, err := linkIn("https://a.test/data", page, "X_GTFS.zip"); err != nil || u != "https://a.test/f/9.zip?a=1&dn=X_GTFS.zip" {
		t.Error(u, err)
	}
	if _, err := linkIn("https://a.test/data", page, "Y.zip"); err == nil {
		t.Error("found what is not there")
	}
}

func TestAlertText(t *testing.T) {
	for _, c := range [][3]string{{"746", "<p>Route 746 &amp; 748:  detour on Main St.</p>", "Route 746 & 748: detour on Main St."}, {"", "Detour", "Detour"}, {"72", "", ""}, {"72", "72", ""},
		{"Routes 72, 74", "No service", "No service"}, {"No trains at 125 St", "long story", "No trains at 125 St"}, {"Delays", "", "Delays"}} {
		if got := alertText(c[0], c[1]); got != c[2] {
			t.Errorf("%q: %q, want %q", c[0], got, c[2])
		}
	}
	if n := len([]rune(alertText("1", strings.Repeat("é ", 900)))); n > 400 {
		t.Error(n, "letters")
	}
}
