FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod ./
COPY . .

RUN go build -o oom-test .

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/

COPY --from=builder /app/oom-test .

CMD ["./oom-test"]
