FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY . .
RUN go mod tidy
RUN go mod download



RUN go build  .


EXPOSE 3000

CMD ["./profile-go"]
