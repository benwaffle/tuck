package main

import (
	"bufio"
	"compress/gzip"
	"io"
	"math"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// Places answers searches for addresses, corners, businesses, stations and neighbourhoods.
type Places struct {
	g       *Graph
	streets []street
	items   []item
	areas   []item
	areaAt  map[[2]int][]int32
	odd     []string          // house numbers such as "37-15"
	townAt  map[[2]int]string // town by map cell, for streets without addresses
}

type street struct {
	name, norm, area string
	h                []house
}
type house struct {
	n        int32
	la, lo   float32
	numbered int32 // when the number is not a plain integer, where it is in Places.odd; else 0
}
type item struct {
	kind, name, norm, area string
	la, lo                 float32
	w                      float64 // larger is better known
}

type Found struct {
	Name string  `json:"name"`
	Sub  string  `json:"sub,omitempty"`
	Kind string  `json:"kind"`
	Lat  float32 `json:"lat"`
	Lon  float32 `json:"lon"`
}

var shortFor = map[string]string{"street": "st", "avenue": "ave", "av": "ave", "road": "rd", "boulevard": "blvd", "place": "pl", "drive": "dr", "lane": "ln", "court": "ct",
	"parkway": "pkwy", "highway": "hwy", "square": "sq", "terrace": "ter", "expressway": "expy", "turnpike": "tpke", "plaza": "plz", "north": "n", "south": "s", "east": "e", "west": "w",
	"saint": "st", "fort": "ft", "mount": "mt", "center": "ctr", "centre": "ctr", "first": "1", "second": "2", "third": "3", "fourth": "4", "fifth": "5", "sixth": "6", "seventh": "7", "eighth": "8", "ninth": "9", "tenth": "10", "and": "&"}

var accents = strings.NewReplacer("é", "e", "è", "e", "á", "a", "à", "a", "ñ", "n", "ö", "o", "ü", "u", "ó", "o", "í", "i", "ç", "c", "’", "", "'", "", ".", "")

// norm lower-cases, drops punctuation and shortens the usual words: "West 4th Street" -> "w 4 st".
func norm(s string) string {
	s = accents.Replace(strings.ToLower(s))
	f := strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '&' })
	for i, w := range f {
		if x, ok := shortFor[w]; ok {
			f[i] = x
		} else if n := len(w); n > 2 && w[0] >= '0' && w[0] <= '9' && strings.Contains("st nd rd th", w[n-2:]) {
			if _, err := strconv.Atoi(w[:n-2]); err == nil {
				f[i] = w[:n-2]
			}
		}
	}
	return strings.Join(f, " ")
}

