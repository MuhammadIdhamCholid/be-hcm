FROM golang:1.25 AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o hcmosi main.go

FROM gcr.io/distroless/base-debian10

WORKDIR /app

COPY --from=builder /app/hcmosi .
COPY --from=builder /app/config ./config

EXPOSE 9090

CMD ["./hcmosi"]
