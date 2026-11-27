FROM golang:1.27-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/bienend_backend_creator ./cmd/bienend_backend_creator

FROM alpine:3.20

WORKDIR /app

COPY --from=builder /bin/bienend_backend_creator /usr/local/bin/bienend_backend_creator

ENTRYPOINT ["bienend_backend_creator"]
