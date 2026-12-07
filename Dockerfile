# syntax=docker/dockerfile:1.7

# ---- frontend build -------------------------------------------------------
FROM node:22-alpine AS web
WORKDIR /src/cmd/neptune-charge/web

# Enable pnpm through corepack; the version comes from package.json.
RUN corepack enable
COPY cmd/neptune-charge/web/package.json cmd/neptune-charge/web/pnpm-lock.yaml ./
RUN --mount=type=cache,target=/root/.local/share/pnpm/store \
    pnpm install --frozen-lockfile

COPY cmd/neptune-charge/web/ ./
RUN pnpm build

# ---- go build -------------------------------------------------------------
FROM golang:1.22-alpine AS build
WORKDIR /src

# The frontend output is embedded, so it must exist before the Go build.
COPY go.mod ./
RUN go mod download
COPY . .
COPY --from=web /src/cmd/neptune-charge/web/dist ./cmd/neptune-charge/web/dist

ARG VERSION=dev
ARG TARGETOS
ARG TARGETARCH
RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH:-amd64} \
    go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" \
    -o /out/neptune-charge ./cmd/neptune-charge

# ---- runtime --------------------------------------------------------------
FROM alpine:3.20

# tzdata keeps scheduled charging local to the deployment timezone and
# ca-certificates is needed for the HTTPS upstream.
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S neptune \
    && adduser -S -G neptune -H -h /data neptune \
    && mkdir -p /data \
    && chown -R neptune:neptune /data

COPY --from=build /out/neptune-charge /usr/local/bin/neptune-charge

# Reservations are persisted here; mount a volume to keep them across restarts.
WORKDIR /data
ENV NEPTUNE_ADDR=:8080 \
    NEPTUNE_RESERVATIONS=/data/reservations.json \
    TZ=Asia/Shanghai

USER neptune
EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8080/healthz || exit 1

ENTRYPOINT ["/usr/local/bin/neptune-charge"]
