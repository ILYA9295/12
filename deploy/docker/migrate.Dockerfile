FROM golang:1.26.12-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/migrate ./cmd/migrate
COPY internal ./internal
COPY migrations ./migrations
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/stardate-migrate ./cmd/migrate

FROM alpine:3.25.1
RUN apk update \
    && apk upgrade --no-cache \
    && apk add --no-cache ca-certificates \
    && addgroup -S -g 10001 stardate \
    && adduser -S -D -H -u 10001 -G stardate stardate
COPY --from=build /out/stardate-migrate /usr/local/bin/stardate-migrate
USER 10001:10001
ENTRYPOINT ["/usr/local/bin/stardate-migrate"]
