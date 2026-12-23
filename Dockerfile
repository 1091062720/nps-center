# Multi-stage Dockerfile for standalone builds (CI / self-host)
FROM node:22-alpine AS web
WORKDIR /src/web
COPY web/package.json web/pnpm-lock.yaml* ./
RUN corepack enable && pnpm install --frozen-lockfile || npm install
COPY web/ ./
RUN pnpm build || npm run build

FROM golang:1.24-alpine AS builder
WORKDIR /src
ENV CGO_ENABLED=0
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
COPY --from=web /src/web/dist ./web/dist
ARG VERSION=1.0.0
RUN go build -trimpath -ldflags "-s -w -X main.Version=${VERSION}" -o /out/nps-center ./cmd/nps-center

FROM scratch
ENV TZ=Asia/Shanghai
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder /out/nps-center /nps-center
VOLUME /data
EXPOSE 9080
ENTRYPOINT ["/nps-center", "-addr=:9080", "-data=/data"]
