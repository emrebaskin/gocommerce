# build stage
FROM golang:1.21-alpine AS builder
WORKDIR /src

# certificates & build deps
RUN apk add --no-cache git build-base

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /app/bin/server ./app

# final stage
FROM alpine:3.18
RUN apk add --no-cache ca-certificates
COPY --from=builder /app/bin/server /usr/local/bin/server
WORKDIR /app
EXPOSE 8000
ENV GIN_MODE=release
CMD ["/usr/local/bin/server"]
