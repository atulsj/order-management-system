CREATE TABLE inventory.reservations (
    order_id   TEXT   NOT NULL,
    product_id BIGINT NOT NULL REFERENCES inventory.products(id),
    quantity   INT    NOT NULL CHECK (quantity > 0),
    status     TEXT   NOT NULL DEFAULT 'RESERVED'
               CHECK (status IN ('RESERVED', 'RELEASED')),
    PRIMARY KEY (order_id, product_id)
);

CREATE TABLE inventory.stock_adjustments (
    idempotency_key TEXT   PRIMARY KEY,
    product_id      BIGINT NOT NULL REFERENCES inventory.products(id),
    delta           INT    NOT NULL
);
