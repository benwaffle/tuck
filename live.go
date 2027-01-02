package main

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"log"
	"math"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	rt "github.com/MobilityData/gtfs-realtime-bindings/golang/gtfs"
	"google.golang.org/protobuf/proto"
)

// Live is what the live feeds say now: scheduled trips to ignore, and their replacements.
type Live struct {
	At       time.Time
	Hidden   []uint64
	Pats     []Pattern // numbered after the timetable's
	Trips    []LiveTrip
	StopPats map[int32][]StopPat
	ByKey    map[string][2]int32 // trip key -> pattern, index
	Gone     map[string]bool     // cancelled trips
	Alerts   map[string][]string // ns|route -> headlines
	Vehicles map[string]Vehicle
	Feeds    map[string]FeedState
}

type LiveTrip struct {
	Key, Head    string
	Shape, Delay int32
}

type Vehicle struct {
	Lat  float32 `json:"lat"`
	Lon  float32 `json:"lon"`
	Head float32 `json:"bearing"`
	At   int64   `json:"at"`
}

type FeedState struct {
	OK    bool   `json:"ok"`
	Age   int    `json:"age"` // seconds since the agency made it
	Trips int    `json:"trips"`
	Err   string `json:"err,omitempty"`
}

func (l *Live) hides(t int32) bool { return l.Hidden[t>>6]>>(t&63)&1 == 1 }

const mtaRT = "https://api-endpoint.mta.info/Dataservice/mtagtfsfeeds/"

type liveFeed struct{ name, ns, url string }

var liveFeeds = []liveFeed{
	{"subway 1-7", "subway", mtaRT + "nyct%2Fgtfs"},
	{"subway ACE", "subway", mtaRT + "nyct%2Fgtfs-ace"},
	{"subway BDFM", "subway", mtaRT + "nyct%2Fgtfs-bdfm"},
	{"subway G", "subway", mtaRT + "nyct%2Fgtfs-g"},
	{"subway JZ", "subway", mtaRT + "nyct%2Fgtfs-jz"},
	{"subway L", "subway", mtaRT + "nyct%2Fgtfs-l"},
	{"subway NQRW", "subway", mtaRT + "nyct%2Fgtfs-nqrw"},
	{"Staten Island Railway", "subway", mtaRT + "nyct%2Fgtfs-si"},
	{"LIRR", "lirr", mtaRT + "lirr%2Fgtfs-lirr"},
	{"Metro-North", "mnr", mtaRT + "mnr%2Fgtfs-mnr"},
	{"MTA buses", "mtabus", "https://gtfsrt.prod.obanyc.com/tripUpdates"},
	{"NYC Ferry", "ferry", "https://nycferry.connexionz.net/rtt/public/utility/gtfsrealtime.aspx/tripupdate"},
	{"NY Waterway", "waterway", "https://nywaterway.connexionz.net/rtt/public/utility/gtfsrealtime.aspx/tripupdate"},
	{"CTtransit", "cttransit", ctRT + "TripUpdate/TripUpdates.pb"},
	{"CTtransit positions", "cttransit", ctRT + "Vehicle/VehiclePositions.pb"},
	{"CTtransit alerts", "cttransit", ctRT + "Alert/Alerts.pb"},
	{"Norwalk", "norwalk", norwalkRT + "tripupdate"},
	{"Norwalk positions", "norwalk", norwalkRT + "vehicleposition"},
	{"Suffolk", "suffolk", "https://tracksctbus.org/gtfs-rt/tripupdates"},
	{"Suffolk positions", "suffolk", "https://tracksctbus.org/gtfs-rt/vehiclepositions"},
	{"Suffolk alerts", "suffolk", "https://tracksctbus.org/gtfs-rt/alerts"},
	{"Hoboken", "hoboken", passio("hoboken") + "realtime/tripUpdates"},
	{"Hoboken positions", "hoboken", passio("hoboken") + "realtime/vehiclePositions"},
	{"Danbury", "hartct", passio("hart") + "realtime/tripUpdates"},
	{"Danbury positions", "hartct", passio("hart") + "realtime/vehiclePositions"},
	{"Rutgers", "rutgers", "https://rutgers.tripshot.com/v1/gtfs/realtime/tripUpdate"},
	{"Rutgers positions", "rutgers", "https://rutgers.tripshot.com/v1/gtfs/realtime/vehiclePosition"},
}

