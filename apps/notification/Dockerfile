ARG GO_VERSION=1.27.0
FROM golang:${GO_VERSION}-bookworm AS builder
WORKDIR /src/apps/notification
COPY api /src/api
COPY apps/notification/go.mod apps/notification/go.sum* ./
RUN go mod download && go mod verify
COPY apps/notification/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /app/bin ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /app/bin /app/bin
ENTRYPOINT ["/app/bin"]
