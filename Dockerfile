# syntax=docker/dockerfile:1

FROM golang:1.23.3 AS build-stage

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY pkg ./pkg/

RUN CGO_ENABLED=0 GOOS=linux go build cmd/main.go

FROM alpine AS final

WORKDIR /

COPY --from=build-stage app/main /repeater

ARG UID=10001

RUN adduser \
  --disabled-password \
  --gecos "" \
  --home "/nonexistent" \
  --shell "/sbin/nologin" \
  --no-create-home \
  --uid "${UID}" \
  appuser

USER appuser

ENTRYPOINT ["/repeater"]
