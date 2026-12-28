ARG GO_VERSION=1.27.0
FROM golang:${GO_VERSION}-bookworm AS builder
WORKDIR /src
COPY go.mod go.sum ./
COPY cmd/jwt-issuer/ ./cmd/jwt-issuer/
COPY internal/jwtissuer/ ./internal/jwtissuer/
RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -ldflags="-s -w" -o /issuer ./cmd/jwt-issuer

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /issuer /issuer
ENTRYPOINT ["/issuer"]
