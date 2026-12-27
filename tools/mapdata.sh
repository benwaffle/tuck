#!/bin/sh
# Builds the street graph and the search index from OpenStreetMap. usage: mapdata.sh graph-program workdir outdir
# Needs curl, gzip and osmium-tool.
set -eu
prog=$1 work=$2 out=$3
box=-74.85,40.15,-72.85,41.45 # as in gtfs.go
mkdir -p "$work/dem" "$out"
get() { [ -s "$2" ] || { curl -fsSL --retry 5 --retry-all-errors -C - -o "$2.part" "$1" && mv "$2.part" "$2"; }; }
get https://download.geofabrik.de/north-america/us/new-york-latest.osm.pbf "$work/ny.pbf" &
a=$!
get https://download.geofabrik.de/north-america/us/new-jersey-latest.osm.pbf "$work/nj.pbf" &
b=$!
get https://download.geofabrik.de/north-america/us/connecticut-latest.osm.pbf "$work/ct.pbf" &
c=$!
for t in N40W073 N40W074 N40W075 N41W073 N41W074 N41W075; do
	get "https://elevation-tiles-prod.s3.amazonaws.com/skadi/${t%W*}/$t.hgt.gz" "$work/dem/$t.hgt.gz"
	gzip -dfk "$work/dem/$t.hgt.gz"
done
wait $a
wait $b
wait $c
for s in ny nj ct; do osmium extract -s complete_ways -b "$box" -O -o "$work/$s-box.pbf" "$work/$s.pbf"; done
osmium merge -O -o "$work/both.osm.pbf" "$work/ny-box.pbf" "$work/nj-box.pbf" "$work/ct-box.pbf"
"$prog" "$work/both.osm.pbf" "$work/dem" "$work/graph.bin" "$work/places.tsv"
gzip -c "$work/graph.bin" > "$out/graph.bin.gz"
gzip -c "$work/places.tsv" > "$out/places.tsv.gz"
ls -l "$out"
