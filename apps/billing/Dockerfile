ARG GO_VERSION=1.27.0
FROM golang:${GO_VERSION}-bookworm AS builder
WORKDIR /src/apps/billing
COPY pkg /src/pkg
COPY apps/billing/go.mod apps/billing/go.sum* ./
RUN go mod download && go mod verify
COPY apps/billing/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /app/bin ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /app/bin /app/bin
ENTRYPOINT ["/app/bin"]
