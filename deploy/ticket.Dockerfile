ARG GO_VERSION=1.27.0
FROM golang:${GO_VERSION}-bookworm AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY cmd/ticket/ ./cmd/ticket/
COPY internal/ticket/ ./internal/ticket/
COPY config/*.go ./config/
COPY pkg/ ./pkg/
RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -ldflags="-s -w" -o /app/bin ./cmd/ticket

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /app/bin /app/bin
ENTRYPOINT ["/app/bin"]