func LoadPlaces(path string, g *Graph) (*Places, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var r io.Reader = f
	if strings.HasSuffix(path, ".gz") {
		if r, err = gzip.NewReader(f); err != nil {
			return nil, err
		}
	}
	p := &Places{g: g, areaAt: map[[2]int][]int32{}, townAt: map[[2]int]string{}, odd: []string{""}}
	weight := map[string]float64{"city": 6, "borough": 6, "town": 5, "village": 5, "suburb": 4, "neighbourhood": 3, "quarter": 3, "hamlet": 2,
		"university": 3, "college": 2, "hospital": 2, "museum": 3, "park": 2, "stadium": 3, "terminal": 3, "aerodrome": 7, "attraction": 2, "theatre": 1, "library": 1, "marketplace": 1, "mall": 2}
	type raw struct {
		n, st  string
		town   string
		la, lo float32
	}
	var addr []raw
	sc := bufio.NewScanner(r)
	sc.Buffer(nil, 1<<20)
	intern := map[string]string{}
	in := func(s string) string {
		if x, ok := intern[s]; ok {
			return x
		}
		s = strings.Clone(s)
		intern[s] = s
		return s
	}
	for sc.Scan() {
		v := strings.Split(sc.Text(), "\t")
		if len(v) != 6 {
			continue
		}
		la, _ := strconv.ParseFloat(v[3], 32)
		lo, _ := strconv.ParseFloat(v[4], 32)
		if v[5] != "" {
			p.townAt[mapCell(float32(la), float32(lo))] = in(v[5])
		}
		switch v[0] {
		case "A":
			addr = append(addr, raw{strings.Clone(v[1]), in(v[2]), in(v[5]), float32(la), float32(lo)})
		default:
			if v[1] == "surveillance" || v[1] == "vending_machine" || v[1] == "vending machine" {
				continue
			}
			it := item{kind: in(v[1]), name: strings.Clone(v[2]), norm: norm(v[2]), area: in(v[5]), la: float32(la), lo: float32(lo), w: weight[v[1]]}
			if v[0] == "P" && (it.kind == "suburb" || it.kind == "neighbourhood" || it.kind == "quarter" || it.kind == "hamlet") {
				k := [2]int{int(la * 50), int(lo * 50)}
				p.areaAt[k] = append(p.areaAt[k], int32(len(p.areas)))
				p.areas = append(p.areas, it)
			}
			p.items = append(p.items, it)
		}
	}
	if sc.Err() != nil {
		return nil, sc.Err()
	}
	for i := range p.items {
		it := &p.items[i]
		it.area = p.area(it.la, it.lo, it.name, it.area)
	}
	at := map[[2]string]int{}
	for _, a := range addr {
		ar := p.area(a.la, a.lo, "", a.town)
		k := [2]string{a.st, ar}
		i, ok := at[k]
		if !ok {
			i = len(p.streets)
			at[k] = i
			p.streets = append(p.streets, street{name: a.st, norm: norm(a.st), area: ar})
		}
		h := house{la: a.la, lo: a.lo}
		if n, err := strconv.Atoi(a.n); err == nil {
			h.n = int32(n)
		} else {
			h.n, h.numbered = houseNum(a.n), int32(len(p.odd))
			p.odd = append(p.odd, a.n)
		}
		p.streets[i].h = append(p.streets[i].h, h)
	}
	for i := range p.streets {
		h := p.streets[i].h
		sort.Slice(h, func(a, b int) bool { return h[a].n < h[b].n })
	}
	return p, nil
}

// houseNum turns "37-15" into 3715 and "12A" into 12, for finding neighbours.
func houseNum(s string) int32 {
	n := int32(0)
	for _, r := range s {
		if r >= '0' && r <= '9' && n < 1e8 {
			n = n*10 + r - '0'
		} else if r != '-' {
			break
		}
	}
	return n
}

// state is "NJ" or "CT", or nothing in New York. Many town names repeat across state lines.
func state(la, lo float32) string {
	at := func(l [][2]float32) float32 { // the border's longitude at this latitude
		for i := 1; i < len(l); i++ {
			if a, b := l[i-1], l[i]; la <= b[0] {
				return a[1] + (max(la, a[0])-a[0])/(b[0]-a[0])*(b[1]-a[1])
			}
		}
		return l[len(l)-1][1]
	}
	if la > 40.985 && lo > at([][2]float32{{40.988, -73.657}, {41.013, -73.655}, {41.1007, -73.7277}, {41.2128, -73.4829}, {41.2953, -73.551}, {41.364, -73.543}, {41.45, -73.527}}) {
		return "CT"
	}
	if la < 40.49 && lo < -73.9 || lo < at([][2]float32{{40.49, -74.262}, {40.52, -74.25}, {40.555, -74.232}, {40.6, -74.203}, {40.642, -74.187}, {40.6421, -74.145}, {40.648, -74.09}, {40.652, -74.052},
		{40.7, -74.03}, {40.75, -74.018}, {40.82, -73.975}, {40.88, -73.936}, {40.998, -73.902}, {41.357, -74.695}}) {
		return "NJ"
	}
	return ""
}

