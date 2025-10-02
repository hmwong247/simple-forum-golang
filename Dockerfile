FROM golang:1.24-alpine AS builder

WORKDIR /src

COPY go.mod go.sum .
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -ldflags '-s -w' -v -o ./main ./cmd/main.go

FROM scratch
WORKDIR /opt/simple_forum
COPY --from=builder /src/main ./main

EXPOSE 9600
CMD ["./main"]