const (
	ctRT      = "https://cttprdtmgtfs.ctttrpcloud.com/TMGTFSRealTimeWebService/"
	norwalkRT = "https://mystop.norwalktransit.com/InfoPoint/gtfs-realtime.ashx?type="
)

const (
	busPositions = "https://gtfsrt.prod.obanyc.com/vehiclePositions"
	mtaAlerts    = mtaRT + "camsys%2Fall-alerts"
	pathArrivals = "https://www.panynj.gov/bin/portauthority/ridepath.json"
)

var web = &http.Client{Timeout: 3 * time.Minute}

func fetch(ctx context.Context, url string) ([]byte, error) {
	r, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	r.Header.Set("User-Agent", "tuck")
	return do(r)
}

func do(r *http.Request) ([]byte, error) {
	res, err := web.Do(r)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, 64<<20))
	if err != nil {
		return nil, err
	}
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", res.StatusCode)
	}
	return b, nil
}

// Snapshot is the raw content of every live feed.
type Snapshot struct {
	At     time.Time
	Feeds  map[string]*rt.FeedMessage // by name
	NS     map[string]string
	Path   []byte
	States map[string]FeedState
}

func poll(ctx context.Context, n *njt) *Snapshot {
	s := &Snapshot{At: time.Now(), Feeds: map[string]*rt.FeedMessage{}, NS: map[string]string{}, States: map[string]FeedState{}}
	var mu sync.Mutex
	var wg sync.WaitGroup
	get := func(name, ns string, f func() ([]byte, error)) {
		wg.Go(func() {
			b, err := f()
			m := &rt.FeedMessage{}
			if err == nil && name != "PATH" {
				err = proto.UnmarshalOptions{AllowPartial: true, DiscardUnknown: true}.Unmarshal(b, m)
			}
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				s.States[name] = FeedState{Err: err.Error()}
				return
			}
			if name == "PATH" {
				s.Path = b
				s.States[name] = FeedState{OK: true}
				return
			}
			age := int(s.At.Unix() - int64(m.GetHeader().GetTimestamp()))
			s.States[name] = FeedState{OK: age < 600 || strings.Contains(name, "alerts") && age < 3*3600, Age: age}
			s.Feeds[name], s.NS[name] = m, ns
		})
	}
	for _, f := range liveFeeds {
		get(f.name, f.ns, func() ([]byte, error) { return fetch(ctx, f.url) })
	}
	get("bus positions", "mtabus", func() ([]byte, error) { return fetch(ctx, busPositions) })
	get("MTA alerts", "", func() ([]byte, error) { return fetch(ctx, mtaAlerts) })
	get("PATH", "path", func() ([]byte, error) { return fetch(ctx, pathArrivals) })
	if n != nil {
		for _, x := range []struct{ name, ns, api, method string }{
			{"NJ Transit rail", "njr", "rail", "getTripUpdates"}, {"NJ Transit rail alerts", "njr", "rail", "getAlerts"}, {"NJ Transit rail positions", "njr", "rail", "getVehiclePositions"},
			{"NJ Transit bus", "njb", "bus", "getTripUpdates"}, {"NJ Transit bus alerts", "njb", "bus", "getAlerts"},
			{"NJ Transit bus positions", "njb", "bus", "getVehiclePositions"},
		} {
			get(x.name, x.ns, func() ([]byte, error) { return n.call(ctx, x.api, x.method) })
		}
	}
	wg.Wait()
	return s
}

type liveBuilder struct {
	tt   *Timetable
	l    *Live
	pb   *patBuilder
	now  int32
	seen map[string]bool // subway trips in the feeds
}

