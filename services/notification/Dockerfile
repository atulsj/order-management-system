# Build stage
FROM golang:1 AS build

WORKDIR /src
COPY . .

RUN CGO_ENABLED=0 go build -o /notification ./services/notification

# Runtime stage
FROM debian:bookworm-slim

COPY --from=build /notification /notification

USER nobody:nogroup

ENTRYPOINT ["/notification"]
