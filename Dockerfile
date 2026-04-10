# syntax=docker/dockerfile:1

FROM golang:1.24-alpine AS build
WORKDIR /src
ENV CGO_ENABLED=0 GOTOOLCHAIN=auto

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -trimpath -ldflags="-s -w" -o /bin/api ./cmd/api

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tini
USER nobody
COPY --from=build /bin/api /api
EXPOSE 8080
ENTRYPOINT ["/sbin/tini", "--"]
CMD ["/api"]