func (b *liveBuilder) hide(t int32) { b.l.Hidden[t>>6] |= 1 << (t & 63) }

// BuildLive applies a snapshot to a timetable.
func BuildLive(tt *Timetable, s *Snapshot) *Live {
	l := &Live{At: s.At, Hidden: make([]uint64, len(tt.Trips)/64+1), StopPats: map[int32][]StopPat{}, ByKey: map[string][2]int32{}, Gone: map[string]bool{},
		Alerts: map[string][]string{}, Vehicles: map[string]Vehicle{}, Feeds: map[string]FeedState{}}
	for k, v := range notes {
		l.Alerts[k] = []string{v}
	}
	b := &liveBuilder{tt: tt, l: l, pb: newPatBuilder(), now: int32(s.At.Unix() - tt.Base), seen: map[string]bool{}}
	names := make([]string, 0, len(s.Feeds))
	for n := range s.Feeds {
		names = append(names, n)
	}
	sort.Strings(names)
	for n, st := range s.States {
		l.Feeds[n] = st
	}
	for _, name := range names {
		m, ns, st := s.Feeds[name], s.NS[name], s.States[name]
		if !st.OK {
			continue // too old to trust
		}
		routes := map[int32]bool{}
		for _, e := range m.Entity {
			if u := e.TripUpdate; u != nil {
				if r, ok := b.trip(ns, e.GetId(), u); ok {
					st.Trips++
					routes[r] = true
				}
			}
			if v := e.Vehicle; v != nil && v.Position != nil && ns != "subway" {
				if off, ok := b.offset(v.Trip); ok {
					l.Vehicles[tripKey(ns, off, v.Trip.GetTripId())] = Vehicle{v.Position.GetLatitude(), v.Position.GetLongitude(), v.Position.GetBearing(), int64(v.GetTimestamp())}
				}
			}
			if e.Alert != nil {
				b.alert(ns, e.Alert, s.At)
			}
		}
		if ns == "subway" {
			b.absent(routes)
		}
		l.Feeds[name] = st
	}
	if s.Path != nil {
		n, err := b.path(s.Path)
		st := l.Feeds["PATH"]
		st.Trips = n
		if err != nil {
			st = FeedState{Err: err.Error()}
		}
		l.Feeds["PATH"] = st
	}
	l.Pats = b.pb.build()
	n := int32(len(tt.Pats))
	for i := range l.Pats {
		p := &l.Pats[i]
		for j, s := range p.Stops {
			l.StopPats[s] = append(l.StopPats[s], StopPat{n + int32(i), int32(j)})
		}
		for j, t := range p.Trips {
			l.ByKey[l.Trips[t].Key] = [2]int32{n + int32(i), int32(j)}
		}
	}
	return l
}

// offset finds which service day a live trip belongs to.
func (b *liveBuilder) offset(t *rt.TripDescriptor) (int32, bool) {
	if t == nil {
		return 0, false
	}
	if d := t.GetStartDate(); d != "" {
		x, err := time.ParseInLocation("20060102", d, nyc)
		if err != nil {
			return 0, false
		}
		return int32(dayBase(x) - b.tt.Base), true
	}
	return 0, true
}

