package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"cmp"
	"fmt"
	"io"
	"math"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Kinds of vehicle.
const (
	Subway = "subway"
	Path   = "path"
	Rail   = "rail"
	Light  = "lightrail"
	Ferry  = "ferry"
	Bus    = "bus"
)

// FeedDef is one agency's schedule. NS is the namespace in which live feeds name its trips.
// URLs are tried in order; the later ones are the Mobility Database's copies. Agency is shown
// with the route when its number alone could be mistaken for another agency's.
type FeedDef struct {
	Name, NS, Agency string
	URLs             []string
}

const (
	mtaS3  = "https://rrgtfsfeeds.s3.amazonaws.com/"
	ny511  = "https://s3.amazonaws.com/datatools-511ny/public/"
	njtWeb = "https://www.njtransit.com/"
)

func mobilityDB(name string) string {
	return "https://storage.googleapis.com/storage/v1/b/mdb-latest/o/us-" + name + ".zip?alt=media"
}

// mainFeeds is how many of the feeds, from the top, the app waits for when it starts.
const mainFeeds = 14

var feedDefs = []FeedDef{
	{"subway", "subway", "", []string{mtaS3 + "gtfs_supplemented.zip"}},
	{"bus_m", "mtabus", "", []string{mtaS3 + "gtfs_m.zip"}},
	{"bus_b", "mtabus", "", []string{mtaS3 + "gtfs_b.zip"}},
	{"bus_bx", "mtabus", "", []string{mtaS3 + "gtfs_bx.zip"}},
	{"bus_q", "mtabus", "", []string{mtaS3 + "gtfs_q.zip"}},
	{"bus_si", "mtabus", "", []string{mtaS3 + "gtfs_si.zip"}},
	{"busco", "mtabus", "", []string{mtaS3 + "gtfs_busco.zip"}},
	{"lirr", "lirr", "", []string{mtaS3 + "gtfslirr.zip"}},
	{"mnr", "mnr", "", []string{mtaS3 + "gtfsmnr.zip"}},
	{"njt_bus", "njb", "NJ Transit", []string{njtWeb + "bus_data.zip"}},
	{"njt_rail", "njr", "", []string{njtWeb + "rail_data.zip"}},
	{"path", "path", "", []string{"https://www.panynj.gov/content/dam/path/gtfs/PATH_GTFS.zip", "https://rapid.nationalrtap.org/GTFSFileManagement/UserUploadFiles/14843/PATHGTFS.zip"}},
	{"nycferry", "ferry", "", []string{"https://nycferry.connexionz.net/rtt/public/utility/gtfs.aspx"}},
	{"waterway", "waterway", "", []string{"https://nywaterway.connexionz.net/rtt/public/resource/gtfs.zip"}},

	{"siferry", "siferry", "", []string{"https://www.nyc.gov/html/dot/downloads/misc/siferry-gtfs.zip", mobilityDB("new-york-staten-island-ferry-gtfs-518")}},
	{"seastreak", "seastreak", "", []string{"https://seastreak.com/api/transit/google_transit.zip", mobilityDB("massachusetts-seastreak-ferry-gtfs-549")}},
	{"roosevelt", "roosevelt", "", []string{"https://rapid.nationalrtap.org/GTFSFileManagement/UserUploadFiles/7707/gtfs.zip", mobilityDB("new-york-roosevelt-island-operating-corporation-tramway-rioc-tramway-gtfs-1109")}},
	{"airtrain_jfk", "airjfk", "", []string{ny511 + "AirTrain_JFK.zip"}},
	{"airtrain_ewr", "airewr", "", nil},
	{"downtown", "downtown", "", []string{"https://mjcaction.com/MJC_GTFS_Public/downtown_nyc_google_transit.zip", mobilityDB("new-york-downtown-alliance-gtfs-519")}},
	{"raillink", "raillink", "", []string{ny511 + "Hudson_Rail_Link.zip"}},

	{"nice", "nice", "NICE", []string{"https://www.nicebus.com/NICE/media/nicebus-gtfs/NICE_GTFS.zip", mobilityDB("new-york-nassau-inter-county-express-nice-bus-gtfs-521")}},
	{"suffolk", "suffolk", "Suffolk Transit", []string{"https://tracksctbus.org/gtfs", mobilityDB("new-york-suffolk-county-transit-gtfs-3115")}},
	{"longbeach", "longbeach", "Long Beach Bus", []string{ny511 + "City_of_Long_Beach.zip"}},
	{"glencove", "glencove", "Glen Cove", []string{ny511 + "City_Of_Glen_Cove.zip"}},
	{"huntington", "hartli", "Huntington HART", []string{ny511 + "HART_Huntington_Area_Rapid_Transit.zip"}},

	{"beeline", "beeline", "Bee-Line", []string{ny511 + "Westchester_County_Bee-Line_System.zip"}},
	{"hudsonlink", "hudsonlink", "Hudson Link", []string{"https://data.trilliumtransit.com/gtfs/hudsonlink-ny-us/hudsonlink-ny-us.zip", ny511 + "Hudson_Link.zip"}},
	{"rockland", "rockland", "Transport of Rockland", []string{ny511 + "TOR_Transport_of_Rockland.zip"}},
	{"clarkstown", "clarkstown", "Clarkstown Mini-Trans", []string{ny511 + "Clarkstown_Mini_Trans.zip"}},
	{"monsey", "monsey", "Monsey Trails", []string{ny511 + "Monsey_Trails.zip"}},
	{"putnam", "putnam", "Putnam Transit", []string{ny511 + "PART_Putnam_Area_Rapid_Transit.zip"}},
	{"leprechaun", "leprechaun", "Leprechaun", []string{ny511 + "Leprechaun_Connection.zip"}},
	{"kiryasjoel", "kiryasjoel", "Kiryas Joel", []string{ny511 + "TransitOrange_-_Kiryas_Joel_Area_Transit.zip"}},
	{"monroe", "monroe", "Monroe Bus", []string{ny511 + "Monroe_Bus_Lines_-_Kiryas_Yoel.zip"}},

	{"academy", "academy", "Academy", []string{njtWeb + "Academy_bus_data.zip"}},
	{"lakeland", "lakeland", "Lakeland", []string{njtWeb + "LakelandBusLines_bus_data.zip"}},
	{"somerset", "somerset", "Somerset County", []string{njtWeb + "SomersetCounty_bus_data.zip"}},
	{"hoboken", "hoboken", "Hoboken Hop", []string{passio("hoboken") + "google_transit.zip"}},
	{"princeton", "princeton", "TigerTransit", []string{"https://princeton.tripshot.com/v1/gtfs.zip"}},
	{"rutgers", "rutgers", "Rutgers", []string{"https://rutgers.tripshot.com/v1/gtfs.zip"}},

	{"cttransit", "cttransit", "CTtransit", []string{"https://www.cttransit.com/sites/default/files/gtfs/googlect_transit.zip", mobilityDB("connecticut-connecticut-transit-gtfs-553")}},
	{"norwalk", "norwalk", "Norwalk Transit", []string{"https://mystop.norwalktransit.com/InfoPoint/gtfs-zip.ashx", mobilityDB("california-norwalk-transit-system-nts-gtfs-2242")}},
	{"bridgeport", "bridgeport", "Bridgeport GBT", []string{"https://data.trilliumtransit.com/gtfs/gbt-ct-us/gbt-ct-us.zip", mobilityDB("connecticut-greater-bridgeport-transit-gtfs-530")}},
	{"milford", "milford", "Milford Transit", []string{"https://hosted-gtfs-feeds.s3.amazonaws.com/Milford/gtfs.zip"}},
	{"danbury", "hartct", "HARTransit", []string{passio("hart") + "google_transit.zip"}},
}

