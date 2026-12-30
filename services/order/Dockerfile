# Build stage
FROM golang:1 AS build

WORKDIR /src
COPY . .

RUN CGO_ENABLED=0 go build -o /order ./services/order

# Runtime stage
FROM debian:bookworm-slim

COPY --from=build /order /order

USER nobody:nogroup

ENTRYPOINT ["/order"]
