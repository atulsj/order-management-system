# Build stage
FROM golang:1 AS build

WORKDIR /src
COPY . .

RUN CGO_ENABLED=0 go build -o /inventory ./services/inventory

# Runtime stage
FROM debian:bookworm-slim

COPY --from=build /inventory /inventory

USER nobody:nogroup

ENTRYPOINT ["/inventory"]
