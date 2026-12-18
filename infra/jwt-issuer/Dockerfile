ARG GO_VERSION=1.27.0
FROM golang:${GO_VERSION}-bookworm AS builder
WORKDIR /app
COPY go.mod main.go ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /issuer .
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /issuer /issuer
ENTRYPOINT ["/issuer"]
