ARG GO_VERSION=1.27.0

FROM golang:${GO_VERSION}-bookworm AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download && go mod verify

COPY . .

RUN CGO_ENABLED=0 go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /app/bin \
    ./cmd/atk


FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /app/bin /app/bin

ENTRYPOINT ["/app/bin"]