// trip adds one live trip and returns its route.
func (b *liveBuilder) trip(ns, entity string, u *rt.TripUpdate) (int32, bool) {
	tt := b.tt
	off, ok := b.offset(u.Trip)
	if !ok {
		return 0, false
	}
	id := u.Trip.GetTripId()
	if ns == "mnr" {
		id = entity // the train number
	}
	key := tripKey(ns, off, id)
	bi, matched := tt.ByID[key]
	if !matched && u.Trip.GetStartDate() == "" { // no date given: try the neighbours
		for _, o := range []int32{-86400, 86400} {
			if i, ok := tt.ByID[tripKey(ns, o, id)]; ok {
				bi, matched, key = i, true, tripKey(ns, o, id)
				break
			}
		}
	}
	rel := u.Trip.GetScheduleRelationship()
	if rel == rt.TripDescriptor_CANCELED || rel == rt.TripDescriptor_DELETED {
		if matched {
			b.hide(bi)
			b.l.Gone[key] = true
		}
		return 0, false
	}
	if _, dup := b.l.ByKey[key]; dup {
		return 0, false
	}
	at := func(e *rt.TripUpdate_StopTimeEvent) (int32, bool) {
		if e == nil || e.Time == nil || e.GetTime() == 0 {
			return 0, false
		}
		return int32(e.GetTime() - tt.Base), true
	}
	if ns != "subway" && matched {
		// the timetable, with the feed's changes laid over it
		t := &tt.Trips[bi]
		p := &tt.Pats[t.Pat]
		n := p.N()
		tm := append([]int32(nil), p.Times[2*int(t.Idx)*n:2*int(t.Idx+1)*n]...)
		fl := append([]uint8(nil), p.Flags...)
		pos, late, first := 0, int32(0), -1
		for _, x := range u.StopTimeUpdate {
			st, ok := tt.StopID[ns+"|"+x.GetStopId()]
			if !ok {
				continue
			}
			i := pos
			for i < n && p.Stops[i] != st {
				i++
			}
			if i == n {
				continue
			}
			for ; pos < i; pos++ { // stops the feed skips over keep the last known delay
				tm[2*pos] += late
				tm[2*pos+1] += late
			}
			if x.GetScheduleRelationship() == rt.TripUpdate_StopTimeUpdate_SKIPPED {
				fl[i] = 0
				continue
			}
			a, okA := at(x.Arrival)
			d, okD := at(x.Departure)
			if !okA && x.Arrival != nil && x.Arrival.Delay != nil {
				a, okA = tm[2*i]+x.Arrival.GetDelay(), true
			}
			if !okD && x.Departure != nil && x.Departure.Delay != nil {
				d, okD = tm[2*i+1]+x.Departure.GetDelay(), true
			}
			switch {
			case okA && !okD:
				d = max(a, tm[2*i+1])
				if late = a - tm[2*i]; late > 0 {
					d = max(d, tm[2*i+1]+late)
				}
			case okD && !okA:
				a = min(d, tm[2*i]+d-tm[2*i+1])
			case !okA && !okD:
				continue
			}
			late = d - tm[2*i+1]
			tm[2*i], tm[2*i+1] = a, d
			if first < 0 {
				first = i
			}
			pos = i + 1
		}
		if first < 0 {
			return 0, false
		}
		for ; pos < n; pos++ {
			tm[2*pos] += late
			tm[2*pos+1] += late
		}
		for i := 0; i < first; i++ {
			fl[i] = 0 // already passed
		}
		b.hide(bi)
		b.add(t.Route, p.Stops, fl, tm, LiveTrip{key, t.Head, t.Shape, 0}, p.Times[2*int(t.Idx)*n:])
		return t.Route, true
	}
	r, ok := tt.RouteID[ns+"|"+u.Trip.GetRouteId()]
	if !ok {
		return 0, false
	}
	// the subway feed lists every remaining stop, and is right when the timetable is not
	var st, tm []int32
	var fl []uint8
	for _, x := range u.StopTimeUpdate {
		i, ok := tt.StopID[ns+"|"+x.GetStopId()]
		if !ok || x.GetScheduleRelationship() == rt.TripUpdate_StopTimeUpdate_SKIPPED {
			continue
		}
		a, okA := at(x.Arrival)
		d, okD := at(x.Departure)
		if !okA && !okD {
			continue
		}
		if !okA {
			a = d
		}
		if !okD {
			d = a
		}
		st, fl, tm = append(st, i), append(fl, 3), append(tm, a, d)
	}
	b.seen[key] = true
	if matched {
		b.hide(bi)
	}
	if len(st) < 2 {
		return r, true
	}
	lt := LiveTrip{Key: key, Shape: -1, Head: tt.Stops[st[len(st)-1]].Name}
	var sched []int32
	if matched {
		t := &tt.Trips[bi]
		lt.Shape = t.Shape
		if t.Head != "" {
			lt.Head = t.Head
		}
		p := &tt.Pats[t.Pat]
		for i, s := range p.Stops {
			if s == st[0] {
				sched = p.Times[2*(int(t.Idx)*p.N()+i):]
				break
			}
		}
	}
	b.add(r, st, fl, tm, lt, sched)
	return r, true
}

