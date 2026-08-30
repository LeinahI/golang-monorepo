INSERT INTO product_categories (name, slug)
VALUES
    ('Electronics', 'electronics'),
    ('Books', 'books')
ON CONFLICT (slug) DO NOTHING;