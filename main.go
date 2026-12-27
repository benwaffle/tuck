// Tuck plans trips that mix public transport with a folding bike.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"syscall"
	"time"
	_ "time/tzdata"
)

var version = "dev"

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

// firstOf returns the first file that exists.
func firstOf(p ...string) string {
	for _, f := range p {
		if _, err := os.Stat(f); err == nil {
			return f
		}
	}
	return p[0]
}

func main() {
	listen, dir, maps := env("TUCK_LISTEN", ":8080"), env("TUCK_DATA", "data"), env("TUCK_MAPS", "data")
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		r, err := http.Get("http://127.0.0.1" + listen + "/healthz")
		if err != nil || r.StatusCode != 200 {
			os.Exit(1)
		}
		return
	}
	if err := os.MkdirAll(filepath.Join(dir, "gtfs"), 0o755); err != nil {
		log.Fatal(err)
	}
	a := &App{dir: dir, days: map[string]*Timetable{}, retry: map[string]time.Time{}, njt: newNJT(os.Getenv("NJT_USERNAME"), os.Getenv("NJT_PASSWORD"), dir)}
	srv := &http.Server{Addr: listen, Handler: a.routes(), ReadHeaderTimeout: 10 * time.Second, WriteTimeout: 90 * time.Second}
	go func() {
		var err error
		t0 := time.Now()
		if a.g, err = LoadGraph(firstOf(filepath.Join(maps, "graph.bin"), filepath.Join(maps, "graph.bin.gz"))); err != nil {
			log.Fatal(err)
		}
		if a.places, err = LoadPlaces(firstOf(filepath.Join(maps, "places.tsv"), filepath.Join(maps, "places.tsv.gz")), a.g); err != nil {
			log.Fatal(err)
		}
		log.Printf("map: %d corners, %d places, %d streets, in %.1fs", len(a.g.Lat), len(a.places.items), len(a.places.streets), time.Since(t0).Seconds())
		a.download(context.Background(), feedDefs[:mainFeeds]) // the rest follow once the app is up
		a.dirty.Store(false)
		if err := a.refreshToday(); err != nil {
			log.Fatal(err)
		}
		debug.FreeOSMemory()
		logStates(a.world.Load().Live.Feeds)
		if a.njt == nil {
			log.Print("NJ Transit runs on its timetable only: set NJT_USERNAME and NJT_PASSWORD for live times")
		}
		a.run()
	}()
	stop, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	go func() {
		<-stop.Done()
		c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(c)
	}()
	log.Printf("tuck %s on %s", version, listen)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
