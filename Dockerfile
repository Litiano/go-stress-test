FROM golang:1.26.1

RUN mkdir /app

WORKDIR /app

COPY . .

RUN go build

ENTRYPOINT ["/app/go-stress-test", "stressTest"]
