-- +goose Up
ALTER TABLE orders
    ADD COLUMN uuid UUID NOT NULL DEFAULT gen_random_uuid(),
    ADD COLUMN order_number VARCHAR(32) NOT NULL DEFAULT '',
    ADD COLUMN qr_payload TEXT NOT NULL DEFAULT '',
    ADD COLUMN subtotal NUMERIC(12, 2) NOT NULL DEFAULT 0 CHECK (subtotal >= 0),
    ADD COLUMN discount_amount NUMERIC(12, 2) NOT NULL DEFAULT 0 CHECK (discount_amount >= 0),
    ADD COLUMN had_prestige_at_checkout BOOLEAN NOT NULL DEFAULT FALSE;

CREATE UNIQUE INDEX idx_orders_uuid ON orders (uuid);
CREATE UNIQUE INDEX idx_orders_order_number ON orders (order_number);

CREATE TABLE user_prestige (
    id              BIGSERIAL PRIMARY KEY,
    user_id         BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    granted_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at      TIMESTAMPTZ NOT NULL,
    source_order_id BIGINT REFERENCES orders (id) ON DELETE SET NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_user_prestige_user_id ON user_prestige (user_id);
CREATE INDEX idx_user_prestige_expires_at ON user_prestige (expires_at);

-- +goose Down
DROP TABLE IF EXISTS user_prestige;

DROP INDEX IF EXISTS idx_orders_order_number;
DROP INDEX IF EXISTS idx_orders_uuid;

ALTER TABLE orders
    DROP COLUMN IF EXISTS had_prestige_at_checkout,
    DROP COLUMN IF EXISTS discount_amount,
    DROP COLUMN IF EXISTS subtotal,
    DROP COLUMN IF EXISTS qr_payload,
    DROP COLUMN IF EXISTS order_number,
    DROP COLUMN IF EXISTS uuid;