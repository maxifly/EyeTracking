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
COPY examples/options.yml /data/options.yml

ENV EYETRACKING_CONFIG=/data/options.yml

EXPOSE 8100

ENTRYPOINT ["./eyetracking"]
