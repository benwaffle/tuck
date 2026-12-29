package main

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// App holds the current world and keeps it fresh.
type App struct {
	dir    string
	g      *Graph
	places *Places
	njt    *njt
	world  atomic.Pointer[World] // today, with live changes

	mu      sync.Mutex
	days    map[string]*Timetable // other dates people asked about
	lastUse atomic.Int64
	pollMu  sync.Mutex
	polled  atomic.Int64
	dirty   atomic.Bool // schedules changed on disk
	retry   map[string]time.Time
}

// download refreshes the given schedules where they are missing or old.
func (a *App) download(ctx context.Context, feeds []FeedDef) {
	var wg sync.WaitGroup
	var mu sync.Mutex
	slots := make(chan bool, 4)
	for _, f := range feeds {
		path := filepath.Join(a.dir, "gtfs", f.Name+".zip")
		every := 20 * time.Hour
		if f.Name == "subway" {
			every = 6 * time.Hour // carries the coming week's service changes
		}
		st, err := os.Stat(path)
		from := []byte(strings.Join(f.URLs, "\n"))
		was, _ := os.ReadFile(path + ".from")
		dev := a.njt != nil && (f.NS == "njb" || f.NS == "njr")
		if dev {
			from = append(from, viaAPI...)
		}
		// a copy from a source since replaced is no good, however recent
		if err == nil && time.Since(st.ModTime()) < every && bytes.Equal(was, from) {
			continue
		}
		mu.Lock()
		later := time.Now().Before(a.retry[f.Name])
		mu.Unlock()
		if later {
			continue
		}
		slots <- true
		wg.Go(func() {
			defer func() { <-slots }()
			changed, public, err := a.downloadOne(ctx, f, path)
			if err != nil {
				log.Printf("schedule %s: %v", f.Name, err)
				mu.Lock()
				a.retry[f.Name] = time.Now().Add(30 * time.Minute)
				mu.Unlock()
				return
			}
			if dev && public { // try the developer API again before long
				from = bytes.TrimSuffix(from, []byte(viaAPI))
				mu.Lock()
				a.retry[f.Name] = time.Now().Add(4 * time.Hour)
				mu.Unlock()
			}
			if err := os.WriteFile(path+".from", from, 0o644); err != nil {
				log.Printf("schedule %s: %v", f.Name, err)
			}
			if changed {
				a.dirty.Store(true)
			}
		})
	}
	wg.Wait()
}

const viaAPI = "\ndeveloper API"

// downloadOne reports whether the schedule changed, and whether it came from its public address.
func (a *App) downloadOne(ctx context.Context, f FeedDef, path string) (changed, public bool, err error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	var b []byte
	// The developer API's schedule is the one its live feed refers to.
	if a.njt != nil && (f.NS == "njb" || f.NS == "njr") {
		if b, err = a.njt.call(ctx, map[string]string{"njb": "bus", "njr": "rail"}[f.NS], "getGTFS"); err != nil {
			log.Printf("schedule %s from the developer API: %v; using the public file", f.Name, err)
			b = nil
		}
	}
	if f.Name == "airtrain_ewr" {
		b = airTrainNewark()
	}
	if b == nil {
		public = true
		for _, u := range f.URLs {
			if b, err = getSchedule(ctx, u); err == nil {
				break
			}
		}
	} else {
		err = checkSchedule(b)
	}
	if err != nil {
		return false, public, err
	}
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, b) {
		now := time.Now()
		return false, public, os.Chtimes(path, now, now)
	}
	if err := os.WriteFile(path+".new", b, 0o644); err != nil {
		return false, public, err
	}
	return true, public, os.Rename(path+".new", path)
}

func getSchedule(ctx context.Context, addr string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 80*time.Second)
	defer cancel()
	// "page#file.zip" is a file whose address changes, linked from a page
	if page, name, ok := strings.Cut(addr, "#"); ok {
		b, err := fetch(ctx, page)
		if err != nil {
			return nil, err
		}
		if addr, err = linkIn(page, b, name); err != nil {
			return nil, err
		}
	}
	r, err := http.NewRequestWithContext(ctx, "GET", addr, nil)
	if err != nil {
		return nil, err
	}
	r.Header.Set("User-Agent", "tuck")
	res, err := web.Do(r)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", res.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, 256<<20))
	if err != nil {
		return nil, err
	}
	return b, checkSchedule(b)
}

