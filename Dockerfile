FROM golang:1.22-alpine AS builder
WORKDIR /src
RUN apk add --no-cache git ca-certificates
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/gmail-raw-api ./cmd/api

FROM alpine:3.20
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata
COPY --from=builder /out/gmail-raw-api /app/gmail-raw-api
COPY migrations /app/migrations
COPY scripts/start-prod.sh /app/start-prod.sh
RUN chmod +x /app/start-prod.sh
EXPOSE 8080
CMD ["/app/start-prod.sh"]
