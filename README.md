# Tuck

Directions for New York City, its New Jersey, Long Island and Hudson Valley suburbs and southwestern Connecticut that mix public transport with a folding bike.
You can ride at the start, in the middle, at the end or not at all; every trip is compared with transit alone and cycling alone.

One Go program serves a phone-first web app that installs to the home screen. It covers:

- the subway, MTA buses, LIRR and Metro-North; NJ Transit trains, buses and light rail; PATH; both AirTrains; the Roosevelt Island tram
- the Staten Island Ferry, NYC Ferry, NY Waterway and Seastreak
- Long Island: NICE, Suffolk, Long Beach, Glen Cove and Huntington buses
- Hudson Valley: Bee-Line, Hudson Link, Rockland, Clarkstown, Putnam, Kiryas Joel, Monroe, Monsey Trails, Leprechaun
- New Jersey: Academy, Lakeland, Somerset County, Hoboken Hop, Rutgers, Princeton
- Connecticut: CTtransit, Norwalk, Bridgeport, Milford, Danbury

It leaves out services that need a booking (Amtrak, long-distance coaches, dial-a-ride). The map runs from Trenton to New Haven
and from Asbury Park to Danbury; `feedDefs` in `gtfs.go` lists every timetable.

## Run it

    tools/mapdata.sh ...   # see below; makes graph.bin.gz and places.tsv.gz
    go build && TUCK_MAPS=mapdata ./tuck     # http://localhost:8080

Timetables download on the first start and refresh themselves.

| Variable | Default | |
|---|---|---|
| `TUCK_LISTEN` | `:8080` | |
| `TUCK_DATA` | `data` | timetables (about 165 MB); can be lost without harm |
| `TUCK_MAPS` | `data` | folder with the street graph and search index |
| `NJT_USERNAME`, `NJT_PASSWORD` | | NJ Transit developer account, for its live times |

### NJ Transit live times

Every other agency's live feed is open. NJ Transit's needs a free account from https://developer.njtransit.com/registration.
Without one its trips show as "Scheduled". Logins are limited to a few a day, so the token is kept in the data folder.

### Map data

The Docker build does this by itself. By hand (needs g++, libosmium2-dev, osmium-tool, curl):

    g++ -O2 -std=c++17 -o graph tools/graph.cpp -lz -lpthread
    tools/mapdata.sh ./graph work mapdata

## Deploy

**Fly.io**: about 1.4 GB of memory at the busiest, so `fly.toml` asks for 2 GB.

    fly apps create tuck        # or change the name in fly.toml
    fly tokens create deploy -a tuck | gh secret set FLY_API_TOKEN     # CI then deploys every push to master
    fly secrets set -a tuck NJT_USERNAME=... NJT_PASSWORD=...          # optional

Or by hand: `fly deploy --ha=false`.

**A Docker host behind Caddy**: CI publishes `ghcr.io/<owner>/tuck`; `deploy/docker` has the compose file and Caddy rule.

## How it works

- `gtfs.go` reads the timetables; `graph.go` the streets, with climbing and bike lanes.
- `router.go` is a multi-criteria RAPTOR. Between rides it searches the whole street network, on foot and by bike, and keeps
  the trade-offs between arrival time, riding time and number of rides.
- `live.go` lays the live feeds over the timetable every 30 seconds: delays, cancellations, skipped stops and extra trains.
- `plan.go` turns results into trips and picks which to show. `places.go` is the address and place search.
- `web/` is the app: plain JavaScript, with MapLibre and OpenFreeMap for the map.

## Tests

    go test ./...                       # the router against a brute-force solver on 30,000 random networks, live data, NJ Transit login
    python3 test/battle.py [url] [n] [seed]   # random real trips, each ride looked up in the raw timetables and feeds
    node test/ui.js outdir [light|dark] [url]; node test/offline.js [url]

Tests that need real data skip without it. `battle.py` reads the timetables from $GTFS (`data/gtfs` by default) and needs polars and gtfs-realtime-bindings.

Map data © OpenStreetMap contributors. Timetables and live times come from the agencies.