func checkSchedule(b []byte) error {
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return fmt.Errorf("not a zip file (%d bytes)", len(b))
	}
	ok := 0
	for _, e := range z.File {
		switch gtfsFile(e.Name) {
		case "stops.txt", "trips.txt", "stop_times.txt":
			ok++
		}
	}
	if ok != 3 {
		return fmt.Errorf("schedule is incomplete")
	}
	return nil
}

func today() time.Time { return time.Now().In(nyc) }

func (a *App) load(d time.Time) (*Timetable, error) {
	t0 := time.Now()
	tt, err := LoadTimetable(filepath.Join(a.dir, "gtfs"), d, func(string, ...any) {})
	if err != nil {
		return nil, err
	}
	tt.Link(a.g)
	log.Printf("timetable %s: %d trips, %d stops, in %.1fs; expired: %v", tt.Date, len(tt.Trips), len(tt.Stops), time.Since(t0).Seconds(), tt.Stale)
	return tt, nil
}

func (a *App) refreshToday() error {
	tt, err := a.load(today())
	if err != nil {
		return err
	}
	a.mu.Lock()
	a.days = map[string]*Timetable{}
	a.mu.Unlock()
	a.pollMu.Lock() // or a poll in progress could put the old timetable back
	a.world.Store(&World{G: a.g, TT: tt})
	a.pollMu.Unlock()
	a.poll(true)
	return nil
}

// on returns the world for a date.
func (a *App) on(d time.Time) (*World, error) {
	w := a.world.Load()
	key := d.Format("2006-01-02")
	if w.TT.Date == key {
		return w, nil
	}
	if n := time.Until(d); n > 60*24*time.Hour || n < -48*time.Hour {
		return nil, fmt.Errorf("schedules only reach about two months ahead")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if tt := a.days[key]; tt != nil {
		return &World{G: a.g, TT: tt}, nil
	}
	tt, err := a.load(d)
	if err != nil {
		return nil, err
	}
	if len(a.days) >= 1 {
		clear(a.days)
	}
	a.days[key] = tt
	return &World{G: a.g, TT: tt}, nil
}

// poll refreshes the live feeds unless that was done moments ago.
func (a *App) poll(force bool) {
	a.pollMu.Lock()
	defer a.pollMu.Unlock()
	if !force && time.Since(time.Unix(a.polled.Load(), 0)) < 20*time.Second {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	s := poll(ctx, a.njt)
	w := a.world.Load()
	a.world.Store(&World{G: a.g, TT: w.TT, Live: BuildLive(w.TT, s)})
	a.polled.Store(time.Now().Unix())
}

// used notes that someone is here, and waits briefly for live data after a quiet spell.
func (a *App) used() {
	a.lastUse.Store(time.Now().Unix())
	if time.Now().Unix()-a.polled.Load() < 90 {
		return
	}
	done := make(chan struct{})
	go func() { a.poll(false); close(done) }()
	select {
	case <-done:
	case <-time.After(6 * time.Second):
	}
}

func (a *App) run() {
	for tick := time.NewTicker(30 * time.Second); ; <-tick.C {
		if time.Now().Unix()-a.lastUse.Load() < 600 {
			a.poll(false)
		}
		a.download(context.Background(), feedDefs)
		if a.world.Load().TT.Date != today().Format("2006-01-02") || a.dirty.Swap(false) {
			if err := a.refreshToday(); err != nil {
				log.Printf("timetable: %v", err)
			}
		}
	}
}

var hrefs = regexp.MustCompile(`href="([^"]+)"`)

// linkIn finds the address on a page that mentions a file.
func linkIn(page string, b []byte, name string) (string, error) {
	base, err := url.Parse(page)
	if err != nil {
		return "", err
	}
	for _, m := range hrefs.FindAllSubmatch(b, -1) {
		if h := html.UnescapeString(string(m[1])); strings.Contains(h, name) {
			u, err := base.Parse(h)
			if err != nil || u.Host != base.Host || u.Scheme != base.Scheme {
				continue
			}
			return u.String(), nil
		}
	}
	return "", fmt.Errorf("no link to %s on %s", name, page)
}
