# syntax=docker/dockerfile:1

# One image holds the server and the admin commands. Compose picks which to run.
# Base images are pinned by digest, so a build can be repeated exactly;
# Dependabot proposes new digests weekly.
FROM golang:1.26.12-alpine@sha256:4d2cf55d41880773be5cf6ad35fbdd53d3555d44e476a7892594482eac973bbe AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /out/ \
    ./cmd/server ./cmd/migrate ./cmd/seed

FROM alpine:3.25@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e
RUN apk add --no-cache ca-certificates \
 && adduser -D -H -u 10001 dfipam \
 && mkdir -p /data/attachments && chown dfipam:dfipam /data/attachments && chmod 700 /data/attachments
COPY --from=build /out/ /app/
USER dfipam
EXPOSE 8080
CMD ["/app/server"]
