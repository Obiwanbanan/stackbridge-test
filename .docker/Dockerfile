FROM golang:1.21-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/subscriptions ./cmd/subscriptions

FROM alpine:3.20

WORKDIR /app

COPY --from=build /out/subscriptions /app/subscriptions
COPY config.yaml /app/config.yaml

EXPOSE 8080

ENTRYPOINT ["/app/subscriptions", "-config", "/app/config.yaml"]
