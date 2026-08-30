-- +goose Up
ALTER TABLE users
    ADD COLUMN uuid UUID NOT NULL DEFAULT gen_random_uuid();

CREATE UNIQUE INDEX idx_users_uuid ON users (uuid);

ALTER TABLE product_categories
    ADD COLUMN uuid UUID NOT NULL DEFAULT gen_random_uuid();

CREATE UNIQUE INDEX idx_product_categories_uuid ON product_categories (uuid);

ALTER TABLE products
    ADD COLUMN uuid UUID NOT NULL DEFAULT gen_random_uuid();

CREATE UNIQUE INDEX idx_products_uuid ON products (uuid);

-- +goose Down
DROP INDEX IF EXISTS idx_products_uuid;
ALTER TABLE products DROP COLUMN IF EXISTS uuid;

DROP INDEX IF EXISTS idx_product_categories_uuid;
ALTER TABLE product_categories DROP COLUMN IF EXISTS uuid;

DROP INDEX IF EXISTS idx_users_uuid;
ALTER TABLE users DROP COLUMN IF EXISTS uuid;
