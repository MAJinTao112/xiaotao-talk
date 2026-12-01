FROM golang:1.25.4-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY api ./api
COPY cmd ./cmd
COPY internal ./internal
COPY pkg ./pkg
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -o /out/gateway ./cmd/gateway && \
    CGO_ENABLED=0 go build -trimpath -o /out/rpc ./cmd/rpc_service

FROM alpine:3.22
WORKDIR /app
RUN apk add --no-cache ca-certificates curl netcat-openbsd tzdata && \
    mkdir -p /app/static/avatars /app/static/files /app/certs
COPY --from=build /out/ /app/
