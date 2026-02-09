FROM golang:1.24.12-alpine AS builder

WORKDIR /app

COPY go.mod ./
COPY internal ./internal
COPY ui ./ui
COPY main.go ./

RUN go build -o /app/metasearch ./

FROM alpine:3.19

WORKDIR /app

COPY --from=builder /app/metasearch ./metasearch
COPY ui ./ui

EXPOSE 8080

CMD ["./metasearch"]
