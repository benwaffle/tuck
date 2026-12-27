#!/bin/sh
# (re)start a local server and wait for it
[ -f /tmp/fr.pid ] && kill $(cat /tmp/fr.pid) 2>/dev/null; sleep .5
go build -o tuck . && { ./tuck > /tmp/fr.log 2>&1 & echo $! > /tmp/fr.pid; }
until curl -sf localhost:8080/healthz >/dev/null; do sleep .5; done