// area names the neighbourhood, the town and, outside New York, the state around a point.
func (p *Places) area(la, lo float32, not, town string) string {
	a, s := p.around(la, lo, not, town), state(la, lo)
	if a == "" || s == "" {
		return a + s
	}
	return a + ", " + s
}

func (p *Places) around(la, lo float32, not, town string) string {
	best, name := 1800.0, ""
	x, y := int(la*50), int(lo*50)
	for i := x - 2; i <= x+2; i++ {
		for j := y - 2; j <= y+2; j++ {
			for _, k := range p.areaAt[[2]int{i, j}] {
				a := &p.areas[k]
				if a.name == not || a.name == town {
					continue
				}
				if d := metres(la, lo, a.la, a.lo); d < best {
					best, name = d, a.name
				}
			}
		}
	}
	if town == not {
		town = ""
		if name != "" && not != "" {
			name = "" // a town is known by its own name
		}
	}
	if name == "" || town == "" {
		return name + town
	}
	return name + ", " + town
}

// match scores a query's words against a normalised name: 0 is no match.
// Every word must start some word of the name or of its neighbourhood.
func match(q []string, name, area string) float64 {
	nw := strings.Fields(name)
	hit, i := 0, 0
	inOrder := true
	for _, w := range q {
		ok := false
		for j := range nw {
			if strings.HasPrefix(nw[j], w) {
				ok = true
				hit++
				if j < i {
					inOrder = false
				}
				i = j
				break
			}
		}
		if !ok {
			for _, a := range strings.Fields(area) {
				if strings.HasPrefix(a, w) {
					ok = true
					break
				}
			}
		}
		if !ok {
			return 0
		}
	}
	if hit == 0 {
		return 0
	}
	s := 4 * float64(hit) / float64(max(len(nw), 1))
	if strings.HasPrefix(name, q[0]) {
		s += 2
	}
	if name == strings.Join(q, " ") {
		s += 3
	}
	if inOrder {
		s++
	}
	return s
}

func (p *Places) Search(q string, tt *Timetable, la, lo float32, n int) []Found {
	words := strings.Fields(norm(q))
	if len(words) == 0 {
		return nil
	}
	type scored struct {
		f Found
		s float64
	}
	var out []scored
	add := func(f Found, s float64) {
		out = append(out, scored{f, s - 1.2*math.Log1p(metres(la, lo, f.Lat, f.Lon)/1500)})
	}
	// "main & lemoine"
	for i, w := range words {
		if w == "&" && i > 0 && i < len(words)-1 {
			for _, f := range p.corner(words[:i], words[i+1:]) {
				add(f, 12)
			}
		}
	}
	// "123 main st"; also "37-15 73 st", whose number the splitter has cut in two
	first := strings.Fields(strings.ToLower(q))[0]
	if first[0] >= '0' && first[0] <= '9' && len(words) > 1 {
		num, rest := houseNum(first), words[1:]
		if strings.Contains(first, "-") && len(words) > 2 {
			rest = words[2:]
		}
		found := len(out)
		for i := range p.streets {
			s := &p.streets[i]
			m := match(rest, s.norm, norm(s.area))
			if m == 0 {
				continue
			}
			k := sort.Search(len(s.h), func(k int) bool { return s.h[k].n >= num })
			best := -1
			for j := k - 1; j <= k; j++ {
				if j >= 0 && j < len(s.h) && (best < 0 || abs(s.h[j].n-num) < abs(s.h[best].n-num)) {
					best = j
				}
			}
			h := s.h[best]
			label := p.odd[h.numbered]
			if label == "" {
				label = strconv.Itoa(int(h.n))
			}
			switch d := abs(h.n - num); {
			case d == 0:
				m += 6
			case d <= 20:
				m += 2
			default:
				continue
			}
			add(Found{label + " " + s.name, s.area, "address", h.la, h.lo}, m)
		}
		if len(out) == found && len(rest) > 0 {
			for _, f := range p.streetOnly(rest, la, lo) {
				add(f, 5)
			}
		}
	}
	for i := range p.items {
		it := &p.items[i]
		if m := match(words, it.norm, ""); m > 0 {
			add(Found{it.name, it.area, kindName(it.kind), it.la, it.lo}, m+it.w)
		} else if len(words) > 1 {
			if m := match(words, it.norm, norm(it.area)); m > 0 {
				add(Found{it.name, it.area, kindName(it.kind), it.la, it.lo}, m+it.w-.5)
			}
		}
	}
	if tt != nil {
		for i := range tt.Stations {
			s := &tt.Stations[i]
			if s.Kind == "" || s.Kind == Bus {
				continue
			}
			if m := match(words, norm(s.Name), ""); m > 0 {
				add(Found{s.Name, p.area(s.Lat, s.Lon, "", ""), s.Kind + " station", s.Lat, s.Lon}, m+3)
			}
		}
	}
	// streets by name alone
	if len(out) < 40 {
		for i := range p.streets {
			s := &p.streets[i]
			if m := match(words, s.norm, norm(s.area)); m > 0 {
				h := s.h[len(s.h)/2]
				add(Found{s.name, s.area, "street", h.la, h.lo}, m-1)
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].s > out[j].s })
	var res []Found
	for _, o := range out {
		dup := false
		for _, r := range res {
			dup = dup || r.Name == o.f.Name && metres(r.Lat, r.Lon, o.f.Lat, o.f.Lon) < 400
		}
		if !dup {
			res = append(res, o.f)
		}
		if len(res) == n {
			break
		}
	}
	return res
}

