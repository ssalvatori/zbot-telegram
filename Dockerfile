FROM --platform=$BUILDPLATFORM golang:1.27.5 AS build

ARG BUILDPLATFORM
ARG BUILDARCH
ARG TARGETOS
ARG TARGETARCH

RUN apt-get update && \
    set -- libsqlite3-dev && \
    if [ "$BUILDARCH" != "$TARGETARCH" ]; then \
      case "$TARGETARCH" in \
        arm64) set -- "$@" gcc-aarch64-linux-gnu ;; \
        amd64) set -- "$@" gcc-x86-64-linux-gnu ;; \
      esac; \
    fi && \
    apt-get install -y --no-install-recommends "$@" && \
    rm -rf /var/lib/apt/lists/*

WORKDIR /go/src/app
COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG VERSION=dev
ARG GIT_HASH=unknown
ARG BUILD_TIME=""

RUN CC=gcc && \
    if [ "$BUILDARCH" != "$TARGETARCH" ]; then \
      case "$TARGETARCH" in \
        arm64) CC=aarch64-linux-gnu-gcc ;; \
        amd64) CC=x86_64-linux-gnu-gcc ;; \
      esac; \
    fi && \
    BUILD_TIME="${BUILD_TIME:-$(TZ=UTC date -u '+%Y-%m-%dT%H:%M:%SZ')}" && \
    CC="$CC" CGO_ENABLED=1 GOOS="${TARGETOS:-linux}" GOARCH="${TARGETARCH:-amd64}" \
    go build \
      -ldflags "-X github.com/ssalvatori/zbot-telegram/zbot.version=${VERSION} \
                -X github.com/ssalvatori/zbot-telegram/zbot.buildTime=${BUILD_TIME} \
                -X github.com/ssalvatori/zbot-telegram/zbot.gitHash=${GIT_HASH}" \
      -o zbot-telegram

FROM debian:bookworm-slim

WORKDIR /app
RUN apt-get update && \
    apt-get install -y --no-install-recommends ca-certificates libsqlite3-0 && \
    update-ca-certificates && \
    rm -rf /var/lib/apt/lists/* && \
    groupadd --system --gid 10001 zbot && \
    useradd --system --uid 10001 --gid zbot --home-dir /app --no-create-home --shell /usr/sbin/nologin zbot && \
    chown zbot:zbot /app

COPY --from=build --chown=10001:10001 /go/src/app/zbot-telegram /app/zbot-telegram

USER 10001:10001

CMD ["/app/zbot-telegram"]