func passio(agency string) string { return "https://passio3.com/" + agency + "/passioTransit/gtfs/" }

type Stop struct {
	Feed           uint8
	ID, Name, Kind string
	Lat, Lon       float32
	Station        int32 // index of the station it belongs to
	Node, Link     int32 // nearest street node, seconds between it and the platform
}

type Route struct {
	Feed                            uint8
	ID, Kind, Name, Long, Color, NS string
	Express                         bool
}

type Trip struct {
	ID, Head string
	Key      string // how the live feed names it
	Route    int32
	Shape    int32
	Off      int32 // seconds between the timetable's midnight and the trip's service day
	Pat, Idx int32
}

// Pattern is a set of trips with the same stops in which no trip overtakes another.
type Pattern struct {
	Route int32
	Stops []int32
	Flags []uint8 // 1 = may board, 2 = may get off
	Times []int32 // arrival, departure per stop, trip after trip
	Trips []int32
}

func (p *Pattern) N() int             { return len(p.Stops) }
func (p *Pattern) Arr(t, i int) int32 { return p.Times[2*(t*len(p.Stops)+i)] }
func (p *Pattern) Dep(t, i int) int32 { return p.Times[2*(t*len(p.Stops)+i)+1] }

type StopPat struct{ Pat, Pos int32 }
type Xfer struct{ To, Secs int32 }
type Seg struct{ From, Secs int32 }

