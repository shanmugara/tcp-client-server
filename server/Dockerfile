FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY server/ ./server/

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /tcp-server ./server/

FROM scratch

COPY --from=builder /tcp-server /tcp-server

EXPOSE 9000

ENTRYPOINT ["/tcp-server"]
CMD ["-addr", ":9000"]