func (b *liveBuilder) add(r int32, st []int32, fl []uint8, tm []int32, t LiveTrip, sched []int32) {
	for i := 1; i < len(tm); i++ {
		tm[i] = max(tm[i], tm[i-1])
	}
	// the delay where the vehicle is now, not where it started
	if len(sched) >= len(tm) {
		for i := range st {
			if fl[i] != 0 && (tm[2*i+1] >= b.now || i == len(st)-1) {
				t.Delay = tm[2*i+1] - sched[2*i+1]
				break
			}
		}
	}
	b.l.ByKey[t.Key] = [2]int32{}
	b.pb.add(r, st, fl, tm, int32(len(b.l.Trips)))
	b.l.Trips = append(b.l.Trips, t)
}

// absent hides scheduled subway trips that should be running or about to, but that the
// feed for their line does not know: they are not coming.
func (b *liveBuilder) absent(routes map[int32]bool) {
	for i := range b.tt.Pats {
		p := &b.tt.Pats[i]
		if !routes[p.Route] || b.tt.Routes[p.Route].NS != "subway" {
			continue
		}
		for j, t := range p.Trips {
			if p.Dep(j, 0) < b.now+20*60 && p.Arr(j, p.N()-1) > b.now-600 {
				x := &b.tt.Trips[t]
				if k := tripKey("subway", x.Off, x.Key); !b.seen[k] {
					b.hide(t)
					b.l.Gone[k] = true
				}
			}
		}
	}
}

func english(t *rt.TranslatedString) string {
	s := ""
	for _, x := range t.GetTranslation() {
		if l := x.GetLanguage(); s == "" || l == "en" || l == "EN" {
			s = x.GetText()
		}
	}
	return strings.TrimSpace(s)
}

var (
	bareRoute = regexp.MustCompile(`(?i)^((bus|rail|line|routes?|no\.?)\s+)*[a-z]{0,3}\d*[a-z]{0,2}([\s,/&-]+[a-z]{0,3}\d+[a-z]{0,2})*:?$`)
	tagRe     = regexp.MustCompile(`<[^>]*>`)
)

// alertText is an alert's headline. NJ Transit puts only the route number there, and what matters in the description.
func alertText(head, more string) string {
	if !bareRoute.MatchString(head) {
		return head
	}
	r := []rune(strings.Join(strings.Fields(html.UnescapeString(tagRe.ReplaceAllString(more, " "))), " "))
	if bareRoute.MatchString(string(r)) {
		return ""
	}
	if len(r) > 400 {
		r = append([]rune(strings.TrimSpace(string(r[:399]))), '…')
	}
	return string(r)
}

func (b *liveBuilder) alert(ns string, a *rt.Alert, now time.Time) {
	on := len(a.ActivePeriod) == 0
	for _, p := range a.ActivePeriod {
		if int64(p.GetStart()) <= now.Unix() && (p.GetEnd() == 0 || int64(p.GetEnd()) >= now.Unix()) {
			on = true
		}
	}
	head := alertText(english(a.HeaderText), english(a.DescriptionText))
	if !on || head == "" {
		return
	}
	for _, i := range a.InformedEntity {
		r := i.GetRouteId()
		if r == "" && i.Trip != nil {
			r = i.Trip.GetRouteId()
		}
		n := ns
		if n == "" {
			n = map[string]string{"MTASBWY": "subway", "MTA NYCT": "mtabus", "MTABC": "mtabus", "LI": "lirr", "MNR": "mnr"}[i.GetAgencyId()]
		}
		if r == "" || n == "" {
			continue
		}
		k := n + "|" + r
		dup := false
		for _, h := range b.l.Alerts[k] {
			dup = dup || h == head
		}
		if !dup && len(b.l.Alerts[k]) < 4 {
			b.l.Alerts[k] = append(b.l.Alerts[k], head)
		}
	}
}

