CREATE SCHEMA inventory;

CREATE TABLE inventory.products (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    sku         TEXT   NOT NULL UNIQUE,
    name        TEXT   NOT NULL,
    price_minor BIGINT NOT NULL CHECK (price_minor > 0),
    available   INT    NOT NULL CHECK (available >= 0)
);
