FROM node:22-alpine AS assets
WORKDIR /src
COPY package*.json ./
RUN npm ci --ignore-scripts --no-audit --no-fund
COPY scripts ./scripts
COPY web/static ./web/static
RUN npm run assets

FROM golang:1.26.12-alpine AS build
WORKDIR /src
COPY go.* ./
RUN go mod download
COPY . .
COPY --from=assets /src/web/static ./web/static
RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -ldflags="-s -w" -o /community ./cmd/server

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata && addgroup -S app && adduser -S -G app app && mkdir -p /data && chown app:app /data
COPY --from=build /community /usr/local/bin/community
USER app
ENV APP_ADDR=:8080 APP_DATA_DIR=/data
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s CMD wget -q -O /dev/null http://127.0.0.1:8080/healthz || exit 1
ENTRYPOINT ["/usr/local/bin/community"]