// Timetable covers one day, plus the tail of the night before and the early hours after.
type Timetable struct {
	trackOnce sync.Once
	trackList []Track
	Date      string
	Base      int64 // unix time of the day's zero
	Stops     []Stop
	Routes    []Route
	Pats      []Pattern
	Trips     []Trip
	Shapes    [][]float32
	StopPats  [][]StopPat
	Xfers     [][]Xfer
	Into      [][]Seg // fastest ride into each stop from the one before
	Stations  []Station
	NodeStop  []int32 // first stop at each street node, or -1
	nextStop  []int32
	ByID      map[string]int32 // ns|service offset|trip key
	StopID    map[string]int32 // ns|stop id
	RouteID   map[string]int32 // ns|route id
	out       []int32          // see deadEnds
	served    map[int32]bool   // islands with a stop
	Stale     []string         // feeds whose schedule has expired and is standing in
}

type Station struct {
	ID, Name, Kind string
	Lat, Lon       float32
	Stops          []int32
}

var nyc = func() *time.Location {
	l, err := time.LoadLocation("America/New_York")
	if err != nil {
		panic(err)
	}
	return l
}()

func dayBase(d time.Time) int64 {
	return time.Date(d.Year(), d.Month(), d.Day(), 12, 0, 0, 0, nyc).Unix() - 12*3600
}

// gtfsFile is the table a zip entry holds. Some agencies zip the folder, not its files.
func gtfsFile(entry string) string {
	if strings.HasPrefix(entry, "__MACOSX") {
		return ""
	}
	return path.Base(entry)
}

