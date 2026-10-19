# syntax=docker/dockerfile:1

FROM golang:1.26-alpine AS build
WORKDIR /src
RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api    ./cmd/api && \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/worker ./cmd/worker

FROM alpine:3.21
WORKDIR /app
RUN apk add --no-cache ca-certificates wget && \
    addgroup -S recova && adduser -S -G recova recova
COPY --from=build /out/api    /usr/local/bin/api
COPY --from=build /out/worker /usr/local/bin/worker
COPY --from=build /src/internal/templates /app/internal/templates
EXPOSE 8080
USER recova
ENTRYPOINT ["/usr/local/bin/api"]
