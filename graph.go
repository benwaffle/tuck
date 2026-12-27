package main

import (
	"bufio"
	"compress/gzip"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
)

// Graph is the street network. Times are in tenths of a second; -1 means not allowed.
type Graph struct {
	Lat, Lon, El []float32
	Off          []int32
	To           []int32
	Bike, Walk   []int32
	Back         []int32 // bike time of the same edge the other way
	Ref          []int32 // edge<<1 | reversed
	Len          []float32
	Geo          []float32
	G0           []int32
	Name         []int32
	Lane         []bool
	Names        []string
	Main         []bool
	grid, isles  map[int32][]int32 // nodes by map cell: joined to the streets, and not
	isle         map[int32]int32   // which island a node is on, or -1
}

func LoadGraph(path string) (*Graph, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var src io.Reader = f
	if strings.HasSuffix(path, ".gz") {
		z, err := gzip.NewReader(f)
		if err != nil {
			return nil, err
		}
		src = z
	}
	r := bufio.NewReaderSize(src, 1<<20)
	var fail error
	buf := make([]byte, 40)
	read := func(n int) []byte {
		if _, err := io.ReadFull(r, buf[:n]); err != nil && fail == nil {
			fail = fmt.Errorf("graph %s: %w", path, err)
		}
		return buf[:n]
	}
	i32 := func(b []byte) int32 { return int32(binary.LittleEndian.Uint32(b)) }
	f32 := func(b []byte) float32 { return math.Float32frombits(binary.LittleEndian.Uint32(b)) }
	n := int(i32(read(4)))
	if fail != nil || n <= 0 || n > 1<<26 {
		return nil, fmt.Errorf("graph %s: bad header", path)
	}
	g := &Graph{Lat: make([]float32, n), Lon: make([]float32, n), El: make([]float32, n), Main: make([]bool, n), Off: make([]int32, n+1)}
	for i := range n {
		b := read(16)
		g.Lat[i], g.Lon[i], g.El[i], g.Main[i] = f32(b), f32(b[4:]), f32(b[8:]), i32(b[12:]) != 0
	}
	m := int(i32(read(4)))
	if fail != nil || m <= 0 || m > 1<<27 {
		return nil, fmt.Errorf("graph %s: bad edge count", path)
	}
	type ed struct{ a, b, bf, bb, w int32 }
	es := make([]ed, m)
	g.Len, g.G0, g.Name, g.Lane = make([]float32, m), make([]int32, m+1), make([]int32, m), make([]bool, m)
	for i := range m {
		b := read(40)
		es[i] = ed{i32(b), i32(b[4:]), i32(b[12:]), i32(b[16:]), i32(b[20:])}
		g.Len[i], g.G0[i], g.G0[i+1], g.Name[i], g.Lane[i] = f32(b[8:]), i32(b[24:]), i32(b[28:]), i32(b[32:]), i32(b[36:])&4 != 0
		g.Off[es[i].a+1]++
		g.Off[es[i].b+1]++
	}
	for i := range n {
		g.Off[i+1] += g.Off[i]
	}
	g.To, g.Bike, g.Back, g.Walk, g.Ref = make([]int32, 2*m), make([]int32, 2*m), make([]int32, 2*m), make([]int32, 2*m), make([]int32, 2*m)
	at := append([]int32(nil), g.Off...)
	for i, e := range es {
		p := at[e.a]
		at[e.a]++
		g.To[p], g.Bike[p], g.Back[p], g.Walk[p], g.Ref[p] = e.b, e.bf, e.bb, e.w, int32(i)<<1
		p = at[e.b]
		at[e.b]++
		g.To[p], g.Bike[p], g.Back[p], g.Walk[p], g.Ref[p] = e.a, e.bb, e.bf, e.w, int32(i)<<1|1
	}
	k := int(i32(read(4)))
	if fail != nil {
		return nil, fail
	}
	g.Geo = make([]float32, 2*k)
	for i := range g.Geo {
		g.Geo[i] = f32(read(4))
	}
	c := int(i32(read(4)))
	if fail != nil {
		return nil, fail
	}
	g.Names = make([]string, c)
	for i := range g.Names {
		l := int(i32(read(4)))
		if fail != nil || l < 0 || l > 4096 {
			return nil, fmt.Errorf("graph %s: bad name", path)
		}
		b := make([]byte, l)
		if _, err := io.ReadFull(r, b); err != nil {
			return nil, err
		}
		g.Names[i] = string(b)
	}
	g.index()
	return g, nil
}

func cell(la, lo float32) int32 {
	return int32(math.Floor(float64(la)*300))*200000 + int32(math.Floor(float64(lo)*300)) + 100000
}

// Paths that do not join the rest of the street network, such as those around an airport
// terminal, are islands: a trip can only start or end there if a train or bus calls.
const smallIsland = 20

