# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY main.go ./

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o log-streamer .

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /app/log-streamer .
COPY application.log .

EXPOSE 8080

ENTRYPOINT ["./log-streamer"]
CMD ["-log=application.log", "-port=8080", "-filter=INFO"]
