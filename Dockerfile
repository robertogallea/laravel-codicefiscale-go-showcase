# syntax=docker/dockerfile:1

# 1. Builder: the stylesheet and the release binary. The Go toolchain must be at
#    least the framework's (Go 1.27).
FROM golang:1.27.1-bookworm AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# The Tailwind CLI is a pinned, checksum-verified download (no Node), the same
# script and version as the Rust showcase. It reads the class names from
# resources/views, which hold the same markup.
RUN scripts/build-css.sh \
    && test -s public/css/app.css

# CGO is off: the SQLite driver is written in Go, and the binary has no
# dependency on the C library. Views, migrations and seeders are inside it.
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/codice-fiscale-studio .


# 2. Dataset: the real birthplace dataset, built by the adapter's own
#    `codice-fiscale:update-places` command from the PHP showcase's mirror of the
#    ANPR, ISTAT and MAECI sources, the same four release assets the PHP and
#    Rust showcases use. ANPR's WAF rejects Render's network, so no government
#    endpoint is contacted, only the GitHub release assets.
FROM debian:bookworm-slim AS dataset

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates python3 \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY --from=builder /out/codice-fiscale-studio /usr/local/bin/codice-fiscale-studio
COPY docker/istat-mirror-shim.py /usr/local/share/istat-mirror-shim.py

# The adapter downloads the ISTAT suppressed-comuni report as pages over POST
# (`?PageNum=N&PageSize=M`, answered as {"totalRows", "body"}), and the mirror
# holds it as one static file, so a local shim (docker/istat-mirror-shim.py,
# the Rust showcase's) pages the mirrored file. The other three sources are
# plain GETs and point at the release assets directly.
ENV ASSETS=https://github.com/robertogallea/laravel-codicefiscale-showcase/releases/download/anpr-sources
ENV CODICEFISCALE_SOURCE_MUNICIPALITIES=${ASSETS}/ANPR_archivio_comuni.csv \
    CODICEFISCALE_SOURCE_SUPPRESSED_MUNICIPALITIES=http://127.0.0.1:8099/ISTAT_comuni_soppressi.json \
    CODICEFISCALE_SOURCE_COUNTRIES=${ASSETS}/tabella_2_statiesteri.xlsx \
    CODICEFISCALE_SOURCE_HISTORICAL_COUNTRIES=${ASSETS}/ISTAT_storico_paesi_esteri.json \
    CODICEFISCALE_DATASET_PATH=/app/storage/codicefiscale/places.json \
    APP_BASE_PATH=/app

# Changing this value invalidates the layer below, so a refresh
# (`--build-arg DATASET_REFRESH=...`) downloads the sources again instead of
# reusing the cached dataset.
#
# buildx's docker-container driver (the publish workflow) exports
# OTEL_EXPORTER_OTLP_TRACES_ENDPOINT=unix:///dev/otel-grpc.sock into every RUN,
# and the framework refuses to start with a non-http OTLP endpoint, so the
# build step unsets it.
ARG DATASET_REFRESH=none
RUN unset OTEL_EXPORTER_OTLP_TRACES_ENDPOINT OTEL_EXPORTER_OTLP_ENDPOINT \
    && mkdir -p /app/storage/codicefiscale \
    && echo "dataset refresh: ${DATASET_REFRESH}" \
    && (python3 /usr/local/share/istat-mirror-shim.py 8099 "$ASSETS" & echo $! > /tmp/shim.pid) \
    && for i in $(seq 50); do python3 -c "import socket; socket.create_connection(('127.0.0.1', 8099), 1).close()" 2>/dev/null && break; sleep 0.2; done \
    && codice-fiscale-studio codice-fiscale:update-places \
    && kill "$(cat /tmp/shim.pid)" \
    && test -s "$CODICEFISCALE_DATASET_PATH"


# 3. Runtime: the binary, public/ and the dataset. Debian slim like the Rust
#    showcase's image.
FROM debian:bookworm-slim AS runtime

RUN useradd --system --create-home --home-dir /app --shell /usr/sbin/nologin app

WORKDIR /app

COPY --from=builder /out/codice-fiscale-studio /usr/local/bin/codice-fiscale-studio
COPY --from=builder --chown=app:app /src/public ./public
COPY --from=dataset --chown=app:app /app/storage ./storage
COPY docker/entrypoint.sh /usr/local/bin/entrypoint
RUN chmod +x /usr/local/bin/entrypoint \
    && mkdir -p storage/app storage/framework storage/logs \
    && chown -R app:app storage

# APP_KEY is not baked in: the host provides it (the entrypoint makes a
# throwaway one when it does not). The People directory's SQLite file lives in
# storage/app, owned by the runtime user, and the dataset (loaded in memory at
# boot) in storage/codicefiscale. The container's disk is ephemeral, so
# the entrypoint migrates and seeds on every start.
#
# The session driver is the cookie driver: the Rust showcase keeps its session
# in an encrypted cookie (laravel-rust's default), and so does Laravel Go by
# default. The database driver would write SQLite on every request. The cache
# and queue are in memory and synchronous so that nothing needs a table.
ENV APP_ENV=production \
    APP_DEBUG=false \
    APP_BASE_PATH=/app \
    SERVER_HOST=0.0.0.0 \
    PORT=10000 \
    DATABASE_URL=sqlite:storage/app/database.sqlite \
    CODICEFISCALE_DATASET_PATH=/app/storage/codicefiscale/places.json \
    SESSION_DRIVER=cookie \
    SESSION_COOKIE=laravel_session \
    CACHE_STORE=memory \
    QUEUE_CONNECTION=sync \
    LOG_CHANNEL=stderr

USER app

EXPOSE 10000

ENTRYPOINT ["entrypoint"]
