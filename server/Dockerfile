ARG GO_VERSION=1.21.3

FROM golang:${GO_VERSION}-bookworm AS builder

WORKDIR /app

COPY src/go.mod ./
RUN go mod download

COPY src/ ./
RUN CGO_ENABLED=1 GOOS=linux go build -trimpath -ldflags="-s -w" -o eyetracking .

FROM debian:bookworm-slim

RUN apt-get update \
    && apt-get install --yes --no-install-recommends ca-certificates tzdata \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY --from=builder /app/eyetracking ./eyetracking
COPY src/internal/pkg/rest/ui ./src/internal/pkg/rest/ui
RUN mkdir -p /config /log

ENV EYETRACKING_CONFIG=/config/options.yml \
    EYETRACKING_LOG_FILE=/log/eyetracking.log

EXPOSE 8100

ENTRYPOINT ["./eyetracking"]
