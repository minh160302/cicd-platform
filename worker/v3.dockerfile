FROM golang:1.25.5 AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o app .

FROM ubuntu:18.04

RUN apt-get update && \
    apt-get install -y ca-certificates amqp-tools \
       --no-install-recommends && \
    rm -rf /var/lib/apt/lists/*

WORKDIR /root/

COPY --from=builder /app/app .

CMD ["sh", "-c", "MESSAGE=$(/usr/bin/amqp-consume --url=$BROKER_URL -q $QUEUE -c 1 cat) && /root/app \"$MESSAGE\""]
