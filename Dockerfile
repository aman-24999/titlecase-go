# syntax=docker/dockerfile:1
FROM golang:1.23-alpine AS builder

WORKDIR /src
COPY go.mod main.go ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/titlecase .

FROM alpine:3.20

RUN adduser -D -u 1000 appuser
COPY --from=builder /out/titlecase /usr/local/bin/titlecase
USER appuser

ENTRYPOINT ["titlecase"]
