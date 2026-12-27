# The street map and search index. Change MAP_DATE to fetch the current map; otherwise the cached one is kept.
FROM --platform=$BUILDPLATFORM debian:trixie-slim AS map
ARG MAP_DATE=2026-12
RUN apt-get update && apt-get install -y --no-install-recommends g++ libosmium2-dev zlib1g-dev libbz2-dev libexpat1-dev osmium-tool curl ca-certificates
COPY tools/graph.cpp tools/mapdata.sh /tools/
RUN g++ -O2 -std=c++17 -o /tools/graph /tools/graph.cpp -lz -lpthread
RUN echo "map of $MAP_DATE" && sh /tools/mapdata.sh /tools/graph /work /map && rm -rf /work

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
COPY web web
ARG TARGETOS TARGETARCH
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w -X main.version=$VERSION" -o /tuck . && mkdir /data

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=map /map /map
COPY --from=build /tuck /tuck
COPY --from=build --chown=65532:65532 /data /data
ENV TUCK_MAPS=/map TUCK_DATA=/data GOMEMLIMIT=1200MiB
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=180s CMD ["/tuck", "healthcheck"]
ENTRYPOINT ["/tuck"]
