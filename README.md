# Order Management System

Inventory service in Go with PostgreSQL.

## Run
    cp .env.example .env    # then set a password
    docker compose up -d --build
    curl localhost:8080/healthz

## Limitations
No authentication yet. Local development only.
