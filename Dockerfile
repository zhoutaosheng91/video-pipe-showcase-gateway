# syntax=docker/dockerfile:1
FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /showcase-gateway .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=build /showcase-gateway /usr/local/bin/showcase-gateway
ENV LISTEN_ADDR=:8090 \
    UPSTREAM_URL=http://video-pipe:8080 \
    STRIP_API_PREFIX=true \
    PRICE_MULTIPLIER=1.2 \
    TRANSFORM_ENABLE=true
EXPOSE 8090
ENTRYPOINT ["/usr/local/bin/showcase-gateway"]