func mapCell(la, lo float32) [2]int { return [2]int{int(la * 250), int(lo * 250)} }

// streetOnly finds streets by name when the house number is not on the map.
func (p *Places) streetOnly(words []string, la, lo float32) []Found {
	g := p.g
	var out []Found
	type at struct {
		n    int32
		town string
	}
	want := map[int32]string{}
	for i, n := range g.Names {
		if n != "" {
			if x := norm(n); strings.HasPrefix(x, words[0]) || len(words) > 1 && strings.Contains(x, words[0]) {
				want[int32(i)] = x
			}
		}
	}
	pts := map[at][]int32{}
	for i := range g.Lat {
		for z := g.Off[i]; z < g.Off[i+1]; z++ {
			n := g.Name[g.Ref[z]>>1]
			if x, ok := want[n]; ok {
				t := p.townAt[mapCell(g.Lat[i], g.Lon[i])]
				if k := (at{n, t}); len(pts[k]) > 0 || match(words, x, norm(t)) > 0 {
					pts[k] = append(pts[k], int32(i))
				}
				break
			}
		}
	}
	for k, v := range pts {
		i := v[len(v)/2]
		sub := "House number not on the map"
		if k.town != "" {
			sub = k.town + ". " + sub
		}
		out = append(out, Found{g.Names[k.n], sub, "street", g.Lat[i], g.Lon[i]})
	}
	sort.Slice(out, func(i, j int) bool {
		return metres(la, lo, out[i].Lat, out[i].Lon) < metres(la, lo, out[j].Lat, out[j].Lon)
	})
	return out[:min(6, len(out))]
}

func abs(x int32) int32 { return max(x, -x) }

// corner finds where two streets meet.
func (p *Places) corner(a, b []string) []Found {
	g := p.g
	ma, mb := map[int32]bool{}, map[int32]bool{}
	for i, n := range g.Names {
		if n == "" {
			continue
		}
		x := norm(n)
		if match(a, x, "") > 0 {
			ma[int32(i)] = true
		}
		if match(b, x, "") > 0 {
			mb[int32(i)] = true
		}
	}
	if len(ma) == 0 || len(mb) == 0 {
		return nil
	}
	var out []Found
	for i := range g.Lat {
		var x, y int32 = -1, -1
		for z := g.Off[i]; z < g.Off[i+1]; z++ {
			n := g.Name[g.Ref[z]>>1]
			if ma[n] {
				x = n
			}
			if mb[n] {
				y = n
			}
		}
		if x >= 0 && y >= 0 && x != y {
			out = append(out, Found{g.Names[x] + " & " + g.Names[y], p.area(g.Lat[i], g.Lon[i], "", ""), "corner", g.Lat[i], g.Lon[i]})
		}
	}
	return out
}

