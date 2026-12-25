FROM golang:1.26.12-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/api ./cmd/api
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/stardate-api ./cmd/api

FROM alpine:3.25.1
RUN apk update \
    && apk upgrade --no-cache \
    && apk add --no-cache ca-certificates \
    && addgroup -S -g 10001 stardate \
    && adduser -S -D -H -u 10001 -G stardate stardate
COPY --from=build /out/stardate-api /usr/local/bin/stardate-api
USER 10001:10001
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=6 \
    CMD wget --quiet --tries=1 --spider http://127.0.0.1:8080/api/v1/health/live || exit 1
ENTRYPOINT ["/usr/local/bin/stardate-api"]
