# syntax=docker/dockerfile:1
#
# 生产镜像：后端 Go + 前端 React（board/），前端由后端同源托管。
#
# ---------- 前端构建（React + BoardUI） ----------
FROM node:22-alpine AS web
ARG NPM_REGISTRY=https://registry.npmmirror.com
WORKDIR /src/board
COPY board/package.json board/package-lock.json* ./
RUN npm config set registry "$NPM_REGISTRY" && npm ci --no-audit --no-fund
COPY board/ .
RUN npm run build

# ---------- 后端构建 ----------
FROM golang:1.27-alpine AS build
WORKDIR /src
ENV CGO_ENABLED=0 GOPROXY=https://goproxy.cn,direct
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/board/dist /src/web/dist
RUN go build -trimpath -ldflags "-s -w" -o /out/planmaster ./cmd/server

# ---------- 运行镜像 ----------
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata && \
    adduser -D -H -u 10001 app && \
    mkdir -p /data && chown app:app /data
WORKDIR /app
COPY --from=build /out/planmaster /app/planmaster
COPY --from=build /src/web/dist /app/web/dist
COPY deploy/entrypoint.sh /app/entrypoint.sh
RUN chmod +x /app/entrypoint.sh

ENV PORT=8080 \
    PLAN_DATA_DIR=/data \
    SEED_DEMO=1 \
    TZ=Asia/Shanghai
VOLUME ["/data"]
EXPOSE 8080
USER app
ENTRYPOINT ["/app/entrypoint.sh"]