func (g *Graph) index() {
	g.grid, g.isles, g.isle = map[int32][]int32{}, map[int32][]int32{}, map[int32]int32{}
	var todo []int32
	for i := range g.Lat {
		k := cell(g.Lat[i], g.Lon[i])
		if g.Main[i] {
			for z := g.Off[i]; z < g.Off[i+1]; z++ {
				if g.Walk[z] > 0 {
					g.grid[k] = append(g.grid[k], int32(i))
					break
				}
			}
			continue
		}
		if _, ok := g.isle[int32(i)]; ok {
			continue
		}
		todo = append(todo[:0], int32(i))
		g.isle[int32(i)] = -1
		for q := 0; q < len(todo); q++ {
			for z := g.Off[todo[q]]; z < g.Off[todo[q]+1]; z++ {
				if t := g.To[z]; g.Walk[z] > 0 {
					if _, ok := g.isle[t]; !ok {
						g.isle[t] = -1
						todo = append(todo, t)
					}
				}
			}
		}
		if len(todo) < smallIsland {
			continue
		}
		for _, n := range todo {
			g.isle[n] = int32(i)
			k := cell(g.Lat[n], g.Lon[n])
			g.isles[k] = append(g.isles[k], n)
		}
	}
}

func (g *Graph) nearest(grid map[int32][]int32, la, lo float32, ok func(int32) bool) (int32, float64) {
	best, bd := int32(-1), 1e18
	for r := 0; r < 6 && (best < 0 || r < 2); r++ {
		for i := -r; i <= r; i++ {
			for j := -r; j <= r; j++ {
				if max(i, -i, j, -j) != r {
					continue
				}
				for _, n := range grid[cell(la+float32(i)/300, lo+float32(j)/300)] {
					if ok != nil && !ok(n) {
						continue
					}
					if d := metres(la, lo, g.Lat[n], g.Lon[n]); d < bd {
						best, bd = n, d
					}
				}
			}
		}
	}
	return best, bd
}

// Nearest returns the closest walkable node and its distance in metres, or -1.
func (g *Graph) Nearest(la, lo float32) (int32, float64) { return g.nearest(g.grid, la, lo, nil) }

// nearest is the place to join the streets, or an island that transit serves.
func (w *World) nearest(la, lo float32) (int32, float64) {
	n, d := w.G.Nearest(la, lo)
	if d < 250 || len(w.TT.served) == 0 {
		return n, d
	}
	if m, e := w.G.nearest(w.G.isles, la, lo, func(n int32) bool { return w.TT.served[w.G.isle[n]] }); m >= 0 && e < d-150 {
		return m, e
	}
	return n, d
}

// Link attaches stops to the street network.
func (tt *Timetable) Link(g *Graph) (unlinked int) {
	tt.served = map[int32]bool{}
	for i := range tt.Stops {
		s := &tt.Stops[i]
		if s.Kind == "" {
			continue
		}
		n, d := g.Nearest(s.Lat, s.Lon)
		if n < 0 || d > 250 {
			if m, e := g.nearest(g.isles, s.Lat, s.Lon, nil); m >= 0 && e < 100 {
				n, d = m, e
				tt.served[g.isle[m]] = true
			}
		}
		if n < 0 || d > 400 {
			unlinked++
			continue
		}
		s.Node, s.Link = n, int32(accessTime(s.Kind, s.Name)+d/1.3)
	}
	tt.chain(len(g.Lat))
	tt.deadEnds(g)
	return
}

// deadEnds finds the nodes beyond which there is nothing: no stop and no way on. Each keeps
// the way back out; -1 means the node is not in a dead end.
func (tt *Timetable) deadEnds(g *Graph) {
	n := int32(len(g.Lat))
	deg, out := make([]int32, n), make([]int32, n)
	var todo []int32
	for i := range n {
		out[i], deg[i] = -1, g.Off[i+1]-g.Off[i]
		if deg[i] == 1 && tt.NodeStop[i] < 0 {
			todo = append(todo, i)
		}
	}
	for k := 0; k < len(todo); k++ {
		v := todo[k]
		if deg[v] != 1 {
			continue
		}
		for z := g.Off[v]; z < g.Off[v+1]; z++ {
			if u := g.To[z]; out[u] != v && u != v {
				if out[u] >= 0 {
					continue
				}
				out[v] = u
				if deg[u]--; deg[u] == 1 && tt.NodeStop[u] < 0 {
					todo = append(todo, u)
				}
				break
			}
		}
	}
	tt.out = out
}

// chain lists the stops at each street node.
func (tt *Timetable) chain(nodes int) {
	tt.NodeStop, tt.nextStop = make([]int32, nodes), make([]int32, len(tt.Stops))
	for i := range tt.NodeStop {
		tt.NodeStop[i] = -1
	}
	for i := range tt.Stops {
		if n := tt.Stops[i].Node; n >= 0 {
			tt.nextStop[i], tt.NodeStop[n] = tt.NodeStop[n], int32(i)
		}
	}
}

// accessTime is the seconds between street and platform.
func accessTime(kind, name string) float64 {
	t := map[string]float64{Subway: 90, Path: 90, Rail: 120, Ferry: 120, Light: 30, Bus: 10}[kind]
	u := strings.ToUpper(name)
	if kind != Subway && kind != Path && (strings.Contains(u, "BUS TERMINAL") || strings.Contains(u, "PENN STATION") || strings.Contains(u, "GRAND CENTRAL")) {
		t += 180
	}
	return t
}

// boardSlack is the margin a rider needs on the platform.
func boardSlack(kind string) int32 {
	switch kind {
	case Bus:
		return 60
	case Ferry:
		return 120
	}
	return 20
}
