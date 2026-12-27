package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"strings"
)

// AirTrain Newark publishes no open timetable, so this makes one from its frequency and the
// airport's own travel times. Trains run every 3 to 5 minutes by day and every 15 at night.
func airTrainNewark() []byte {
	const url = "https://www.newarkairport.com"
	stops := []struct {
		id, name string
		la, lo   float64
		min      int
	}{
		{"rail", "Newark Airport Rail Station", 40.70419, -74.19009, 0}, {"p4", "P4", 40.69675, -74.18218, 4}, {"c", "Terminal C", 40.69600, -74.17752, 7},
		{"b", "Terminal B", 40.69076, -74.17663, 11}, {"p3", "P3", 40.68965, -74.18737, 16}, {"a", "Terminal A", 40.68735, -74.19077, 20},
	}
	var st, tr, tm strings.Builder
	st.WriteString("stop_id,stop_name,stop_lat,stop_lon\n")
	for _, s := range stops {
		fmt.Fprintf(&st, "%s,%s,%f,%f\n", s.id, s.name, s.la, s.lo)
	}
	tr.WriteString("route_id,service_id,trip_id,trip_headsign\n")
	tm.WriteString("trip_id,arrival_time,departure_time,stop_id,stop_sequence\n")
	for m := 0; m < 1440; {
		for dir, head := range []string{"Terminals", "Airport Rail Station"} {
			id := fmt.Sprintf("%d-%d", dir, m)
			fmt.Fprintf(&tr, "ewr,all,%s,%s\n", id, head)
			for i := range stops {
				s, at := stops[i], 0
				if dir == 1 {
					s = stops[len(stops)-1-i]
					at = stops[len(stops)-1].min
				}
				at = m + max(at-s.min, s.min-at)
				t := fmt.Sprintf("%d:%02d:00", at/60, at%60)
				fmt.Fprintf(&tm, "%s,%s,%s,%s,%d\n", id, t, t, s.id, i)
			}
		}
		if m >= 5*60 {
			m += 5
		} else {
			m += 15
		}
	}
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, f := range [][2]string{
		{"agency.txt", "agency_id,agency_name,agency_url,agency_timezone\newr,AirTrain Newark," + url + ",America/New_York\n"},
		{"routes.txt", "route_id,agency_id,route_short_name,route_long_name,route_type,route_color\newr,ewr,AirTrain,AirTrain Newark,0,00558C\n"},
		{"calendar.txt", "service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date\nall,1,1,1,1,1,1,1,20260101,20351231\n"},
		{"stops.txt", st.String()}, {"trips.txt", tr.String()}, {"stop_times.txt", tm.String()},
	} {
		w, _ := z.Create(f[0]) // writing to memory cannot fail
		w.Write([]byte(f[1]))
	}
	z.Close()
	return b.Bytes()
}

// notes are standing advice about a route, shown with its service alerts.
var notes = map[string]string{
	"airewr|ewr": "On most weekdays from 5 AM to 3 PM, shuttle buses replace the AirTrain between the rail station and the terminals. Times are approximate.",
}