func kindName(k string) string {
	if k == "neighbourhood" {
		return "neighborhood"
	}
	return strings.ReplaceAll(k, "_", " ")
}

// Near names the address closest to a point.
func (p *Places) Near(la, lo float32) (Found, bool) {
	best, out := 60.0, Found{}
	for i := range p.streets {
		s := &p.streets[i]
		for j := range s.h {
			h := &s.h[j]
			if d := h.la - la; d > .0006 || d < -.0006 {
				continue
			}
			if d := metres(la, lo, h.la, h.lo); d < best {
				n := p.odd[h.numbered]
				if n == "" {
					n = strconv.Itoa(int(h.n))
				}
				best, out = d, Found{n + " " + s.name, s.area, "address", la, lo}
			}
		}
	}
	return out, best < 60
}

var keepCaps = map[string]bool{"NJ": true, "NY": true, "NYC": true, "JFK": true, "LGA": true, "EWR": true, "MTA": true, "LIRR": true, "PATH": true, "SBS": true, "UN": true, "CUNY": true, "SUNY": true,
	"GW": true, "GWB": true, "NJT": true, "II": true, "III": true, "IV": true, "NJIT": true, "VA": true, "YMCA": true, "PABT": true, "BMCC": true, "NYU": true, "IKEA": true, "HBLR": true, "NW": true, "NE": true, "SW": true, "SE": true, "US": true, "PS": true, "IS": true}

// calm rewrites names given all in capitals: "42ND ST/8TH AV via MAIN ST" -> "42nd St/8th Av via Main St".
func calm(s string) string {
	if t := strings.ReplaceAll(strings.ReplaceAll(s, " via ", " "), " to ", " "); t != strings.ToUpper(t) || t == strings.ToLower(t) {
		return s
	}
	r := []rune(s)
	for i := 0; i < len(r); {
		if !unicode.IsLetter(r[i]) && !unicode.IsDigit(r[i]) {
			i++
			continue
		}
		j := i
		for j < len(r) && (unicode.IsLetter(r[j]) || unicode.IsDigit(r[j]) || r[j] == '\'') {
			j++
		}
		w := string(r[i:j])
		coded := unicode.IsLetter(r[i]) && strings.ContainsAny(w, "0123456789") // M14A
		if !keepCaps[w] && !coded {
			k := i
			if unicode.IsLetter(r[i]) {
				k++
			}
			for ; k < j; k++ {
				r[k] = unicode.ToLower(r[k])
			}
		}
		i = j
	}
	return string(r)
}

// headsign drops a route number repeated at the front: "158 FORT LEE" on the 158 is "Fort Lee".
var fareNote = regexp.MustCompile(`\s*-\s*(Exa\w*( F\w*)?|Free Fare)$`)

func headsign(h, route string) string {
	h = fareNote.ReplaceAllString(h, "")
	mark := "" // 156R, a variant of the 156
	if first, rest, ok := strings.Cut(h, " "); ok && route != "" && rest != "" {
		if v := strings.TrimPrefix(first, route); v == "" {
			h = rest
		} else if v != first && len(v) <= 2 && v != "TH" && v != "ST" && v != "ND" && v != "RD" && v == strings.ToUpper(v) && !strings.ContainsAny(v, "0123456789-/&") {
			h, mark = rest, " ("+first+")"
		}
	}
	h = strings.TrimPrefix(calm(h), "Select Bus ")
	return strings.ReplaceAll(h, " Via ", " via ") + mark
}
