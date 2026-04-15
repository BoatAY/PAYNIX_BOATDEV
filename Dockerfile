# syntax=docker/dockerfile:1

FROM golang:1.24-alpine

WORKDIR /app

COPY . .

RUN go mod tidy

RUN go build -o /meeting

EXPOSE 8080

# CMD ["/bin/sh", "-c", "/meeting & sleep infinity"]

CMD ["/meeting"]