// table streams a GTFS csv, calling f with the wanted columns ("" when absent).
func table(z *zip.Reader, name string, cols []string, f func(v []string)) error {
	for _, e := range z.File {
		if gtfsFile(e.Name) != name {
			continue
		}
		r, err := e.Open()
		if err != nil {
			return err
		}
		defer r.Close()
		b := bufio.NewReaderSize(r, 1<<20)
		var at []int
		out := make([]string, len(cols))
		var row []string
		for {
			line, err := b.ReadSlice('\n')
			if err == bufio.ErrBufferFull {
				return fmt.Errorf("%s: line too long", name)
			}
			line = bytes.TrimRight(line, "\r\n")
			if len(line) > 0 {
				// one string per line; the fields are slices of it
				row = splitCSV(string(line), row[:0])
				if at == nil {
					at = make([]int, len(cols))
					for i, c := range cols {
						at[i] = -1
						for j, h := range row {
							if strings.TrimSpace(strings.TrimPrefix(h, "\ufeff")) == c {
								at[i] = j
							}
						}
					}
				} else {
					for i, j := range at {
						out[i] = ""
						if j >= 0 && j < len(row) {
							out[i] = strings.TrimSpace(row[j])
						}
					}
					f(out)
				}
			}
			if err == io.EOF {
				return nil
			}
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func splitCSV(s string, out []string) []string {
	if strings.IndexByte(s, '"') < 0 {
		for {
			i := strings.IndexByte(s, ',')
			if i < 0 {
				return append(out, s)
			}
			out = append(out, s[:i])
			s = s[i+1:]
		}
	}
	var b strings.Builder
	q := false
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '"' && q && i+1 < len(s) && s[i+1] == '"':
			b.WriteByte('"')
			i++
		case c == '"':
			q = !q
		case c == ',' && !q:
			out = append(out, b.String())
			b.Reset()
		default:
			b.WriteByte(c)
		}
	}
	return append(out, b.String())
}

func hms(s string) int32 {
	v, n := int32(0), int32(0)
	if s == "" {
		return -1
	}
	for i := 0; i < len(s); i++ {
		if s[i] == ':' {
			v = (v + n) * 60
			n = 0
		} else if s[i] >= '0' && s[i] <= '9' {
			n = n*10 + int32(s[i]-'0')
		}
	}
	return v + n
}

// services returns the services running on a date. When the schedule has expired it
// returns those of the nearest date with the same weekday it covers, and stale = true.
func services(z *zip.Reader, date time.Time) (map[string]bool, bool) {
	type cal struct {
		id, days, from, to string
	}
	var cs []cal
	table(z, "calendar.txt", []string{"service_id", "sunday", "monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "start_date", "end_date"}, func(v []string) {
		cs = append(cs, cal{v[0], strings.Join(v[1:8], ""), v[8], v[9]})
	})
	ex := map[string]map[string]string{}
	last := ""
	table(z, "calendar_dates.txt", []string{"service_id", "date", "exception_type"}, func(v []string) {
		if ex[v[1]] == nil {
			ex[v[1]] = map[string]string{}
		}
		ex[v[1]][v[0]] = v[2]
		if v[2] == "1" {
			last = max(last, v[1])
		}
	})
	first := last
	for d, m := range ex {
		for _, k := range m {
			if k == "1" {
				first = min(first, d)
			}
		}
	}
	for _, c := range cs {
		last = max(last, c.to)
		if first == "" || c.from < first {
			first = c.from
		}
	}
	on := func(t time.Time) map[string]bool {
		d, wd, s := t.Format("20060102"), int(t.Weekday()), map[string]bool{}
		for _, c := range cs {
			if len(c.days) == 7 && c.days[wd] == '1' && c.from <= d && d <= c.to {
				s[c.id] = true
			}
		}
		for id, k := range ex[d] {
			if k == "1" {
				s[id] = true
			} else {
				delete(s, id)
			}
		}
		return s
	}
	d := date.Format("20060102")
	if d < first { // the agency published its next schedule early, in place of the current one
		for i := 1; i < 10; i++ {
			t := date.AddDate(0, 0, 7*i)
			if s := on(t); len(s) > 0 && t.Format("20060102") >= first {
				return s, true
			}
		}
		return nil, true
	}
	if d <= last {
		return on(date), false
	}
	for i := 1; i < 80; i++ {
		t := date.AddDate(0, 0, -7*i)
		if t.Format("20060102") <= last {
			if s := on(t); len(s) > 0 {
				return s, true
			}
		}
	}
	return nil, true
}

var expressRe = regexp.MustCompile(`^(BM|BXM|QM|SIM|X)\d`)

func routeKind(f, typ, id string) string {
	switch {
	case f == "path":
		return Path
	case typ == "3" || (len(typ) == 3 && typ[0] == '7'):
		return Bus
	case typ == "4":
		return Ferry
	case f == "subway":
		return Subway
	case typ == "0", typ == "5", typ == "6":
		return Light
	}
	return Rail
}

var bbox = [4]float32{40.15, -74.85, 41.45, -72.85} // as in tools/mapdata.sh

// subwayKey reduces "AFA25-Sunday-00_118650_4..N06R" and the live "118650_4..N" to "118650_4N".
func subwayKey(id string) string {
	p := strings.Split(id, "_")
	if len(p) < 2 {
		return id
	}
	r, o := p[len(p)-1], p[len(p)-2]
	i := strings.IndexByte(r, '.')
	if i < 0 {
		return id
	}
	d := strings.TrimLeft(r[i:], ".")
	if d == "" {
		return id
	}
	return o + "_" + r[:i] + d[:1]
}

func tripKey(ns string, off int32, id string) string {
	if ns == "subway" {
		id = subwayKey(id)
	}
	return ns + "|" + strconv.Itoa(int(off/43200)) + "|" + id
}

// LoadTimetable reads every feed in dir for the given date.
func LoadTimetable(dir string, date time.Time, logf func(string, ...any)) (*Timetable, error) {
	tt := &Timetable{Date: date.Format("2006-01-02"), Base: dayBase(date), ByID: map[string]int32{}, StopID: map[string]int32{}, RouteID: map[string]int32{}}
	b := newPatBuilder()
	stationAt := map[string]int32{}
	seenTrip := map[string]bool{}
	var xf [][3]string
	loaded := 0
	for fi, fd := range feedDefs {
		raw, err := os.ReadFile(filepath.Join(dir, fd.Name+".zip"))
		if err != nil {
			logf("schedule %s missing: %v", fd.Name, err)
			continue
		}
		z, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
		if err != nil {
			logf("schedule %s unreadable: %v", fd.Name, err)
			continue
		}
		loaded++
		// which services matter, and with what time offset
		offs := map[string][]int32{}
		for k := -1; k <= 1; k++ {
			d := date.AddDate(0, 0, k)
			sv, stale := services(z, d)
			if stale && k == 0 {
				tt.Stale = append(tt.Stale, fd.Name)
			}
			for s := range sv {
				offs[s] = append(offs[s], int32(dayBase(d)-tt.Base))
			}
		}
		table(z, "routes.txt", []string{"route_id", "route_short_name", "route_long_name", "route_type", "route_color"}, func(v []string) {
			if _, ok := tt.RouteID[fd.NS+"|"+v[0]]; ok {
				return
			}
			r := Route{Feed: uint8(fi), ID: v[0], Name: v[1], Long: v[2], Color: strings.TrimPrefix(v[4], "#"), NS: fd.NS, Kind: routeKind(fd.Name, v[3], v[0])}
			if r.Name == "" {
				r.Name = v[2]
			}
			switch fd.NS {
			case "path":
				r.Name = "PATH"
			case "lirr", "njr":
				r.Name = v[2]
			case "mnr":
				r.Name = v[2]
			case "ferry", "waterway":
				if r.Long != "" {
					r.Name = r.Long
				}
			case "mtabus":
				r.Express = expressRe.MatchString(strings.ToUpper(r.Name))
			}
			if r.Name == "" {
				r.Name = v[0]
			}
			tt.RouteID[fd.NS+"|"+v[0]] = int32(len(tt.Routes))
			tt.Routes = append(tt.Routes, r)
		})
		type tr struct {
			route, shape int32
			head, key    string
			offs         []int32
		}
		trips := map[string]*tr{}
		shapeIx := map[string]int32{}
		table(z, "trips.txt", []string{"trip_id", "route_id", "service_id", "trip_headsign", "shape_id", "trip_short_name"}, func(v []string) {
			o := offs[v[2]]
			if len(o) == 0 || seenTrip[fd.NS+v[0]] {
				return
			}
			r, ok := tt.RouteID[fd.NS+"|"+v[1]]
			if !ok {
				return
			}
			sh := int32(-1)
			if v[4] != "" {
				if i, ok := shapeIx[v[4]]; ok {
					sh = i
				} else {
					sh = int32(len(tt.Shapes))
					shapeIx[strings.Clone(v[4])] = sh
					tt.Shapes = append(tt.Shapes, nil)
				}
			}
			key := v[0]
			if fd.NS == "mnr" && v[5] != "" {
				key = v[5]
			}
			trips[strings.Clone(v[0])] = &tr{r, sh, strings.Clone(v[3]), strings.Clone(key), o}
		})
		if fd.NS == "mtabus" {
			for t := range trips {
				seenTrip[fd.NS+t] = true
			}
		}
		local := map[string]int32{}
		table(z, "stops.txt", []string{"stop_id", "stop_name", "stop_lat", "stop_lon", "parent_station"}, func(v []string) {
			la, _ := strconv.ParseFloat(v[2], 32)
			lo, _ := strconv.ParseFloat(v[3], 32)
			if float32(la) < bbox[0] || float32(la) > bbox[2] || float32(lo) < bbox[1] || float32(lo) > bbox[3] {
				return
			}
			k := fd.NS + "|" + v[0]
			if i, ok := tt.StopID[k]; ok { // borough bus feeds share stops
				local[v[0]] = i
				return
			}
			p := v[4]
			if p == "" {
				p = v[0]
			}
			if fd.NS == "path" { // each platform is its own stop, with no parent
				p = v[1]
			}
			name := calm(strings.Clone(v[1]))
			if strings.HasPrefix(name, "Terminal ") {
				name = map[string]string{"airjfk": "JFK ", "airewr": "Newark Airport "}[fd.NS] + name
			}
			i := int32(len(tt.Stops))
			tt.Stops = append(tt.Stops, Stop{Feed: uint8(fi), ID: strings.Clone(v[0]), Name: name, Lat: float32(la), Lon: float32(lo), Node: -1, Station: -1})
			tt.StopID[k], local[tt.Stops[i].ID] = i, i
			sk := fd.NS + ":" + p
			s, ok := stationAt[sk]
			if !ok {
				s = int32(len(tt.Stations))
				stationAt[sk] = s
				tt.Stations = append(tt.Stations, Station{ID: sk, Name: tt.Stops[i].Name, Lat: float32(la), Lon: float32(lo)})
			}
			tt.Stops[i].Station = s
			tt.Stations[s].Stops = append(tt.Stations[s].Stops, i)
		})
		if fd.NS == "subway" {
			table(z, "transfers.txt", []string{"from_stop_id", "to_stop_id", "min_transfer_time", "transfer_type"}, func(v []string) {
				if v[3] != "3" {
					xf = append(xf, [3]string{"subway:" + v[0], "subway:" + v[1], strings.Clone(v[2])})
				}
			})
		}
		// stop_times, grouped by trip but not always sorted
		type ev struct {
			seq, stop, a, d int32
			fl              uint8
		}
		evs := map[string][]ev{}
		err = table(z, "stop_times.txt", []string{"trip_id", "stop_id", "arrival_time", "departure_time", "stop_sequence", "pickup_type", "drop_off_type"}, func(v []string) {
			if trips[v[0]] == nil {
				return
			}
			s, ok := local[v[1]]
			if !ok {
				return
			}
			q, _ := strconv.Atoi(v[4])
			e := ev{int32(q), s, hms(v[2]), hms(v[3]), 0}
			if e.a < 0 {
				e.a = e.d
			}
			if e.d < 0 {
				e.d = e.a
			}
			if v[5] != "1" {
				e.fl |= 1
			}
			if v[6] != "1" {
				e.fl |= 2
			}
			l, ok := evs[v[0]]
			if !ok {
				l = make([]ev, 0, 32)
			}
			if ok {
				evs[v[0]] = append(l, e)
			} else {
				evs[strings.Clone(v[0])] = append(l, e)
			}
		})
		if err != nil {
			logf("schedule %s: %v", fd.Name, err)
		}
		ids := make([]string, 0, len(evs))
		for id := range evs {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		n := 0
		for _, id := range ids {
			l, t := evs[id], trips[id]
			sort.SliceStable(l, func(i, j int) bool { return l[i].seq < l[j].seq })
			unwrap(len(l), func(i int) (*int32, *int32) { return &l[i].a, &l[i].d })
			// untimed stops sit between timed ones, by distance
			for i := 0; i < len(l); i++ {
				if l[i].a >= 0 {
					continue
				}
				j := i
				for j < len(l) && l[j].a < 0 {
					j++
				}
				if i == 0 || j == len(l) {
					l = append(l[:i], l[j:]...)
					i--
					continue
				}
				far := make([]float64, j-i+1) // from the last timed stop to each of the next
				for k := range far {
					x, y := &tt.Stops[l[i+k-1].stop], &tt.Stops[l[i+k].stop]
					far[k] = metres(x.Lat, x.Lon, y.Lat, y.Lon) + 1
					if k > 0 {
						far[k] += far[k-1]
					}
				}
				for k := i; k < j; k++ {
					l[k].a = l[i-1].d + int32(float64(l[j].a-l[i-1].d)*far[k-i]/far[j-i])
					l[k].d = l[k].a
				}
			}
			if len(l) < 2 {
				continue
			}
			terminus := tt.Stops[l[len(l)-1].stop].Name
			if l[0].stop == l[len(l)-1].stop { // a loop
				terminus = tt.Routes[t.route].Long
			}
			for _, off := range t.offs {
				if off < 0 && l[len(l)-1].a+off < 0 || off > 0 && l[0].d >= 6*3600 {
					continue
				}
				st, fl, tm := make([]int32, len(l)), make([]uint8, len(l)), make([]int32, 0, 2*len(l))
				p := int32(math.MinInt32)
				for i, e := range l {
					a := max(e.a+off, p)
					d := max(e.d+off, a)
					p = d
					st[i], fl[i], tm = e.stop, e.fl, append(tm, a, d)
				}
				g := int32(len(tt.Trips))
				tt.Trips = append(tt.Trips, Trip{ID: id, Key: t.key, Head: headsign(cmp.Or(t.head, terminus), tt.Routes[t.route].Name), Route: t.route, Shape: t.shape, Off: off, Pat: -1})
				tt.ByID[tripKey(fd.NS, off, t.key)] = g
				b.add(t.route, st, fl, tm, g)
				n++
			}
		}
		loadShapes(z, shapeIx, tt.Shapes)
		logf("schedule %-9s %6d trips", fd.Name, n)
	}
	if loaded == 0 {
		return nil, fmt.Errorf("no schedules in %s", dir)
	}
	tt.Pats = b.build()
	tt.StopPats = make([][]StopPat, len(tt.Stops))
	into := map[[2]int32]int32{}
	for pi := range tt.Pats {
		p := &tt.Pats[pi]
		for i, t := range p.Trips {
			tt.Trips[t].Pat, tt.Trips[t].Idx = int32(pi), int32(i)
		}
		for i, s := range p.Stops {
			tt.StopPats[s] = append(tt.StopPats[s], StopPat{int32(pi), int32(i)})
			if tt.Stops[s].Kind == "" {
				tt.Stops[s].Kind = tt.Routes[p.Route].Kind
			}
			if i > 0 {
				k := [2]int32{p.Stops[i-1], s}
				m, ok := into[k]
				if !ok {
					m = math.MaxInt32
				}
				for t := range p.Trips {
					m = min(m, p.Arr(t, i)-p.Dep(t, i-1))
				}
				into[k] = m
			}
		}
	}
	tt.Into = make([][]Seg, len(tt.Stops))
	for k, m := range into {
		tt.Into[k[1]] = append(tt.Into[k[1]], Seg{k[0], m})
	}
	for i := range tt.Stops {
		if s := &tt.Stops[i]; s.Kind != "" && tt.Stations[s.Station].Kind == "" {
			tt.Stations[s.Station].Kind = s.Kind
		}
	}
	// changes within a station, then between subway stations that share a complex
	x := map[[2]int32]int32{}
	for _, s := range tt.Stations {
		if s.Kind == Bus || s.Kind == "" {
			continue
		}
		for _, i := range s.Stops {
			for _, j := range s.Stops {
				if i != j && tt.Stops[i].Kind != "" && tt.Stops[j].Kind != "" {
					x[[2]int32{i, j}] = 120
				}
			}
		}
	}
	for _, t := range xf {
		a, ok1 := stationAt[t[0]]
		c, ok2 := stationAt[t[1]]
		if !ok1 || !ok2 || a == c {
			continue
		}
		s, err := strconv.Atoi(t[2])
		if err != nil {
			s = 180
		}
		for _, i := range tt.Stations[a].Stops {
			for _, j := range tt.Stations[c].Stops {
				if tt.Stops[i].Kind != "" && tt.Stops[j].Kind != "" {
					x[[2]int32{i, j}] = int32(max(s, 60))
				}
			}
		}
	}
	tt.Xfers = make([][]Xfer, len(tt.Stops))
	for k, v := range x {
		tt.Xfers[k[0]] = append(tt.Xfers[k[0]], Xfer{k[1], v})
	}
	for i := range tt.Xfers {
		sort.Slice(tt.Xfers[i], func(a, b int) bool { return tt.Xfers[i][a].To < tt.Xfers[i][b].To })
	}
	debug.FreeOSMemory()
	return tt, nil
}

// patBuilder groups trips into patterns.
type patBuilder struct {
	keys  []string
	group map[string][]rawTrip
	head  map[string]rawPat
}
type rawTrip struct {
	tm []int32
	id int32
}
type rawPat struct {
	route int32
	st    []int32
	fl    []uint8
}

func newPatBuilder() *patBuilder {
	return &patBuilder{group: map[string][]rawTrip{}, head: map[string]rawPat{}}
}

func (b *patBuilder) add(route int32, st []int32, fl []uint8, tm []int32, id int32) {
	k := make([]byte, 0, 5*len(st)+4)
	k = append(k, byte(route), byte(route>>8), byte(route>>16))
	for i, s := range st {
		k = append(k, byte(s), byte(s>>8), byte(s>>16), fl[i])
	}
	ks := string(k)
	if _, ok := b.head[ks]; !ok {
		b.head[ks] = rawPat{route, st, fl}
		b.keys = append(b.keys, ks)
	}
	b.group[ks] = append(b.group[ks], rawTrip{tm, id})
}

func (b *patBuilder) build() []Pattern {
	var out []Pattern
	for _, k := range b.keys {
		h, ts := b.head[k], b.group[k]
		sort.SliceStable(ts, func(i, j int) bool { return ts[i].tm[1] < ts[j].tm[1] })
		var gs [][]rawTrip
	next:
		for _, t := range ts {
		group:
			for gi := range gs {
				l := gs[gi][len(gs[gi])-1]
				for i := range t.tm {
					if l.tm[i] > t.tm[i] {
						continue group
					}
				}
				gs[gi] = append(gs[gi], t)
				continue next
			}
			gs = append(gs, []rawTrip{t})
		}
		for _, g := range gs {
			p := Pattern{Route: h.route, Stops: h.st, Flags: h.fl, Times: make([]int32, 0, len(g)*2*len(h.st)), Trips: make([]int32, 0, len(g))}
			for _, t := range g {
				p.Times = append(p.Times, t.tm...)
				p.Trips = append(p.Trips, t.id)
			}
			out = append(out, p)
		}
	}
	return out
}

func loadShapes(z *zip.Reader, ix map[string]int32, out [][]float32) {
	type pt struct {
		q      int
		la, lo float32
	}
	m := map[int32][]pt{}
	table(z, "shapes.txt", []string{"shape_id", "shape_pt_lat", "shape_pt_lon", "shape_pt_sequence"}, func(v []string) {
		i, ok := ix[v[0]]
		if !ok {
			return
		}
		la, _ := strconv.ParseFloat(v[1], 32)
		lo, _ := strconv.ParseFloat(v[2], 32)
		q, _ := strconv.Atoi(v[3])
		m[i] = append(m[i], pt{q, float32(la), float32(lo)})
	})
	for i, l := range m {
		sort.SliceStable(l, func(a, b int) bool { return l[a].q < l[b].q })
		g := make([]float32, 0, 2*len(l))
		for _, p := range l {
			g = append(g, p.la, p.lo)
		}
		out[i] = append([]float32(nil), simplify(g, 6)...)
	}
}

const mLat = 111320.0

func metres(a, b, c, d float32) float64 {
	return math.Hypot(float64(a-c)*mLat, float64(b-d)*mLat*math.Cos(float64(a)*math.Pi/180))
}

// simplify is Douglas-Peucker on lat,lon pairs with a tolerance in metres.
func simplify(g []float32, tol float64) []float32 {
	n := len(g) / 2
	if n < 3 {
		return g
	}
	keep := make([]bool, n)
	keep[0], keep[n-1] = true, true
	st := [][2]int{{0, n - 1}}
	for len(st) > 0 {
		a, b := st[len(st)-1][0], st[len(st)-1][1]
		st = st[:len(st)-1]
		k := math.Cos(float64(g[2*a]) * math.Pi / 180)
		bx, by := float64(g[2*b+1]-g[2*a+1])*mLat*k, float64(g[2*b]-g[2*a])*mLat
		l := math.Hypot(bx, by)
		best, at := 0.0, -1
		for i := a + 1; i < b; i++ {
			x, y := float64(g[2*i+1]-g[2*a+1])*mLat*k, float64(g[2*i]-g[2*a])*mLat
			d := math.Hypot(x, y)
			if l > 1 {
				t := max(0, min(1, (x*bx+y*by)/(l*l)))
				d = math.Hypot(x-t*bx, y-t*by)
			}
			if d > best {
				best, at = d, i
			}
		}
		if best > tol {
			keep[at] = true
			st = append(st, [2]int{a, at}, [2]int{at, b})
		}
	}
	out := g[:0:0]
	for i := range keep {
		if keep[i] {
			out = append(out, g[2*i], g[2*i+1])
		}
	}
	return out
}

// unwrap repairs trips written with clock times that start again at midnight (PATH's are):
// 23:55 then 0:06 means 24:06.
func unwrap(n int, at func(i int) (arr, dep *int32)) {
	add, last := int32(0), int32(-1)
	fix := func(t *int32) {
		if *t < 0 {
			return // untimed
		}
		if *t+add < last-43200 {
			add += 86400
		}
		*t += add
		last = *t
	}
	for i := range n {
		a, d := at(i)
		fix(a)
		fix(d)
	}
}
