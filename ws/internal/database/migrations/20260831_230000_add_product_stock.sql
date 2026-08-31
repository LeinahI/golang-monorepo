-- +goose Up
ALTER TABLE products
    ADD COLUMN stock INTEGER NOT NULL DEFAULT 0 CHECK (stock >= 0);

UPDATE products SET stock = 100 WHERE stock = 0;

-- +goose Down
ALTER TABLE products DROP COLUMN stock;
