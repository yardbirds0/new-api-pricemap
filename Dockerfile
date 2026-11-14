# syntax=docker/dockerfile:1

FROM node:22-bookworm-slim AS web-builder
WORKDIR /src/web
COPY web/package.json web/package-lock.json* ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM node:22-bookworm-slim AS agent-builder
WORKDIR /src/agent
COPY agent/package.json agent/package-lock.json ./
RUN npm ci --omit=dev --ignore-scripts
COPY agent/manager-tools.ts ./

FROM golang:1.26-bookworm AS go-builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ ./cmd/
COPY internal/ ./internal/
ARG TARGETOS=linux
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags="-s -w" -o /out/pricemap ./cmd/server

FROM node:22-bookworm-slim AS runtime
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates tzdata wget \
    && rm -rf /var/lib/apt/lists/* \
    && groupadd --gid 10001 pricemap \
    && useradd --uid 10001 --gid 10001 --create-home --shell /usr/sbin/nologin pricemap

WORKDIR /app
COPY --from=go-builder /out/pricemap /app/pricemap
COPY --from=web-builder /src/web/dist /app/web/dist
COPY --from=agent-builder /src/agent /app/agent
COPY data/ /app/data/

RUN mkdir -p /app/var && chown -R pricemap:pricemap /app

ENV TZ=Asia/Shanghai \
    GOMEMLIMIT=256MiB \
    PRICEMAP_LISTEN=0.0.0.0:8787 \
    PRICEMAP_DATA_DIR=/app/var \
    PRICEMAP_WEB_DIR=/app/web/dist \
    PRICEMAP_SOURCES=/app/data/source-recipes.json \
    PRICEMAP_EXTENSION=/app/agent/manager-tools.ts \
    PRICEMAP_PI_COMMAND=/app/agent/node_modules/@earendil-works/pi-coding-agent/dist/bundle/cli.js \
    PRICEMAP_WEB_AUTH=true

USER pricemap
VOLUME ["/app/var"]
EXPOSE 8787

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8787/healthz >/dev/null || exit 1

ENTRYPOINT ["/app/pricemap"]
