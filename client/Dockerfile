FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY client/ ./client/

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /tcp-client ./client/

FROM alpine:latest

COPY --from=builder /tcp-client /tcp-client

ENTRYPOINT ["/tcp-client"]
CMD ["-addr", "tcp-server:9000", "-interval", "2s"]
