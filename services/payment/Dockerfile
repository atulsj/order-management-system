# Build stage
FROM golang:1 AS build

WORKDIR /src
COPY . .

RUN CGO_ENABLED=0 go build -o /payment ./services/payment

# Runtime stage
FROM debian:bookworm-slim

COPY --from=build /payment /payment

USER nobody:nogroup

ENTRYPOINT ["/payment"]