var pathCodes = map[string]string{"9th Street": "09S", "14th Street": "14S", "23rd Street": "23S", "33rd Street": "33S", "Christopher Street": "CHR", "Exchange Place": "EXP",
	"Grove Street": "GRV", "Harrison": "HAR", "Hoboken": "HOB", "Journal Square": "JSQ", "Newport": "NEW", "Newark": "NWK", "World Trade Center": "WTC"}

// path fits PATH's countdown clocks to its timetable. The clocks do not name trains, so each
// scheduled train takes the nearest countdown for its destination at its next station.
func (b *liveBuilder) path(raw []byte) (int, error) {
	var d struct {
		Results []struct {
			ConsideredStation string
			Destinations      []struct {
				Messages []struct {
					Target           string
					SecondsToArrival json.Number
					LastUpdated      time.Time
				}
			}
		}
	}
	if err := json.Unmarshal(raw, &d); err != nil {
		return 0, err
	}
	type clock struct {
		t    int32
		used bool
	}
	clocks := map[string][]*clock{}
	for _, s := range d.Results {
		for _, x := range s.Destinations {
			for _, m := range x.Messages {
				n, err := m.SecondsToArrival.Int64()
				at := m.LastUpdated.Unix() - b.tt.Base + n
				if err == nil && int64(b.now)-(m.LastUpdated.Unix()-b.tt.Base) < 600 {
					k := s.ConsideredStation + m.Target
					clocks[k] = append(clocks[k], &clock{t: int32(at)})
				}
			}
		}
	}
	type fit struct {
		pat, trip, pos int
		c              *clock
		diff           int32
	}
	var fits []fit
	for i := range b.tt.Pats {
		p := &b.tt.Pats[i]
		if b.tt.Routes[p.Route].NS != "path" {
			continue
		}
		n := p.N()
		target := pathCodes[b.tt.Stops[p.Stops[n-1]].Name]
		for t := range p.Trips {
			if p.Dep(t, 0) > b.now+45*60 || p.Arr(t, n-1) < b.now-10*60 {
				continue
			}
			for j := 0; j < n-1; j++ {
				if p.Dep(t, j) < b.now-6*60 {
					continue
				}
				for _, c := range clocks[pathCodes[b.tt.Stops[p.Stops[j]].Name]+target] {
					if df := c.t - p.Dep(t, j); df > -5*60 && df < 8*60 && c.t >= b.now-60 {
						fits = append(fits, fit{i, t, j, c, df})
					}
				}
				if p.Dep(t, j) > b.now+8*60 {
					break
				}
			}
		}
	}
	sort.SliceStable(fits, func(i, j int) bool {
		return math.Abs(float64(fits[i].diff)) < math.Abs(float64(fits[j].diff))
	})
	done := map[[2]int]bool{}
	for _, f := range fits {
		if f.c.used || done[[2]int{f.pat, f.trip}] {
			continue
		}
		f.c.used, done[[2]int{f.pat, f.trip}] = true, true
		p := &b.tt.Pats[f.pat]
		n := p.N()
		sched := p.Times[2*f.trip*n : 2*(f.trip+1)*n]
		tm, fl := append([]int32(nil), sched...), append([]uint8(nil), p.Flags...)
		for j := range fl {
			if j < f.pos {
				fl[j] = 0
			} else {
				tm[2*j] += f.diff
				tm[2*j+1] += f.diff
			}
		}
		t := &b.tt.Trips[p.Trips[f.trip]]
		b.hide(p.Trips[f.trip])
		b.add(p.Route, p.Stops, fl, tm, LiveTrip{Key: tripKey("path", t.Off, t.Key), Head: t.Head, Shape: t.Shape}, sched)
	}
	return len(done), nil
}

func logStates(m map[string]FeedState) {
	for n, s := range m {
		if s.Err != "" {
			log.Printf("live feed %s: %s", n, s.Err)
		}
	}
}
