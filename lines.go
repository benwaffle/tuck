package main

import (
	"math"
	"net/http"
	"slices"
	"sort"
)

// Track is a stretch of subway line in one colour. Where several colours share the
// tracks each has its own Off, in line widths from the middle.
type Track struct {
	Color string    `json:"color"`
	Off   float32   `json:"off"`
	Geo   []float32 `json:"g"`
}

func (a *App) lines(w http.ResponseWriter, r *http.Request) {
	a.used()
	w.Header().Set("Cache-Control", "public, max-age=3600")
	reply(w, r, a.world.Load().TT.tracks())
}

// tracks draws the subway as it runs today, every piece of track once per colour.
func (tt *Timetable) tracks() []Track {
	tt.trackOnce.Do(func() {
		color := map[int32]string{}
		for i := range tt.Trips {
			t := &tt.Trips[i]
			if r := &tt.Routes[t.Route]; r.Kind == Subway && t.Shape >= 0 {
				color[t.Shape] = r.Color
			}
		}
		type pt [2]float32
		type seg [2]pt
		at := func(g []float32, i int) pt { return pt{g[2*i], g[2*i+1]} }
		key := func(a, b pt) seg {
			if a[0] > b[0] || a[0] == b[0] && a[1] > b[1] {
				a, b = b, a
			}
			return seg{a, b}
		}
		on := map[seg][]string{}
		var ids []int32
		for id, c := range color {
			ids = append(ids, id)
			g := tt.Shapes[id]
			for i := 1; i < len(g)/2; i++ {
				k := key(at(g, i-1), at(g, i))
				if !slices.Contains(on[k], c) {
					on[k] = append(on[k], c)
				}
			}
		}
		for _, c := range on {
			sort.Strings(c)
		}
		sort.Slice(ids, func(i, j int) bool { // longest first, so that pieces stay whole
			if a, b := len(tt.Shapes[ids[i]]), len(tt.Shapes[ids[j]]); a != b {
				return a > b
			}
			return ids[i] < ids[j]
		})
		out, done := []Track{}, map[seg]bool{}
		for _, id := range ids {
			g := tt.Shapes[id]
			var run []float32
			var cs []string
			end := func() {
				if len(run) >= 4 {
					line := thin(run, 4)
					for i, c := range cs {
						out = append(out, Track{c, float32(i) - float32(len(cs)-1)/2, line})
					}
				}
				run, cs = nil, nil
			}
			for i := 1; i < len(g)/2; i++ {
				a, b := at(g, i-1), at(g, i)
				k := key(a, b)
				if a == b {
					continue
				}
				if done[k] {
					end()
					continue
				}
				done[k] = true
				if !slices.Equal(cs, on[k]) {
					end()
				}
				if run == nil {
					run, cs = []float32{a[0], a[1]}, on[k]
				}
				run = append(run, b[0], b[1])
			}
			end()
		}
		tt.trackList = out
	})
	return tt.trackList
}

// thin drops the points of a line that lie within tol metres of it.
func thin(g []float32, tol float64) []float32 {
	n := len(g) / 2
	keep := make([]bool, n)
	keep[0], keep[n-1] = true, true
	kx := 111320 * math.Cos(float64(g[0])*math.Pi/180)
	xy := func(i int) (float64, float64) {
		return float64(g[2*i+1]-g[1]) * kx, float64(g[2*i]-g[0]) * 111320
	}
	var cut func(a, b int)
	cut = func(a, b int) {
		ax, ay := xy(a)
		bx, by := xy(b)
		dx, dy := bx-ax, by-ay
		at, far := -1, tol
		for i := a + 1; i < b; i++ {
			x, y := xy(i)
			t := 0.0
			if l := dx*dx + dy*dy; l > 0 {
				t = max(0, min(1, ((x-ax)*dx+(y-ay)*dy)/l))
			}
			if d := math.Hypot(x-ax-t*dx, y-ay-t*dy); d > far {
				at, far = i, d
			}
		}
		if at > 0 {
			keep[at] = true
			cut(a, at)
			cut(at, b)
		}
	}
	cut(0, n-1)
	var out []float32
	for i, k := range keep {
		if k {
			out = append(out, g[2*i], g[2*i+1])
		}
	}
	return out
}
