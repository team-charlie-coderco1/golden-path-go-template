
FROM golang:1.27.4-alpine AS builder

WORKDIR /src

COPY go.mod go.sum* ./

RUN go mod download

COPY . .

RUN go test ./...

RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/service .

FROM scratch

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder /out/service /service

USER 65532:65532

EXPOSE 8080

ENTRYPOINT ["/service"]
