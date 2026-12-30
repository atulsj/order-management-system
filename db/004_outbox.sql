CREATE TABLE orders.outbox (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_type   TEXT   NOT NULL,
    order_id     BIGINT NOT NULL,
    published_at TIMESTAMPTZ
);

CREATE FUNCTION orders.add_event() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO orders.outbox (event_type, order_id)
    VALUES ('order.' || lower(NEW.status), NEW.id);
    RETURN NEW;
END $$;

CREATE TRIGGER order_status_event AFTER UPDATE OF status ON orders.orders
FOR EACH ROW WHEN (OLD.status IS DISTINCT FROM NEW.status)
EXECUTE FUNCTION orders.add_event();

CREATE SCHEMA notifications;
CREATE TABLE notifications.processed (event_id BIGINT PRIMARY KEY);
