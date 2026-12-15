FROM --platform=$BUILDPLATFORM golang:1.23.3 AS build-stage
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY pkg ./pkg
ARG TARGETARCH
RUN CGO_ENABLED=0 GOARCH=$TARGETARCH go build -o /repeater ./cmd

FROM python:3.12-slim AS final
WORKDIR /app
RUN apt-get update && apt-get install -y --no-install-recommends libgomp1 && rm -rf /var/lib/apt/lists/* \
    && useradd --create-home --uid 10001 appuser
COPY voice.py .
RUN pip install --no-cache-dir faster-whisper==1.2.1 av==16.1.0
USER appuser
RUN python -c "import voice"
ENV HF_HUB_OFFLINE=1
COPY --from=build-stage /repeater /repeater
ENTRYPOINT ["/repeater"]
