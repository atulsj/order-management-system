CREATE SCHEMA payments;
CREATE TABLE payments.payments (
    order_id     TEXT   PRIMARY KEY,
    amount_minor BIGINT NOT NULL CHECK (amount_minor > 0),
    status       TEXT   NOT NULL DEFAULT 'CHARGED'
                 CHECK (status IN ('CHARGED', 'REFUNDED'))
);
