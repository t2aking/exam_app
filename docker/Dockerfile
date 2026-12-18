# 開発用イメージ: Go + Node.js + Laravel CLI
FROM golang:1.27-bookworm AS go

FROM node:25-bookworm

# Go を公式イメージからコピー
COPY --from=go /usr/local/go /usr/local/go
ENV GOPATH=/go \
    GOCACHE=/go/cache \
    PATH=/usr/local/go/bin:/go/bin:/opt/laravel/bin:$PATH

# Laravel CLI（バージョン固定。更新時は LARAVEL_CLI_VERSION を変える）
ARG LARAVEL_CLI_VERSION=0.5.5
ARG TARGETARCH
RUN set -eux; \
    case "$TARGETARCH" in \
      arm64) arch=aarch64-unknown-linux-gnu ;; \
      amd64) arch=x86_64-unknown-linux-gnu ;; \
      *) echo "unsupported arch: $TARGETARCH"; exit 1 ;; \
    esac; \
    mkdir -p /opt/laravel/bin; \
    curl -fsSL "https://github.com/laravel/cli-releases/releases/download/v${LARAVEL_CLI_VERSION}/laravel-cli-${arch}.tar.xz" \
      | tar -xJ -C /opt/laravel/bin --strip-components=1; \
    laravel --version

# 非 root ユーザーで動かす（Linux ホストでは --build-arg UID/GID で所有者を合わせられる。
# Docker Desktop for Mac では所有者は自動でホストのユーザーになる）
ARG UID=1000
ARG GID=1000
RUN set -eux; \
    if getent passwd node >/dev/null; then userdel -r node; fi; \
    groupadd -o -g "$GID" dev; \
    useradd -o -m -u "$UID" -g "$GID" -s /bin/bash dev; \
    mkdir -p /go /app/node_modules && chown -R dev:dev /go /app

USER dev
WORKDIR /app
